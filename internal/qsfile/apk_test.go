package qsfile

import (
	"archive/zip"
	"bytes"
	"encoding/binary"
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"
)

// signedZip is a zip with a signing block shaped like the one of apksigner: a v2 pair and the padding to a page.
func signedZip(t *testing.T) []byte {
	t.Helper()
	var b bytes.Buffer
	w := zip.NewWriter(&b)
	f, err := w.Create("classes.dex")
	if err != nil {
		t.Fatal(err)
	}
	_, _ = f.Write(bytes.Repeat([]byte("code"), 100))
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	raw := b.Bytes()
	cd := int(binary.LittleEndian.Uint32(raw[len(raw)-6:]))
	body := appendPair(nil, apkPair{id: apkV2ID, value: []byte("the signature")})
	body = appendPair(body, apkPair{id: apkPadID, value: make([]byte, apkPage-(len(body)+32)%apkPage-12)})
	block := binary.LittleEndian.AppendUint64(nil, uint64(len(body)+24))
	block = append(block, body...)
	block = binary.LittleEndian.AppendUint64(block, uint64(len(body)+24))
	block = append(block, apkMagic...)
	out := append(append(append([]byte{}, raw[:cd]...), block...), raw[cd:]...)
	binary.LittleEndian.PutUint32(out[len(out)-6:], uint32(cd+len(block))) //nolint:gosec // tiny
	return out
}

func TestAPKConfig(t *testing.T) {
	apk := signedZip(t)
	conf := Config{Server: "linager.example:9443", ServerFP: "ab", CmdPubkey: bytes.Repeat([]byte{1}, 32), Token: "qs_1_x"}
	out, err := AppendAPK(apk, conf)
	if err != nil {
		t.Fatal(err)
	}
	again, err := AppendAPK(out, conf) // a second time replaces, it does not add
	if err != nil || len(again) != len(out) {
		t.Fatalf("again: %d and %d bytes, %v", len(out), len(again), err)
	}
	start, cd, _, pairs, err := apkBlock(bytes.NewReader(out), int64(len(out)))
	if err != nil || (cd-start)%apkPage != 0 || len(pairs) != 3 {
		t.Fatalf("block of %d bytes with %d pairs: %v", cd-start, len(pairs), err)
	}
	z, err := zip.NewReader(bytes.NewReader(out), int64(len(out)))
	if err != nil || len(z.File) != 1 {
		t.Fatalf("the zip no longer reads: %v", err)
	}
	r, err := z.File[0].Open()
	if err != nil {
		t.Fatal(err)
	}
	if data, err := io.ReadAll(r); err != nil || len(data) != 400 {
		t.Fatalf("the file of the zip: %d bytes, %v", len(data), err)
	}
	path := filepath.Join(t.TempDir(), "a.apk")
	if err := os.WriteFile(path, out, 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := ReadAPK(path)
	if err != nil || got.Server != conf.Server || got.Token != conf.Token {
		t.Fatalf("read back %+v, %v", got, err)
	}
	if err := os.WriteFile(path, apk, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadAPK(path); !errors.Is(err, ErrNone) {
		t.Fatalf("a package without a configuration: %v", err)
	}
	if _, err := AppendAPK([]byte("MZ not a package at all, only long enough"), conf); err == nil {
		t.Fatal("not a package must be refused")
	}
}
