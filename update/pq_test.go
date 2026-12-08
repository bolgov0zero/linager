package update

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/bolgov0zero/linager/internal/release"
	"github.com/bolgov0zero/linager/internal/release/releasetest"
)

// A release is downloaded and used from the cache only with both signatures, and a cache filled before the
// post-quantum one existed is not used until the release is downloaded again.
func TestPostQuantumDownloadAndCache(t *testing.T) {
	_, priv, _ := ed25519.GenerateKey(rand.Reader)
	pq, err := release.ParsePQPublicKey(releasetest.PublicKey)
	if err != nil {
		t.Fatal(err)
	}
	key := &release.Key{Pub: priv.Public().(ed25519.PublicKey), PQ: pq}

	binary := []byte("binary")
	sum := sha256.Sum256(binary)
	assets := map[string]release.Asset{}
	for _, a := range release.Arches {
		assets[a] = release.Asset{Name: release.BinaryAsset(a), SHA256: hex.EncodeToString(sum[:]), Size: int64(len(binary))}
	}
	mb, _ := json.Marshal(release.Manifest{Version: "v1.0.0", SHA256: hex.EncodeToString(sum[:]), Size: int64(len(binary)), Assets: assets})
	sig := ed25519.Sign(priv, mb)
	global := ed25519.Sign(priv, append(append([]byte(nil), sig...), "t"...))
	ed := "untrusted comment: x\n" + base64.StdEncoding.EncodeToString(append(append([]byte("Ed"), key.ID[:]...), sig...)) +
		"\ntrusted comment: t\n" + base64.StdEncoding.EncodeToString(global) + "\n"

	files := map[string][]byte{"/manifest.json": mb, "/" + release.SigName: []byte(ed), "/" + release.PQSigName: []byte(releasetest.Sign(mb))}
	web := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if b, ok := files[r.URL.Path]; ok {
			_, _ = w.Write(b)
			return
		}
		_, _ = w.Write(binary)
	}))
	defer web.Close()
	rel := Release{Tag: "v1.0.0", Assets: map[string]string{}}
	for _, n := range []string{"manifest.json", release.SigName, release.PQSigName} {
		rel.Assets[n] = web.URL + "/" + n
	}
	for _, a := range release.Arches {
		rel.Assets[release.BinaryAsset(a)] = web.URL + "/" + release.BinaryAsset(a)
	}
	cache := t.TempDir()

	without := Release{Tag: rel.Tag, Assets: map[string]string{}}
	for n, u := range rel.Assets {
		if n != release.PQSigName {
			without.Assets[n] = u
		}
	}
	if _, err := Download(context.Background(), without, key, cache); err == nil {
		t.Fatal("a release without the post-quantum signature must be refused")
	}
	if _, err := Download(context.Background(), rel, key, cache); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadCached(key, cache, "v1.0.0"); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(cache, "v1.0.0", release.PQSigName)); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadCached(key, cache, "v1.0.0"); err == nil {
		t.Fatal("a cache without the post-quantum signature must not be used")
	}
	if _, err := Download(context.Background(), rel, key, cache); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadCached(key, cache, "v1.0.0"); err != nil {
		t.Fatalf("downloaded again: %v", err)
	}
}
