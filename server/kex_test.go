package server

import (
	"crypto/tls"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
)

// The agent port and the port of the applications agree on the hybrid post-quantum key exchange with a Go client (the
// agent and the desktop application are Go), and the server knows which one it was. A change of the TLS settings that
// loses it fails here.
func TestHybridKeyExchange(t *testing.T) {
	dir := t.TempDir()
	if err := InitKeys(dir, []string{"127.0.0.1"}); err != nil {
		t.Fatal(err)
	}
	keys, err := LoadKeys(filepath.Clean(dir))
	if err != nil {
		t.Fatal(err)
	}
	for name, config := range map[string]*tls.Config{
		"agent port":       (&AgentPort{Keys: keys}).TLSConfig(),
		"application port": (&Connection{keys: keys}).appTLS(),
	} {
		var seen string
		srv := httptest.NewUnstartedServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) { seen = keyExchange(r) }))
		srv.TLS = config
		srv.StartTLS()
		client := &http.Client{Transport: &http.Transport{TLSClientConfig: &tls.Config{MinVersion: tls.VersionTLS13, InsecureSkipVerify: true}}} //nolint:gosec // only the key exchange is judged
		res, err := client.Get(srv.URL)
		if err != nil {
			srv.Close()
			t.Fatalf("%s: %v", name, err)
		}
		_ = res.Body.Close()
		srv.Close()
		if seen != "X25519MLKEM768" {
			t.Errorf("%s: key exchange %q, want X25519MLKEM768", name, seen)
		}
	}
}
