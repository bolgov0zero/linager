package protocol

import "testing"

func TestParseTCPAddress(t *testing.T) {
	for in, want := range map[string]string{" db.local:5432 ": "db.local:5432", "192.168.1.64:554": "192.168.1.64:554", "[::1]:22": "[::1]:22"} {
		if got, _, _, err := ParseTCPAddress(in); err != nil || got != want {
			t.Errorf("%q: %q %v", in, got, err)
		}
	}
	for _, in := range []string{"", "host", ":22", "host:0", "host:70000", "http://host:80/", "user@host:22", "ho st:22", "host:22/x"} {
		if _, _, _, err := ParseTCPAddress(in); err == nil {
			t.Errorf("%q is accepted", in)
		}
	}
}
