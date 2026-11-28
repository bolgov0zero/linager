package protocol

import (
	"net"
	"testing"
)

func TestParseWebAddress(t *testing.T) {
	good := map[string][3]any{
		"http://127.0.0.1:3000/":     {"http://127.0.0.1:3000/", "127.0.0.1", 3000},
		"https://router.lan/admin#x": {"https://router.lan/admin", "router.lan", 443},
		" http://[::1]:8080/a?b=c ":  {"http://[::1]:8080/a?b=c", "::1", 8080},
		"http://grafana":             {"http://grafana", "grafana", 80},
	}
	for in, w := range good {
		c, h, p, err := ParseWebAddress(in)
		if err != nil || c != w[0] || h != w[1] || p != w[2] {
			t.Errorf("%q: %q %q %d %v", in, c, h, p, err)
		}
	}
	for _, in := range []string{"", "127.0.0.1:3000", "ftp://x/", "http://", "http://u:p@host/", "http://host:99999/", "http://ho st/", "javascript:alert(1)"} {
		if _, _, _, err := ParseWebAddress(in); err == nil {
			t.Errorf("%q must be refused", in)
		}
	}
}

func TestProxyAllowed(t *testing.T) {
	lookup := func(h string) []net.IP {
		if h == "grafana.lan" {
			return []net.IP{net.ParseIP("10.0.0.5")}
		}
		return nil
	}
	cases := []struct {
		list []string
		host string
		port int
		want bool
	}{
		{nil, "anything", 1, true},
		{[]string{"127.0.0.1:3000"}, "127.0.0.1", 3000, true},
		{[]string{"127.0.0.1:3000"}, "127.0.0.1", 9090, false},
		{[]string{"127.0.0.1"}, "127.0.0.1", 9090, true},
		{[]string{"10.0.0.0/24"}, "10.0.0.77", 80, true},
		{[]string{"10.0.0.0/24"}, "10.0.1.1", 80, false},
		{[]string{"10.0.0.0/24"}, "grafana.lan", 80, true},
		{[]string{"Grafana.LAN:80"}, "grafana.lan", 80, true},
		{[]string{"grafana.lan"}, "other.lan", 80, false},
		{[]string{"10.0.0.5"}, "grafana.lan", 80, true},
		{[]string{"bad entry !"}, "127.0.0.1", 80, false},
	}
	for _, c := range cases {
		if got := ProxyAllowed(c.list, c.host, c.port, lookup); got != c.want {
			t.Errorf("%v %s:%d = %v", c.list, c.host, c.port, got)
		}
	}
	if got := SplitAllow("a:1 # note\n\n 10.0.0.0/8\r\n#c"); len(got) != 2 || got[0] != "a:1" || got[1] != "10.0.0.0/8" {
		t.Errorf("SplitAllow: %q", got)
	}
	if !ValidAllowEntry("10.0.0.0/24") || !ValidAllowEntry("host.lan:8080") || ValidAllowEntry("a b") || ValidAllowEntry("h:99999") {
		t.Error("ValidAllowEntry")
	}
}
