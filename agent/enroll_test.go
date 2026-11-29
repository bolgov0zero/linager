package agent

import "testing"

func TestJoinCodeIsSentOnlyToAServerThatWasToldApart(t *testing.T) {
	for _, c := range []struct {
		token, fp string
		want      string
		held      bool
	}{
		{"code", "SHA256:abc", "code", false}, // the install gave the fingerprint of the server
		{"code", "", "", true},                // no fingerprint: any server could answer, so it is not sent
		{"", "SHA256:abc", "", false},         // no code, nothing to hold
		{"", "", "", false},
	} {
		got, held := joinCodeFor(c.token, c.fp)
		if got != c.want || held != c.held {
			t.Errorf("%+v: got %q %v", c, got, held)
		}
	}
}
