package server

import (
	"testing"

	"github.com/bolgov0zero/linager/internal/pki"
)

// The two certificates have two fingerprints, and each is the one of its own certificate: a client that gets the ECDSA one
// (an iPhone) must find its fingerprint where the server shows it. After a replacement the fingerprints are new, and the
// old ones lead to them.
func TestKeysFingerprints(t *testing.T) {
	dir := t.TempDir()
	if err := InitKeys(dir, []string{"127.0.0.1"}); err != nil {
		t.Fatal(err)
	}
	k, err := LoadKeys(dir)
	if err != nil {
		t.Fatal(err)
	}
	fp, alt := k.Fingerprints()
	if fp != pki.Fingerprint(k.DER()) || alt != pki.Fingerprint(k.AltDER()) {
		t.Fatalf("fingerprints %q %q do not match the certificates", fp, alt)
	}
	if fp == alt {
		t.Fatal("the two certificates must have different fingerprints")
	}

	if err := k.RotateServer([]string{"127.0.0.1", "new.example.com"}); err != nil {
		t.Fatal(err)
	}
	// what is on disk is what is shown: a restart changes nothing
	again, err := LoadKeys(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, keys := range []*Keys{k, again} {
		now, nowAlt := keys.Fingerprints()
		if now == fp || nowAlt == alt || pki.Generation(keys.LeafDER()) != 2 || pki.Generation(keys.AltLeafDER()) != 2 {
			t.Fatalf("not replaced: %s %s", now, nowAlt)
		}
		if got, ok := pki.AcceptServer(keys.LeafDER(), fp); !ok || got != now {
			t.Fatal("the old fingerprint does not lead to the new certificate")
		}
		if got, ok := pki.AcceptServer(keys.AltLeafDER(), alt); !ok || got != nowAlt {
			t.Fatal("the old ECDSA fingerprint does not lead to the new certificate")
		}
	}

	if err := k.RotateCA(); err != nil {
		t.Fatal(err)
	}
	if err := k.RotateCA(); err != ErrPreviousCA {
		t.Fatalf("a second CA while the first replaced one is trusted: %v", err)
	}
	again, err = LoadKeys(dir)
	if err != nil || again.PrevCA() == nil || CAGeneration(again.CA().Cert) != 2 {
		t.Fatalf("the CA after a restart: %v", err)
	}
	if err := again.DropPrevCA(); err != nil || again.PrevCA() != nil {
		t.Fatalf("drop: %v", err)
	}
}
