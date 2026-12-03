package qsfile

import (
	"bytes"
	"testing"
)

func TestAppendAndRead(t *testing.T) {
	exe := bytes.Repeat([]byte{0x4d, 0x5a, 0x00}, 1000)
	want := Config{Server: "panel.example.com:9443", ServerFP: "SHA256:abc", CmdPubkey: bytes.Repeat([]byte{7}, 32), Token: "qs_1_secret"}
	out, err := Append(exe, want)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(out, exe) {
		t.Fatal("the executable must stay as it is")
	}
	got, err := From(bytes.NewReader(out), int64(len(out)))
	if err != nil || got.Server != want.Server || got.Token != want.Token || got.ServerFP != want.ServerFP || !bytes.Equal(got.CmdPubkey, want.CmdPubkey) {
		t.Fatalf("read back: %+v %v", got, err)
	}
	for name, b := range map[string][]byte{"plain exe": exe, "short": {1, 2}, "cut": out[:len(out)-1]} {
		if _, err := From(bytes.NewReader(b), int64(len(b))); err == nil {
			t.Errorf("%s: a configuration was read", name)
		}
	}
	// a configuration that is not complete is not accepted
	half, _ := Append(exe, Config{Server: "x:1"})
	if _, err := From(bytes.NewReader(half), int64(len(half))); err == nil {
		t.Error("an incomplete configuration was read")
	}
}
