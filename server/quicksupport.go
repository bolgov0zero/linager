package server

import (
	"context"
	"crypto/ed25519"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/coder/websocket"

	"github.com/bolgov0zero/linager/internal/assist"
	"github.com/bolgov0zero/linager/internal/protocol"
	"github.com/bolgov0zero/linager/server/store"
)

// Quick Support: a program a person starts on a Windows computer or an Android phone to be helped once. It connects with the secret of an issued file,
// is listed while it is connected and is gone when it closes; only the log of its file keeps that it was there. It takes the routes of a server that
// Quick Support allows (qsRoutes) under the id the server gives it, so the Assistant, the files, the terminal and the task
// manager of the application work with it as they do with a server. The person at the computer allows every connection there;
// the terminal and the files are there only when that person switched them on, and need one more yes.

const (
	maxQSPerFile = 50
	maxQSTotal   = 200
	// qsHoldGrace is how long the files and the terminal stay with an operator whose Assistant has just closed: it connects again
	// by itself when Windows changes the session (a sign-in, a lock).
	qsHoldGrace = 30 * time.Second
	// qsAskTime is how long the server waits for the answer about the terminal and the files: the program itself waits a minute.
	qsAskTime = 75 * time.Second
)

// QSComputer is a connected Quick Support program.
type QSComputer struct {
	ID      string
	FileID  int64
	Host    string
	User    string
	OS      string
	Version string
	Address string
	Since   time.Time
	// FilesTerminal is the switch of the person: without it the computer has no terminal and no files.
	FilesTerminal bool

	c *conn
	// guarded by Hub.mu
	settings assist.Settings
	holder   int64     // the operator whose Assistant is open (or has just been)
	holds    int       // open Assistants of the holder
	holdTill time.Time // the end of the grace after the last one closed
	granted  int64     // the operator the person allowed the terminal and the files to
	resume   string    // the mark of the window of the holder; empty after a move to another window
	asst     *qsAssistant
}

// asServer is the computer as the handlers of a server see it.
func (c *QSComputer) asServer() *store.Server {
	return &store.Server{ID: c.ID, Name: c.Host, OS: c.OS, AgentVersion: c.Version, Address: c.Address}
}

// android reports whether the computer is a phone: it has a screen to show and nothing else.
func (c *QSComputer) android() bool { return strings.HasPrefix(c.OS, "Android") }

// modules are the parts of the application that work with the computer.
func (c *QSComputer) modules() []string {
	if c.android() {
		return []string{"assistant"}
	}
	m := []string{"assistant", "processes", "services"}
	if c.FilesTerminal {
		m = append(m, "terminal", "files")
	}
	return m
}

// detail is the computer as the windows of the application read a server: they need its name, its system and what it can do.
func (c *QSComputer) detail() map[string]any {
	return map[string]any{
		"quick_support": true, "files_terminal": c.FilesTerminal, "modules": c.modules(),
		"id": c.ID, "name": c.Host, "hostname": c.Host, "address": c.Address, "os": c.OS, "agent_version": c.Version, "online": true,
		"last_seen_at": nil, "enrolled_at": c.Since, "system": nil, "sample": nil, "spark": []float64{}, "recent": []any{}, "tags": []string{}, "tag_items": []any{},
	}
}

// QS returns the connected Quick Support computer with this id, or nil.
func (h *Hub) QS(id string) *QSComputer {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return h.qs[id]
}

// qsList returns the connected computers, the oldest first.
func (h *Hub) qsList() []*QSComputer {
	h.mu.RLock()
	out := make([]*QSComputer, 0, len(h.qs))
	for _, c := range h.qs {
		out = append(out, c)
	}
	h.mu.RUnlock()
	sort.Slice(out, func(i, j int) bool {
		if !out[i].Since.Equal(out[j].Since) {
			return out[i].Since.Before(out[j].Since)
		}
		return out[i].ID < out[j].ID
	})
	return out
}

