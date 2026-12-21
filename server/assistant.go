package server

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"sync"
	"sync/atomic"
	"time"
	"unicode/utf8"

	"github.com/coder/websocket"

	"github.com/bolgov0zero/linager/internal/assist"
	"github.com/bolgov0zero/linager/internal/protocol"
	"github.com/bolgov0zero/linager/server/store"
)

// assistLimitCode is the WebSocket close code sent when the session has as many Assistants open as it may (one, unless the
// administrator raised the limit of a Windows computer).
const assistLimitCode websocket.StatusCode = 4031

// maxAssistTypings is how many texts of keys a browser may type into the sign-in or UAC screen in one open Assistant.
const maxAssistTypings = 60

// maxAssistBlocks is how many times a browser may switch the lock of the keyboard and the mouse in one open Assistant.
const maxAssistBlocks = 60

// maxAssistMessages is how many messages to the person at the computer one open Assistant may send.
const maxAssistMessages = 60

// assistSessionRe is the session the browser asks for: the one at the console of the computer or a number of Windows.
var assistSessionRe = regexp.MustCompile(`^(console|[0-9]{1,6})$`)

// assistPeer is one open Assistant of a session. nudge says that the people in the session changed.
type assistPeer struct {
	login string
	nudge chan struct{}
	// name, notify and watch are for the notice on the computer: the name of the person, whether the account asks for it, and whether the
	// person only watches.
	name   string
	notify bool
	watch  bool
}

// assistBlock is the lock of the keyboard and the mouse of a session of a computer: who switched it on and since when. It belongs to the
// session, not to the operator: it stays while anybody is in the session and goes with the last one.
type assistBlock struct {
	by    string
	since time.Time
}

// assistBlocked is the lock of a session, if there is one.
func (a *Admin) assistBlocked(serverID, session string) (assistBlock, bool) {
	a.termMu.Lock()
	defer a.termMu.Unlock()
	b, ok := a.assistBlks[serverID+"/"+session]
	return b, ok
}

// assistSetBlock switches the lock of a session on or off and wakes everybody in it (each helper is told, each window shows it). It says
// whether anything changed and, when the lock was taken off, how long it had been on.
func (a *Admin) assistSetBlock(serverID, session, by string, on bool) (changed bool, held time.Duration) {
	key := serverID + "/" + session
	a.termMu.Lock()
	defer a.termMu.Unlock()
	was, had := a.assistBlks[key]
	if on == had {
		return false, 0
	}
	if on {
		if a.assistBlks == nil {
			a.assistBlks = map[string]assistBlock{}
		}
		a.assistBlks[key] = assistBlock{by: by, since: time.Now()}
	} else {
		delete(a.assistBlks, key)
		held = time.Since(was.since)
	}
	a.assistNudge(key)
	return true, held
}

// assistJoin reserves a place in a session of a computer: nil when `limit` Assistants are open on it already. Everyone in the
// session (the new one too) is told that the people in it changed.
func (a *Admin) assistJoin(serverID, session, login string, limit int, opts ...assistPeerOpt) *assistPeer {
	key := serverID + "/" + session
	a.termMu.Lock()
	defer a.termMu.Unlock()
	if a.assists == nil {
		a.assists = map[string][]*assistPeer{}
	}
	if len(a.assists[key]) >= limit {
		return nil
	}
	p := &assistPeer{login: login, name: login, nudge: make(chan struct{}, 1)}
	for _, o := range opts {
		o(p)
	}
	a.assists[key] = append(a.assists[key], p)
	a.assistNudge(key)
	return p
}

// assistPeerOpt sets what the notice on the computer says about a person.
type assistPeerOpt func(*assistPeer)

func withNotice(name string, notify, watch bool) assistPeerOpt {
	return func(p *assistPeer) {
		if name != "" {
			p.name = name
		}
		p.notify, p.watch = notify, watch
	}
}

