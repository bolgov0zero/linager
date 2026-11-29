package server_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"

	"github.com/bolgov0zero/linager/internal/protocol"
)

// checkWebTunnel runs against a server whose real agent is online: the intermediary is turned on, a resource that points at a
// local web server is checked by the agent (GET) and opened through the tunnel, and a list of the allowed addresses refuses what is
// not in it.
func checkWebTunnel(t *testing.T, api *apiClient, serverID string) {
	t.Helper()
	page := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/down" {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		_, _ = io.WriteString(w, "hello "+r.Host) //nolint:gosec // a test handler
	}))
	defer page.Close()
	addr := strings.TrimPrefix(page.URL, "http://")
	if code := api.do("PUT", "/api/servers/"+serverID+"/proxy", map[string]any{"enabled": true}, nil); code != 200 {
		t.Fatalf("turn the intermediary on: %d", code)
	}
	var probe struct {
		State string `json:"state"`
		Code  *int   `json:"code"`
		Text  string `json:"text"`
	}
	if code := api.do("POST", "/api/web/probe", map[string]any{"server_id": serverID, "address": page.URL + "/"}, &probe); code != 200 || probe.State != "ok" || probe.Code == nil || *probe.Code != 200 {
		t.Fatalf("the agent checks the address: %d %+v", code, probe)
	}
	if code := api.do("POST", "/api/web/probe", map[string]any{"server_id": serverID, "address": page.URL + "/down"}, &probe); code != 200 || probe.State != "warn" || probe.Text != "503 Service Unavailable" {
		t.Fatalf("an answer with an error: %d %+v", code, probe)
	}
	var res webRes
	if code := api.do("POST", "/api/web/resources", map[string]any{"name": "Page", "icon": "globe", "server_id": serverID, "address": page.URL + "/"}, &res); code != 200 {
		t.Fatalf("create: %d", code)
	}
	path := "/api/web/resources/" + strconv.FormatInt(res.ID, 10)
	var checked webRes
	if code := api.do("POST", path+"/check", nil, &checked); code != 200 || checked.State != "ok" {
		t.Fatalf("the check of the resource is kept and shown: %d %+v", code, checked)
	}

	// the tunnel carries the bytes of an HTTP request to the page and back
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	dial := func() (*websocket.Conn, error) {
		c, _, err := websocket.Dial(ctx, "wss://"+strings.TrimPrefix(api.base, "https://")+path+"/tunnel", &websocket.DialOptions{HTTPClient: api.hc})
		return c, err
	}
	c, err := dial()
	if err != nil {
		t.Fatalf("tunnel: %v", err)
	}
	if err := c.Write(ctx, websocket.MessageBinary, []byte("GET / HTTP/1.0\r\nHost: "+addr+"\r\n\r\n")); err != nil {
		t.Fatal(err)
	}
	var got strings.Builder
	for !strings.Contains(got.String(), "hello "+addr) {
		_, b, err := c.Read(ctx)
		if err != nil {
			t.Fatalf("the page did not come back: %q %v", got.String(), err)
		}
		got.Write(b)
	}
	_ = c.CloseNow()

	// a list of the allowed addresses: the page is not in it, so the agent refuses it, in the check and in the tunnel
	if code := api.do("PUT", "/api/servers/"+serverID+"/proxy", map[string]any{"enabled": true, "allow": "10.99.0.0/16"}, nil); code != 200 {
		t.Fatalf("set the list: %d", code)
	}
	if code := api.do("POST", "/api/web/probe", map[string]any{"server_id": serverID, "address": page.URL + "/"}, &probe); code != 200 || probe.State != "crit" || probe.Text != "proxy_denied" {
		t.Fatalf("a refused address: %d %+v", code, probe)
	}
	c, err = dial()
	if err != nil {
		t.Fatalf("tunnel to a refused address opens, then ends: %v", err)
	}
	if _, _, err := c.Read(ctx); err == nil {
		t.Fatal("the connection to a refused address must end")
	}
	_ = c.CloseNow()
	if code := api.do("PUT", "/api/servers/"+serverID+"/proxy", map[string]any{"enabled": true, "allow": ""}, nil); code != 200 {
		t.Fatalf("clear the list: %d", code)
	}
	if code := api.do("DELETE", path, nil, nil); code != 200 {
		t.Fatalf("delete: %d", code)
	}
}

