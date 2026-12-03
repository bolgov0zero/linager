package update

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/bolgov0zero/linager/internal/release"
)

// A cache made by an earlier version lacks the file only the new one asks for: it is fetched once, and what does not match
// the manifest is not kept.
func TestFetchAssetFillsACache(t *testing.T) {
	body := []byte("MZ quick support")
	hits := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		hits++
		_, _ = w.Write(body)
	}))
	defer srv.Close()
	sum := sha256.Sum256(body)
	a := release.Asset{Name: release.QuickSupportAsset, SHA256: hex.EncodeToString(sum[:]), Size: int64(len(body))}
	c := &Cached{Version: "v1.0.0", Dir: t.TempDir()}
	rel := Release{Tag: "v1.0.0", Assets: map[string]string{a.Name: srv.URL}}
	for range 2 {
		path, err := FetchAsset(context.Background(), rel, c, a)
		if err != nil {
			t.Fatal(err)
		}
		if got, err := os.ReadFile(path); err != nil || string(got) != string(body) { //nolint:gosec // a test file
			t.Fatalf("content: %q %v", got, err)
		}
	}
	if hits != 1 {
		t.Errorf("downloaded %d times, want once", hits)
	}
	// without the list of releases a file that is there is still served
	if _, err := FetchAsset(context.Background(), Release{}, c, a); err != nil {
		t.Errorf("a cached file needs no release: %v", err)
	}
	other := a
	other.Name, other.SHA256 = "other.exe", hex.EncodeToString(make([]byte, 32))
	rel.Assets[other.Name] = srv.URL
	if _, err := FetchAsset(context.Background(), rel, c, other); err == nil {
		t.Error("a file that does not match the manifest was accepted")
	}
	left, _ := filepath.Glob(filepath.Join(c.Dir, "*"))
	hidden, _ := filepath.Glob(filepath.Join(c.Dir, ".download-*"))
	if len(left)+len(hidden) != 1 {
		t.Errorf("left in the cache: %v %v", left, hidden)
	}
}