// assistNotice is the notice of a session: the people in it whose account asks for one, in the order they came. Empty: no notice.
func (a *Admin) assistNotice(serverID, session string) assist.Notice {
	a.termMu.Lock()
	defer a.termMu.Unlock()
	_, locked := a.assistBlks[serverID+"/"+session]
	out := assist.Notice{Operators: []assist.NoticeOp{}, Locked: locked}
	for _, x := range a.assists[serverID+"/"+session] {
		if x.notify {
			out.Operators = append(out.Operators, assist.NoticeOp{Name: x.name, Watch: x.watch})
		}
	}
	return out
}

// assistLeave gives the place back. It says whether the lock of the keyboard and the mouse went with the last one.
func (a *Admin) assistLeave(serverID, session string, p *assistPeer) (released bool) {
	key := serverID + "/" + session
	a.termMu.Lock()
	defer a.termMu.Unlock()
	list := a.assists[key]
	for i, x := range list {
		if x == p {
			list = append(list[:i:i], list[i+1:]...)
			break
		}
	}
	if len(list) == 0 {
		delete(a.assists, key)
		_, released = a.assistBlks[key]
		delete(a.assistBlks, key) // nobody is left to keep the person at the computer out
		return released
	}
	a.assists[key] = list
	a.assistNudge(key)
	return false
}

// assistNudge wakes the open Assistants of a session (termMu is held).
func (a *Admin) assistNudge(key string) {
	for _, p := range a.assists[key] {
		select {
		case p.nudge <- struct{}{}:
		default:
		}
	}
}

// assistOthers are the logins of the other operators in the session of p.
func (a *Admin) assistOthers(serverID, session string, p *assistPeer) []string {
	a.termMu.Lock()
	defer a.termMu.Unlock()
	out := []string{}
	for _, x := range a.assists[serverID+"/"+session] {
		if x != p {
			out = append(out, x.login)
		}
	}
	return out
}

// assistLive is a stream of an open Assistant: whose it is and what its viewer can do, so that a change of the settings
// reaches it in the form that fits it.
type assistLive struct {
	user  int64
	watch bool // opened to watch only
	vp9   bool // the viewer decodes VP9
	ack   bool // the viewer confirms the pictures it has shown
}

// settings are the settings of the person as this connection takes them.
func (l assistLive) settings(set assist.Settings) assist.Settings {
	if l.watch {
		set = watchSettings(set)
	}
	if !l.vp9 || set.Codec == "" {
		set.Codec = assist.CodecTiles
	}
	set.Ack = l.ack
	return set
}

// assistLiveAdd remembers an open Assistant until the returned function is called.
func (a *Admin) assistLiveAdd(sh *StreamHandle, l assistLive) (remove func()) {
	a.termMu.Lock()
	defer a.termMu.Unlock()
	if a.assistLive == nil {
		a.assistLive = map[*StreamHandle]assistLive{}
	}
	a.assistLive[sh] = l
	return func() {
		a.termMu.Lock()
		defer a.termMu.Unlock()
		delete(a.assistLive, sh)
	}
}

// assistPush sends the settings of a person to every Assistant that person has open and says how many there were.
func (a *Admin) assistPush(ctx context.Context, userID int64, set assist.Settings) int {
	a.termMu.Lock()
	list := map[*StreamHandle]assistLive{}
	for sh, l := range a.assistLive {
		if l.user == userID {
			list[sh] = l
		}
	}
	a.termMu.Unlock()
	for sh, l := range list {
		_ = sendAssistJSON(ctx, sh, assist.TypeSettings, l.settings(set))
	}
	return len(list)
}

// watchSettings are the settings of an Assistant that only watches: the pointer of the computer is always in the picture (the
// browser has no pointer of its own to show there, because nothing it does reaches the computer).
func watchSettings(s assist.Settings) assist.Settings {
	s.ShowCursor = true
	s.Effects = assist.EffectsOn // a watcher changes nothing on the computer
	return s
}

// watchRefuses says whether a frame of the browser would act on the computer (the mouse, the keys, a text typed, the clipboard in
// either direction). What a watcher may still send is the choice of a display and the pause of the picture.
func watchRefuses(typ byte) bool {
	switch typ {
	case assist.TypeMonitor, assist.TypePause, assist.TypeAck, assist.TypeAudioCtl:
		return false // (the sound of the computer changes nothing on it)
	}
	return true
}