// checkWebCertificates runs against a server whose real agent is online (the intermediary is on): the certificate of an https resource is
// shown by the check of the dialog, pinned by default, judged by the agent under every mode, and kept when the resource is saved again.
func checkWebCertificates(t *testing.T, api *apiClient, serverID string) {
	t.Helper()
	page := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = io.WriteString(w, "secure") }))
	defer page.Close()
	pin := protocol.CertPin(page.Certificate().Raw)
	var probe struct {
		State string `json:"state"`
		Cert  *struct {
			Pin   string `json:"pin"`
			Valid bool   `json:"valid"`
		} `json:"cert"`
	}
	if code := api.do("POST", "/api/web/probe", map[string]any{"server_id": serverID, "address": page.URL + "/"}, &probe); code != 200 || probe.State != "ok" || probe.Cert == nil || probe.Cert.Pin != pin || probe.Cert.Valid {
		t.Fatalf("the check of the dialog shows the certificate (a self-signed one is not valid): %d %+v", code, probe)
	}
	type view struct {
		ID      int64  `json:"id"`
		State   string `json:"state"`
		Text    string `json:"text"`
		TLSMode string `json:"tls_mode"`
		TLSPin  string `json:"tls_pin"`
	}
	base := map[string]any{"name": "Secure", "icon": "lock", "server_id": serverID, "address": page.URL + "/"}
	with := func(extra map[string]any) map[string]any {
		b := map[string]any{}
		for k, v := range base {
			b[k] = v
		}
		for k, v := range extra {
			b[k] = v
		}
		return b
	}
	// nothing said: the certificate that the agent reads is pinned
	var res view
	if code := api.do("POST", "/api/web/resources", with(nil), &res); code != 200 || res.TLSMode != "pin" || res.TLSPin != pin {
		t.Fatalf("a new https resource pins the certificate it shows: %d %+v", code, res)
	}
	path := "/api/web/resources/" + strconv.FormatInt(res.ID, 10)
	check := func(want, text string) {
		t.Helper()
		var v view
		if code := api.do("POST", path+"/check", nil, &v); code != 200 || v.State != want || v.Text != text && want != "ok" {
			t.Fatalf("check: want %s %q, got %d %+v", want, text, code, v)
		}
	}
	check("ok", "")
	// saved again with nothing about the certificate: the pin stays
	var v view
	if code := api.do("PUT", path, with(map[string]any{"name": "Secure 2"}), &v); code != 200 || v.TLSMode != "pin" || v.TLSPin != pin {
		t.Fatalf("the pin is kept: %d %+v", code, v)
	}
	// another fingerprint: the certificate that is shown is not the accepted one
	wrong := "SHA256:" + strings.Repeat("B", 43)
	if code := api.do("PUT", path, with(map[string]any{"tls_mode": "pin", "tls_pin": wrong}), &v); code != 200 || v.TLSPin != wrong {
		t.Fatalf("pin another: %d %+v", code, v)
	}
	check("crit", "cert_changed")
	// the administrator accepts the new certificate (the check of the dialog shows it, the form sends it)
	if code := api.do("PUT", path, with(map[string]any{"tls_mode": "pin", "tls_pin": pin}), &v); code != 200 || v.TLSPin != pin {
		t.Fatalf("accept: %d %+v", code, v)
	}
	check("ok", "")
	if code := api.do("PUT", path, with(map[string]any{"tls_mode": "verify"}), &v); code != 200 || v.TLSMode != "verify" || v.TLSPin != "" {
		t.Fatalf("verify: %d %+v", code, v)
	}
	check("crit", "cert_untrusted")
	if code := api.do("PUT", path, with(map[string]any{"tls_mode": "off"}), &v); code != 200 || v.TLSMode != "off" {
		t.Fatalf("off: %d %+v", code, v)
	}
	check("ok", "")
	if code := api.do("PUT", path, with(map[string]any{"name": "Secure 3"}), &v); code != 200 || v.TLSMode != "off" {
		t.Fatalf("a resource that was not checked stays so when it is saved again: %d %+v", code, v)
	}
	if code := api.do("PUT", path, with(map[string]any{"tls_mode": "maybe"}), nil); code != http.StatusUnprocessableEntity {
		t.Fatalf("an unknown mode: %d", code)
	}
	if code := api.do("PUT", path, with(map[string]any{"tls_mode": "pin", "tls_pin": "not a fingerprint"}), nil); code != http.StatusUnprocessableEntity {
		t.Fatalf("a fingerprint of a wrong form: %d", code)
	}
	if code := api.do("DELETE", path, nil, nil); code != 200 {
		t.Fatalf("delete: %d", code)
	}
	// an address with http has no certificate to judge
	var plain view
	if code := api.do("POST", "/api/web/resources", map[string]any{"name": "Plain", "icon": "globe", "server_id": serverID, "address": "http://127.0.0.1:1/", "tls_mode": "pin"}, &plain); code != 200 || plain.TLSMode != "off" || plain.TLSPin != "" {
		t.Fatalf("http: %d %+v", code, plain)
	}
	_ = api.do("DELETE", "/api/web/resources/"+strconv.FormatInt(plain.ID, 10), nil, nil)
}
