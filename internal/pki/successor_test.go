package pki

import (
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

type pair struct{ cert, key []byte }

func (p pair) der(t *testing.T) []byte {
	t.Helper()
	c, err := ParseCertPEM(p.cert)
	if err != nil {
		t.Fatal(err)
	}
	return c.Raw
}

func chain(t *testing.T, ecdsaKey bool, n int) []pair {
	t.Helper()
	gen := NewServerCert
	if ecdsaKey {
		gen = NewServerCertECDSA
	}
	c, k, err := gen([]string{"linager.test", "10.0.0.1"})
	if err != nil {
		t.Fatal(err)
	}
	out := []pair{{c, k}}
	for len(out) < n {
		prev := out[len(out)-1]
		c, k, err := NewSuccessor(prev.cert, prev.key, []string{"new.test", "linager.test"})
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, pair{c, k})
	}
	return out
}

// Any certificate the server had leads to the one it shows now, and nothing else does.
func TestSuccessorChain(t *testing.T) {
	for name, ec := range map[string]bool{"ed25519": false, "ecdsa": true} {
		t.Run(name, func(t *testing.T) {
			all := chain(t, ec, 4)
			last := all[3].der(t)
			want := Fingerprint(Identity(last))
			if Generation(last) != 4 || Generation(all[0].der(t)) != 1 {
				t.Fatalf("generations: %d and %d", Generation(last), Generation(all[0].der(t)))
			}
			for i, p := range all {
				pin := Fingerprint(Identity(p.der(t)))
				got, ok := AcceptServer(last, pin)
				if !ok || got != want {
					t.Fatalf("a client that pinned certificate %d is not led to the last one", i+1)
				}
			}
			// no way back: a client that moved does not take an older certificate
			for i := range 3 {
				if _, ok := AcceptServer(all[i].der(t), want); ok {
					t.Fatalf("certificate %d accepted after the client moved on", i+1)
				}
			}
			// a successor of somebody else's key
			other := chain(t, ec, 2)
			if _, ok := AcceptServer(other[1].der(t), Fingerprint(all[0].der(t))); ok {
				t.Fatal("a certificate of another server was accepted")
			}
			c, err := x509.ParseCertificate(last)
			if err != nil {
				t.Fatal(err)
			}
			if len(c.DNSNames) != 2 || len(c.IPAddresses) != 1 {
				t.Fatalf("names: %v %v", c.DNSNames, c.IPAddresses)
			}
			// the history grows by a step, it does not nest
			if len(last) > 4000 {
				t.Fatalf("the certificate has %d bytes", len(last))
			}
			if _, err := tls.X509KeyPair(all[3].cert, all[3].key); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestSuccessorDamaged(t *testing.T) {
	all := chain(t, false, 2)
	der := append([]byte(nil), all[1].der(t)...)
	pin := Fingerprint(all[0].der(t))
	// the signature of the old key is the end of the extension; the signature of the certificate itself follows it
	_, links, err := history(mustParse(t, der))
	if err != nil || len(links) != 1 {
		t.Fatalf("history: %v %d", err, len(links))
	}
	i := indexOf(der, links[0].sig)
	der[i+10] ^= 1
	if _, ok := AcceptServer(der, pin); ok {
		t.Fatal("a changed signature was accepted")
	}
}

func mustParse(t *testing.T, der []byte) *x509.Certificate {
	t.Helper()
	c, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func indexOf(b, sub []byte) int {
	for i := 0; i+len(sub) <= len(b); i++ {
		if string(b[i:i+len(sub)]) == string(sub) {
			return i
		}
	}
	return -1
}

// TestSuccessorFixtures keeps testdata/successor.json: the certificates the other implementations of the check (the
// applications) are tested with. Set LINAGER_WRITE_FIXTURES=1 to make new ones after a change of the format.
func TestSuccessorFixtures(t *testing.T) {
	type fixture struct {
		Pins  []string `json:"pins"`
		Leafs []string `json:"leafs"`
		Other string   `json:"other"`
		// Forged is the second certificate with a damaged signature of the first one.
		Forged string `json:"forged"`
	}
	path := filepath.Join("testdata", "successor.json")
	if os.Getenv("LINAGER_WRITE_FIXTURES") != "" {
		out := map[string]fixture{}
		for name, ec := range map[string]bool{"ed25519": false, "ecdsa": true} {
			f := fixture{Other: Fingerprint(chain(t, ec, 1)[0].der(t))}
			for _, p := range chain(t, ec, 3) {
				f.Pins = append(f.Pins, Fingerprint(Identity(p.der(t))))
				f.Leafs = append(f.Leafs, base64.StdEncoding.EncodeToString(p.der(t)))
			}
			second, err := base64.StdEncoding.DecodeString(f.Leafs[1])
			if err != nil {
				t.Fatal(err)
			}
			_, links, err := history(mustParse(t, second))
			if err != nil {
				t.Fatal(err)
			}
			second[indexOf(second, links[0].sig)+10] ^= 1
			f.Forged = base64.StdEncoding.EncodeToString(second)
			out[name] = f
		}
		b, _ := json.MarshalIndent(out, "", "  ")
		if err := os.MkdirAll("testdata", 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, append(b, '\n'), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	var got map[string]fixture
	b, err := os.ReadFile(path) //nolint:gosec // a file of the tests
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(b, &got); err != nil {
		t.Fatal(err)
	}
	for name, f := range got {
		last, err := base64.StdEncoding.DecodeString(f.Leafs[len(f.Leafs)-1])
		if err != nil {
			t.Fatal(err)
		}
		forged, err := base64.StdEncoding.DecodeString(f.Forged)
		if err != nil {
			t.Fatal(err)
		}
		if _, ok := AcceptServer(forged, f.Pins[0]); ok {
			t.Fatalf("%s: a damaged signature is accepted", name)
		}
		for _, p := range f.Pins {
			if id, ok := AcceptServer(last, p); !ok || id != f.Pins[len(f.Pins)-1] {
				t.Fatalf("%s: the fixture no longer verifies", name)
			}
		}
	}
}
