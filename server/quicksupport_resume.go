package server

import (
	"context"
	"regexp"
	"sync/atomic"
	"time"

	"github.com/coder/websocket"
)

// What becomes of the Assistant of a Quick Support computer when the operator's side of it ends. Closed by the operator: the
// person's yes ends at once. Lost (the network, the application) or moved to another window: it stays for a few seconds, and
// only the window that was lost comes back without a new question.

const (
	// assistMovedCode is the close code the application sends when the Assistant goes to another window.
	assistMovedCode websocket.StatusCode = 4032
	// the operator's side is asked whether it is there, so that a network that went without a word is noticed
	qsPingEvery = 4 * time.Second
	qsPingWait  = 6 * time.Second
	// qsBeatEvery is how often the application is told that the server is there, for the same reason
	qsBeatEvery = 3 * time.Second
)

// qsDropWindow is how long a lost or moved Assistant has to come back.
var qsDropWindow = 10 * time.Second

// SetQuickSupportDropWindow shortens it for tests; call it before the server starts. Zero puts the default back.
func SetQuickSupportDropWindow(d time.Duration) {
	if d == 0 {
		d = 10 * time.Second
	}
	qsDropWindow = d
}

// the mark a window of the application gives itself
var qsResumeRe = regexp.MustCompile(`^[A-Za-z0-9-]{8,64}$`)

// how the operator's side ended
const (
	qsPeerClosed  = iota // closed by the operator, or cut by the server (a right taken away): at once
	qsPeerDropped        // lost
	qsPeerMoved          // gone to another window
)

// qsPeerEnd says how the operator's side ended from the error of its socket.
func qsPeerEnd(err error) int32 {
	switch websocket.CloseStatus(err) {
	case websocket.StatusNormalClosure, websocket.StatusGoingAway:
		return qsPeerClosed
	case assistMovedCode:
		return qsPeerMoved
	}
	return qsPeerDropped
}

// qsPing cancels the connection of an operator that stops answering.
func qsPing(ctx context.Context, ws *websocket.Conn, peer *atomic.Int32, cancel context.CancelFunc) {
	t := time.NewTicker(qsPingEvery)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			pctx, done := context.WithTimeout(ctx, qsPingWait)
			err := ws.Ping(pctx)
			done()
			if err != nil && ctx.Err() == nil {
				peer.CompareAndSwap(qsPeerClosed, qsPeerDropped)
				cancel()
				return
			}
		}
	}
}

// qsAssistant is the Assistant that is open on a computer now.
type qsAssistant struct {
	user     int64
	resume   string
	cancel   context.CancelFunc
	done     chan struct{} // closed when it has left its place
	replaced atomic.Bool
}

// qsReplace ends the Assistant of the same window that has not been noticed as lost yet, so that the window that came back
// takes its place. False: the place is somebody else's.
func (a *Admin) qsReplace(id string, userID int64, resume string) bool {
	a.Hub.mu.RLock()
	var old *qsAssistant
	if c := a.Hub.qs[id]; c != nil {
		old = c.asst
	}
	a.Hub.mu.RUnlock()
	if old == nil || old.user != userID || old.resume != resume {
		return false
	}
	old.replaced.Store(true)
	old.cancel()
	select {
	case <-old.done:
		return true
	case <-time.After(8 * time.Second):
		return false
	}
}

// qsOpened notes the Assistant that took the place; the returned function forgets it.
func (a *Admin) qsOpened(id string, s *qsAssistant) func() {
	a.Hub.mu.Lock()
	if c := a.Hub.qs[id]; c != nil {
		c.asst = s
	}
	a.Hub.mu.Unlock()
	return func() {
		a.Hub.mu.Lock()
		if c := a.Hub.qs[id]; c != nil && c.asst == s {
			c.asst = nil
		}
		a.Hub.mu.Unlock()
		close(s.done)
	}
}
