package server

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"regexp"
	"sync/atomic"
	"time"
	"unicode/utf8"

	"github.com/coder/websocket"

	"github.com/bolgov0zero/linager/internal/assist"
	"github.com/bolgov0zero/linager/server/store"
)

// assistLimitCode is the WebSocket close code sent when the session has as many Assistants open as it may (one, unless the
// administrator raised the limit of a Windows computer).
const assistLimitCode websocket.StatusCode = 4031

// maxAssistTypings is how many texts of keys a browser may type into the sign-in or UAC screen in one open Assistant.
const maxAssistTypings = 60

// assistSessionRe is the session the browser asks for: the one at the console of the computer or a number of Windows.
var assistSessionRe = regexp.MustCompile(`^(console|[0-9]{1,6})$`)

// assistPeer is one open Assistant of a session. nudge says that the people in the session changed.
type assistPeer struct {
	login string
	nudge chan struct{}
}

// assistJoin reserves a place in a session of a computer: nil when `limit` Assistants are open on it already. Everyone in the
// session (the new one too) is told that the people in it changed.
func (a *Admin) assistJoin(serverID, session, login string, limit int) *assistPeer {
	key := serverID + "/" + session
	a.termMu.Lock()
	defer a.termMu.Unlock()
	if a.assists == nil {
		a.assists = map[string][]*assistPeer{}
	}
	if len(a.assists[key]) >= limit {
		return nil
	}
	p := &assistPeer{login: login, nudge: make(chan struct{}, 1)}
	a.assists[key] = append(a.assists[key], p)
	a.assistNudge(key)
	return p
}

// assistLeave gives the place back.
func (a *Admin) assistLeave(serverID, session string, p *assistPeer) {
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
		return
	}
	a.assists[key] = list
	a.assistNudge(key)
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

// assistLiveSet adds or removes (add false) a stream of an open Assistant, so a change of the settings reaches it.
func (a *Admin) assistLiveSet(serverID string, sh *StreamHandle, add bool) {
	a.termMu.Lock()
	defer a.termMu.Unlock()
	if a.assistLive == nil {
		a.assistLive = map[string]map[*StreamHandle]struct{}{}
	}
	if add {
		if a.assistLive[serverID] == nil {
			a.assistLive[serverID] = map[*StreamHandle]struct{}{}
		}
		a.assistLive[serverID][sh] = struct{}{}
		return
	}
	delete(a.assistLive[serverID], sh)
	if len(a.assistLive[serverID]) == 0 {
		delete(a.assistLive, serverID)
	}
}

