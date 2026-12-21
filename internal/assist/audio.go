package assist

import (
	"encoding/binary"
	"errors"
	"math"
)

// The sound of the computer is carried as mono 16-bit samples at AudioRate, packed with IMA ADPCM (4 bits a sample: about 96 kbit/s), in
// blocks of AudioBlock samples (40 ms). Every block names the state of the coder, so a lost or skipped block does not spoil the next one
// and a silent stretch is simply not sent.
//
// The payload of TypeAudio is: codec (1 byte, AudioADPCM), channels (1 byte), the rate divided by 100 (u16 big endian), the predictor
// (int16 big endian), the step index (1 byte), a reserved byte, then the samples as nibbles, the low nibble first.
const (
	AudioADPCM   = 1
	AudioRate    = 24000
	AudioBlock   = 960
	audioHeader  = 8
	audioSilence = 6 // a block whose samples are all below this is not sent
)

var imaSteps = [89]int{7, 8, 9, 10, 11, 12, 13, 14, 16, 17, 19, 21, 23, 25, 28, 31, 34, 37, 41, 45, 50, 55, 60, 66, 73, 80, 88, 97, 107, 118,
	130, 143, 157, 173, 190, 209, 230, 253, 279, 307, 337, 371, 408, 449, 494, 544, 598, 658, 724, 796, 876, 963, 1060, 1166, 1282, 1411,
	1552, 1707, 1878, 2066, 2272, 2499, 2749, 3024, 3327, 3660, 4026, 4428, 4871, 5358, 5894, 6484, 7132, 7845, 8630, 9493, 10442, 11487,
	12635, 13899, 15289, 16818, 18500, 20350, 22385, 24623, 27086, 29794, 32767}

var imaIndex = [16]int{-1, -1, -1, -1, 2, 4, 6, 8, -1, -1, -1, -1, 2, 4, 6, 8}

func clamp16(v int) int {
	if v > 32767 {
		return 32767
	}
	if v < -32768 {
		return -32768
	}
	return v
}

// adpcmState is the state of the coder: the last sample and the step index.
type adpcmState struct{ pred, idx int }

func (s *adpcmState) encode(sample int16) byte {
	step := imaSteps[s.idx]
	diff := int(sample) - s.pred
	code := 0
	if diff < 0 {
		code, diff = 8, -diff
	}
	d := step >> 3
	if diff >= step {
		code |= 4
		diff -= step
		d += step
	}
	if diff >= step>>1 {
		code |= 2
		diff -= step >> 1
		d += step >> 1
	}
	if diff >= step>>2 {
		code |= 1
		d += step >> 2
	}
	s.apply(code, d)
	return byte(code)
}

func (s *adpcmState) apply(code, d int) {
	if code&8 != 0 {
		s.pred -= d
	} else {
		s.pred += d
	}
	s.pred = clamp16(s.pred)
	s.idx += imaIndex[code]
	if s.idx < 0 {
		s.idx = 0
	}
	if s.idx > 88 {
		s.idx = 88
	}
}

func (s *adpcmState) decode(code int) int16 {
	step := imaSteps[s.idx]
	d := step >> 3
	if code&4 != 0 {
		d += step
	}
	if code&2 != 0 {
		d += step >> 1
	}
	if code&1 != 0 {
		d += step >> 2
	}
	s.apply(code, d)
	return int16(s.pred) //nolint:gosec // clamped
}

// PackAudio makes the payload of a TypeAudio frame from samples (mono, AudioRate); st is the state of the coder and moves on.
func packAudio(st *adpcmState, samples []int16) []byte {
	out := make([]byte, audioHeader+(len(samples)+1)/2)
	out[0], out[1] = AudioADPCM, 1
	binary.BigEndian.PutUint16(out[2:], AudioRate/100)
	binary.BigEndian.PutUint16(out[4:], uint16(int16(st.pred))) //nolint:gosec // clamped
	out[6] = byte(st.idx)
	for i, v := range samples {
		c := st.encode(v)
		if i%2 == 0 {
			out[audioHeader+i/2] = c
		} else {
			out[audioHeader+i/2] |= c << 4
		}
	}
	return out
}

