package server_test

import (
	"bytes"
	"context"
	"io"
	"net"
	"net/http"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
)

type tcpRes struct {
	ID        int64   `json:"id"`
	Kind      string  `json:"kind"`
	Icon      string  `json:"icon"`
	Address   string  `json:"address"`
	LocalPort int     `json:"local_port"`
	State     string  `json:"state"`
	Text      string  `json:"text"`
	TLSMode   string  `json:"tls_mode"`
	Access    []int64 `json:"access"`
}

// checkTCPTunnel runs against a server whose real agent is online: a TCP resource is checked by connecting to it, is shown only to an
// application that asks for it, carries megabytes both ways without losing a byte (the service speaks first, as SSH does), and the
// journal gets what went through when it is closed.
func checkTCPTunnel(t *testing.T, api *apiClient, serverID string) {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = ln.Close() }()
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			go func() {
				defer func() { _ = c.Close() }()
				if _, err := io.WriteString(c, "hello\n"); err != nil {
					return
				}
				_, _ = io.Copy(c, c)
			}()
		}
	}()
	addr := ln.Addr().String()
	if code := api.do("PUT", "/api/servers/"+serverID+"/proxy", map[string]any{"enabled": true, "allow": ""}, nil); code != 200 {
		t.Fatalf("turn the intermediary on: %d", code)
	}
	var probe struct {
		State string `json:"state"`
		Text  string `json:"text"`
	}
	if code := api.do("POST", "/api/web/probe", map[string]any{"server_id": serverID, "address": addr, "kind": "tcp"}, &probe); code != 200 || probe.State != "ok" || probe.Text != "connected" {
		t.Fatalf("the agent connects to the port: %d %+v", code, probe)
	}
	if code := api.do("POST", "/api/web/probe", map[string]any{"server_id": serverID, "address": "127.0.0.1:1", "kind": "tcp"}, &probe); code != 200 || probe.State != "crit" {
		t.Fatalf("nobody listens: %d %+v", code, probe)
	}
	for _, bad := range []map[string]any{
		{"kind": "tcp", "address": "http://" + addr + "/"},
		{"kind": "tcp", "address": "127.0.0.1"},
		{"kind": "tcp", "address": "127.0.0.1:70000"},
		{"kind": "tcp", "address": addr, "local_port": -1},
		{"kind": "udp", "address": addr},
		{"kind": "web", "address": "http://" + addr + "/", "local_port": 15432},
	} {
		bad["name"], bad["server_id"] = "Bad", serverID
		if code := api.do("POST", "/api/web/resources", bad, nil); code != http.StatusUnprocessableEntity {
			t.Fatalf("%v: %d", bad, code)
		}
	}
	var res tcpRes
	body := map[string]any{"name": "Echo", "kind": "tcp", "server_id": serverID, "address": addr, "local_port": 15432, "tls_mode": "pin"}
	if code := api.do("POST", "/api/web/resources", body, &res); code != 200 || res.Kind != "tcp" || res.Icon != "cable" || res.LocalPort != 15432 || res.Address != addr || res.TLSMode != "off" {
		t.Fatalf("create: %d %+v", code, res)
	}
	path := "/api/web/resources/" + strconv.FormatInt(res.ID, 10)
	var checked tcpRes
	if code := api.do("POST", path+"/check", nil, &checked); code != 200 || checked.State != "ok" {
		t.Fatalf("the check: %d %+v", code, checked)
	}
	has := func(query string) bool {
		var l []tcpRes
		if code := api.do("GET", "/api/web/resources"+query, nil, &l); code != 200 {
			t.Fatalf("list: %d", code)
		}
		for _, x := range l {
			if x.ID == res.ID {
				return true
			}
		}
		return false
	}
	if has("") || !has("?kinds=web,tcp") {
		t.Fatal("a TCP resource is listed only for an application that asks for the kind")
	}
	if code := api.do("PUT", path, map[string]any{"name": "Echo", "kind": "web", "server_id": serverID, "address": "http://" + addr + "/"}, nil); code != http.StatusUnprocessableEntity {
		t.Fatalf("the kind cannot be changed: %d", code)
	}

	if code := api.do("POST", path+"/open", map[string]any{}, nil); code != 200 {
		t.Fatalf("open: %d", code)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	ws, _, err := websocket.Dial(ctx, "wss://"+strings.TrimPrefix(api.base, "https://")+path+"/tunnel", &websocket.DialOptions{HTTPClient: api.hc})
	if err != nil {
		t.Fatalf("tunnel: %v", err)
	}
	ws.SetReadLimit(1 << 20)
	c := websocket.NetConn(ctx, ws, websocket.MessageBinary)
	greeting := make([]byte, 6)
	if _, err := io.ReadFull(c, greeting); err != nil || string(greeting) != "hello\n" {
		t.Fatalf("the service speaks first: %q %v", greeting, err)
	}
	data := make([]byte, 8<<20)
	for i := range data {
		data[i] = byte(i*7 + i>>9)
	}
	werr := make(chan error, 1)
	go func() { // in pieces, as an application copies a connection: one message of a tunnel is limited
		var err error
		for rest := data; len(rest) > 0 && err == nil; {
			n := min(len(rest), 32<<10)
			_, err = c.Write(rest[:n])
			rest = rest[n:]
		}
		werr <- err
	}()
	back := make([]byte, len(data))
	if n, err := io.ReadFull(c, back); err != nil {
		t.Fatalf("only %d of %d bytes came back: %v", n, len(data), err)
	}
	if err := <-werr; err != nil || !bytes.Equal(data, back) {
		t.Fatalf("the bytes are not the same (write: %v)", err)
	}
	_ = ws.Close(websocket.StatusNormalClosure, "")

	var journal struct {
		Items []struct {
			Action  string         `json:"action"`
			Details map[string]any `json:"details"`
		} `json:"items"`
	}
	deadline := time.Now().Add(5 * time.Second)
	for { // the count of a connection is added when its handler ends
		time.Sleep(200 * time.Millisecond)
		if code := api.do("POST", path+"/close", map[string]any{}, nil); code != 200 {
			t.Fatalf("close: %d", code)
		}
		if code := api.do("GET", "/api/audit?limit=20", nil, &journal); code != 200 {
			t.Fatalf("journal: %d", code)
		}
		for _, e := range journal.Items {
			if e.Action != "web.close" {
				continue
			}
			sent, _ := e.Details["sent"].(float64)
			received, _ := e.Details["received"].(float64)
			if sent != float64(len(data)) || received != float64(len(data)+6) || e.Details["connections"] != float64(1) {
				t.Fatalf("the journal counts what went through: %v", e.Details)
			}
			if code := api.do("DELETE", path, nil, nil); code != 200 {
				t.Fatalf("delete: %d", code)
			}
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("no web.close in the journal: %+v", journal)
		}
	}
}
