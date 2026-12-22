package agent

import (
	"testing"
	"time"

	"github.com/bolgov0zero/linager/internal/assist"
	"github.com/bolgov0zero/linager/internal/vp9"
)

// fakeVideo is an encoder that tells what it was asked for.
type fakeVideo struct {
	frames int
	keys   int
	kbps   int    // the bit rate of the last frame
	active []byte // a copy of the last map; nil: the whole picture
	q      func(n int) int
	floor  int
	closed bool
}

func (f *fakeVideo) Encode(_ []byte, key bool, kbps int, _ time.Duration, active []byte) ([]byte, bool, error) {
	f.frames++
	f.kbps = kbps
	if key {
		f.keys++
	}
	f.active = nil
	if active != nil {
		f.active = append([]byte(nil), active...)
	}
	return []byte{0x82, 0x49, 0x83, 0x42}, key, nil
}
func (f *fakeVideo) Quantizer() (int, int) { return f.q(f.frames), f.floor }
func (f *fakeVideo) Close()                { f.closed = true }

func newVideoPictures(f *fakeVideo) *assistPictures {
	p := newAssistPictures(nil)
	p.newVideo = func(int, int, int) (vp9.Encoder, error) { return f, nil }
	return p
}

const tw, th = 160, 96 // 10 by 6 blocks

func flat() []byte { return make([]byte, tw*th*4) }

func draw(pix []byte, x, y, w, h int, v byte) []byte {
	out := append([]byte(nil), pix...)
	for yy := y; yy < y+h; yy++ {
		for xx := x; xx < x+w; xx++ {
			out[(yy*tw+xx)*4+1] = v
		}
	}
	return out
}

func countActive(a []byte) int {
	n := 0
	for _, v := range a {
		n += int(v)
	}
	return n
}

