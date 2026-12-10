package server

import (
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/tls"
	"testing"

	"github.com/bolgov0zero/linager/internal/pki"
)

// A client that cannot verify Ed25519 (Windows Schannel) must be given the ECDSA certificate, one that can gets the Ed25519 one.
func TestAgentPortOffersEcdsaToClientsWithoutEd25519(t *testing.T) {
	dir := t.TempDir()
	if err := InitKeys(dir, []string{"127.0.0.1", "panel.example.com"}); err != nil {
		t.Fatal(err)
	}
	keys, err := LoadKeys(dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := keys.Cert().PrivateKey.(ed25519.PrivateKey); !ok {
		t.Fatal("the main certificate is Ed25519")
	}
	if _, ok := keys.AltCert().PrivateKey.(*ecdsa.PrivateKey); !ok {
		t.Fatal("the second certificate is ECDSA")
	}
	if pki.Fingerprint(keys.DER()) == pki.Fingerprint(keys.AltDER()) {
		t.Fatal("two certificates, two fingerprints")
	}
	agentCfg := (&AgentPort{Keys: keys}).TLSConfig()
	// pick chooses as crypto/tls does: GetCertificate for a client that names the server or when there is no list
	pick := func(cfg *tls.Config, name string, schemes []tls.SignatureScheme, versions []uint16) *tls.Certificate {
		hi := &tls.ClientHelloInfo{ServerName: name, SignatureSchemes: schemes, SupportedVersions: versions, SupportedCurves: []tls.CurveID{tls.CurveP256, tls.X25519}, SupportedPoints: []uint8{0}, CipherSuites: []uint16{tls.TLS_ECDHE_ECDSA_WITH_AES_128_GCM_SHA256, tls.TLS_ECDHE_RSA_WITH_AES_128_GCM_SHA256, tls.TLS_AES_128_GCM_SHA256}}
		c := cfg
		if cfg.GetConfigForClient != nil {
			if g, err := cfg.GetConfigForClient(hi); err == nil && g != nil {
				c = g
			}
		}
		if c.GetCertificate != nil && (name != "" || len(c.Certificates) == 0) {
			got, err := c.GetCertificate(hi)
			if err != nil {
				t.Fatal(err)
			}
			return got
		}
		for i := range c.Certificates {
			if hi.SupportsCertificate(&c.Certificates[i]) == nil {
				return &c.Certificates[i]
			}
		}
		return nil
	}
	schannel := []tls.SignatureScheme{tls.ECDSAWithP256AndSHA256, tls.ECDSAWithP384AndSHA384, tls.PSSWithSHA256, tls.PKCS1WithSHA256}
	appCfg := (&Connection{keys: keys}).appTLS()
	// the names: none, one of the certificate, and two it does not list (a domain and a public address)
	for _, name := range []string{"", "panel.example.com", "ddns.example.net", "203.0.113.5"} {
		if c := pick(agentCfg, name, schannel, []uint16{tls.VersionTLS12}); c == nil || string(c.Certificate[0]) != string(keys.AltDER()) {
			t.Fatalf("%q: a client without Ed25519 must get the ECDSA certificate", name)
		}
		for _, cfg := range []*tls.Config{agentCfg, appCfg} {
			if c := pick(cfg, name, schannel, []uint16{tls.VersionTLS13}); c == nil || string(c.Certificate[0]) != string(keys.AltDER()) {
				t.Fatalf("%q: a TLS 1.3 client without Ed25519 must get the ECDSA certificate", name)
			}
			modern := append([]tls.SignatureScheme{tls.Ed25519}, schannel...)
			if c := pick(cfg, name, modern, []uint16{tls.VersionTLS13, tls.VersionTLS12}); c == nil || string(c.Certificate[0]) != string(keys.DER()) {
				t.Fatalf("%q: an agent (Ed25519) must keep getting the Ed25519 certificate", name)
			}
		}
	}
	// a server of an earlier version has no ECDSA certificate yet: it is made on load, for the same hosts
	loaded, err := LoadKeys(dir)
	if err != nil || loaded.AltDER() == nil {
		t.Fatalf("reload: %v", err)
	}
}
