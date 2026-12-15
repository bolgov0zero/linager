package local

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/bolgov0zero/linager/app/internal/webproxy"
)

// The proxy of a resource serves all its tabs and stops with the last one that was closed; a path that is not a page of the resource is refused.
func TestWebCloseWaitsForTheLastTab(t *testing.T) {
	inst, err := webproxy.Start("http://127.0.0.1:1/", func(context.Context) (net.Conn, error) { return nil, net.ErrClosed }, webproxy.TLSPolicy{})
	if err != nil {
		t.Fatal(err)
	}
	s := &Server{}
	k7 := webKey{id: 7}
	s.web.open = map[webKey]*webEntry{k7: {address: "http://127.0.0.1:1/", inst: inst, tabs: map[string]bool{"1": true, "2": true}}}
	post := func(h http.HandlerFunc, body string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		h(rec, httptest.NewRequest("POST", "/", strings.NewReader(body)))
		return rec
	}
	post(s.webClose, `{"id":7,"tab":"1"}`)
	if s.web.open[k7] == nil {
		t.Fatal("a tab is still open: the proxy stays")
	}
	post(s.webClose, `{"id":7,"tab":"1"}`) // twice does not count twice
	if s.web.open[k7] == nil {
		t.Fatal("closing the same tab twice must not stop the proxy")
	}
	post(s.webClose, `{"id":7,"tab":"2"}`)
	if s.web.open[k7] != nil {
		t.Fatal("the last tab is closed: the proxy stops")
	}
	if rec := post(s.webOpen, `{"id":7,"address":"http://127.0.0.1:1/","path":"//evil.example/"}`); rec.Code != http.StatusBadRequest {
		t.Fatalf("a path that leaves the resource: %d", rec.Code)
	}
	if rec := post(s.webExternal, `{"url":"file:///etc/passwd"}`); rec.Code != http.StatusBadRequest {
		t.Fatalf("only http and https go to the browser: %d", rec.Code)
	}
}
