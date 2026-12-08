// Package releasetest signs with a throwaway post-quantum key, for tests only. The keys here were made by minisign 2
// and protect nothing.
package releasetest

import (
	_ "embed" // the keys

	"github.com/jedisct1/go-minisign"
)

//go:embed test.key
var secretKey string

// PublicKey is the public half of the key Sign uses, as a .pub file.
//
//go:embed test.pub
var PublicKey string

// OtherPublicKey is a key Sign does not use.
//
//go:embed other.pub
var OtherPublicKey string

// Sign returns the .minisig2 file of message.
func Sign(message []byte) string {
	sk, err := minisign.DecodePrivateKey(secretKey)
	if err != nil {
		panic(err)
	}
	sig, err := sk.Sign(message, minisign.SignOptions{})
	if err != nil {
		panic(err)
	}
	return string(sig.Encode())
}
