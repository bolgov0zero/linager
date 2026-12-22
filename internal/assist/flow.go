package assist

import (
	"math"
	"time"
)

// Flow keeps the helper from sending pictures faster than the viewer takes them. Every picture is numbered (Mark) and the
// viewer confirms what it has shown (Ack). While the oldest unconfirmed picture is older than a round trip plus a little
// queue, no new one is made; so a slow network delays the picture by a fraction of a second and no more. From the same
// confirmations it learns how fast the network is and lowers the traffic budget to it. It is used by one goroutine.
type Flow struct {
	seq     uint32
	pending []flowSent

	rtt, rttNext time.Duration // the smallest round trip of this window and of the next one
	rttSince     time.Time

	delivered int // bytes confirmed so far
	lastSent  time.Time
	samples   []flowSample

	net      float64 // the budget the network allows, bytes per second; zero: the network has not been the limit
	adjusted time.Time
}

type flowSent struct {
	seq       uint32
	bytes     int
	at        time.Time
	delivered int // what had been confirmed when it was sent
}

type flowSample struct {
	at   time.Time
	rate float64
}

const (
	// flowQueue is how long a picture may wait in the queues of the path, beyond the round trip, before no more are made.
	flowQueue = 250 * time.Millisecond
	// flowMax is the most pictures in flight, whatever the round trip is.
	flowMax = 32
	// flowLost: a picture that old will not be confirmed any more.
	flowLost = 10 * time.Second

	flowSlow      = 200 * time.Millisecond // waiting in queues above this means the network is the limit
	flowQuick     = 60 * time.Millisecond  // and below this there is room for more
	flowEvery     = 500 * time.Millisecond // how often the budget moves
	flowWindow    = 2 * time.Second        // the delivery rate is the best of this long
	flowRTTWindow = 30 * time.Second

	// FlowMinRate is the lowest budget the network is taken to have: 0.2 Mbit/s.
	FlowMinRate = 25000.0
	// flowFree: a budget that has grown this far is not a limit any more.
	flowFree = 100 * 125000.0
)

// Ready says whether another picture may be made now.
func (f *Flow) Ready(now time.Time) bool {
	if len(f.pending) == 0 {
		return true
	}
	age := now.Sub(f.pending[0].at)
	if age > flowLost {
		f.pending = f.pending[:0]
		return true
	}
	return len(f.pending) < flowMax && age < f.rtt+flowQueue
}

// Sent numbers a picture of the given size that was just sent.
func (f *Flow) Sent(bytes int, now time.Time) uint32 {
	f.seq++
	f.lastSent = now
	f.pending = append(f.pending, flowSent{seq: f.seq, bytes: bytes, at: now, delivered: f.delivered})
	return f.seq
}

// Ack takes the confirmation of every picture up to seq.
func (f *Flow) Ack(seq uint32, now time.Time) {
	n := 0
	var last flowSent
	for n < len(f.pending) && int32(f.pending[n].seq-seq) <= 0 { //nolint:gosec // the distance of two numbers that wrap
		last = f.pending[n]
		f.delivered += last.bytes
		n++
	}
	if n == 0 {
		return
	}
	f.pending = append(f.pending[:0], f.pending[n:]...)
	took := max(now.Sub(last.at), time.Millisecond)

	if f.rttSince.IsZero() || now.Sub(f.rttSince) > flowRTTWindow {
		if f.rttNext > 0 {
			f.rtt = f.rttNext
		}
		f.rttNext, f.rttSince = 0, now
	}
	if f.rtt == 0 || took < f.rtt {
		f.rtt = took
	}
	if f.rttNext == 0 || took < f.rttNext {
		f.rttNext = took
	}

	f.samples = append(f.samples, flowSample{at: now, rate: float64(f.delivered-last.delivered) / took.Seconds()})
	old := 0
	for old < len(f.samples)-1 && now.Sub(f.samples[old].at) > flowWindow {
		old++
	}
	f.samples = append(f.samples[:0], f.samples[old:]...)

	if !f.adjusted.IsZero() && now.Sub(f.adjusted) < flowEvery {
		return
	}
	switch queued := took - f.rtt; {
	case queued > flowSlow:
		best := 0.0
		for _, s := range f.samples {
			best = max(best, s.rate)
		}
		next := best * 0.9
		if f.net > 0 {
			next = min(next, f.net*0.85)
		}
		f.net = math.Max(next, FlowMinRate)
		f.adjusted = now
	case queued < flowQuick && f.net > 0:
		f.net *= 1.15
		if f.net >= flowFree {
			f.net = 0
		}
		f.adjusted = now
	}
}

// flowIdle is how long nothing has to be sent before a limit that was measured is taken for stale.
const flowIdle = 2 * time.Second

// Relax lets the limit go up while nothing is sent. A limit is measured from the pictures that were in flight; a screen that has gone quiet
// sends none, so nothing would ever show that the network is free again, and the picture would stay as coarse as the limit made it.
func (f *Flow) Relax(now time.Time) {
	if f.net == 0 || len(f.pending) > 0 || now.Sub(f.lastSent) < flowIdle {
		return
	}
	if !f.adjusted.IsZero() && now.Sub(f.adjusted) < flowEvery {
		return
	}
	f.net *= 1.15
	if f.net >= flowFree {
		f.net = 0
	}
	f.adjusted = now
}

// Rate is the budget the network allows now, in bytes per second; zero when the network has not been the limit.
func (f *Flow) Rate() float64 { return f.net }

// Reset forgets the pictures in flight (the viewer will not confirm them: it was paused or the numbering starts again).
func (f *Flow) Reset() { f.pending = f.pending[:0] }
