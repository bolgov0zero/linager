package server

import (
	"crypto/ed25519"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"

	"github.com/bolgov0zero/linager/internal/pki"
)

// Keys is the server key material kept in the data directory. The server certificates and the CA can be replaced while
// the server runs, so they are reached through methods.
type Keys struct {
	CmdKey    ed25519.PrivateKey
	CmdPubkey ed25519.PublicKey

	dir string
	mu  sync.RWMutex
	ca  *pki.CA
	// prevCA is the CA that was replaced, kept until the administrator removes it: agents that still hold a certificate
	// of its own may connect and get one of the new CA. Nil when there is none.
	prevCA *x509.Certificate
	tls    tls.Certificate
	// alt is the same server with an ECDSA key, for clients that cannot verify Ed25519 (Windows PowerShell).
	alt tls.Certificate
}

func writeSecret(path string, data []byte) error {
	return os.WriteFile(path, data, 0o600)
}

// Cert and AltCert are the certificates the listeners show now: the Ed25519 one and the ECDSA one.
func (k *Keys) Cert() tls.Certificate {
	k.mu.RLock()
	defer k.mu.RUnlock()
	return k.tls
}

// AltCert is the ECDSA certificate.
func (k *Keys) AltCert() tls.Certificate {
	k.mu.RLock()
	defer k.mu.RUnlock()
	return k.alt
}

// LeafDER and AltLeafDER are the certificates as a handshake shows them: what a program that is not ours compares (the
// PowerShell of an install link).
func (k *Keys) LeafDER() []byte    { return k.Cert().Certificate[0] }
func (k *Keys) AltLeafDER() []byte { return k.AltCert().Certificate[0] }

// DER and AltDER are the certificates a fingerprint is taken of (see pki.Identity): what the agents and the applications
// pin. For a certificate that was never replaced it is the certificate itself.
func (k *Keys) DER() []byte    { return pki.Identity(k.LeafDER()) }
func (k *Keys) AltDER() []byte { return pki.Identity(k.AltLeafDER()) }

// Fingerprints are the fingerprints of the two server certificates: the Ed25519 one and the ECDSA one. Which of them a client sees
// depends on what it can verify: Go and wget get the first, Apple's TLS (iPhone, iPad) and Windows PowerShell get the second. A person who
// compares what a client shows with what the server shows needs the one the client got.
func (k *Keys) Fingerprints() (primary, alt string) {
	return pki.Fingerprint(k.DER()), pki.Fingerprint(k.AltDER())
}

// CA is the CA that signs agent certificates now.
func (k *Keys) CA() *pki.CA {
	k.mu.RLock()
	defer k.mu.RUnlock()
	return k.ca
}

// PrevCA is the replaced CA that is still trusted, or nil.
func (k *Keys) PrevCA() *x509.Certificate {
	k.mu.RLock()
	defer k.mu.RUnlock()
	return k.prevCA
}

// ClientCAs is what the agent port trusts for agent certificates.
func (k *Keys) ClientCAs() *x509.CertPool {
	k.mu.RLock()
	defer k.mu.RUnlock()
	pool := x509.NewCertPool()
	pool.AddCert(k.ca.Cert)
	if k.prevCA != nil {
		pool.AddCert(k.prevCA)
	}
	return pool
}

// VerifyAgentCert checks an agent certificate against the CA and, while it is kept, against the one before it. old tells
// that the certificate was issued by the replaced CA.
func (k *Keys) VerifyAgentCert(cert *x509.Certificate) (id string, old bool, err error) {
	ca, prev := k.CA(), k.PrevCA()
	id, err = ca.VerifyAgentCert(cert)
	if err == nil || prev == nil || cert.CheckSignatureFrom(prev) != nil {
		return id, false, err
	}
	id, err = (&pki.CA{Cert: prev}).VerifyAgentCert(cert)
	return id, true, err
}

