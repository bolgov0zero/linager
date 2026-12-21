package assist

import (
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"math"
	"os"
	"slices"
	"testing"
)

func pcm16(n, rate, ch int, hz, amp float64) []byte {
	b := make([]byte, 0, n*ch*2)
	for i := 0; i < n; i++ {
		v := int16(amp * math.Sin(2*math.Pi*hz*float64(i)/float64(rate))) //nolint:gosec // test
		for c := 0; c < ch; c++ {
			b = binary.LittleEndian.AppendUint16(b, uint16(v)) //nolint:gosec // test
		}
	}
	return b
}

func snr(ref, got []int16) float64 {
	var sig, noise float64
	for i := range ref {
		d := float64(ref[i]) - float64(got[i])
		sig += float64(ref[i]) * float64(ref[i])
		noise += d * d
	}
	return 10 * math.Log10(sig/(noise+1e-9))
}

func TestAudioRoundTrip(t *testing.T) {
	// a 440 Hz tone at the native rate: what comes out is what went in, within the error of 4-bit coding
	e := NewAudioEncoder(AudioRate, 1, false)
	blocks := e.Write(pcm16(AudioBlock*4, AudioRate, 1, 440, 12000))
	if len(blocks) != 4 {
		t.Fatalf("got %d blocks, want 4", len(blocks))
	}
	var got []int16
	for _, b := range blocks {
		s, rate, err := UnpackAudio(b)
		if err != nil || rate != AudioRate || len(s) != AudioBlock {
			t.Fatalf("unpack: %v rate %d n %d", err, rate, len(s))
		}
		got = append(got, s...)
	}
	ref := make([]int16, len(got))
	for i := range ref {
		ref[i] = int16(12000 * math.Sin(2*math.Pi*440*float64(i)/AudioRate)) //nolint:gosec // test
	}
	if s := snr(ref[100:], got[100:]); s < 20 {
		t.Fatalf("SNR %.1f dB, want at least 20", s)
	}
	if len(blocks[0]) != audioHeader+AudioBlock/2 {
		t.Fatalf("block size %d", len(blocks[0]))
	}
}

func TestAudioResamplesAndMixes(t *testing.T) {
	// 48 kHz stereo is mixed to mono and halved in rate: 4 blocks of 24 kHz need 8 blocks worth of 48 kHz input
	e := NewAudioEncoder(48000, 2, false)
	blocks := e.Write(pcm16(AudioBlock*2*4, 48000, 2, 1000, 10000))
	if len(blocks) != 4 {
		t.Fatalf("got %d blocks, want 4", len(blocks))
	}
	s, rate, err := UnpackAudio(blocks[2])
	if err != nil || rate != AudioRate {
		t.Fatal(err, rate)
	}
	var peak int16
	for _, v := range s {
		if v > peak {
			peak = v
		}
	}
	if peak < 8000 || peak > 11000 {
		t.Fatalf("peak %d: the level changed", peak)
	}
}

func TestAudioFloatAnd44100(t *testing.T) {
	e := NewAudioEncoder(44100, 2, true)
	var raw []byte
	for i := 0; i < 44100/2; i++ { // half a second
		v := float32(0.4 * math.Sin(2*math.Pi*500*float64(i)/44100))
		raw = binary.LittleEndian.AppendUint32(raw, math.Float32bits(v))
		raw = binary.LittleEndian.AppendUint32(raw, math.Float32bits(v))
	}
	blocks := e.Write(raw)
	if want := 12000 / AudioBlock; len(blocks) != want { // 0.5 s at 24 kHz is 12000 samples
		t.Fatalf("got %d blocks, want %d", len(blocks), want)
	}
}

func TestAudioSilenceIsNotSent(t *testing.T) {
	e := NewAudioEncoder(AudioRate, 1, false)
	if b := e.Write(make([]byte, AudioBlock*2*3)); len(b) != 0 {
		t.Fatalf("silence gave %d blocks", len(b))
	}
	if b := e.Write(pcm16(AudioBlock, AudioRate, 1, 300, 9000)); len(b) != 1 {
		t.Fatal("a tone after silence was lost")
	}
}

func TestUnpackAudioRefusesBadBlocks(t *testing.T) {
	good := packAudio(&adpcmState{}, make([]int16, 8))
	for name, b := range map[string][]byte{
		"short":    good[:4],
		"codec":    append([]byte{9}, good[1:]...),
		"channels": append([]byte{1, 2}, good[2:]...),
		"index":    append(append(append([]byte{}, good[:6]...), 200), good[7:]...),
	} {
		if _, _, err := UnpackAudio(b); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}

func TestParseLockAndAudioCtl(t *testing.T) {
	if l, err := ParseLock([]byte(`{"on":true}`)); err != nil || !l.On {
		t.Fatal(l, err)
	}
	if _, err := ParseLock([]byte(`{"on":`)); err == nil {
		t.Fatal("bad JSON accepted")
	}
	if a, err := ParseAudioCtl([]byte(`{"on":true}`)); err != nil || !a.On {
		t.Fatal(a, err)
	}
}

// testdata/audio.json is the check of the decoders of the viewers (the application, the iPhone, Android): one block that the encoder made
// and the samples it decodes to. Every viewer has a test that reads the same file; UPDATE_FIXTURE=1 writes it again.
func TestAudioFixtureForTheViewers(t *testing.T) {
	e := NewAudioEncoder(AudioRate, 1, false)
	blocks := e.Write(pcm16(AudioBlock*2, AudioRate, 1, 523, 14000))
	if len(blocks) != 2 {
		t.Fatalf("blocks %d", len(blocks))
	}
	samples, rate, err := UnpackAudio(blocks[1])
	if err != nil {
		t.Fatal(err)
	}
	type fixture struct {
		Block   string  `json:"block"` // base64 of the payload of a TypeAudio frame
		Rate    int     `json:"rate"`
		Samples []int16 `json:"samples"`
	}
	want := fixture{Block: base64.StdEncoding.EncodeToString(blocks[1]), Rate: rate, Samples: samples}
	const path = "testdata/audio.json"
	if os.Getenv("UPDATE_FIXTURE") == "1" {
		b, _ := json.Marshal(want)
		if err := os.WriteFile(path, append(b, '\n'), 0o644); err != nil { //nolint:gosec // a test file
			t.Fatal(err)
		}
	}
	b, err := os.ReadFile(path) //nolint:gosec // a test file
	if err != nil {
		t.Fatal(err)
	}
	var got fixture
	if err := json.Unmarshal(b, &got); err != nil {
		t.Fatal(err)
	}
	if got.Block != want.Block || got.Rate != want.Rate || !slices.Equal(got.Samples, want.Samples) {
		t.Fatal("the fixture of the viewers is out of date: UPDATE_FIXTURE=1 go test ./internal/assist -run Fixture")
	}
}
