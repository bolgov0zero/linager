// Package qsfile is the form of a Quick Support program: the Windows executable of the release with the connection to one server
// written after its end. The server writes it when an administrator downloads a file, the program reads it from itself.
//
//	[ executable ][ JSON of Config ][ length of the JSON, 4 bytes, little endian ][ magic ]
package qsfile

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"errors"
	"io"
	"os"
)

const (
	magic = "LNGRQS01"
	// maxConfig bounds what is read back: a configuration is a few hundred bytes.
	maxConfig = 16 << 10
	tail      = 4 + len(magic)
)

// ErrNone means the executable carries no configuration.
var ErrNone = errors.New("this file carries no Quick Support configuration")

// Config is what a Quick Support program needs to reach its server.
type Config struct {
	Server    string `json:"server"`     // host:port of the agent port
	ServerFP  string `json:"server_fp"`  // fingerprint of the certificate of that port, the only one trusted
	CmdPubkey []byte `json:"cmd_pubkey"` // the key the server signs its commands with
	Token     string `json:"token"`      // the secret of the issued file
}

// Valid reports whether the configuration is complete.
func (c Config) Valid() bool {
	return c.Server != "" && c.ServerFP != "" && len(c.CmdPubkey) == 32 && c.Token != ""
}

// Append returns the executable with the configuration after it.
func Append(exe []byte, c Config) ([]byte, error) {
	b, err := json.Marshal(c)
	if err != nil {
		return nil, err
	}
	if len(b) > maxConfig {
		return nil, errors.New("the configuration is too long")
	}
	out := make([]byte, 0, len(exe)+len(b)+tail)
	out = append(out, exe...)
	out = append(out, b...)
	out = binary.LittleEndian.AppendUint32(out, uint32(len(b))) //nolint:gosec // bounded above
	return append(out, magic...), nil
}

// Read takes the configuration from the end of a file.
func Read(path string) (Config, error) {
	f, err := os.Open(path) //nolint:gosec // the program reads its own file
	if err != nil {
		return Config{}, err
	}
	defer func() { _ = f.Close() }()
	st, err := f.Stat()
	if err != nil {
		return Config{}, err
	}
	return From(f, st.Size())
}

// From takes the configuration from the end of size bytes.
func From(r io.ReaderAt, size int64) (Config, error) {
	var c Config
	if size < int64(tail) {
		return c, ErrNone
	}
	end := make([]byte, tail)
	if _, err := r.ReadAt(end, size-int64(tail)); err != nil {
		return c, err
	}
	if !bytes.Equal(end[4:], []byte(magic)) {
		return c, ErrNone
	}
	n := int64(binary.LittleEndian.Uint32(end[:4]))
	if n <= 0 || n > maxConfig || n > size-int64(tail) {
		return c, ErrNone
	}
	b := make([]byte, n)
	if _, err := r.ReadAt(b, size-int64(tail)-n); err != nil {
		return c, err
	}
	if err := json.Unmarshal(b, &c); err != nil || !c.Valid() {
		return Config{}, ErrNone
	}
	return c, nil
}