// InitKeys creates missing keys (CA, agent-port TLS certificate, command signing key).
// Existing files are never overwritten.
func InitKeys(dir string, hosts []string) error {
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return err
	}
	if _, err := os.Stat(filepath.Join(dir, "ca.key")); errors.Is(err, os.ErrNotExist) {
		ca, err := pki.NewCA("Linager CA")
		if err != nil {
			return err
		}
		if err := writeSecret(filepath.Join(dir, "ca.crt"), ca.CertPEM); err != nil {
			return err
		}
		if err := writeSecret(filepath.Join(dir, "ca.key"), ca.KeyPEM()); err != nil {
			return err
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "agents.key")); errors.Is(err, os.ErrNotExist) {
		c, k, err := pki.NewServerCert(hosts)
		if err != nil {
			return err
		}
		if err := writeSecret(filepath.Join(dir, "agents.crt"), c); err != nil {
			return err
		}
		if err := writeSecret(filepath.Join(dir, "agents.key"), k); err != nil {
			return err
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "agents-ec.key")); errors.Is(err, os.ErrNotExist) {
		c, k, err := pki.NewServerCertECDSA(hosts)
		if err != nil {
			return err
		}
		if err := writeSecret(filepath.Join(dir, "agents-ec.crt"), c); err != nil {
			return err
		}
		if err := writeSecret(filepath.Join(dir, "agents-ec.key"), k); err != nil {
			return err
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "cmd.key")); errors.Is(err, os.ErrNotExist) {
		_, priv, err := pki.GenerateKey()
		if err != nil {
			return err
		}
		return writeSecret(filepath.Join(dir, "cmd.key"), pki.MarshalPrivateKey(priv))
	}
	return nil
}

// secretKeyFiles are the files of the data directory that hold a private key.
var secretKeyFiles = []string{"ca.key", "agents.key", "agents-ec.key", "cmd.key"}

// SecureKeyFiles takes the access of the group and of everybody away from the private keys (InitKeys writes them with 0600, but a
// restore from a backup, a copy by hand or a umask of an archive tool may bring them back with 0644). It returns the files it had
// to correct. The owner keeps the access, so the service still reads them.
func SecureKeyFiles(dir string) (fixed []string, err error) {
	for _, n := range secretKeyFiles {
		p := filepath.Join(dir, n)
		st, err := os.Stat(p)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return fixed, err
		}
		if st.Mode().Perm()&0o077 == 0 {
			continue
		}
		if err := os.Chmod(p, 0o600); err != nil {
			return fixed, fmt.Errorf("%s is readable by others and cannot be corrected: %w", p, err)
		}
		fixed = append(fixed, p)
	}
	return fixed, nil
}

