package server

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/bolgov0zero/linager/internal/protocol"
	"github.com/bolgov0zero/linager/server/store"
)

func TestNetOfIsTheSiteNotTheHost(t *testing.T) {
	for in, want := range map[string]string{
		"203.0.113.77":        "203.0.113.0/24",
		"2001:db8:1:2:3::9":   "2001:db8:1:2::/64",
		"::ffff:198.51.100.9": "198.51.100.0/24",
		"not an address":      "not an address",
	} {
		if got := netOfText(in); got != want {
			t.Errorf("%s: %s, want %s", in, got, want)
		}
	}
}

func enrollTestDB(t *testing.T) *store.Store {
	t.Helper()
	dsn := os.Getenv("LINAGER_TEST_DSN")
	if dsn == "" {
		t.Skip("LINAGER_TEST_DSN is not set")
	}
	if !strings.Contains(dsn, "test") {
		t.Fatal("refusing to wipe a database whose DSN does not contain 'test'")
	}
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	conn, err := pgx.Connect(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Exec(ctx, `DROP SCHEMA public CASCADE; CREATE SCHEMA public`); err != nil {
		t.Fatal(err)
	}
	_ = conn.Close(ctx)
	db, err := store.Open(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(db.Close)
	return db
}

// enrollFrom sends a signed request of a host with a new key; remote is the address it comes from, link its install link ("" for none).
func enrollFrom(t *testing.T, h http.Handler, remote, link string) int {
	t.Helper()
	pub, priv, _ := ed25519.GenerateKey(rand.Reader)
	ts := time.Now().Unix()
	host := fmt.Sprintf("host-%x", pub[:4])
	req := protocol.EnrollRequest{Pubkey: pub, Hostname: host, OS: "Debian 12", AgentVersion: "1.0.0", Protocol: protocol.Version, TS: ts, JoinToken: link,
		Sig: ed25519.Sign(priv, protocol.EnrollSigningBytes(pub, host, ts))}
	body, _ := json.Marshal(req)
	r := httptest.NewRequest(http.MethodPost, "/v1/enroll", bytes.NewReader(body))
	r.RemoteAddr = remote
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w.Code
}

// The queue of requests cannot be filled by strangers: without a link a network gets three places and everybody together thirty; a request
// with a valid link is not stopped by that, and a link has a limit of its own.
func TestEnrollmentQueueCannotBeFilledByStrangers(t *testing.T) {
	db := enrollTestDB(t)
	ctx := context.Background()
	ap := NewAgentPort(db, nil, nil, nil, nil, slog.New(slog.NewTextHandler(io.Discard, nil)))
	ap.enrollL = newLimiter(100000, time.Minute) // the test sends many requests from one address
	ap.enrollNetL = newLimiter(100000, time.Minute)
	h := ap.Handler()

	// one network: three places, and the same host again replaces its own request
	for i := 0; i < maxPendingPerNet; i++ {
		if c := enrollFrom(t, h, fmt.Sprintf("198.51.100.%d:5000", i+1), ""); c != 200 {
			t.Fatalf("request %d of a network: %d", i, c)
		}
	}
	if c := enrollFrom(t, h, "198.51.100.200:5000", ""); c != http.StatusServiceUnavailable {
		t.Fatalf("a fourth request of the same /24 must wait, got %d", c)
	}
	// another network is not touched
	if c := enrollFrom(t, h, "203.0.113.9:5000", ""); c != 200 {
		t.Fatalf("another network: %d", c)
	}
	// an IPv6 host takes one /64, however many addresses it has
	for i := 0; i < maxPendingPerNet; i++ {
		if c := enrollFrom(t, h, fmt.Sprintf("[2001:db8:7:7::%x]:5000", i+1), ""); c != 200 {
			t.Fatalf("v6 request %d: %d", i, c)
		}
	}
	if c := enrollFrom(t, h, "[2001:db8:7:7:ffff::1]:5000", ""); c != http.StatusServiceUnavailable {
		t.Fatalf("a fourth address of the same /64: %d", c)
	}

	// all together: thirty strangers fill the queue
	for i := 0; ; i++ {
		c := enrollFrom(t, h, fmt.Sprintf("10.%d.%d.1:5000", i/250, i%250), "")
		if c == http.StatusServiceUnavailable {
			break
		}
		if c != 200 || i > maxPendingAnon+5 {
			t.Fatalf("filling the queue: %d at %d", c, i)
		}
	}
	anon := 0
	list, _ := db.PendingEnrollments(ctx)
	for _, e := range list {
		if e.TokenID == 0 {
			anon++
		}
	}
	if anon != maxPendingAnon {
		t.Fatalf("the queue of strangers holds %d, want %d", anon, maxPendingAnon)
	}

	// a valid link still gets in, though the queue of strangers is full
	secret, label, hash, err := newJoinSecret()
	if err != nil {
		t.Fatal(err)
	}
	tok, err := db.CreateJoinToken(ctx, store.JoinToken{Label: label, Kind: "link", CreatedBy: "test", ExpiresAt: time.Now().Add(time.Hour), MaxUses: 0}, hash)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < maxPendingPerLink; i++ {
		if c := enrollFrom(t, h, "192.0.2.10:5000", secret); c != 200 {
			t.Fatalf("a valid link while the queue of strangers is full, request %d: %d", i, c)
		}
	}
	// the link has its own limit, and a refused request does not spend a use
	if c := enrollFrom(t, h, "192.0.2.10:5000", secret); c != http.StatusServiceUnavailable {
		t.Fatalf("a link over its limit: %d", c)
	}
	got, _ := db.JoinTokenByHash(ctx, hash)
	if got.Uses != maxPendingPerLink || got.ID != tok.ID {
		t.Fatalf("uses of the link: %d, want %d", got.Uses, maxPendingPerLink)
	}
	// a wrong link is refused as before
	if c := enrollFrom(t, h, "192.0.2.10:5000", "lk_"+strings.Repeat("A", 22)); c != http.StatusUnauthorized {
		t.Fatalf("a wrong link: %d", c)
	}
}