// assistMode is how an Assistant is opened: to control the computer or only to watch it. The query "mode=watch" asks for the second;
// an administrator has both, an operator the one that was given (the modules "assistant" and "assistant_view"), and an operator who has
// only the second is not given the first.
func (a *Admin) assistMode(r *http.Request, u *store.User) (watch, ok bool) {
	watch = r.URL.Query().Get("mode") == "watch"
	module := "assistant"
	if watch {
		module = "assistant_view"
	}
	return watch, a.moduleOpen(r, u, module)
}

func sendAssistJSON(ctx context.Context, sh *StreamHandle, typ byte, v any) error {
	var buf frameBuf
	if err := assist.WriteJSON(&buf, typ, v); err != nil {
		return err
	}
	return sh.Input(ctx, buf.b)
}

// frameBuf is a writer that keeps what was written.
type frameBuf struct{ b []byte }

func (f *frameBuf) Write(p []byte) (int, error) { f.b = append(f.b, p...); return len(p), nil }

// assistantWS is the Assistant: the picture of a session of the computer goes to the browser, the keys and the mouse
// come back. The browser sends the type byte and the payload of a frame in one message and gets the same; the panel
// adds the length for the stream to the agent and checks every input on the way.
func (a *Admin) assistantWS(w http.ResponseWriter, r *http.Request, u *store.User) {
	s := a.serverOr404(w, r)
	if s == nil {
		return
	}
	session := r.URL.Query().Get("session")
	if session == "" {
		session = "console"
	}
	if !assistSessionRe.MatchString(session) {
		jsonErr(w, http.StatusBadRequest, "invalid session")
		return
	}
	watch, allowed := a.assistMode(r, u)
	if !allowed {
		jsonErr(w, http.StatusForbidden, "forbidden")
		return
	}
	if watch && qsOf(r) != nil {
		jsonErr(w, http.StatusNotFound, "a Quick Support computer is only controlled, not watched")
		return
	}
	if !a.Hub.Online(s.ID) {
		jsonErr(w, http.StatusServiceUnavailable, "agent is offline")
		return
	}
	qs := qsOf(r)
	set, err := a.DB.AssistantSettings(r.Context(), u.ID)
	if err != nil {
		jsonErr(w, http.StatusInternalServerError, "internal error")
		return
	}
	// what this viewer can do; an application of an earlier version says nothing and gets tiles without confirmations
	live := assistLive{user: u.ID, watch: watch, vp9: r.URL.Query().Get("vp9") == "1", ack: r.URL.Query().Get("ack") == "1"}
	set = live.settings(set)
	// one person at a time on Linux and where the limit is not raised; on Windows the administrator may let up to
	// assist.MaxOperators operators into one session (Settings, Connection: one number for the whole system)
	limit := 1
	// a Quick Support computer takes one operator: its person allowed one, and a second must not answer for them
	if isWindowsOS(s.OS) && qs == nil {
		limit = a.DB.AssistantOperators(r.Context())
	}
	// a Quick Support computer shows one session only, the one of its person, whatever is asked for
	place := session
	if qs != nil {
		session, place = "console", "quicksupport"
	}
	// the mark of the window of the operator: a computer of Quick Support lets the same window back without a question
	resume := r.URL.Query().Get("resume")
	beats := qs != nil && qsResumeRe.MatchString(resume)
	if qs != nil && !beats {
		resume = protocol.NewID() // an application that gives none is a new window every time
	}
	ctx, cancel := context.WithCancel(context.WithoutCancel(r.Context()))
	defer cancel()
	join := func() *assistPeer {
		return a.assistJoin(s.ID, place, u.Login, limit, withNotice(a.DB.UserName(r.Context(), u.ID), u.NotifyConnect, watch))
	}
	me := join()
	if me == nil && qs != nil && a.qsReplace(qs.ID, u.ID, resume) {
		me = join()
	}
	if me == nil {
		if ws, err := websocket.Accept(w, r, nil); err == nil {
			_ = ws.Close(assistLimitCode, "this session is already open in the Assistant")
		}
		return
	}
	var open *qsAssistant
	if qs != nil {
		open = &qsAssistant{user: u.ID, resume: resume, cancel: cancel, done: make(chan struct{})}
		defer a.qsOpened(qs.ID, open)() // runs after the place is left
	}
	defer func() {
		if a.assistLeave(s.ID, place, me) {
			a.audit(r, u, "assistant.block", "server", s.ID, s.Name, "ok", map[string]any{"session": session, "on": false, "reason": "left"})
		}
	}()
	ws, err := websocket.Accept(w, r, nil) // same-origin check is on by default
	if err != nil {
		return
	}
	defer func() { _ = ws.CloseNow() }()
	ws.SetReadLimit(assist.MaxClipFrame + 16) // a clipboard text is the largest thing that comes up
	mode := "assistant"
	if watch {
		mode = "assistant_view"
	}
	params := map[string]any{"session": session}
	denied := false
	mark := ""
	var peer atomic.Int32 // how the operator's side ended: qsPeerClosed until something else is seen
	if qs != nil {
		// the person at the computer is told who asks, and the files and the terminal belong to this operator from now on
		params["operator"] = map[string]any{"id": u.ID, "name": me.name}
		mark = protocol.NewID()
		params["conn"], params["resume"] = mark, resume
		a.qsHoldStart(qs.ID, u.ID, resume)
		defer func() {
			stay := qsHoldGrace
			if peer.Load() != qsPeerClosed {
				stay = qsDropWindow
			}
			a.qsHoldEnd(qs.ID, u.ID, denied, peer.Load() == qsPeerMoved, stay)
		}()
	}
	defer a.hold(r, u, cancel, a.mayOpen(r, u.ID, s.ID, mode))()
	sh, err := a.Hub.OpenStream(ctx, s.ID, "assistant", params)
	if err != nil {
		_ = ws.Close(websocket.StatusInternalError, "cannot open the Assistant")
		return
	}
	defer sh.Close()
	defer a.assistLiveAdd(sh, live)()
	if err := sendAssistJSON(ctx, sh, assist.TypeSettings, set); err != nil {
		_ = ws.Close(websocket.StatusInternalError, "cannot open the Assistant")
		return
	}
	start := time.Now()
	a.audit(r, u, "assistant.open", "server", s.ID, s.Name, "ok", map[string]any{"session": session, "sid": sh.SID,
		"codec": set.Codec, "colors": set.Colors, "fps": set.FPS, "others": len(a.assistOthers(s.ID, place, me)), "watch": watch})
	var bytesOut int64
	var clipSet, clipGet, typed, blocks atomic.Int32
	// the messages to the person at the computer that were sent and are not answered yet
	var sentMu sync.Mutex
	waiting := map[int]bool{}
	messages := 0

	go func() { // browser -> agent: input, clipboard and the choice of a display, and only what parses
		defer cancel()
		for {
			typ, b, err := ws.Read(ctx)
			if err != nil {
				if ctx.Err() == nil { // not a connection the server itself cut
					peer.Store(qsPeerEnd(err))
				}
				return
			}
			if typ != websocket.MessageBinary || len(b) < 1 {
				continue
			}
			var ok bool
			body := b[1:]
			if watch && watchRefuses(b[0]) {
				continue // a watcher sends nothing that reaches the computer, whatever the browser says
			}
			switch b[0] {
			case assist.TypeInput:
				_, err := assist.ParseInput(b[1:])
				ok = err == nil
			case assist.TypeClipSet:
				_, err := assist.ParseClip(b[1:])
				ok = err == nil
				if ok {
					clipSet.Add(1)
				}
			case assist.TypeClipGet:
				ok = len(b) == 1
				if ok {
					clipGet.Add(1)
				}
			case assist.TypeType:
				// a login or a password of a key of the vault for the sign-in or UAC screen: the text is never logged,
				// only that it was typed and the name of the key the browser says it is
				t, err := assist.ParseTyping(b[1:])
				ok = err == nil && typed.Load() < maxAssistTypings
				if ok {
					typed.Add(1)
					a.audit(r, u, "assistant.type", "server", s.ID, s.Name, "ok", map[string]any{"session": session, "sid": sh.SID,
						"label": t.Label, "chars": utf8.RuneCountInString(t.Text), "after": t.After})
				}
			case assist.TypeMessage:
				// a message to the person at the computer: the name on it is the one of the account, whatever the application says
				m, err := assist.ParseMessage(b[1:])
				if err != nil || qs != nil || !isWindowsOS(s.OS) || messages >= maxAssistMessages {
					break
				}
				messages++
				m.From = me.name
				if body, err = json.Marshal(m); err != nil {
					break
				}
				sentMu.Lock()
				waiting[m.ID] = true
				sentMu.Unlock()
				ok = true
				a.audit(r, u, "assistant.message", "server", s.ID, s.Name, "ok", map[string]any{"session": session, "sid": sh.SID, "kind": m.Kind, "text": m.Text})
			case assist.TypeAck:
				_, err := assist.ParseAck(b[1:])
				ok = err == nil
			case assist.TypeLock:
				// the keyboard and the mouse of the computer itself: a state of the session, which every helper in it is told through the nudge
				// below, so the frame itself goes nowhere; it is not for a Quick Support computer (its person allowed the help, and keeps hands on it)
				l, err := assist.ParseLock(b[1:])
				if err != nil || qs != nil || !isWindowsOS(s.OS) || blocks.Add(1) > maxAssistBlocks {
					break
				}
				if changed, held := a.assistSetBlock(s.ID, place, me.name, l.On); changed {
					a.audit(r, u, "assistant.block", "server", s.ID, s.Name, "ok", map[string]any{"session": session, "sid": sh.SID, "on": l.On, "seconds": int(held.Seconds())})
				}
			case assist.TypeAudioCtl:
				// the sound of the computer, for this viewer only; a Quick Support computer sends none
				_, err := assist.ParseAudioCtl(b[1:])
				ok = err == nil && qs == nil && isWindowsOS(s.OS)
			case assist.TypeMonitor:
				_, err := assist.ParseMonitor(b[1:])
				ok = err == nil
			case assist.TypePause:
				_, err := assist.ParsePause(b[1:])
				ok = err == nil
			}
			if !ok {
				continue
			}
			if sh.Input(ctx, assist.AppendFrame(nil, b[0], body)) != nil {
				return
			}
		}
	}()

	var beat <-chan time.Time // nil: never
	if qs != nil {
		go qsPing(ctx, ws, &peer, cancel)
		if beats {
			t := time.NewTicker(qsBeatEvery)
			defer t.Stop()
			beat = t.C
		}
	}
	var re assist.Reassembler
	forward := func(chunk []byte) error {
		frames, err := re.Push(chunk)
		for _, f := range frames {
			bytesOut += int64(len(f.Data))
			if f.Type == assist.TypeReply {
				if rep, err := assist.ParseReply(f.Data); err == nil && rep.State == assist.ReplyAnswered {
					sentMu.Lock()
					mine := waiting[rep.ID]
					delete(waiting, rep.ID)
					sentMu.Unlock()
					if mine {
						a.audit(r, u, "assistant.reply", "server", s.ID, s.Name, "ok", map[string]any{"session": session, "sid": sh.SID, "answer": rep.Answer})
					}
				}
			}
			if werr := ws.Write(ctx, websocket.MessageBinary, append([]byte{f.Type}, f.Data...)); werr != nil {
				return werr
			}
		}
		return err
	}
	var loopErr error
	byProgram := false // the computer ended the stream; otherwise the side of the operator did
loop:
	for {
		select {
		case b := <-sh.Data:
			if loopErr = forward(b); loopErr != nil {
				break loop
			}
		case <-sh.Done():
			byProgram = true
			for { // what is already queued is still sent
				select {
				case b := <-sh.Data:
					_ = forward(b)
					continue
				default:
				}
				break
			}
			break loop
		case <-me.nudge: // somebody came into the session or left it
			blk, locked := a.assistBlocked(s.ID, place)
			b, _ := json.Marshal(assist.Peers{Others: a.assistOthers(s.ID, place, me), Locked: locked, LockedBy: blk.by})
			if loopErr = ws.Write(ctx, websocket.MessageBinary, append([]byte{assist.TypePeers}, b...)); loopErr != nil {
				break loop
			}
			if isWindowsOS(s.OS) && qs == nil { // the person at the computer is told who is connected (an empty list takes the notice away)
				_ = sendAssistJSON(ctx, sh, assist.TypeNotice, a.assistNotice(s.ID, place))
				_ = sendAssistJSON(ctx, sh, assist.TypeLock, assist.Lock{On: locked}) // every helper of the session holds the lock: one that stays holds it after the others leave
			}
		case <-beat:
			if loopErr = ws.Write(ctx, websocket.MessageBinary, []byte{assist.TypeBeat}); loopErr != nil {
				break loop
			}
		case <-ctx.Done():
			break loop
		}
	}
	if loopErr != nil && !byProgram { // the operator's side could not be written to
		peer.CompareAndSwap(qsPeerClosed, qsPeerDropped)
	}
	reason := sh.Reason()
	denied = reason == assist.ReasonDenied || reason == assist.ReasonDisconnected || reason == assist.ReasonRevoked
	if qs != nil && !byProgram && !open.replaced.Load() {
		// tell the computer what became of the operator: closed ends the yes of the person at once, and with it the files and
		// the terminal; lost or moved leaves it a few seconds
		how := peer.Load()
		after := time.Duration(0)
		if how != qsPeerClosed {
			after = qsDropWindow
		} else {
			denied = true
		}
		rctx, done := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		_, err := a.Hub.Call(rctx, s.ID, "qs", "release", map[string]any{"operator": map[string]any{"id": u.ID, "name": me.name}, "conn": mark,
			"after_ms": after.Milliseconds(), "moved": how == qsPeerMoved}, false, 5*time.Second)
		done()
		if err != nil {
			a.Log.Debug("quick support release", "err", err) // a program of an earlier version does not know it
		}
	}
	result := "ok"
	if reason != "" || (loopErr != nil && !errors.Is(loopErr, context.Canceled)) {
		result = "failed"
		if reason == "" && loopErr != nil {
			reason = loopErr.Error()
		}
	}
	a.audit(r, u, "assistant.close", "server", s.ID, s.Name, result, map[string]any{"session": session, "sid": sh.SID,
		"seconds": int(time.Since(start).Seconds()), "bytes_out": bytesOut, "typed": typed.Load(), "clipboard_sent": clipSet.Load(), "clipboard_asked": clipGet.Load(), "reason": reason})
	if reason != "" {
		var buf frameBuf
		_ = assist.WriteJSON(&buf, assist.TypeEnd, assist.End{Reason: reason})
		_ = ws.Write(context.WithoutCancel(ctx), websocket.MessageBinary, append([]byte{assist.TypeEnd}, buf.b[5:]...))
		_ = ws.Close(websocket.StatusNormalClosure, truncate(reason, 120))
		return
	}
	_ = ws.Close(websocket.StatusNormalClosure, "")
}