// LoadKeys reads the key material created by InitKeys.
func LoadKeys(dir string) (*Keys, error) {
	if err := finishReplacement(dir); err != nil {
		return nil, err
	}
	read := func(n string) ([]byte, error) { return os.ReadFile(filepath.Join(dir, n)) } //nolint:gosec // fixed names in the data dir
	caCrt, err := read("ca.crt")
	if err != nil {
		return nil, err
	}
	caKey, err := read("ca.key")
	if err != nil {
		return nil, err
	}
	ca, err := pki.LoadCA(caCrt, caKey)
	if err != nil {
		return nil, err
	}
	crt, err := read("agents.crt")
	if err != nil {
		return nil, err
	}
	key, err := read("agents.key")
	if err != nil {
		return nil, err
	}
	pair, err := tls.X509KeyPair(crt, key)
	if err != nil {
		return nil, err
	}
	// the ECDSA certificate was added later: a server that was installed before gets it here, for the same hosts
	if _, err := os.Stat(filepath.Join(dir, "agents-ec.key")); errors.Is(err, os.ErrNotExist) {
		leaf, lerr := x509.ParseCertificate(pair.Certificate[0])
		if lerr != nil {
			return nil, lerr
		}
		hosts := append([]string{}, leaf.DNSNames...)
		for _, ip := range leaf.IPAddresses {
			hosts = append(hosts, ip.String())
		}
		c, k, gerr := pki.NewServerCertECDSA(hosts)
		if gerr != nil {
			return nil, gerr
		}
		if werr := writeSecret(filepath.Join(dir, "agents-ec.crt"), c); werr != nil {
			return nil, werr
		}
		if werr := writeSecret(filepath.Join(dir, "agents-ec.key"), k); werr != nil {
			return nil, werr
		}
	}
	altCrt, err := read("agents-ec.crt")
	if err != nil {
		return nil, err
	}
	altKey, err := read("agents-ec.key")
	if err != nil {
		return nil, err
	}
	alt, err := tls.X509KeyPair(altCrt, altKey)
	if err != nil {
		return nil, err
	}
	cmdPEM, err := read("cmd.key")
	if err != nil {
		return nil, err
	}
	cmd, err := pki.ParsePrivateKey(cmdPEM)
	if err != nil {
		return nil, err
	}
	k := &Keys{dir: dir, ca: ca, tls: pair, alt: alt, CmdKey: cmd, CmdPubkey: cmd.Public().(ed25519.PublicKey)}
	if b, err := read("ca-prev.crt"); err == nil {
		if k.prevCA, err = pki.ParseCertPEM(b); err != nil {
			return nil, err
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	return k, nil
}

// certificateFor picks the certificate by what the client can verify and never by the name it asked for. The two
// certificates list the names the server was installed with, but a client may come by any other (a public address, a
// domain added later), and it checks the fingerprint, not the name. Left to itself, crypto/tls gives a client with an
// unlisted name the first certificate, which Windows PowerShell and Apple's TLS cannot verify.
func (k *Keys) certificateFor(hi *tls.ClientHelloInfo) (*tls.Certificate, error) {
	first, alt := k.Cert(), k.AltCert()
	anyName := *hi
	anyName.ServerName = ""
	if anyName.SupportsCertificate(&first) != nil && anyName.SupportsCertificate(&alt) == nil {
		return &alt, nil
	}
	return &first, nil
}

// ErrPreviousCA means the CA cannot be replaced again while the one before it is still trusted.
var ErrPreviousCA = errors.New("remove the previous CA first")

// replaceMarker lists the files of a replacement that is being put in place: a start after a crash finishes it.
const replaceMarker = "replace.commit"

// replaceFiles writes new content of several files so that either all of them or none are replaced.
func replaceFiles(dir string, files map[string][]byte) error {
	names := make([]string, 0, len(files))
	for n, data := range files {
		if err := writeSecret(filepath.Join(dir, n+".new"), data); err != nil {
			return err
		}
		names = append(names, n)
	}
	if err := writeSecret(filepath.Join(dir, replaceMarker), []byte(strings.Join(names, "\n"))); err != nil {
		return err
	}
	return finishReplacement(dir)
}

func finishReplacement(dir string) error {
	b, err := os.ReadFile(filepath.Join(dir, replaceMarker)) //nolint:gosec // a fixed name in the data directory
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	for n := range strings.SplitSeq(string(b), "\n") {
		if n == "" || n != filepath.Base(n) {
			continue
		}
		if err := os.Rename(filepath.Join(dir, n+".new"), filepath.Join(dir, n)); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}
	return os.Remove(filepath.Join(dir, replaceMarker))
}

// RotateServer replaces both server certificates with successors signed by the current ones. The old private keys are
// overwritten: the signatures are inside the new certificates.
func (k *Keys) RotateServer(hosts []string) error {
	k.mu.Lock()
	defer k.mu.Unlock()
	files := map[string][]byte{}
	var pairs []tls.Certificate
	for _, name := range []string{"agents", "agents-ec"} {
		crt, err := os.ReadFile(filepath.Join(k.dir, name+".crt")) //nolint:gosec // fixed names in the data dir
		if err != nil {
			return err
		}
		key, err := os.ReadFile(filepath.Join(k.dir, name+".key")) //nolint:gosec // same
		if err != nil {
			return err
		}
		c, kk, err := pki.NewSuccessor(crt, key, hosts)
		if err != nil {
			return err
		}
		pair, err := tls.X509KeyPair(c, kk)
		if err != nil {
			return err
		}
		files[name+".crt"], files[name+".key"] = c, kk
		pairs = append(pairs, pair)
	}
	if err := replaceFiles(k.dir, files); err != nil {
		return err
	}
	k.tls, k.alt = pairs[0], pairs[1]
	return nil
}

// RotateCA makes a new CA for agent certificates; the one before it stays trusted until DropPrevCA.
func (k *Keys) RotateCA() error {
	k.mu.Lock()
	defer k.mu.Unlock()
	if k.prevCA != nil {
		return ErrPreviousCA
	}
	ca, err := pki.NewCA(fmt.Sprintf("Linager CA %d", CAGeneration(k.ca.Cert)+1))
	if err != nil {
		return err
	}
	prev := k.ca
	if err := replaceFiles(k.dir, map[string][]byte{"ca-prev.crt": prev.CertPEM, "ca.crt": ca.CertPEM, "ca.key": ca.KeyPEM()}); err != nil {
		return err
	}
	k.ca, k.prevCA = ca, prev.Cert
	return nil
}

// DropPrevCA stops trusting the replaced CA.
func (k *Keys) DropPrevCA() error {
	k.mu.Lock()
	defer k.mu.Unlock()
	if err := os.Remove(filepath.Join(k.dir, "ca-prev.crt")); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	k.prevCA = nil
	return nil
}

// CAGeneration counts the CAs: 1 for the one of the installation ("Linager CA"), then "Linager CA 2" and so on.
func CAGeneration(c *x509.Certificate) int {
	n, err := strconv.Atoi(strings.TrimPrefix(c.Subject.CommonName, "Linager CA "))
	if err != nil || n < 2 {
		return 1
	}
	return n
}