// addQS registers a computer; false when there is no room. The same program connecting again replaces its old connection.
func (h *Hub) addQS(q *QSComputer) bool {
	h.mu.Lock()
	old := h.qs[q.ID]
	if old == nil {
		same := 0
		for _, c := range h.qs {
			if c.FileID == q.FileID {
				same++
			}
		}
		if same >= maxQSPerFile || len(h.qs) >= maxQSTotal || h.conns[q.ID] != nil {
			h.mu.Unlock()
			return false
		}
	} else {
		q.settings, q.holder, q.holds, q.holdTill, q.resume = old.settings, old.holder, old.holds, old.holdTill, old.resume
	}
	h.qs[q.ID], h.conns[q.ID] = q, q.c
	h.mu.Unlock()
	if old != nil {
		old.c.cancel()
		_ = old.c.ws.Close(websocket.StatusPolicyViolation, "replaced by a new connection")
	}
	return true
}

// removeQS forgets a computer, unless a newer connection took its place.
func (h *Hub) removeQS(q *QSComputer) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.qs[q.ID] != q {
		return false
	}
	delete(h.qs, q.ID)
	delete(h.conns, q.ID)
	return true
}

// kickQSFile tells every computer of a revoked file and cuts it off at once, with everything that is open on it.
func (h *Hub) kickQSFile(fileID int64) int {
	h.mu.Lock()
	var hit []*QSComputer
	for id, c := range h.qs {
		if c.FileID == fileID {
			hit = append(hit, c)
			delete(h.qs, id)
			delete(h.conns, id)
		}
	}
	h.mu.Unlock()
	for _, q := range hit {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		_ = q.c.send(ctx, protocol.TypeQSRevoked, nil)
		cancel()
		q.c.failAll()
		_ = q.c.ws.Close(websocket.StatusPolicyViolation, "revoked")
		q.c.cancel()
	}
	return len(hit)
}

// ---- the secret of a file ----

var qsTokenRe = regexp.MustCompile(`^qs_([0-9]{1,18})_([A-Za-z0-9_-]{43})$`)

// qsToken is the secret of a file: it is made from the key of the server, so it is never stored.
func qsToken(key ed25519.PrivateKey, id int64, nonce []byte) string {
	m := hmac.New(sha256.New, key.Seed())
	_, _ = fmt.Fprintf(m, "linager-quick-support\n%d\n%s", id, hex.EncodeToString(nonce))
	return "qs_" + strconv.FormatInt(id, 10) + "_" + base64.RawURLEncoding.EncodeToString(m.Sum(nil))
}

// qsFileOfToken returns the file a secret belongs to, when it is the right one and not revoked.
func qsFileOfToken(ctx context.Context, db *store.Store, key ed25519.PrivateKey, token string) *store.QSFile {
	m := qsTokenRe.FindStringSubmatch(token)
	if m == nil {
		return nil
	}
	id, err := strconv.ParseInt(m[1], 10, 64)
	if err != nil {
		return nil
	}
	f, err := db.QSFileByID(ctx, id)
	if err != nil || f.RevokedAt != nil || !hmac.Equal([]byte(qsToken(key, f.ID, f.Nonce)), []byte(token)) {
		return nil
	}
	return f
}

// qsID is the id of a computer: made from the key of this run of the program, so it stays through a reconnect and nobody else can
// take it (a connection proves that it holds the key).
func qsID(pub []byte) string {
	h := sha256.Sum256(append([]byte("linager-quick-support-computer\n"), pub...))
	h[6], h[8] = h[6]&0x0f|0x40, h[8]&0x3f|0x80
	s := hex.EncodeToString(h[:16])
	return s[:8] + "-" + s[8:12] + "-" + s[12:16] + "-" + s[16:20] + "-" + s[20:]
}

// ---- the agent port ----

func qsClip(s string, n int) string {
	s = strings.Map(func(r rune) rune {
		if r < 32 || r == 127 {
			return -1
		}
		return r
	}, s)
	if r := []rune(s); len(r) > n {
		return string(r[:n])
	}
	return s
}

