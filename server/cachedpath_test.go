package server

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
	"github.com/bolgov0zero/linager/update"
)

// A server updated by a version that did not know the macOS agent has the release without that file: it is fetched
// when a Mac asks for it.
func TestCachedPathFetchesAMissingFile(t *testing.T) {
	body := []byte("the macOS agent")
	sum := sha256.Sum256(body)
	asset := release.Asset{Name: release.DarwinBinaryAsset, SHA256: hex.EncodeToString(sum[:]), Size: int64(len(body))}
	web := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write(body) }))
	defer web.Close()
	c := &update.Cached{Version: "v1.17.0", Dir: t.TempDir(), Manifest: release.Manifest{Assets: map[string]release.Asset{release.DarwinKey: asset}}}
	// a release is taken only when it has what an update of the server needs, so the list names that too
	u := &Updates{releases: []update.Release{{Tag: "v1.17.0", Assets: map[string]string{asset.Name: web.URL,
		release.BinaryAsset(release.ArchAMD64): web.URL, "manifest.json": web.URL, "manifest.json.minisig": web.URL}}}}

	path, err := u.cachedPath(context.Background(), c, asset.Name)
	if err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(path) //nolint:gosec // a file of this test
	if err != nil || string(got) != string(body) || path != filepath.Join(c.Dir, asset.Name) {
		t.Fatalf("%s %q %v", path, got, err)
	}
	if _, err := u.cachedPath(context.Background(), c, "linager-unknown"); err == nil {
		t.Fatal("a file the release does not name is not served")
	}
}
