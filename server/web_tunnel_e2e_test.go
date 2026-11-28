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
