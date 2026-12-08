package main

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"os"
	"path/filepath"
	"testing"

	"github.com/bolgov0zero/linager/internal/release"
	"github.com/bolgov0zero/linager/internal/release/releasetest"
)

func TestSignAndCheck(t *testing.T) {
	_, priv, _ := ed25519.GenerateKey(rand.Reader)
	message := []byte("manifest")
	sig := ed25519.Sign(priv, message)
	global := ed25519.Sign(priv, append(append([]byte(nil), sig...), "t"...))
	ed := "untrusted comment: x\n" + base64.StdEncoding.EncodeToString(append(append([]byte("Ed"), make([]byte, 8)...), sig...)) +
		"\ntrusted comment: t\n" + base64.StdEncoding.EncodeToString(global) + "\n"
	file := filepath.Join(t.TempDir(), "manifest.json")
	for name, content := range map[string]string{file: string(message), file + ".minisig": ed} {
		if err := os.WriteFile(name, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	secret, err := os.ReadFile("../../internal/release/releasetest/test.key")
	if err != nil {
		t.Fatal(err)
	}
	keys := func(pqPub string) func() (*release.Key, error) {
		return func() (*release.Key, error) {
			pq, err := release.ParsePQPublicKey(pqPub)
			if err != nil {
				return nil, err
			}
			return &release.Key{Pub: priv.Public().(ed25519.PublicKey), PQ: pq}, nil
		}
	}
	// a secret that is not the one of the built-in key: nothing is written
	if run(string(secret), []string{file}, keys(releasetest.OtherPublicKey)) == nil {
		t.Fatal("a signature the programs would refuse must fail the release")
	}
	if _, err := os.Stat(file + ".minisig2"); err == nil {
		t.Fatal("a refused signature must not be written")
	}
	if err := run(string(secret), []string{file}, keys(releasetest.PublicKey)); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(file + ".minisig2"); err != nil {
		t.Fatal(err)
	}
	if run("", []string{file}, keys(releasetest.PublicKey)) == nil {
		t.Fatal("no key")
	}
}
