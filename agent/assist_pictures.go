package agent

import (
	"bytes"
	"log/slog"
	"time"

	"github.com/bolgov0zero/linager/internal/assist"
	"github.com/bolgov0zero/linager/internal/vp9"
)

const (
	// vp9Refine is how many more frames of a still screen are encoded: at a constant bit rate each one sharpens the picture.
	vp9Refine = 8
	// vp9Free is the bit rate without a limit of the traffic (a local network), kbit/s.
	vp9Free = 16000
)

// assistPictures turns screen shots into the frames of the way that was chosen: the changed tiles as JPEG pictures, or a
// VP9 stream when the settings ask for it and this build has the encoder.
type assistPictures struct {
	log   *slog.Logger
	set   assist.Settings
	tiles *assist.Encoder
	net   float64 // what the network allows, bytes per second; zero: not a limit

	video  vp9.Encoder // nil until the first picture and after a change of the size
	w, h   int
	prev   []byte
	still  int
	key    bool
	last   time.Time
	broken bool // the video encoder failed: tiles from now on
}

func newAssistPictures(log *slog.Logger) *assistPictures {
	p := &assistPictures{log: log, tiles: assist.NewEncoder(assist.DefaultSettings())}
	p.set = p.tiles.Settings()
	return p
}

// vp9On says whether the pictures go as video now.
func (p *assistPictures) vp9On() bool {
	return p.set.Codec == assist.CodecVP9 && !p.broken && vp9.Available()
}

func (p *assistPictures) codec() string {
	if p.vp9On() {
		return assist.CodecVP9
	}
	return assist.CodecTiles
}

func (p *assistPictures) setSettings(s assist.Settings) {
	was := p.vp9On()
	p.set = s
	p.tiles.SetSettings(s)
	if p.vp9On() != was {
		p.reset()
	}
}

func (p *assistPictures) setNetRate(bytesPerSecond float64) {
	p.net = bytesPerSecond
	p.tiles.SetNetRate(bytesPerSecond)
}

func (p *assistPictures) interval() time.Duration { return p.tiles.Interval() }

// quality is the JPEG quality of the tiles; a video stream has none to show.
func (p *assistPictures) quality() int {
	if p.vp9On() {
		return 0
	}
	return p.tiles.Quality()
}

// reset makes the next picture a whole one (a new viewer, another size or monitor, another way).
func (p *assistPictures) reset() {
	p.tiles.Reset()
	p.close()
}

// wantKey: the viewer lost its place in the video stream.
func (p *assistPictures) wantKey() {
	p.key = true
	p.tiles.Reset()
}

func (p *assistPictures) close() {
	if p.video != nil {
		p.video.Close()
		p.video = nil
	}
	p.prev = p.prev[:0]
}

// bitrate is the bit rate of the video now, kbit/s.
func (p *assistPictures) bitrate() int {
	kbps := vp9Free
	if !p.set.NoLimit {
		kbps = int(p.set.Mbit * 1000)
	}
	if p.set.Auto && p.net > 0 {
		kbps = min(kbps, int(p.net*8/1000))
	}
	return max(kbps, 100)
}

// encode returns the frame to send, or nothing when the screen did not change.
func (p *assistPictures) encode(bgra []byte, w, h int, now time.Time) (byte, []byte, error) {
	if p.vp9On() {
		payload, err := p.encodeVideo(bgra, w, h, now)
		if err == nil {
			return assist.TypeVideo, payload, nil
		}
		if p.log != nil {
			p.log.Warn("assistant: the video encoder failed, tiles are sent", "err", err)
		}
		p.broken = true
		p.reset()
	}
	tiles, err := p.tiles.Encode(bgra, w, h, now)
	if err != nil || len(tiles) == 0 {
		return 0, nil, err
	}
	return assist.TypeTiles, assist.PackTiles(tiles), nil
}

func (p *assistPictures) encodeVideo(bgra []byte, w, h int, now time.Time) ([]byte, error) {
	n := w * h * 4
	if w <= 0 || h <= 0 || len(bgra) < n {
		return nil, assist.ErrFrameTooBig
	}
	if p.video != nil && (w != p.w || h != p.h) {
		p.close()
	}
	key := p.key
	if p.video == nil {
		enc, err := vp9.New(w, h, p.bitrate())
		if err != nil {
			return nil, err
		}
		p.video, p.w, p.h, key = enc, w, h, true
	}
	if !key && bytes.Equal(p.prev, bgra[:n]) {
		if p.still >= vp9Refine {
			return nil, nil
		}
		p.still++
	} else {
		p.still = 0
	}
	took := p.interval()
	if !p.last.IsZero() {
		took = min(max(now.Sub(p.last), 10*time.Millisecond), 200*time.Millisecond)
	}
	p.last = now
	data, isKey, err := p.video.Encode(bgra[:n], key, p.bitrate(), took)
	if err != nil || len(data) == 0 {
		return nil, err
	}
	p.key = false
	p.prev = append(p.prev[:0], bgra[:n]...)
	return assist.PackVideo(w, h, isKey, data), nil
}
