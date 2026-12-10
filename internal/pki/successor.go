package pki

// Replacement of a server certificate without pairing every client again.
//
// A new server certificate carries, in an extension, what a client needs to move from the certificate it has pinned to
// the new one: its own "identity" (the same certificate without the extension) and, for every certificate that came
// before it, that certificate and a signature of its key over the public key of the next one. A client that pinned any
// of them follows the signatures to the certificate the server shows now, and pins that.
//
// The identity is what a fingerprint is taken of: it does not hold the history, so the history of a later certificate
// grows by one small certificate and one signature per replacement and does not nest.

import (
	"bytes"
	"crypto"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/asn1"
	"encoding/binary"
	"encoding/pem"
	"errors"
	"net"
	"time"
)

// oidSuccessor is the extension of a replaced server certificate.
var oidSuccessor = asn1.ObjectIdentifier{1, 3, 6, 1, 4, 1, 61183, 1, 1}

const (
	successorVersion = 1
	successorContext = "linager-successor-v1\x00" // what a signature is for: it cannot be taken for anything else
	maxGenerations   = 64
)

// link is one step of the history: a certificate the server had and the signature of its key over the next public key.
type link struct{ cert, sig []byte }

// history reads the extension of a certificate: its identity and the steps that lead to it, oldest first. A certificate
// without the extension is its own identity.
func history(leaf *x509.Certificate) (identity []byte, links []link, err error) {
	var ext []byte
	for _, e := range leaf.Extensions {
		if e.Id.Equal(oidSuccessor) {
			ext = e.Value
		}
	}
	if ext == nil {
		return leaf.Raw, nil, nil
	}
	if len(ext) < 1 || ext[0] != successorVersion {
		return nil, nil, errors.New("unknown history of a certificate")
	}
	rest := ext[1:]
	next := func() ([]byte, bool) {
		if len(rest) < 2 {
			return nil, false
		}
		n := int(binary.BigEndian.Uint16(rest))
		if n == 0 || len(rest) < 2+n {
			return nil, false
		}
		v := rest[2 : 2+n]
		rest = rest[2+n:]
		return v, true
	}
	bad := errors.New("damaged history of a certificate")
	identity, ok := next()
	if !ok {
		return nil, nil, bad
	}
	for len(rest) > 0 {
		c, ok1 := next()
		s, ok2 := next()
		if !ok1 || !ok2 || len(links) >= maxGenerations {
			return nil, nil, bad
		}
		links = append(links, link{c, s})
	}
	// the identity is the same server key as the certificate the handshake proved
	id, err := x509.ParseCertificate(identity)
	if err != nil || !bytes.Equal(id.RawSubjectPublicKeyInfo, leaf.RawSubjectPublicKeyInfo) {
		return nil, nil, bad
	}
	return identity, links, nil
}

// Identity is the certificate a fingerprint of this server certificate is taken of (DER). A certificate that cannot be
// read is returned as it is.
func Identity(leafDER []byte) []byte {
	leaf, err := x509.ParseCertificate(leafDER)
	if err != nil {
		return leafDER
	}
	id, _, err := history(leaf)
	if err != nil {
		return leafDER
	}
	return id
}

// Generation counts the server certificates: 1 for the one of the installation, one more for every replacement.
func Generation(leafDER []byte) int {
	leaf, err := x509.ParseCertificate(leafDER)
	if err != nil {
		return 1
	}
	_, links, err := history(leaf)
	if err != nil {
		return 1
	}
	return len(links) + 1
}

// AcceptServer judges the certificate a server shows against the pinned fingerprint. It is accepted when it is the pinned
// one or when the pinned one leads to it through signatures; identity is the fingerprint to pin from now on.
func AcceptServer(leafDER []byte, pinned string) (identity string, ok bool) {
	leaf, err := x509.ParseCertificate(leafDER)
	if err != nil {
		return "", false
	}
	id, links, err := history(leaf)
	if err != nil {
		return "", false
	}
	identity = Fingerprint(id)
	if identity == pinned {
		return identity, true
	}
	from := -1
	for i, l := range links {
		if Fingerprint(l.cert) == pinned {
			from = i
		}
	}
	if from < 0 {
		return "", false
	}
	for i := from; i < len(links); i++ {
		signer, err := x509.ParseCertificate(links[i].cert)
		if err != nil {
			return "", false
		}
		next := leaf.RawSubjectPublicKeyInfo
		if i+1 < len(links) {
			c, err := x509.ParseCertificate(links[i+1].cert)
			if err != nil {
				return "", false
			}
			next = c.RawSubjectPublicKeyInfo
		}
		if !verifySuccessor(signer.PublicKey, next, links[i].sig) {
			return "", false
		}
	}
	return identity, true
}

