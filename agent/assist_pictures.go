package agent

import (
	"log/slog"
	"time"

	"github.com/bolgov0zero/linager/internal/assist"
	"github.com/bolgov0zero/linager/internal/vp9"
)

const (
	// vp9Free is the bit rate without a limit of the traffic (a local network), kbit/s.
	vp9Free = 16000
	// A part of the screen that changed is sharpened by encoding it again and again while the screen is quiet ("top-off"): at a constant
	// bit rate each frame the encoder gets for nothing new is spent on making the blocks it is given sharper. It goes on while the
	// quantizer falls and ends when it reaches the floor, when it has not fallen for vp9Stall frames, or after vp9RefineMax frames.
	vp9Stall     = 15
	vp9RefineMax = 90
	// A change of more than 1/vp9Busy of the screen (a video, a scroll) is not sharpened meanwhile: it is encoded as it comes.
	vp9Busy = 20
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
	key    bool
	last   time.Time
	broken bool // the video encoder failed: tiles from now on

	// what the encoder is told about the picture: which blocks changed now (chg), which it is given (act), which changed since the last
	// time the picture was sharp (top), and how the sharpening goes
	chg, act, top []byte
	topN          int
	rows          []bool // the rows that differ from the last picture
	bestQ, stall  int
	refined       int

	newVideo func(w, h, kbps int) (vp9.Encoder, error) // vp9.New; a test gives its own
}

func newAssistPictures(log *slog.Logger) *assistPictures {
	p := &assistPictures{log: log, tiles: assist.NewEncoder(assist.DefaultSettings()), newVideo: vp9.New}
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

// configured is the bit rate the settings give, kbit/s.
func (p *assistPictures) configured() int {
	if p.set.NoLimit {
		return vp9Free
	}
	return int(p.set.Mbit * 1000)
}

// bitrate is the bit rate of the video now, kbit/s: the one of the settings, and no more than the network takes when the quality lowers itself.
func (p *assistPictures) bitrate() int {
	kbps := p.configured()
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
	cols, rows := vp9.Blocks(w, h)
	if p.video == nil {
		enc, err := p.newVideo(w, h, p.bitrate())
		if err != nil {
			return nil, err
		}
		p.video, p.w, p.h, key = enc, w, h, true
		p.chg, p.act, p.top = make([]byte, cols*rows), make([]byte, cols*rows), make([]byte, cols*rows)
		p.rows = make([]bool, h)
	}

	// what to encode: the whole picture for a key frame; else the blocks that changed (with a margin), and, when the screen is quiet, the
	// blocks that are still to be sharpened too
	var active []byte
	changed, busy, refining := 0, false, false
	if key {
		p.endRefine()
	} else {
		changed = diffBlocks(p.prev, bgra[:n], w, h, vp9.Block, p.chg, p.rows)
		if changed == 0 && p.topN == 0 {
			return nil, nil // nothing changed and nothing is left to sharpen
		}
		busy = changed*vp9Busy > cols*rows
		copy(p.act, p.chg)
		if !busy && p.topN > 0 {
			refining = true
			for i, v := range p.top {
				if v != 0 {
					p.act[i] = 1
				}
			}
		}
		for i, v := range p.chg {
			if v != 0 && p.top[i] == 0 {
				p.top[i] = 1
				p.topN++
			}
		}
		active = p.act
	}

	took := p.interval()
	if !p.last.IsZero() {
		took = min(max(now.Sub(p.last), 10*time.Millisecond), 200*time.Millisecond)
	}
	p.last = now
	kbps := p.bitrate()
	if refining {
		// A quiet screen costs little: the few frames that sharpen it get the whole budget of the settings, not the lower one that a busy moment
		// measured (else the picture stays as coarse as that moment made it, and nothing is sent to better it).
		kbps = max(kbps, p.configured())
	}
	data, isKey, err := p.video.Encode(bgra[:n], key, kbps, took, active)
	if err != nil || len(data) == 0 {
		return nil, err
	}
	p.key = false
	if key || len(p.prev) != n {
		p.prev = append(p.prev[:0], bgra[:n]...)
	} else {
		stride := w * 4
		for y, c := range p.rows { // only the rows that differ are copied
			if c {
				copy(p.prev[y*stride:(y+1)*stride], bgra[y*stride:(y+1)*stride])
			}
		}
	}
	if refining {
		p.refineStep()
	}
	return assist.PackVideo(w, h, isKey, data), nil
}

// endRefine says that the picture is sharp: nothing is left to sharpen.
func (p *assistPictures) endRefine() {
	clear(p.top)
	p.topN, p.stall, p.refined, p.bestQ = 0, 0, 0, 63
}

// refineStep is called after a frame that carried blocks to sharpen: it decides whether the sharpening is over.
func (p *assistPictures) refineStep() {
	last, floor := p.video.Quantizer()
	p.refined++
	if last < p.bestQ {
		p.bestQ, p.stall = last, 0
	} else {
		p.stall++
	}
	if last <= floor || p.stall >= vp9Stall || p.refined >= vp9RefineMax {
		p.endRefine()
	}
}
