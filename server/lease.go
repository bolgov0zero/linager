package server

import (
	"context"
	"errors"
	"net/http"
	"sync"
	"time"

	"github.com/bolgov0zero/linager/server/store"
)

// A lease ties a connection that stays open (a terminal, the remote desktop, the Assistant, a tunnel of a web resource, the stream of
// events) to the sign-in it was opened by. The sign-in is checked when the connection is opened, and a connection may last for hours, so
// without a lease an administrator who signs a person out, refuses their device, removes them or takes a module away would still see
// that person at work in a terminal.
//
// Two things end a connection whose sign-in is gone: the places that revoke (sign-out, a removed or refused device, a removed user, a
// new password) call kickSession, kickDevice and kickUser, which close it at once; and every leaseEvery the connection asks the database
// whether the session still stands and whether the user may still do what the connection does, which also covers what no call
// announced (a role or a grant that was changed, a session that ran out, a command line of the server in another process).

// leaseEvery is how often an open connection checks its sign-in.
const leaseEvery = 5 * time.Second

type lease struct {
	// events marks the stream of events: when a device is refused or removed it ends by its own last message ("signedout", which tells the
	// application to go to the sign-in screen), so kickDevice leaves it to say it; every other revocation closes it like the rest.
	events bool
	// qs marks a connection to a Quick Support computer: a change of the files or of the rights checks it at once.
	qs     bool
	still  func(context.Context) bool
	user   int64
	sess   []byte // the session the connection was opened by
	device int64  // its device (0: none)
	cancel context.CancelFunc
}

type leaseSet struct {
	mu sync.Mutex
	m  map[*lease]struct{}
}

func (s *leaseSet) add(l *lease) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.m == nil {
		s.m = map[*lease]struct{}{}
	}
	s.m[l] = struct{}{}
}

func (s *leaseSet) remove(l *lease) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.m, l)
}

// kick closes the connections that match.
func (s *leaseSet) kick(match func(*lease) bool) {
	s.mu.Lock()
	var hit []*lease
	for l := range s.m {
		if match(l) {
			hit = append(hit, l)
		}
	}
	s.mu.Unlock()
	for _, l := range hit {
		l.cancel()
	}
}

// kickSession closes the connections of one session.
func (a *Admin) kickSession(sess []byte) {
	a.leases.kick(func(l *lease) bool { return string(l.sess) == string(sess) })
}

// kickUser closes the connections of a user; keep is the session that stays (nil: none).
func (a *Admin) kickUser(userID int64, keep []byte) {
	a.leases.kick(func(l *lease) bool { return l.user == userID && (keep == nil || string(l.sess) != string(keep)) })
}

// kickDevice closes the connections of a device, except its stream of events, which ends by its own message (see lease.events).
func (a *Admin) kickDevice(deviceID int64) {
	a.leases.kick(func(l *lease) bool { return l.device == deviceID && !l.events })
}

// kickAllBut closes every connection except the ones of one session (nil: every one).
func (a *Admin) kickAllBut(keep []byte) {
	a.leases.kick(func(l *lease) bool { return keep == nil || string(l.sess) != string(keep) })
}

// hold registers an open connection. cancel ends it; still (may be nil) tells whether the user may still do what the connection does.
// The returned function releases the lease when the connection is over.
func (a *Admin) hold(r *http.Request, u *store.User, cancel context.CancelFunc, still func(context.Context) bool) func() {
	return a.holdAs(r, u, cancel, still, false)
}

// holdEvents is hold for the stream of events (see lease.events).
func (a *Admin) holdEvents(r *http.Request, u *store.User, cancel context.CancelFunc, still func(context.Context) bool) func() {
	return a.holdAs(r, u, cancel, still, true)
}

func (a *Admin) holdAs(r *http.Request, u *store.User, cancel context.CancelFunc, still func(context.Context) bool, events bool) func() {
	l := &lease{user: u.ID, cancel: cancel, events: events, qs: qsOf(r) != nil, still: still}
	if se, ok := r.Context().Value(keySession).(*store.Session); ok {
		l.sess = se.ID
	}
	if d := deviceOfRequest(r); d != nil {
		l.device = d.ID
	}
	a.leases.add(l)
	every := a.leaseEvery
	if every <= 0 {
		every = leaseEvery
	}
	done := make(chan struct{})
	go func() {
		t := time.NewTicker(every)
		defer t.Stop()
		for {
			select {
			case <-done:
				return
			case <-t.C:
				if !a.leaseHolds(l, still) {
					cancel()
					return
				}
			}
		}
	}()
	return func() {
		close(done)
		a.leases.remove(l)
	}
}

// leaseHolds asks the database. An error of the database is not a reason to close a connection: only a definite no is.
func (a *Admin) leaseHolds(l *lease, still func(context.Context) bool) bool {
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	if l.sess != nil {
		if alive, err := a.DB.SessionAlive(ctx, l.sess); err == nil && !alive {
			return false
		}
	}
	return still == nil || still(ctx)
}

// mayStream is the check of a connection to a server: the role, the grant of the server and, when the connection needs one, the grant of
// the module are read again, so a change of the rights reaches a connection that is already open.
func (a *Admin) mayStream(userID int64, serverID, module string) func(context.Context) bool {
	return func(ctx context.Context) bool {
		role, err := a.DB.RoleOf(ctx, userID)
		if err != nil {
			return true
		}
		switch role {
		case store.RoleAdmin:
			return true
		case "":
			return false
		}
		if ok, err := a.DB.ServerAllowed(ctx, userID, serverID); err == nil && !ok {
			return false
		}
		if module != "" {
			if role != store.RoleOperator {
				return false
			}
			if ok, err := a.DB.ModuleAllowed(ctx, userID, module); err == nil && !ok {
				return false
			}
		}
		return true
	}
}

// mayWeb is the check of a tunnel of a web resource: the resource must still be given to the user and the intermediary still on.
func (a *Admin) mayWeb(userID, resID int64) func(context.Context) bool {
	return func(ctx context.Context) bool {
		role, err := a.DB.RoleOf(ctx, userID)
		if err != nil {
			return true
		}
		res, err := a.DB.WebResourceFor(ctx, resID, userID, role)
		if errors.Is(err, store.ErrNotFound) {
			return false
		}
		return err != nil || res.ProxyOn
	}
}

// sameRole is the check of the stream of events: it is closed when the role of the user changes, and the client opens it again with the
// events of the new role.
func (a *Admin) sameRole(userID int64, role string) func(context.Context) bool {
	return func(ctx context.Context) bool {
		cur, err := a.DB.RoleOf(ctx, userID)
		return err != nil || cur == role
	}
}