// assistPush sends a frame to every open Assistant of a computer and says how many there were.
func (a *Admin) assistPush(ctx context.Context, serverID string, typ byte, v any) int {
	a.termMu.Lock()
	var list []*StreamHandle
	for sh := range a.assistLive[serverID] {
		list = append(list, sh)
	}
	a.termMu.Unlock()
	for _, sh := range list {
		_ = sendAssistJSON(ctx, sh, typ, v)
	}
	return len(list)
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
	if !a.Hub.Online(s.ID) {
		jsonErr(w, http.StatusServiceUnavailable, "agent is offline")
		return
	}
	set, err := a.DB.AssistantSettings(r.Context(), s.ID)
	if err != nil {
		jsonErr(w, http.StatusInternalServerError, "internal error")
		return
	}
	// one person at a time on Linux and where the limit is not raised; on Windows the administrator may let up to
	// assist.MaxSessions operators into one session (the setting "Sessions" of the tab Management)
	limit := 1
	if isWindowsOS(s.OS) {
		limit = set.Limit()
	}
	me := a.assistJoin(s.ID, session, u.Login, limit)
	if me == nil {
		if ws, err := websocket.Accept(w, r, nil); err == nil {
			_ = ws.Close(assistLimitCode, "this session is already open in the Assistant")
		}
		return
	}
	defer a.assistLeave(s.ID, session, me)
	ws, err := websocket.Accept(w, r, nil) // same-origin check is on by default
	if err != nil {
		return
	}
	defer func() { _ = ws.CloseNow() }()
	ws.SetReadLimit(assist.MaxClipFrame + 16) // a clipboard text is the largest thing that comes up
	ctx, cancel := context.WithCancel(context.WithoutCancel(r.Context()))
	defer cancel()
	defer a.hold(r, u, cancel, a.mayStream(u.ID, s.ID, "assistant"))()
	sh, err := a.Hub.OpenStream(ctx, s.ID, "assistant", map[string]any{"session": session})
	if err != nil {
		_ = ws.Close(websocket.StatusInternalError, "cannot open the Assistant")
		return
	}
	defer sh.Close()
	a.assistLiveSet(s.ID, sh, true)
	defer a.assistLiveSet(s.ID, sh, false)
	if err := sendAssistJSON(ctx, sh, assist.TypeSettings, set); err != nil {
		_ = ws.Close(websocket.StatusInternalError, "cannot open the Assistant")
		return
	}
	start := time.Now()
	a.audit(r, u, "assistant.open", "server", s.ID, s.Name, "ok", map[string]any{"session": session, "sid": sh.SID,
		"colors": set.Colors, "fps": set.FPS, "others": len(a.assistOthers(s.ID, session, me))})
	var bytesOut int64
	var clipSet, clipGet, typed atomic.Int32

	go func() { // browser -> agent: input, clipboard and the choice of a display, and only what parses
		defer cancel()
		for {
			typ, b, err := ws.Read(ctx)
			if err != nil {
				return
			}
			if typ != websocket.MessageBinary || len(b) < 1 {
				continue
			}
			var ok bool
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
			if sh.Input(ctx, assist.AppendFrame(nil, b[0], b[1:])) != nil {
				return
			}
		}
	}()

	var re assist.Reassembler
	forward := func(chunk []byte) error {
		frames, err := re.Push(chunk)
		for _, f := range frames {
			bytesOut += int64(len(f.Data))
			if werr := ws.Write(ctx, websocket.MessageBinary, append([]byte{f.Type}, f.Data...)); werr != nil {
				return werr
			}
		}
		return err
	}
	var loopErr error
loop:
	for {
		select {
		case b := <-sh.Data:
			if loopErr = forward(b); loopErr != nil {
				break loop
			}
		case <-sh.Done():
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
			b, _ := json.Marshal(assist.Peers{Others: a.assistOthers(s.ID, session, me)})
			if loopErr = ws.Write(ctx, websocket.MessageBinary, append([]byte{assist.TypePeers}, b...)); loopErr != nil {
				break loop
			}
		case <-ctx.Done():
			break loop
		}
	}
	reason := sh.Reason()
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

// assistantSettingsGet returns the picture settings of the computer.
func (a *Admin) assistantSettingsGet(w http.ResponseWriter, r *http.Request, _ *store.User) {
	s := a.serverOr404(w, r)
	if s == nil {
		return
	}
	set, err := a.DB.AssistantSettings(r.Context(), s.ID)
	if err != nil {
		jsonErr(w, http.StatusInternalServerError, "internal error")
		return
	}
	writeJSON(w, http.StatusOK, set)
}

// assistantSettingsSet stores the picture settings and sends them to the Assistants that are open now.
func (a *Admin) assistantSettingsSet(w http.ResponseWriter, r *http.Request, u *store.User) {
	s := a.serverOr404(w, r)
	if s == nil {
		return
	}
	var set assist.Settings
	if !decode(w, r, &set) {
		return
	}
	if err := set.Validate(); err != nil {
		jsonErr(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	if err := a.DB.SetAssistantSettings(r.Context(), s.ID, set); err != nil {
		jsonErr(w, http.StatusInternalServerError, "internal error")
		return
	}
	n := a.assistPush(context.WithoutCancel(r.Context()), s.ID, assist.TypeSettings, set)
	a.audit(r, u, "assistant.settings", "server", s.ID, s.Name, "ok", map[string]any{"colors": set.Colors, "fps": set.FPS,
		"mbit": set.Mbit, "nolimit": set.NoLimit, "auto": set.Auto, "applied": n})
	writeJSON(w, http.StatusOK, map[string]any{"settings": set, "applied": n})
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
