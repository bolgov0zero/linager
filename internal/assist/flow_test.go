package assist

import (
	"bytes"
	"testing"
	"time"
)

func TestFlowHoldsBackWhileTheNetworkIsBehind(t *testing.T) {
	var f Flow
	at := time.Unix(1000, 0)
	if !f.Ready(at) {
		t.Fatal("the first picture goes at once")
	}
	seq := f.Sent(1000, at)
	f.Ack(seq, at.Add(50*time.Millisecond)) // the round trip of the path
	at = at.Add(time.Second)
	last := f.Sent(50000, at)
	if !f.Ready(at.Add(100 * time.Millisecond)) {
		t.Fatal("a picture inside the round trip does not hold the next one")
	}
	if f.Ready(at.Add(400 * time.Millisecond)) {
		t.Fatal("an old unconfirmed picture holds the next one")
	}
	f.Ack(last, at.Add(500*time.Millisecond))
	if !f.Ready(at.Add(500 * time.Millisecond)) {
		t.Fatal("confirmed: the next one goes")
	}
	f.Sent(10, at.Add(time.Second))
	if !f.Ready(at.Add(12 * time.Second)) {
		t.Fatal("a confirmation that never came does not stop the pictures for good")
	}
}

func TestFlowFollowsTheRateOfTheNetwork(t *testing.T) {
	var f Flow
	now := time.Unix(1000, 0)
	// a path of 100 KB/s with a round trip of 40 ms: one picture of 1 KB fixes the round trip
	f.Ack(f.Sent(1000, now), now.Add(40*time.Millisecond))
	now = now.Add(time.Second)
	for i := 0; i < 8; i++ {
		s := f.Sent(50000, now)
		now = now.Add(540 * time.Millisecond)
		f.Ack(s, now)
	}
	if r := f.Rate(); r <= FlowMinRate || r > 100000 {
		t.Fatalf("the budget follows what is delivered: %.0f", r)
	}
	// the network is quick again: the budget grows and then is no limit
	for i := 0; i < 60 && f.Rate() > 0; i++ {
		s := f.Sent(1000, now)
		now = now.Add(600 * time.Millisecond)
		f.Ack(s, now.Add(-560*time.Millisecond))
	}
	if r := f.Rate(); r != 0 {
		t.Fatalf("a quick network is not a limit: %.0f", r)
	}
}

func TestVideoFrame(t *testing.T) {
	w, h, key, data, err := UnpackVideo(PackVideo(1920, 1080, true, []byte{1, 2, 3}))
	if err != nil || w != 1920 || h != 1080 || !key || !bytes.Equal(data, []byte{1, 2, 3}) {
		t.Fatalf("%d %d %v %v %v", w, h, key, data, err)
	}
	if _, _, _, _, err := UnpackVideo([]byte{0, 0, 1, 0, 1}); err == nil {
		t.Fatal("a frame without a picture")
	}
}

// A limit that was measured from a busy moment goes up again while the screen is quiet, or a still picture would stay as coarse as it made it.
func TestFlowRelaxesWhileNothingIsSent(t *testing.T) {
	var f Flow
	now := time.Unix(1000, 0)
	f.Ack(f.Sent(1000, now), now.Add(40*time.Millisecond))
	now = now.Add(time.Second)
	for i := 0; i < 8; i++ {
		s := f.Sent(50000, now)
		now = now.Add(540 * time.Millisecond)
		f.Ack(s, now)
	}
	limit := f.Rate()
	if limit <= 0 {
		t.Fatal("the busy moment set a limit")
	}
	f.Relax(now.Add(time.Second)) // not idle long enough
	if f.Rate() != limit {
		t.Fatal("a limit does not move right after the pictures")
	}
	later := now.Add(3 * time.Second)
	f.Relax(later)
	if f.Rate() <= limit {
		t.Fatalf("an idle line relaxes the limit: %.0f", f.Rate())
	}
	for i := 0; i < 80 && f.Rate() > 0; i++ {
		later = later.Add(600 * time.Millisecond)
		f.Relax(later)
	}
	if f.Rate() != 0 {
		t.Fatalf("after a long quiet the limit is gone: %.0f", f.Rate())
	}
	// a picture in flight is not idle
	g := Flow{net: 50000}
	g.Sent(1000, now)
	g.Relax(now.Add(time.Minute))
	if g.Rate() != 50000 {
		t.Fatal("a picture that waits for its confirmation is traffic")
	}
}
