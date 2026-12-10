package remote

// A server may replace its certificate without the application being told by a person: the new certificate carries the
// signature of the one before it. This is the verifying half of internal/pki/successor.go of the server (the
// application is a module of its own); the format is described there. Keep the two alike.

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/sha256"
	"crypto/x509"
	"encoding/asn1"
	"encoding/binary"
	"errors"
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

// identity is the certificate a fingerprint of this server certificate is taken of (DER). A certificate that cannot be
// read is returned as it is.
func identityOf(leafDER []byte) []byte {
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

// acceptServer judges the certificate a server shows against the pinned fingerprint. It is accepted when it is the pinned
// one or when the pinned one leads to it through signatures; identity is the fingerprint to pin from now on.
func acceptServer(leafDER []byte, pinned string) (identity string, ok bool) {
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
