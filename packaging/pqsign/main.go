// Command pqsign adds the post-quantum signature to the files of a release and checks both signatures of each of them
// with the keys built into the programs, so a release nobody could install is never published.
//
//	MINISIGN_PQ_KEY="$(cat linager-release-pq.key)" go run ./packaging/pqsign bin/manifest.json bin/SHA256SUMS
//
// Every file must already have its .minisig (Ed25519); the .minisig2 (SLH-DSA, minisign 2) is written beside it.
package main

import (
	"errors"
	"fmt"
	"os"

	"github.com/jedisct1/go-minisign"

	"github.com/bolgov0zero/linager/internal/release"
)

func main() {
	if err := run(os.Getenv("MINISIGN_PQ_KEY"), os.Args[1:], release.Embedded); err != nil {
		fmt.Fprintln(os.Stderr, "pqsign:", err)
		os.Exit(1)
	}
}

func run(secret string, files []string, keys func() (*release.Key, error)) error {
	if secret == "" || len(files) == 0 {
		return errors.New("MINISIGN_PQ_KEY and at least one file are needed")
	}
	sk, err := minisign.DecodePrivateKey(secret)
	if err != nil {
		return err
	}
	defer sk.Wipe()
	key, err := keys()
	if err != nil {
		return err
	}
	for _, file := range files {
		message, err := os.ReadFile(file) //nolint:gosec // a file named by the release workflow
		if err != nil {
			return err
		}
		ed, err := os.ReadFile(file + ".minisig") //nolint:gosec // see above
		if err != nil {
			return err
		}
		sig, err := sk.SignFile(file, minisign.SignOptions{})
		if err != nil {
			return err
		}
		pq := sig.Encode()
		if err := key.Verify(message, string(ed), string(pq)); err != nil {
			return fmt.Errorf("%s would not be accepted by the programs: %w", file, err)
		}
		if err := os.WriteFile(file+".minisig2", pq, 0o644); err != nil { //nolint:gosec // not secret
			return err
		}
		fmt.Println("signed and checked:", file)
	}
	return nil
}
