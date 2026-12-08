package qsfile

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
)

// The Android program of Quick Support cannot carry its configuration after its end: a package with bytes there no longer
// installs. It carries it inside the "APK Signing Block", which lies between the files and the central directory of the zip.
// The signature of a package (scheme v2 and v3) covers everything but that block, so the server adds a pair of its own there
// without the key of the project and the package stays signed as it was.
//
//	[ files ][ size | pairs (length, id, value) | size | magic ][ central directory ][ end record ]

const (
	apkMagic   = "APK Sig Block 42"
	apkPairID  = 0x4c4e5153 // "LNQS": our configuration
	apkPadID   = 0x42726577 // the padding apksigner adds to keep the block a multiple of 4096
	apkV2ID    = 0x7109871a
	apkV3ID    = 0xf05368c0
	apkPage    = 4096
	eocdMin    = 22
	eocdSig    = 0x06054b50
	maxAPKSigs = 16 << 20
)

var errNotAPK = errors.New("not a signed Android package")

type apkPair struct {
	id    uint32
	value []byte
}

// apkBlock finds the signing block: where it starts, where the central directory starts, where the end record starts.
func apkBlock(r io.ReaderAt, size int64) (start, cd, eocd int64, pairs []apkPair, err error) {
	if size < eocdMin {
		return 0, 0, 0, nil, errNotAPK
	}
	tailLen := min(size, int64(eocdMin+0xFFFF))
	tailBuf := make([]byte, tailLen)
	if _, err := r.ReadAt(tailBuf, size-tailLen); err != nil && !errors.Is(err, io.EOF) {
		return 0, 0, 0, nil, err
	}
	eocd = -1
	for i := len(tailBuf) - eocdMin; i >= 0; i-- {
		if binary.LittleEndian.Uint32(tailBuf[i:]) == eocdSig && int(binary.LittleEndian.Uint16(tailBuf[i+20:])) == len(tailBuf)-i-eocdMin {
			eocd = size - tailLen + int64(i)
			cd = int64(binary.LittleEndian.Uint32(tailBuf[i+16:]))
			break
		}
	}
	if eocd < 0 || cd < 32 || cd > eocd {
		return 0, 0, 0, nil, errNotAPK
	}
	var foot [24]byte
	if _, err := r.ReadAt(foot[:], cd-24); err != nil {
		return 0, 0, 0, nil, err
	}
	if string(foot[8:]) != apkMagic {
		return 0, 0, 0, nil, errNotAPK
	}
	n := binary.LittleEndian.Uint64(foot[:8])
	if n < 24 || n > maxAPKSigs || int64(n)+8 > cd { //nolint:gosec // bounded here
		return 0, 0, 0, nil, errNotAPK
	}
	start = cd - int64(n) - 8
	block := make([]byte, n+8)
	if _, err := r.ReadAt(block, start); err != nil {
		return 0, 0, 0, nil, err
	}
	if binary.LittleEndian.Uint64(block) != n {
		return 0, 0, 0, nil, errNotAPK
	}
	for rest := block[8 : len(block)-24]; len(rest) > 0; {
		if len(rest) < 12 {
			return 0, 0, 0, nil, errNotAPK
		}
		l := binary.LittleEndian.Uint64(rest)
		if l < 4 || l > uint64(len(rest)-8) { //nolint:gosec // rest holds at least 12 bytes
			return 0, 0, 0, nil, errNotAPK
		}
		pairs = append(pairs, apkPair{id: binary.LittleEndian.Uint32(rest[8:]), value: rest[12 : 8+l]})
		rest = rest[8+l:]
	}
	return start, cd, eocd, pairs, nil
}

func appendPair(b []byte, p apkPair) []byte {
	b = binary.LittleEndian.AppendUint64(b, uint64(len(p.value)+4))
	b = binary.LittleEndian.AppendUint32(b, p.id)
	return append(b, p.value...)
}

// AppendAPK returns the signed package with the configuration in its signing block.
func AppendAPK(apk []byte, c Config) ([]byte, error) {
	conf, err := json.Marshal(c)
	if err != nil {
		return nil, err
	}
	if len(conf) > maxConfig {
		return nil, errors.New("the configuration is too long")
	}
	start, cd, eocd, pairs, err := apkBlock(bytes.NewReader(apk), int64(len(apk)))
	if err != nil {
		return nil, err
	}
	signed, padded := false, false
	var body []byte
	for _, p := range pairs {
		switch p.id {
		case apkPadID:
			padded = true
			continue
		case apkPairID:
			continue
		case apkV2ID, apkV3ID:
			signed = true
		}
		body = appendPair(body, p)
	}
	if !signed {
		return nil, fmt.Errorf("%w: no signature of scheme v2 or v3", errNotAPK)
	}
	body = appendPair(body, apkPair{id: apkPairID, value: conf})
	if padded { // the whole block, with both sizes and the magic, stays a multiple of a page
		if over := (len(body) + 32) % apkPage; over != 0 {
			pad := apkPage - over
			if pad < 12 {
				pad += apkPage
			}
			body = appendPair(body, apkPair{id: apkPadID, value: make([]byte, pad-12)})
		}
	}
	n := uint64(len(body) + 24)
	block := binary.LittleEndian.AppendUint64(make([]byte, 0, len(body)+32), n)
	block = append(block, body...)
	block = binary.LittleEndian.AppendUint64(block, n)
	block = append(block, apkMagic...)
	moved := start + int64(len(block))
	if moved > int64(^uint32(0)) {
		return nil, errors.New("the package is too large")
	}
	out := make([]byte, 0, len(apk)+len(block))
	out = append(out, apk[:start]...)
	out = append(out, block...)
	out = append(out, apk[cd:]...)
	// the end record says where the central directory begins now
	binary.LittleEndian.PutUint32(out[eocd+(moved-cd)+16:], uint32(moved)) //nolint:gosec // checked above
	return out, nil
}

// ReadAPK takes the configuration from the signing block of an installed package.
func ReadAPK(path string) (Config, error) {
	var c Config
	f, err := os.Open(path) //nolint:gosec // the program reads its own package
	if err != nil {
		return c, err
	}
	defer func() { _ = f.Close() }()
	st, err := f.Stat()
	if err != nil {
		return c, err
	}
	_, _, _, pairs, err := apkBlock(f, st.Size())
	if err != nil {
		return c, err
	}
	for _, p := range pairs {
		if p.id == apkPairID && len(p.value) <= maxConfig {
			if err := json.Unmarshal(p.value, &c); err != nil {
				return Config{}, err
			}
			if !c.Valid() {
				return Config{}, ErrNone
			}
			return c, nil
		}
	}
	return c, ErrNone
}