// assistantSessions lists the Windows sessions the Assistant can show.
func (a *Admin) assistantSessions(w http.ResponseWriter, r *http.Request, _ *store.User) {
	a.proxyCall(w, r, "assistant", "sessions", map[string]any{}, 15*time.Second)
}

// assistantSettingsGet returns the picture settings of the person: the same for every computer.
func (a *Admin) assistantSettingsGet(w http.ResponseWriter, r *http.Request, u *store.User) {
	set, err := a.DB.AssistantSettings(r.Context(), u.ID)
	if err != nil {
		jsonErr(w, http.StatusInternalServerError, "internal error")
		return
	}
	writeJSON(w, http.StatusOK, set)
}

// assistantSettingsSet stores the picture settings of the person and sends them to the Assistants that person has open.
func (a *Admin) assistantSettingsSet(w http.ResponseWriter, r *http.Request, u *store.User) {
	var set assist.Settings
	if !decode(w, r, &set) {
		return
	}
	set.Ack = false
	if err := set.Validate(); err != nil {
		jsonErr(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	// an application of an earlier version does not know of the codec or of the effects: it does not take the choice away
	if set.Codec == "" || set.Effects == "" {
		was, err := a.DB.AssistantSettings(r.Context(), u.ID)
		if err != nil {
			jsonErr(w, http.StatusInternalServerError, "internal error")
			return
		}
		set.Codec = cmp.Or(set.Codec, was.Codec, assist.CodecTiles)
		set.Effects = cmp.Or(set.Effects, was.Effects, assist.EffectsOn)
	}
	if err := a.DB.SetAssistantSettings(r.Context(), u.ID, set); err != nil {
		jsonErr(w, http.StatusInternalServerError, "internal error")
		return
	}
	n := a.assistPush(context.WithoutCancel(r.Context()), u.ID, set)
	a.audit(r, u, "assistant.settings", "system", "", "", "ok", map[string]any{"codec": set.Codec, "colors": set.Colors, "fps": set.FPS,
		"mbit": set.Mbit, "nolimit": set.NoLimit, "auto": set.Auto, "effects": set.Effects, "applied": n})
	writeJSON(w, http.StatusOK, map[string]any{"settings": set, "applied": n})
}

// assistantOperatorsGet returns how many operators may have one session of a Windows computer open at once.
func (a *Admin) assistantOperatorsGet(w http.ResponseWriter, r *http.Request, _ *store.User) {
	writeJSON(w, http.StatusOK, map[string]any{"operators": a.DB.AssistantOperators(r.Context()), "max": assist.MaxOperators})
}

// assistantOperatorsSet stores that number. It applies to the Assistants opened from now on; the windows that are open stay.
func (a *Admin) assistantOperatorsSet(w http.ResponseWriter, r *http.Request, u *store.User) {
	var req struct {
		Operators int `json:"operators"`
	}
	if !decode(w, r, &req) {
		return
	}
	if !assist.ValidOperators(req.Operators) {
		jsonErr(w, http.StatusUnprocessableEntity, fmt.Sprintf("operators per session must be 1..%d", assist.MaxOperators))
		return
	}
	was := a.DB.AssistantOperators(r.Context())
	if err := a.DB.SetAssistantOperators(r.Context(), req.Operators); err != nil {
		jsonErr(w, http.StatusInternalServerError, "internal error")
		return
	}
	a.audit(r, u, "assistant.operators", "system", "", "", "ok", map[string]any{"from": was, "to": req.Operators})
	writeJSON(w, http.StatusOK, map[string]any{"operators": req.Operators, "max": assist.MaxOperators})
}

// desktopDisable turns the remote desktop (RDP) of a Windows computer off. Sessions that are open stay; new ones
// are refused. The agent and the Assistant do not depend on it.
func (a *Admin) desktopDisable(w http.ResponseWriter, r *http.Request, u *store.User) {
	s := a.serverOr404(w, r)
	if s == nil {
		return
	}
	var req confirmReq
	if !decode(w, r, &req) {
		return
	}
	if !req.Confirm {
		needConfirm(w)
		return
	}
	a.secCall(w, r, u, s, "desktop", "disable", "desktop.disable", map[string]any{}, map[string]any{}, 60*time.Second)
}

// assistantSas lets Windows accept Ctrl+Alt+Del from the agent service (the Windows policy "Software SAS generation")
// or stops it. A change of a Windows policy: confirmed, and in the audit log.
func (a *Admin) assistantSas(w http.ResponseWriter, r *http.Request, u *store.User) {
	s := a.serverOr404(w, r)
	if s == nil {
		return
	}
	var req struct {
		Enable  bool `json:"enable"`
		Confirm bool `json:"confirm"`
	}
	if !decode(w, r, &req) {
		return
	}
	if !req.Confirm {
		needConfirm(w)
		return
	}
	a.secCall(w, r, u, s, "assistant", "sas", "assistant.sas", map[string]any{"enable": req.Enable}, map[string]any{"enable": req.Enable}, 30*time.Second)
}
