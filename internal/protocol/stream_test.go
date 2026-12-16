package protocol

import (
	"bytes"
	"crypto/ed25519"
	"testing"
	"time"
)

func TestBinaryStream(t *testing.T) {
	pub, key, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	data := []byte{0, 1, 2, 250, 251}
	b, err := SignStream(key, 7, "sid-1", data)
	if err != nil {
		t.Fatal(err)
	}
	seq, d, err := ParseStream(pub, b, time.Now())
	if err != nil || seq != 7 || d.SID != "sid-1" || !bytes.Equal(d.Data, data) {
		t.Fatalf("%d %+v %v", seq, d, err)
	}
	// nothing of it can be changed, and an old one is not taken
	for i := range b {
		bad := bytes.Clone(b)
		bad[i] ^= 1
		if _, _, err := ParseStream(pub, bad, time.Now()); err == nil {
			t.Fatalf("a change of byte %d passed", i)
		}
	}
	if _, _, err := ParseStream(pub, b, time.Now().Add(MaxSkew+time.Minute)); err == nil {
		t.Fatal("an old message passed")
	}
	for n := 0; n < len(b)-len(data); n += 5 {
		if _, _, err := ParseStream(pub, b[:n], time.Now()); err == nil {
			t.Fatalf("a cut message of %d bytes passed", n)
		}
	}
}
