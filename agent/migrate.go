package agent

// Moving to another Linager server (protocol.TypeMigrate). The agent registers at the target with its own key, carries
// the history over if asked, tries the target and asks the source for the last word. Until that word nothing of its own
// state changes, so whatever fails leaves it where it was. The attempt lives only as long as the connection to the
// source: the source sends the command again after a reconnect.

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/bolgov0zero/linager/internal/pki"
	"github.com/bolgov0zero/linager/internal/protocol"
)

// migrateGoWait is how long the agent waits for the word of the source after "ready".
var migrateGoWait = time.Minute

// moved is what an attempt that succeeded hands to the session: the new state to write.
type moved struct {
	id   string
	st   State
	cert []byte
}

type migration struct {
	mu     sync.Mutex
	id     string
	cancel context.CancelFunc
	word   chan bool  // the answer of the source to "ready"
	done   chan moved // the session switches when something comes here
}

func newMigration() *migration { return &migration{done: make(chan moved, 1)} }

// start begins an attempt; the same one twice is one, another one replaces it.
func (m *migration) start(ctx context.Context, cmd protocol.Migrate, run func(ctx context.Context, word <-chan bool) (*moved, string, error),
	report func(state, reason string), log func(err error)) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.id == cmd.ID && m.cancel != nil {
		return
	}
	if m.cancel != nil {
		m.cancel()
	}
	ctx, cancel := context.WithCancel(ctx)
	word := make(chan bool, 1)
	m.id, m.cancel, m.word = cmd.ID, cancel, word
	go func() {
		res, reason, err := run(ctx, word)
		m.mu.Lock()
		current := m.id == cmd.ID
		if current && res == nil {
			m.id, m.cancel = "", nil // the source may ask again
		}
		m.mu.Unlock()
		if !current || errors.Is(ctx.Err(), context.Canceled) {
			return // canceled, replaced or the connection is gone
		}
		if err != nil {
			log(err)
			report(protocol.MigrateFailed, reason)
			return
		}
		if res != nil {
			m.done <- *res
		}
	}()
}

// answer passes the word of the source to the attempt.
func (m *migration) answer(id string, goOn bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.id != id || m.cancel == nil {
		return
	}
	if !goOn {
		m.cancel() // the attempt ends itself and cleans up at the target
		m.id, m.cancel = "", nil
		return
	}
	select {
	case m.word <- true:
	default:
	}
}

// migrateTarget is an attempt at one target.
type migrateTarget struct {
	cmd    protocol.Migrate
	o      RunOptions
	st     State // of the source
	cert   tls.Certificate
	key    ed25519.PrivateKey
	report func(state, reason string)
}

func (t *migrateTarget) run(ctx context.Context, word <-chan bool) (res *moved, reason string, err error) {
	t.report(protocol.MigrateCheck, "")
	der, _, err := probe(ctx, t.cmd.Address)
	if err != nil {
		return nil, protocol.MigrateErrAddress, fmt.Errorf("cannot reach %s: %w", t.cmd.Address, err)
	}
	if _, ok := pki.AcceptServer(der, t.cmd.Fingerprint); !ok {
		return nil, protocol.MigrateErrPin, errors.New("the certificate of the target is not the expected one")
	}
	t.report(protocol.MigrateRegister, "")
	pub := t.key.Public().(ed25519.PublicKey)
	ts := time.Now().Unix()
	body, _ := json.Marshal(protocol.MigrateJoinRequest{Pubkey: pub, Hostname: hostname(), OS: helloOS(), AgentVersion: t.o.AgentVersion,
		TS: ts, Sig: ed25519.Sign(t.key, protocol.MigrateJoinSigningBytes(pub, ts))})
	base := "https://" + t.cmd.Address
	anon := &http.Client{Timeout: 30 * time.Second, Transport: &http.Transport{TLSClientConfig: pinnedTLS(t.cmd.Fingerprint, nil), DisableKeepAlives: true}}
	var join protocol.MigrateJoinResponse
	// the limit on registrations of one address may be hit when many devices behind it move at once
	for try := 0; ; try++ {
		err = doJSON(ctx, anon, http.MethodPost, base+"/v1/migrate/join", body, &join)
		if err == nil {
			break
		}
		if try >= 2 {
			return nil, protocol.MigrateErrRefused, fmt.Errorf("the target refused: %w", err)
		}
		select {
		case <-ctx.Done():
			return nil, "", ctx.Err()
		case <-time.After(time.Duration(try+1) * 2 * time.Second):
		}
	}
	certPEM := []byte(join.CertPEM)
	cert, err := tls.X509KeyPair(certPEM, pki.MarshalPrivateKey(t.key))
	if err != nil {
		return nil, protocol.MigrateErrInternal, fmt.Errorf("certificate of the target: %w", err)
	}
	target := &http.Client{Timeout: time.Minute, Transport: &http.Transport{TLSClientConfig: pinnedTLS(t.cmd.Fingerprint, &cert)}}
	defer target.CloseIdleConnections()
	defer func() {
		if res == nil { // not coming: the target throws away what was sent ahead
			abort, cancel := context.WithTimeout(context.WithoutCancel(ctx), 30*time.Second)
			defer cancel()
			_ = doJSON(abort, target, http.MethodPost, base+"/v1/migrate/abort", []byte("{}"), &struct{}{})
		}
	}()
	if t.cmd.History {
		t.report(protocol.MigrateHistory, "")
		if err := t.history(ctx, target, base); err != nil {
			return nil, protocol.MigrateErrHistory, fmt.Errorf("history: %w", err)
		}
	}
	// the trial: the target takes the new certificate
	if err := doJSON(ctx, target, http.MethodGet, base+"/v1/migrate/hello", nil, &struct{}{}); err != nil {
		return nil, protocol.MigrateErrRefused, fmt.Errorf("trial connection: %w", err)
	}
	t.report(protocol.MigrateReady, "")
	select {
	case <-ctx.Done():
		return nil, "", ctx.Err()
	case <-word:
	case <-time.After(migrateGoWait):
		return nil, protocol.MigrateErrInternal, errors.New("the source did not answer")
	}
	return &moved{id: t.cmd.ID, st: State{Server: t.cmd.Address, ServerFP: t.cmd.Fingerprint, ServerID: join.ServerID, CmdPubkey: join.CmdPubkey}, cert: certPEM}, "", nil
}

