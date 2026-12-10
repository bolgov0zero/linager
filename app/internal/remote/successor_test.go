package remote

import (
	"encoding/base64"
	"encoding/json"
	"os"
	"testing"
)

// The certificates of testdata/successor.json are made by the server's own code (internal/pki, TestSuccessorFixtures):
// the application must read them the same way.
func TestSuccessor(t *testing.T) {
	var f map[string]struct {
		Pins   []string `json:"pins"`
		Leafs  []string `json:"leafs"`
		Other  string   `json:"other"`
		Forged string   `json:"forged"`
	}
	b, err := os.ReadFile("../../../internal/pki/testdata/successor.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(b, &f); err != nil {
		t.Fatal(err)
	}
	der := func(s string) []byte {
		out, err := base64.StdEncoding.DecodeString(s)
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	for kind, c := range f {
		last := der(c.Leafs[len(c.Leafs)-1])
		want := c.Pins[len(c.Pins)-1]
		if Fingerprint(identityOf(last)) != want {
			t.Fatalf("%s: identity", kind)
		}
		for i, p := range c.Pins {
			if got, ok := acceptServer(last, p); !ok || got != want {
				t.Fatalf("%s: certificate %d does not lead to the last one", kind, i+1)
			}
		}
		if _, ok := acceptServer(der(c.Leafs[0]), want); ok {
			t.Fatalf("%s: back to an older certificate", kind)
		}
		if _, ok := acceptServer(der(c.Forged), c.Pins[0]); ok {
			t.Fatalf("%s: a damaged signature", kind)
		}
		if _, ok := acceptServer(last, c.Other); ok {
			t.Fatalf("%s: another server", kind)
		}
	}
}