// ErrAudio is returned for a block that is not a sound block this version knows.
var ErrAudio = errors.New("assist: bad audio block")

// UnpackAudio decodes the payload of a TypeAudio frame: the samples and their rate. Channels other than one, other codecs and cut blocks
// are refused (a newer computer may send them: the viewer then plays nothing, it does not guess).
func UnpackAudio(b []byte) (samples []int16, rate int, err error) {
	if len(b) < audioHeader || b[0] != AudioADPCM || b[1] != 1 || b[6] > 88 {
		return nil, 0, ErrAudio
	}
	rate = int(binary.BigEndian.Uint16(b[2:])) * 100
	if rate < 8000 || rate > 96000 {
		return nil, 0, ErrAudio
	}
	st := adpcmState{pred: int(int16(binary.BigEndian.Uint16(b[4:]))), idx: int(b[6])} //nolint:gosec // the header is a signed 16-bit number
	n := (len(b) - audioHeader) * 2
	samples = make([]int16, n)
	for i := 0; i < n; i++ {
		c := b[audioHeader+i/2]
		if i%2 == 1 {
			c >>= 4
		}
		samples[i] = st.decode(int(c & 15))
	}
	return samples, rate, nil
}

// AudioEncoder turns what the sound card of the computer plays (interleaved samples of any rate and any number of channels, 16-bit or
// 32-bit float) into TypeAudio payloads: it mixes to mono, brings the rate to AudioRate by averaging, packs blocks and leaves silence out.
type AudioEncoder struct {
	inRate, inCh int
	float        bool
	step         float64 // input samples for one output sample
	pos, acc     float64 // the end of the last input sample taken into the output sample, and its sum
	filled       float64 // how much of the output sample is filled by now (in input samples)
	pend         []int16
	st           adpcmState
}

// NewAudioEncoder makes an encoder for the format the computer plays in.
func NewAudioEncoder(rate, channels int, float bool) *AudioEncoder {
	if rate <= 0 {
		rate = AudioRate
	}
	if channels <= 0 {
		channels = 2
	}
	return &AudioEncoder{inRate: rate, inCh: channels, float: float, step: float64(rate) / AudioRate}
}

// Write takes a piece of interleaved samples (little endian bytes) and returns the blocks that are complete.
func (e *AudioEncoder) Write(raw []byte) [][]byte {
	width := 2
	if e.float {
		width = 4
	}
	frame := width * e.inCh
	var out [][]byte
	for off := 0; off+frame <= len(raw); off += frame {
		sum := 0.0
		for c := 0; c < e.inCh; c++ {
			p := raw[off+c*width:]
			if e.float {
				sum += float64(math.Float32frombits(binary.LittleEndian.Uint32(p)))
			} else {
				sum += float64(int16(binary.LittleEndian.Uint16(p))) / 32768 //nolint:gosec // a signed sample
			}
		}
		e.acc += sum / float64(e.inCh)
		e.filled++
		if e.filled < e.step {
			continue
		}
		// an output sample is the mean of `step` input samples; the remainder of the fraction is carried by rounding the count
		v := e.acc / e.filled
		e.acc, e.filled = 0, e.filled-e.step
		if v > 1 {
			v = 1
		} else if v < -1 {
			v = -1
		}
		e.pend = append(e.pend, int16(v*32767))
		if len(e.pend) == AudioBlock {
			if blk := e.block(e.pend); blk != nil {
				out = append(out, blk)
			}
			e.pend = e.pend[:0]
		}
	}
	return out
}

// block packs a block, or returns nil for a silent one (and the coder starts from zero after it).
func (e *AudioEncoder) block(s []int16) []byte {
	loud := false
	for _, v := range s {
		if v > audioSilence || v < -audioSilence {
			loud = true
			break
		}
	}
	if !loud {
		e.st = adpcmState{}
		return nil
	}
	return packAudio(&e.st, s)
}