func (p *assistPictures) frame(t *testing.T, pix []byte) bool {
	t.Helper()
	data, err := p.encodeVideo(pix, tw, th, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	return data != nil
}

func TestVideoSendsOnlyWhatChangedAndSharpensItWhileQuiet(t *testing.T) {
	f := &fakeVideo{floor: 10, q: func(n int) int { return max(10, 40-4*n) }}
	p := newVideoPictures(f)
	pix := flat()
	if !p.frame(t, pix) || f.keys != 1 || f.active != nil {
		t.Fatalf("the first picture is a whole key frame: keys %d, map %v", f.keys, f.active != nil)
	}
	if p.frame(t, pix) || f.frames != 1 {
		t.Fatal("a picture that did not change sends nothing")
	}

	// one block changes: only it (and its margin) is looked at
	pix = draw(pix, 40, 40, 4, 4, 200)
	if !p.frame(t, pix) {
		t.Fatal("the change is sent")
	}
	if f.active == nil || countActive(f.active) == 0 || countActive(f.active) > 4 {
		t.Fatalf("a small change marks a few blocks: %d", countActive(f.active))
	}
	changedBlocks := countActive(f.active)

	// the screen is quiet: the same blocks are encoded again until the quantizer reaches the floor, then nothing is sent
	sharpening := 0
	for i := 0; i < 50; i++ {
		if !p.frame(t, pix) {
			break
		}
		sharpening++
		if countActive(f.active) != changedBlocks {
			t.Fatalf("sharpening encodes the blocks that changed (%d), not %d", changedBlocks, countActive(f.active))
		}
	}
	if sharpening == 0 || sharpening >= 49 {
		t.Fatalf("the sharpening goes on while the quantizer falls and then stops: %d frames", sharpening)
	}
	if p.topN != 0 {
		t.Fatal("what was sharpened is not sharpened again")
	}
	if p.frame(t, pix) {
		t.Fatal("a sharp quiet screen sends nothing")
	}
}

func TestVideoSharpeningEndsWhenTheQuantizerStopsFalling(t *testing.T) {
	f := &fakeVideo{floor: 8, q: func(int) int { return 30 }} // the encoder cannot do better
	p := newVideoPictures(f)
	pix := flat()
	p.frame(t, pix)
	pix = draw(pix, 0, 0, 20, 20, 90)
	p.frame(t, pix)
	n := 0
	for p.frame(t, pix) {
		n++
		if n > vp9RefineMax+5 {
			t.Fatal("the sharpening never ends")
		}
	}
	if n < vp9Stall-1 || n > vp9Stall+1 {
		t.Fatalf("it ends after %d frames of no progress, not %d", vp9Stall, n)
	}
}

func TestVideoABusyChangeIsEncodedAsItComes(t *testing.T) {
	f := &fakeVideo{floor: 10, q: func(int) int { return 50 }}
	p := newVideoPictures(f)
	pix := flat()
	p.frame(t, pix)
	pix = draw(pix, 100, 60, 4, 4, 50) // a little change, to be sharpened
	p.frame(t, pix)
	small := countActive(f.active)
	// now the whole screen changes: the blocks waiting to be sharpened are not added to the frame, but they are not forgotten
	big := draw(pix, 0, 0, tw, th, 77)
	p.frame(t, big)
	if countActive(f.active) != 10*6 {
		t.Fatalf("a full change marks every block: %d", countActive(f.active))
	}
	if p.topN < small {
		t.Fatal("what changed is waiting to be sharpened")
	}
	// the change that follows is small again: the waiting blocks come with it
	next := draw(big, 0, 0, 4, 4, 5)
	p.frame(t, next)
	if countActive(f.active) <= countActive(p.chg) {
		t.Fatalf("a quiet frame takes the waiting blocks too: %d of %d", countActive(f.active), p.topN)
	}
}

func TestVideoKeyFrameIsWholeAndStartsOver(t *testing.T) {
	f := &fakeVideo{floor: 10, q: func(int) int { return 50 }}
	p := newVideoPictures(f)
	pix := flat()
	p.frame(t, pix)
	pix = draw(pix, 0, 0, 8, 8, 9)
	p.frame(t, pix)
	if p.topN == 0 {
		t.Fatal("something waits to be sharpened")
	}
	p.wantKey() // the viewer lost its place
	if !p.frame(t, pix) || f.keys != 2 || f.active != nil {
		t.Fatalf("a requested key frame is whole: keys %d", f.keys)
	}
	if p.topN != 0 {
		t.Fatal("a key frame carries everything: nothing is left to sharpen")
	}
}

func TestVideoAnotherSizeStartsANewStream(t *testing.T) {
	first := &fakeVideo{floor: 10, q: func(int) int { return 50 }}
	second := &fakeVideo{floor: 10, q: func(int) int { return 50 }}
	p := newAssistPictures(nil)
	made := 0
	p.newVideo = func(int, int, int) (vp9.Encoder, error) {
		made++
		if made == 1 {
			return first, nil
		}
		return second, nil
	}
	p.frame(t, flat())
	if _, err := p.encodeVideo(make([]byte, 96*64*4), 96, 64, time.Now()); err != nil {
		t.Fatal(err)
	}
	if made != 2 || !first.closed || second.keys != 1 || second.active != nil {
		t.Fatalf("a new size is a new encoder and a key frame: made %d, closed %v", made, first.closed)
	}
}

func TestVideoWithoutTheEncoderSendsTiles(t *testing.T) {
	p := newAssistPictures(nil)
	s := p.set
	s.Codec = assist.CodecVP9
	p.setSettings(s)
	typ, _, err := p.encode(flat(), tw, th, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if vp9.Available() {
		if typ != assist.TypeVideo {
			t.Fatalf("with the encoder the frame is video, got %d", typ)
		}
		return
	}
	if typ != assist.TypeTiles {
		t.Fatalf("a build without the encoder sends tiles, got %d", typ)
	}
}

// The network limit that a busy moment measured must not keep a quiet screen coarse: the frames that sharpen it get the whole budget.
func TestVideoSharpeningIgnoresTheNetworkLimit(t *testing.T) {
	f := &fakeVideo{floor: 10, q: func(n int) int { return max(10, 40-4*n) }}
	p := newVideoPictures(f)
	s := p.set
	s.Mbit, s.Auto, s.NoLimit = 12, true, false
	p.setSettings(s)
	p.setNetRate(60_000) // 480 kbit/s, measured while something big was on the screen
	pix := flat()
	p.frame(t, pix)
	pix = draw(pix, 40, 40, 4, 4, 200)
	p.frame(t, pix)
	if f.kbps != 480 {
		t.Fatalf("a frame with a change keeps to the network: %d kbit/s", f.kbps)
	}
	if !p.frame(t, pix) || f.kbps != 12000 {
		t.Fatalf("a frame that sharpens a quiet screen gets the budget of the settings: %d kbit/s", f.kbps)
	}
}
