// Package update finds, downloads, verifies and installs a new version of the application. The releases are the ones the
// server and the agent come from: a signed manifest.json (minisign) lists every file with its sha256 and size, so a
// file that does not match what the owner signed is never installed.
package update

import (
	"bytes"
	"crypto/ed25519"
	"encoding/base64"
	"errors"
	"strings"

	"github.com/jedisct1/go-minisign"
	"golang.org/x/crypto/blake2b"
)

// PublicKey is the release signing key (a minisign public key line), the same one the server and the agent trust.
var PublicKey = "RWQlhVj7fNoehSMCgQigmYrwQMjs/DyxnH1zLVEXkNXINxSTC0HDdCOU"

// PQPublicKey is the post-quantum release key (SLH-DSA, minisign 2), the line of packaging/release-pq.pub. A release
// carries a signature of each key, and both must be good: forging an update then takes breaking both schemes.
var PQPublicKey = "U0z1VJDp+Xp0BHT/LZnBkyoCzgp862gK1Ye3okUk958OOf7v5tMpN5cO"

// The signature files of the manifest, and how large the post-quantum one may be (an SLH-DSA signature is 7856 bytes).
const (
	SigName   = "manifest.json.minisig"
	PQSigName = "manifest.json.minisig2"
	MaxPQSig  = 16 << 10
)

// Key is a parsed release key: the Ed25519 minisign key and, for the keys built into the programs, the SLH-DSA one.
type Key struct {
	ID  [8]byte
	Pub ed25519.PublicKey
	PQ  *minisign.PublicKey
}

// ParsePQPublicKey accepts the bare base64 line or a whole minisign 2 .pub file.
func ParsePQPublicKey(s string) (*minisign.PublicKey, error) {
	line := ""
	for _, l := range strings.Split(strings.TrimSpace(s), "\n") {
		l = strings.TrimSpace(l)
		if l != "" && !strings.HasPrefix(l, "untrusted comment:") {
			line = l
			break
		}
	}
	k, err := minisign.NewPublicKey(line)
	if err != nil || k.SignatureAlgorithm != [2]byte{'S', 'L'} {
		return nil, errors.New("invalid post-quantum public key")
	}
	return &k, nil
}

// ParsePublicKey accepts the bare base64 line or a whole .pub file.
func ParsePublicKey(s string) (*Key, error) {
	line := ""
	for _, l := range strings.Split(strings.TrimSpace(s), "\n") {
		l = strings.TrimSpace(l)
		if l != "" && !strings.HasPrefix(l, "untrusted comment:") {
			line = l
			break
		}
	}
	b, err := base64.StdEncoding.DecodeString(line)
	if err != nil || len(b) != 42 || b[0] != 'E' || b[1] != 'd' {
		return nil, errors.New("invalid minisign public key")
	}
	k := &Key{Pub: ed25519.PublicKey(append([]byte(nil), b[10:]...))}
	copy(k.ID[:], b[2:10])
	return k, nil
}

// Embedded returns the keys compiled into the application, the Ed25519 and the post-quantum one: a build without either
// of them accepts no release.
func Embedded() (*Key, error) {
	k, err := ParsePublicKey(PublicKey)
	if err != nil {
		return nil, err
	}
	if k.PQ, err = ParsePQPublicKey(PQPublicKey); err != nil {
		return nil, err
	}
	return k, nil
}

// Verify checks the signatures over message: the .minisig file by the Ed25519 key and, when the key has a post-quantum
// half, the .minisig2 file by it too. A missing or bad one of either kind fails.
func (k *Key) Verify(message []byte, sigFile, pqSigFile string) error {
	if err := k.verifyEd25519(message, sigFile); err != nil {
		return err
	}
	if k.PQ == nil {
		return nil // a key without the post-quantum half exists in tests only: Embedded always has both
	}
	if pqSigFile == "" {
		return errors.New("the release has no post-quantum signature")
	}
	sig, err := minisign.DecodeSignature(strings.ReplaceAll(pqSigFile, "\r\n", "\n"))
	if err != nil || sig.SignatureAlgorithm != [2]byte{'S', 'L'} {
		return errors.New("malformed post-quantum signature file")
	}
	if ok, err := k.PQ.Verify(message, sig); !ok || err != nil {
		return errors.New("post-quantum signature verification failed")
	}
	return nil
}

// verifyEd25519 checks a minisign signature file (.minisig) over message, including the trusted comment.
func (k *Key) verifyEd25519(message []byte, sigFile string) error {
	lines := strings.Split(strings.ReplaceAll(sigFile, "\r\n", "\n"), "\n")
	if len(lines) < 4 || !strings.HasPrefix(lines[0], "untrusted comment:") || !strings.HasPrefix(lines[2], "trusted comment:") {
		return errors.New("malformed signature file")
	}
	sig, err := base64.StdEncoding.DecodeString(strings.TrimSpace(lines[1]))
	if err != nil || len(sig) != 74 {
		return errors.New("malformed signature")
	}
	if !bytes.Equal(sig[2:10], k.ID[:]) {
		return errors.New("signature was made with a different key")
	}
	body := message
	switch string(sig[:2]) {
	case "Ed":
	case "ED":
		h := blake2b.Sum512(message)
		body = h[:]
	default:
		return errors.New("unsupported signature algorithm")
	}
	if !ed25519.Verify(k.Pub, body, sig[10:]) {
		return errors.New("signature verification failed")
	}
	trusted := strings.TrimPrefix(lines[2], "trusted comment:")
	trusted = strings.TrimPrefix(trusted, " ")
	global, err := base64.StdEncoding.DecodeString(strings.TrimSpace(lines[3]))
	if err != nil || len(global) != ed25519.SignatureSize {
		return errors.New("malformed trusted-comment signature")
	}
	if !ed25519.Verify(k.Pub, append(append([]byte(nil), sig[10:]...), trusted...), global) {
		return errors.New("trusted comment verification failed")
	}
	return nil
}