// history carries the pieces the source gives to the target, as they are (compressed), one at a time.
func (t *migrateTarget) history(ctx context.Context, target *http.Client, base string) error {
	source := &http.Client{Timeout: time.Minute, Transport: &http.Transport{TLSClientConfig: pinnedTLS(t.st.ServerFP, &t.cert)}}
	defer source.CloseIdleConnections()
	cursor := ""
	for n := 0; n < 100_000; n++ {
		var piece []byte
		var next, encoding string
		err := retry(ctx, func() error {
			req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://"+t.st.Server+"/v1/migrate/export?cursor="+url.QueryEscape(cursor), nil)
			if err != nil {
				return err
			}
			req.Header.Set("Accept-Encoding", "gzip") // asked for by hand, so the body stays as it came
			resp, err := source.Do(req)
			if err != nil {
				return err
			}
			defer func() { _ = resp.Body.Close() }()
			if resp.StatusCode != http.StatusOK {
				return fmt.Errorf("export: %s", resp.Status)
			}
			next, encoding = resp.Header.Get(protocol.HeaderCursor), resp.Header.Get("Content-Encoding")
			piece, err = io.ReadAll(io.LimitReader(resp.Body, 16<<20))
			return err
		})
		if err != nil {
			return err
		}
		err = retry(ctx, func() error {
			req, err := http.NewRequestWithContext(ctx, http.MethodPost, base+"/v1/migrate/import", bytes.NewReader(piece))
			if err != nil {
				return err
			}
			req.Header.Set("Content-Type", "application/json")
			if encoding != "" {
				req.Header.Set("Content-Encoding", encoding)
			}
			resp, err := target.Do(req)
			if err != nil {
				return err
			}
			defer func() { _ = resp.Body.Close() }()
			if resp.StatusCode != http.StatusOK {
				return fmt.Errorf("import: %s", resp.Status)
			}
			_, _ = io.Copy(io.Discard, resp.Body)
			return nil
		})
		if err != nil {
			return err
		}
		if next == "" {
			return nil
		}
		cursor = next
	}
	return errors.New("the history does not end")
}

// retry tries a step a few times, so that a short break does not lose what has gone already.
func retry(ctx context.Context, f func() error) error {
	var err error
	for i := range 4 {
		if err = f(); err == nil || ctx.Err() != nil {
			return err
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(time.Duration(i+1) * time.Second):
		}
	}
	return err
}

// The new state of a move is written beside the old one and takes its place in one step: state.next.json appearing is
// that step. finishMigration completes it, also after a stop in the middle.
const (
	nextCertFile  = "agent.crt.next"
	nextStateFile = "state.next.json"
)

func saveMigrated(dir string, st *State, certPEM []byte) error {
	_ = os.Remove(filepath.Join(dir, nextStateFile))
	if err := writeSynced(filepath.Join(dir, nextCertFile), certPEM); err != nil {
		return err
	}
	b, _ := json.Marshal(st)
	tmp := filepath.Join(dir, nextStateFile+".tmp")
	if err := writeSynced(tmp, b); err != nil {
		return err
	}
	if err := os.Rename(tmp, filepath.Join(dir, nextStateFile)); err != nil {
		return err
	}
	return finishMigration(dir)
}

func finishMigration(dir string) error {
	next := filepath.Join(dir, nextStateFile)
	if _, err := os.Stat(next); err != nil {
		return nil // nothing to finish
	}
	if err := os.Rename(filepath.Join(dir, nextCertFile), filepath.Join(dir, certFile)); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return os.Rename(next, filepath.Join(dir, stateFile))
}

func writeSynced(path string, data []byte) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o600) //nolint:gosec // fixed names inside the data dir
	if err != nil {
		return err
	}
	if _, err := f.Write(data); err != nil {
		_ = f.Close()
		return err
	}
	if err := f.Sync(); err != nil {
		_ = f.Close()
		return err
	}
	return f.Close()
}
