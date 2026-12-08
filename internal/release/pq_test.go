package release

import (
	"crypto/ed25519"
	"crypto/rand"
	"os"
	"strings"
	"testing"

	"github.com/bolgov0zero/linager/internal/release/releasetest"
)

// A signature made by minisign 2 itself verifies.
func TestVerifyRealMinisign2Fixture(t *testing.T) {
	msg, err := os.ReadFile("testdata/pq/message.txt")
	if err != nil {
		t.Fatal(err)
	}
	sig, err := os.ReadFile("testdata/pq/message.txt.minisig2")
	if err != nil {
		t.Fatal(err)
	}
	pq, err := ParsePQPublicKey(releasetest.PublicKey)
	if err != nil {
		t.Fatal(err)
	}
	_, priv, _ := ed25519.GenerateKey(rand.Reader)
	k := &Key{Pub: priv.Public().(ed25519.PublicKey), PQ: pq}
	ed := signFile(priv, k.ID, msg, true, "t")
	if err := k.Verify(msg, ed, string(sig)); err != nil {
		t.Fatalf("a signature made by minisign 2 must verify: %v", err)
	}
	if err := k.Verify(msg, ed, strings.ReplaceAll(string(sig), "\n", "\r\n")); err != nil {
		t.Fatalf("with Windows line ends: %v", err)
	}
}

// Both signatures are required: either one alone, or one by another key, is refused.
func TestBothSignaturesRequired(t *testing.T) {
	msg := []byte("manifest")
	_, priv, _ := ed25519.GenerateKey(rand.Reader)
	_, stranger, _ := ed25519.GenerateKey(rand.Reader)
	pq, err := ParsePQPublicKey(releasetest.PublicKey)
	if err != nil {
		t.Fatal(err)
	}
	k := &Key{Pub: priv.Public().(ed25519.PublicKey), PQ: pq}
	ed, pqSig := signFile(priv, k.ID, msg, true, "t"), releasetest.Sign(msg)
	if err := k.Verify(msg, ed, pqSig); err != nil {
		t.Fatal(err)
	}
	other, err := ParsePQPublicKey(releasetest.OtherPublicKey)
	if err != nil {
		t.Fatal(err)
	}
	for name, c := range map[string]struct {
		key     *Key
		ed, pq  string
		message []byte
	}{
		"no post-quantum signature":    {k, ed, "", msg},
		"no Ed25519 signature":         {k, "", pqSig, msg},
		"garbage":                      {k, ed, "garbage", msg},
		"Ed25519 by another key":       {k, signFile(stranger, k.ID, msg, true, "t"), pqSig, msg},
		"post-quantum by another key":  {&Key{Pub: k.Pub, PQ: other}, ed, pqSig, msg},
		"post-quantum of another text": {k, ed, releasetest.Sign([]byte("other")), msg},
		"changed message":              {k, ed, pqSig, []byte("manifesu")},
		"Ed25519 file in its place":    {k, ed, ed, msg},
	} {
		if c.key.Verify(c.message, c.ed, c.pq) == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}

// The programs of a release carry both keys, and the post-quantum one is the line the repository publishes.
func TestEmbeddedKeys(t *testing.T) {
	k, err := Embedded()
	if err != nil || k.PQ == nil {
		t.Fatalf("both keys must be built in: %v", err)
	}
	published, err := os.ReadFile("../../packaging/release-pq.pub")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(published), PQPublicKey) {
		t.Fatal("PQPublicKey is not the key of packaging/release-pq.pub")
	}
	app, err := os.ReadFile("../../app/internal/update/minisign.go")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(app), PQPublicKey) || !strings.Contains(string(app), PublicKey) {
		t.Fatal("the desktop application must trust the same keys")
	}
}