func successorMessage(spki []byte) []byte { return append([]byte(successorContext), spki...) }

func verifySuccessor(pub any, spki, sig []byte) bool {
	msg := successorMessage(spki)
	switch k := pub.(type) {
	case ed25519.PublicKey:
		return ed25519.Verify(k, msg, sig)
	case *ecdsa.PublicKey:
		sum := sha256.Sum256(msg)
		return ecdsa.VerifyASN1(k, sum[:], sig)
	}
	return false
}

// NewSuccessor makes the certificate that replaces a server certificate: a new key of the same kind, the names of the old
// one with the given hosts added, and the history signed by the old key.
func NewSuccessor(oldCertPEM, oldKeyPEM []byte, hosts []string) (certPEM, keyPEM []byte, err error) {
	old, err := ParseCertPEM(oldCertPEM)
	if err != nil {
		return nil, nil, err
	}
	block, _ := pem.Decode(oldKeyPEM)
	if block == nil {
		return nil, nil, errors.New("no PEM data in the key")
	}
	parsed, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		return nil, nil, err
	}
	oldKey, ok := parsed.(crypto.Signer)
	if !ok {
		return nil, nil, errors.New("the key cannot sign")
	}
	oldIdentity, links, err := history(old)
	if err != nil {
		return nil, nil, err
	}
	if len(links) >= maxGenerations-1 {
		return nil, nil, errors.New("too many replacements of this certificate")
	}

	var newKey crypto.Signer
	switch oldKey.(type) {
	case ed25519.PrivateKey:
		_, k, gerr := ed25519.GenerateKey(rand.Reader)
		newKey, err = k, gerr
	case *ecdsa.PrivateKey:
		newKey, err = ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	default:
		return nil, nil, errors.New("unknown kind of key")
	}
	if err != nil {
		return nil, nil, err
	}
	spki, err := x509.MarshalPKIXPublicKey(newKey.Public())
	if err != nil {
		return nil, nil, err
	}

	var sig []byte
	switch k := oldKey.(type) {
	case ed25519.PrivateKey:
		sig = ed25519.Sign(k, successorMessage(spki))
	case *ecdsa.PrivateKey:
		sum := sha256.Sum256(successorMessage(spki))
		if sig, err = ecdsa.SignASN1(rand.Reader, k, sum[:]); err != nil {
			return nil, nil, err
		}
	}
	links = append(links, link{oldIdentity, sig})

	sn, err := serial()
	if err != nil {
		return nil, nil, err
	}
	tpl := &x509.Certificate{
		SerialNumber: sn,
		Subject:      pkix.Name{CommonName: old.Subject.CommonName},
		NotBefore:    time.Now().Add(-time.Minute),
		NotAfter:     time.Now().AddDate(10, 0, 0),
		KeyUsage:     x509.KeyUsageDigitalSignature,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		DNSNames:     append([]string{}, old.DNSNames...),
		IPAddresses:  append([]net.IP{}, old.IPAddresses...),
	}
	addHosts(tpl, hosts)
	identity, err := x509.CreateCertificate(rand.Reader, tpl, tpl, newKey.Public(), newKey)
	if err != nil {
		return nil, nil, err
	}

	ext := []byte{successorVersion}
	put := func(v []byte) {
		ext = binary.BigEndian.AppendUint16(ext, uint16(len(v))) //nolint:gosec // a certificate or a signature is far below 64 KiB
		ext = append(ext, v...)
	}
	put(identity)
	for _, l := range links {
		put(l.cert)
		put(l.sig)
	}
	tpl.ExtraExtensions = []pkix.Extension{{Id: oidSuccessor, Value: ext}}
	der, err := x509.CreateCertificate(rand.Reader, tpl, tpl, newKey.Public(), newKey)
	if err != nil {
		return nil, nil, err
	}
	kder, err := x509.MarshalPKCS8PrivateKey(newKey)
	if err != nil {
		return nil, nil, err
	}
	return pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}), pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: kder}), nil
}

// addHosts adds names and addresses that the certificate does not hold yet.
func addHosts(tpl *x509.Certificate, hosts []string) {
	for _, h := range hosts {
		if ip := net.ParseIP(h); ip != nil {
			known := false
			for _, x := range tpl.IPAddresses {
				known = known || x.Equal(ip)
			}
			if !known {
				tpl.IPAddresses = append(tpl.IPAddresses, ip)
			}
			continue
		}
		known := h == ""
		for _, x := range tpl.DNSNames {
			known = known || x == h
		}
		if !known {
			tpl.DNSNames = append(tpl.DNSNames, h)
		}
	}
}