// qsWS is the connection of a Quick Support program.
func (a *AgentPort) qsWS(w http.ResponseWriter, r *http.Request) {
	ip := remoteAddr(r).String()
	if !a.qsL.Allow(ip) {
		http.Error(w, "too many requests", http.StatusTooManyRequests)
		return
	}
	token := r.Header.Get(protocol.HeaderQSToken)
	file := qsFileOfToken(r.Context(), a.DB, a.Keys.CmdKey, token)
	if file == nil {
		w.Header().Set("X-Linager-Reason", protocol.ReasonRevoked)
		http.Error(w, "this Quick Support file is not valid", http.StatusUnauthorized)
		return
	}
	pubB, err := base64.StdEncoding.DecodeString(r.Header.Get(protocol.HeaderQSKey))
	if err != nil || len(pubB) != ed25519.PublicKeySize {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	pub := ed25519.PublicKey(pubB)
	ws, err := websocket.Accept(w, r, nil)
	if err != nil {
		return
	}
	ws.SetReadLimit(1 << 20)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	c := &conn{ws: ws, key: a.Keys.CmdKey, cancel: cancel, state: newConnState()}
	defer c.failAll()
	defer func() { _ = ws.Close(websocket.StatusNormalClosure, "") }()

	var guard protocol.SeqGuard
	read := func(wait time.Duration) (*protocol.Envelope, error) {
		rctx, done := context.WithTimeout(ctx, wait)
		defer done()
		_, b, err := ws.Read(rctx)
		if err != nil {
			return nil, err
		}
		var env protocol.Envelope
		if err := json.Unmarshal(b, &env); err != nil {
			return nil, err
		}
		if err := protocol.Verify(pub, &env, time.Now()); err != nil {
			return nil, err
		}
		return &env, guard.Accept(env.Seq)
	}
	hello, err := read(20 * time.Second)
	if err != nil || hello.Type != protocol.TypeHello {
		// a clock that is far off is the usual reason: say it, the person can set the clock
		_ = ws.Close(websocket.StatusPolicyViolation, "bad hello: check the date and time of this computer")
		return
	}
	var h protocol.Hello
	_ = json.Unmarshal(hello.Payload, &h)
	q := &QSComputer{ID: qsID(pub), FileID: file.ID, Host: qsClip(h.Hostname, 64), User: qsClip(h.User, 100), OS: qsClip(h.OS, 200),
		Version: qsClip(h.AgentVersion, 50), Address: ip, FilesTerminal: h.FilesTerminal, Since: time.Now(), c: c, settings: assist.DefaultSettings()}
	if q.android() {
		q.FilesTerminal = false // whatever the program says of itself
	}
	if q.Host == "" {
		q.Host = "Windows"
		if q.android() {
			q.Host = "Android"
		}
	}
	if err := c.send(ctx, protocol.TypeHello, protocol.Hello{MinProtocol: protocol.MinVersion}); err != nil {
		return
	}
	if !a.Hub.addQS(q) {
		_ = ws.Close(websocket.StatusTryAgainLater, "too many computers are connected")
		return
	}
	actor := "quicksupport:" + file.Label
	journal := func(action string, details map[string]any) {
		_ = a.DB.WriteAudit(context.Background(), store.Audit{Actor: actor, Action: action, TargetType: "quicksupport", TargetID: q.ID, TargetName: q.Host,
			RemoteAddr: ip, ClientIP: ip, Result: "ok", Details: details})
	}
	changed := func() {
		if a.Live != nil {
			a.Live.Publish("quicksupport", map[string]any{})
		}
	}
	// a file revoked between the check and the registration
	if f, err := a.DB.QSFileByID(ctx, file.ID); err == nil && f.RevokedAt != nil {
		a.Hub.kickQSFile(file.ID)
		return
	}
	journal("quicksupport.connect", map[string]any{"file": file.Label, "user": q.User, "os": q.OS, "files_terminal": q.FilesTerminal})
	entry, err := a.DB.QSConnected(ctx, file.ID, q.ID, q.Host, q.User, ip)
	if err != nil {
		a.Log.Warn("the log of the Quick Support file was not written", "err", err)
	}
	seen := time.Now()
	changed()
	a.Log.Info("quick support computer connected", "host", q.Host, "file", file.Label)
	gone := func() {
		journal("quicksupport.disconnect", map[string]any{"file": file.Label, "seconds": int(time.Since(q.Since).Seconds())})
		changed()
		a.Log.Info("quick support computer disconnected", "host", q.Host, "file", file.Label)
	}
	defer func() {
		a.Hub.removeQS(q)
		if a.Hub.QS(q.ID) == nil { // not a connection that a newer one of the same run replaced
			end, done := context.WithTimeout(context.Background(), 4*time.Second)
			defer done()
			_ = a.DB.QSDisconnected(end, entry)
		}
		gone()
	}()
	for {
		// the program pings every few seconds: a computer that stops answering leaves the list soon
		env, err := read(45 * time.Second)
		if err != nil {
			return
		}
		switch env.Type {
		case protocol.TypeCmdResult, protocol.TypeStreamData, protocol.TypeStreamClose:
			c.deliver(ctx, env)
		case protocol.TypePing:
			if time.Since(seen) >= 30*time.Second { // should the server stop, the log knows until when the computer was there
				seen = time.Now()
				_ = a.DB.QSSeen(ctx, entry)
			}
			if c.send(ctx, protocol.TypePong, nil) != nil {
				return
			}
		}
	}
}

// ---- who may do what ----

// what a route of a Quick Support computer needs beyond the right to the computer
type qsNeed int

const (
	qsOpen  qsNeed = iota // nothing
	qsHold                // the Assistant of the computer open by the same operator: the person allowed that one, and nobody else
	qsFiles               // that, the switch of the person and their second yes: the terminal and the files
)

// qsRoutes are the routes of a server that a Quick Support computer takes. There is no list of its sessions of Windows: only the
// one of the person who started the program is shown.
var qsRoutes = map[string]qsNeed{
	"GET /api/servers/{id}": qsOpen, // what the windows of the application read first (a record made on the spot)

	"GET /api/servers/{id}/assistant":          qsOpen,
	"GET /api/servers/{id}/assistant/settings": qsOpen,
	"PUT /api/servers/{id}/assistant/settings": qsOpen,
	"POST /api/servers/{id}/qs/access":         qsHold, // asks the person for the terminal and the files

	"GET /api/servers/{id}/stream": qsFiles, // the terminal only (checked in streamWS)

	"GET /api/servers/{id}/files":           qsFiles,
	"GET /api/servers/{id}/files/content":   qsFiles,
	"PUT /api/servers/{id}/files/content":   qsFiles,
	"POST /api/servers/{id}/files/mkdir":    qsFiles,
	"POST /api/servers/{id}/files/create":   qsFiles,
	"POST /api/servers/{id}/files/rename":   qsFiles,
	"GET /api/servers/{id}/files/stat":      qsFiles,
	"GET /api/servers/{id}/files/du":        qsFiles,
	"POST /api/servers/{id}/files/copy":     qsFiles,
	"POST /api/servers/{id}/files/move":     qsFiles,
	"GET /api/servers/{id}/files/zip":       qsFiles,
	"POST /api/servers/{id}/files/compress": qsFiles,
	"POST /api/servers/{id}/files/extract":  qsFiles,
	"POST /api/servers/{id}/files/delete":   qsFiles,
	"GET /api/servers/{id}/files/download":  qsFiles,
	"POST /api/servers/{id}/files/upload":   qsFiles,

	"GET /api/servers/{id}/processes":             qsHold,
	"POST /api/servers/{id}/processes/{pid}/kill": qsHold,
	"GET /api/servers/{id}/services":              qsHold,
	"GET /api/servers/{id}/services-ignored":      qsHold,
	"GET /api/servers/{id}/services/{unit}/info":  qsHold,
}

type qsKey struct{}

// qsOf is the Quick Support computer a request is about, set by guardQS.
func qsOf(r *http.Request) *QSComputer {
	c, _ := r.Context().Value(qsKey{}).(*QSComputer)
	return c
}

// qsOfPath finds the Quick Support computer of a route of a server.
func (a *Admin) qsOfPath(r *http.Request) *QSComputer {
	if a.Hub == nil || !strings.Contains(r.Pattern, " /api/servers/{id}") {
		return nil
	}
	return a.Hub.QS(r.PathValue("id"))
}

// qsPermitted reports whether a user may reach a computer: an administrator, or an operator with the right "quicksupport" and a
// tag of its file.
func (a *Admin) qsPermitted(ctx context.Context, userID int64, role string, c *QSComputer) bool {
	switch role {
	case store.RoleAdmin:
		return true
	case store.RoleOperator:
		ok, err := a.DB.QSAllowed(ctx, userID, c.FileID)
		return err == nil && ok
	}
	return false
}

func (a *Admin) guardQS(w http.ResponseWriter, r *http.Request, u *store.User, c *QSComputer, next func(http.ResponseWriter, *http.Request, *store.User)) {
	if !a.qsPermitted(r.Context(), u.ID, u.Role, c) {
		jsonErr(w, http.StatusNotFound, "server not found") // what a user may not see does not exist for them
		return
	}
	need, allowed := qsRoutes[r.Pattern]
	if !allowed || c.android() && need == qsHold { // a phone has no processes, services or files to ask about
		jsonErr(w, http.StatusNotFound, "not available on a Quick Support computer")
		return
	}
	if need != qsOpen && !a.qsHeld(c.ID, u.ID) {
		jsonErr(w, http.StatusForbidden, "open the Assistant of this computer first")
		return
	}
	if need == qsFiles && !c.FilesTerminal {
		jsonErr(w, http.StatusForbidden, qsFilesOff)
		return
	}
	if need == qsFiles && !a.qsGranted(c.ID, u.ID) {
		jsonErr(w, http.StatusForbidden, qsNotGranted)
		return
	}
	next(w, r.WithContext(context.WithValue(r.Context(), qsKey{}, c)), u)
}

// mayOpen is the lease check of a connection to what the path names: a server, or a Quick Support computer.
func (a *Admin) mayOpen(r *http.Request, userID int64, id, module string) func(context.Context) bool {
	c := qsOf(r)
	if c == nil {
		return a.mayStream(userID, id, module)
	}
	assistant := module == "assistant" || module == "assistant_view"
	return func(ctx context.Context) bool {
		cur := a.Hub.QS(c.ID)
		if cur == nil {
			return false
		}
		role, err := a.DB.RoleOf(ctx, userID)
		if err != nil {
			return true
		}
		if !a.qsPermitted(ctx, userID, role, cur) {
			return false
		}
		// every other stream of these computers is the terminal
		return assistant || a.qsHeld(c.ID, userID) && a.qsGranted(c.ID, userID)
	}
}

// recheckQS checks every open connection to a Quick Support computer now: a right or a tag that was taken away ends it at once.
func (a *Admin) recheckQS() {
	a.leases.mu.Lock()
	var open []*lease
	for l := range a.leases.m {
		if l.qs {
			open = append(open, l)
		}
	}
	a.leases.mu.Unlock()
	for _, l := range open {
		if !a.leaseHolds(l, l.still) {
			l.cancel()
		}
	}
}

// qsHoldStart gives the files and the terminal of a computer to the operator who opens its Assistant.
func (a *Admin) qsHoldStart(id string, userID int64, resume string) {
	a.Hub.mu.Lock()
	defer a.Hub.mu.Unlock()
	if c := a.Hub.qs[id]; c != nil {
		// another operator, another window of the same one, or the same after the grace: the program has forgotten its yes, so
		// has the server
		if c.holder != userID || c.holds == 0 && (!time.Now().Before(c.holdTill) || c.resume != "" && c.resume != resume) {
			c.holder, c.holds, c.granted = userID, 0, 0
		}
		c.resume = resume
		c.holds++
		if a.Live != nil {
			a.Live.Publish("quicksupport", map[string]any{})
		}
	}
}

// qsHoldEnd closes one Assistant of the holder. cut: it was refused or ended, there is no grace; otherwise the holder keeps the
// computer for stay. moved: the next window of the holder takes it over.
func (a *Admin) qsHoldEnd(id string, userID int64, cut, moved bool, stay time.Duration) {
	a.Hub.mu.Lock()
	c := a.Hub.qs[id]
	if c != nil && c.holder == userID {
		c.holds = max(c.holds-1, 0)
		c.holdTill = time.Now().Add(stay)
		if moved {
			c.resume = ""
		}
		if cut {
			c.holder, c.holds, c.holdTill, c.granted = 0, 0, time.Time{}, 0
		}
	}
	a.Hub.mu.Unlock()
	if a.Live != nil {
		a.Live.Publish("quicksupport", map[string]any{})
	}
}

// qsHeld reports whether the operator holds the computer now.
func (a *Admin) qsHeld(id string, userID int64) bool {
	a.Hub.mu.RLock()
	defer a.Hub.mu.RUnlock()
	c := a.Hub.qs[id]
	return c != nil && c.holder == userID && (c.holds > 0 || time.Now().Before(c.holdTill))
}

const (
	qsFilesOff   = "the terminal and the files are switched off on this computer"
	qsNotGranted = "the person at the computer has not allowed the terminal and the files"
)

// qsGranted reports whether the person allowed the operator the terminal and the files.
func (a *Admin) qsGranted(id string, userID int64) bool {
	a.Hub.mu.RLock()
	defer a.Hub.mu.RUnlock()
	c := a.Hub.qs[id]
	return c != nil && c.granted == userID
}

// qsAccess asks the person at the computer to let the operator open the terminal and the files. The program is always asked: it
// is the one that remembers a yes (and answers at once while it does), so a yes the person took back never lives on here. The
// server keeps a note of the last answer to guard its routes.
func (a *Admin) qsAccess(w http.ResponseWriter, r *http.Request, u *store.User) {
	c := qsOf(r)
	if c == nil {
		jsonErr(w, http.StatusNotFound, "not a Quick Support computer")
		return
	}
	if !c.FilesTerminal {
		jsonErr(w, http.StatusForbidden, qsFilesOff)
		return
	}
	known := a.qsGranted(c.ID, u.ID)
	raw, err := a.Hub.Call(r.Context(), c.ID, "qs", "access", map[string]any{"operator": map[string]any{"id": u.ID, "name": a.DB.UserName(r.Context(), u.ID)}}, false, qsAskTime)
	var res struct {
		Allowed bool `json:"allowed"`
	}
	if err == nil {
		err = json.Unmarshal(raw, &res)
	}
	allowed := err == nil && res.Allowed
	a.Hub.mu.Lock()
	// only while the operator still holds the computer: the connection may have ended while the person was deciding
	if cur := a.Hub.qs[c.ID]; cur != nil && cur.holder == u.ID {
		cur.granted = 0
		if allowed {
			cur.granted = u.ID
		}
	}
	a.Hub.mu.Unlock()
	switch { // a yes that was known already is not a new line of the audit log
	case err != nil:
		a.audit(r, u, "quicksupport.access", "quicksupport", c.ID, c.Host, "failed", nil)
		callErr(w, err)
		return
	case !res.Allowed:
		a.audit(r, u, "quicksupport.access", "quicksupport", c.ID, c.Host, "denied", nil)
	case !known:
		a.audit(r, u, "quicksupport.access", "quicksupport", c.ID, c.Host, "ok", nil)
	}
	writeJSON(w, http.StatusOK, map[string]bool{"allowed": allowed && a.qsGranted(c.ID, u.ID)})
}

// assistSettingsOf are the picture settings of what the path names: stored for a server, kept in memory for a Quick Support computer.
func (a *Admin) assistSettingsOf(r *http.Request, id string) (assist.Settings, error) {
	if c := qsOf(r); c != nil {
		a.Hub.mu.RLock()
		defer a.Hub.mu.RUnlock()
		return c.settings, nil
	}
	return a.DB.AssistantSettings(r.Context(), id)
}

func (a *Admin) setAssistSettingsOf(r *http.Request, id string, set assist.Settings) error {
	if c := qsOf(r); c != nil {
		a.Hub.mu.Lock()
		defer a.Hub.mu.Unlock()
		c.settings = set
		return nil
	}
	return a.DB.SetAssistantSettings(r.Context(), id, set)
}
