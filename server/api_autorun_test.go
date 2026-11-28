package server

import "testing"

func TestAutorunInput(t *testing.T) {
	for _, c := range []struct{ in, want string }{
		{"", ""},
		{"  \n ", ""},
		{"uptime", "uptime\r"},
		{"uptime\r\n\r\n", "uptime\r"},
		{"cd /srv\nls -l\n", "cd /srv\rls -l\r"},
		{"cd /srv\r\nls", "cd /srv\rls\r"},
	} {
		if got := string(autorunInput(c.in)); got != c.want {
			t.Errorf("autorunInput(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}
