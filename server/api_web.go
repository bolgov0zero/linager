package server

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/coder/websocket"

	"github.com/bolgov0zero/linager/internal/protocol"
	"github.com/bolgov0zero/linager/server/store"
)

// Web resources: a web interface that only a server can reach is opened through the intermediary of that server. The address
// lives here, in the record of the resource; the application asks the server for a tunnel to a resource and never names an
// address itself. Only administrators add, change and remove resources. An operator opens the resources it was given one
// by one: the access to a server does not give the access to its resources.

const (
	maxWebName      = 40
	maxWebResources = 500
	maxAllowLines   = 100
	maxAllowLine    = 200
	webCheckEvery   = time.Minute
	webCheckWorkers = 8
	webCheckTimeout = 20 * time.Second
	// webTunnelLimit is how many tunnels one resource may have open at once (a page uses a handful of connections)
	webTunnelLimit = 40
)

// webIcons is the pack of the icons a resource can choose (Lucide names).
var webIcons = []string{
	"globe", "activity", "gauge", "chart-line", "database", "hard-drive", "server", "container", "box", "blocks",
	"git-branch", "bug", "router", "network", "radio", "cctv", "printer", "house", "shield-check", "lock",
	"scroll-text", "wrench", "cloud", "bot", "mail", "camera", "video", "shield", "laptop", "monitor-cog",
	"store", "book-open", "calendar", "chart-bar", "chart-pie", "code", "users", "user", "tv", "speaker",
	"music", "thermometer", "zap", "battery-charging", "plug", "usb", "bluetooth", "antenna", "radio-tower", "satellite-dish",
	"workflow", "git-merge", "package", "truck", "newspaper", "map", "lightbulb", "fan", "flame", "droplets",
	"sun", "moon", "alarm-clock", "fingerprint-pattern", "scan-line", "qr-code", "cable", "server-cog", "database-backup", "cloud-upload",
	"cloud-cog", "folder-open", "files", "table", "layout-dashboard", "ticket", "message-square", "phone", "headphones", "gamepad-2",
	"building-2", "factory", "warehouse", "microchip", "circuit-board", "boxes", "puzzle", "rocket", "flask-conical", "brain",
	"sparkles",
}

// webView is a resource as the application sees it. The state is what the person sees: "off" when the intermediary of the
// server is off or the server is offline (nothing can be checked), else the last check.
type webView struct {
	ID         int64      `json:"id"`
	Name       string     `json:"name"`
	Icon       string     `json:"icon"`
	Address    string     `json:"address"`
	ServerID   string     `json:"server_id"`
	Kind       string     `json:"kind"` // web or tcp
	LocalPort  int        `json:"local_port"`
	TLSMode    string     `json:"tls_mode"` // off, pin or verify: how the certificate of an https address is judged
	TLSPin     string     `json:"tls_pin"`
	ServerName string     `json:"server_name"`
	GroupID    *int64     `json:"group_id"`     // the folder it stands in
	OwnGroupID *int64     `json:"own_group_id"` // the folder that was chosen for it; null: it follows its server
	Online     bool       `json:"online"`
	ProxyOn    bool       `json:"proxy_on"`
	Favorite   bool       `json:"favorite"`
	State      string     `json:"state"` // ok, warn, crit, unknown, off
	Code       *int       `json:"code"`
	Text       string     `json:"text"`
	MS         *int       `json:"ms"`
	CheckedAt  *time.Time `json:"checked_at"`
	Access     []int64    `json:"access"` // for administrators; operators get an empty list
}

func (a *Admin) webViewOf(w *store.WebResource, u *store.User) webView {
	online := a.Hub.Online(w.ServerID)
	state := w.Check.State
	if !w.ProxyOn || !online {
		state = "off"
	}
	v := webView{ID: w.ID, Name: w.Name, Icon: w.Icon, Address: w.Address, Kind: w.Kind, LocalPort: w.LocalPort, TLSMode: w.TLSMode, TLSPin: w.TLSPin, ServerID: w.ServerID, ServerName: w.ServerName, GroupID: w.GroupID, OwnGroupID: w.OwnGroup,
		Online: online, ProxyOn: w.ProxyOn, Favorite: w.Favorite, State: state, Code: w.Check.Code, Text: w.Check.Text, MS: w.Check.MS, CheckedAt: w.Check.At, Access: []int64{}}
	if u.Role == store.RoleAdmin && w.Access != nil {
		v.Access = w.Access
	}
	return v
}

func webID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id < 1 {
		jsonErr(w, http.StatusNotFound, "resource not found")
		return 0, false
	}
	return id, true
}

// webFor loads the resource of the path for a user; one the user may not open does not exist for them.
func (a *Admin) webFor(w http.ResponseWriter, r *http.Request, u *store.User) *store.WebResource {
	id, ok := webID(w, r)
	if !ok {
		return nil
	}
	res, err := a.DB.WebResourceFor(r.Context(), id, u.ID, u.Role)
	if err != nil {
		jsonErr(w, http.StatusNotFound, "resource not found")
		return nil
	}
	return res
}

func (a *Admin) webList(w http.ResponseWriter, r *http.Request, u *store.User) {
	list, err := a.DB.WebResources(r.Context(), u.ID, u.Role)
	if err != nil {
		jsonErr(w, http.StatusInternalServerError, "internal error")
		return
	}
	// An application that does not know TCP resources would show one as a page: it gets them only when it asks.
	tcp := slices.Contains(strings.Split(r.URL.Query().Get("kinds"), ","), protocol.KindTCP)
	out := make([]webView, 0, len(list))
	for _, x := range list {
		if x.Kind == protocol.KindTCP && !tcp {
			continue
		}
		out = append(out, a.webViewOf(x, u))
	}
	writeJSON(w, http.StatusOK, out)
}

type webInput struct {
	Name     string `json:"name"`
	Icon     string `json:"icon"`
	ServerID string `json:"server_id"`
	Address  string `json:"address"`
	// Access are the operators who may open the resource; left out, a resource that is saved again keeps them (the application gives the
	// access in the window of a user).
	Access []int64 `json:"access"`
	// Kind is "web" (the default) or "tcp"; a resource keeps the kind it was made with.
	Kind      string `json:"kind"`
	LocalPort int    `json:"local_port"`
	// Folder is the folder of the resource: a number, or null for the folder of its server; left out, a new resource follows its server and
	// a resource that is saved again keeps its folder.
	Folder json.RawMessage `json:"folder"`
	// TLSMode and TLSPin say how the certificate of an https address is judged (see store.WebResource). Left out, a new resource pins the
	// certificate that its address shows now, and a resource that is saved again keeps what it had.
	TLSMode string `json:"tls_mode"`
	TLSPin  string `json:"tls_pin"`
}

// parseFolder reads the folder of a resource: null is the folder of its server, a positive number a folder.
func parseFolder(raw json.RawMessage) (*int64, bool) {
	var v *int64
	if err := json.Unmarshal(raw, &v); err != nil || (v != nil && *v < 1) {
		return nil, false
	}
	return v, true
}

// webMove puts a resource into a folder, or back to the folder of its server (an administrator; the folders only order the list).
func (a *Admin) webMove(w http.ResponseWriter, r *http.Request, u *store.User) {
	id, ok := webID(w, r)
	if !ok {
		return
	}
	var in struct {
		Folder json.RawMessage `json:"folder"`
	}
	if !decode(w, r, &in) {
		return
	}
	folder, ok := parseFolder(in.Folder)
	if !ok {
		jsonErr(w, http.StatusUnprocessableEntity, "invalid folder")
		return
	}
	old, err := a.DB.WebResourceFor(r.Context(), id, u.ID, u.Role)
	if err != nil {
		jsonErr(w, http.StatusNotFound, "resource not found")
		return
	}
	if err := a.DB.SetWebFolder(r.Context(), id, folder); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			jsonErr(w, http.StatusNotFound, "folder not found")
		} else {
			jsonErr(w, http.StatusInternalServerError, "internal error")
		}
		return
	}
	var to any
	if folder != nil {
		to = *folder
	}
	a.audit(r, u, "web.move", "web", strconv.FormatInt(id, 10), old.Name, "ok", map[string]any{"to": to})
	a.webReply(w, r, u, id, http.StatusOK)
}

// certPinRe is the fingerprint of a certificate as the application shows it: SHA256: and the base64 of 32 bytes without the padding.
var certPinRe = regexp.MustCompile(`^SHA256:[A-Za-z0-9+/]{43}$`)

// webValidate checks what an administrator typed and returns the resource to store; it writes the error itself.
func (a *Admin) webValidate(w http.ResponseWriter, r *http.Request, in webInput, old *store.WebResource) (*store.WebResource, bool) {
	name := strings.TrimSpace(in.Name)
	if name == "" || utf8.RuneCountInString(name) > maxWebName || strings.IndexFunc(name, unicode.IsControl) >= 0 {
		jsonErr(w, http.StatusUnprocessableEntity, "invalid name")
		return nil, false
	}
	kind := in.Kind
	if old != nil {
		if kind != "" && kind != old.Kind {
			jsonErr(w, http.StatusUnprocessableEntity, "the kind of a resource cannot be changed")
			return nil, false
		}
		kind = old.Kind
	}
	if kind == "" {
		kind = protocol.KindWeb
	}
	if kind != protocol.KindWeb && kind != protocol.KindTCP {
		jsonErr(w, http.StatusUnprocessableEntity, "invalid kind")
		return nil, false
	}
	if in.LocalPort < 0 || in.LocalPort > 65535 || (kind == protocol.KindWeb && in.LocalPort != 0) {
		jsonErr(w, http.StatusUnprocessableEntity, "invalid local port")
		return nil, false
	}
	icon := in.Icon
	if icon == "" {
		icon = "globe"
		if kind == protocol.KindTCP {
			icon = "cable"
		}
	}
	if !slices.Contains(webIcons, icon) {
		jsonErr(w, http.StatusUnprocessableEntity, "unknown icon")
		return nil, false
	}
	clean, _, _, err := parseResourceAddress(kind, in.Address)
	if err != nil {
		jsonErr(w, http.StatusUnprocessableEntity, "invalid address")
		return nil, false
	}
	s, err := a.DB.ServerByID(r.Context(), in.ServerID)
	if err != nil {
		jsonErr(w, http.StatusUnprocessableEntity, "server not found")
		return nil, false
	}
	if on, _, err := a.DB.ServerProxy(r.Context(), s.ID); err != nil || !on {
		jsonErr(w, http.StatusUnprocessableEntity, "proxy_off")
		return nil, false
	}
	given := in.Access
	if given == nil && old != nil {
		given = old.Access
	}
	ops, err := a.DB.OperatorIDs(r.Context(), given)
	if err != nil {
		jsonErr(w, http.StatusInternalServerError, "internal error")
		return nil, false
	}
	res := &store.WebResource{ServerID: s.ID, ServerName: s.Name, Name: name, Icon: icon, Address: clean, Access: ops, Kind: kind, LocalPort: in.LocalPort}
	if old != nil {
		res.OwnGroup = old.OwnGroup
	}
	if len(in.Folder) > 0 {
		folder, ok := parseFolder(in.Folder)
		if !ok {
			jsonErr(w, http.StatusUnprocessableEntity, "invalid folder")
			return nil, false
		}
		if folder != nil {
			if _, err := a.DB.GroupName(r.Context(), *folder); err != nil {
				jsonErr(w, http.StatusUnprocessableEntity, "folder not found")
				return nil, false
			}
		}
		res.OwnGroup = folder
	}
	if !a.webTLS(w, r, in, old, res) {
		return nil, false
	}
	return res, true
}

// webTLS decides how the certificate of the resource is judged. An address with http has none. For https the administrator chooses: with
// nothing said, a resource that is saved again keeps its mode and its fingerprint while the address stays, and any other starts as "pin",
// the fingerprint being the one that the agent reads from the address now. Nothing is accepted behind the back of the administrator for a
// resource that has already been given a fingerprint, and a fingerprint that is typed is checked for its form.
func (a *Admin) webTLS(w http.ResponseWriter, r *http.Request, in webInput, old *store.WebResource, res *store.WebResource) bool {
	res.TLSMode = protocol.TLSOff
	if !strings.HasPrefix(res.Address, "https://") {
		return true
	}
	same := old != nil && old.Address == res.Address && old.ServerID == res.ServerID
	mode := in.TLSMode
	switch {
	case mode == "" && same:
		mode = old.TLSMode
	case mode == "":
		mode = protocol.TLSPin
	case !protocol.ValidTLSMode(mode):
		jsonErr(w, http.StatusUnprocessableEntity, "invalid tls_mode")
		return false
	}
	res.TLSMode = mode
	if mode != protocol.TLSPin {
		return true
	}
	pin := strings.TrimSpace(in.TLSPin)
	switch {
	case pin == "" && same && old.TLSMode == protocol.TLSPin:
		pin = old.TLSPin
	case pin == "":
		_, allow, _ := a.DB.ServerProxy(r.Context(), res.ServerID)
		_, cert, offline := a.runCheck(r.Context(), res.ServerID, res.Address, allow, "", "")
		switch {
		case offline:
			jsonErr(w, http.StatusServiceUnavailable, "agent is offline")
			return false
		case cert == nil:
			jsonErr(w, http.StatusUnprocessableEntity, "cert_unreadable")
			return false
		}
		pin = cert.Pin
	}
	if !certPinRe.MatchString(pin) {
		jsonErr(w, http.StatusUnprocessableEntity, "invalid tls_pin")
		return false
	}
	res.TLSPin = pin
	return true
}

// parseResourceAddress checks the address of a resource of a kind.
func parseResourceAddress(kind, raw string) (clean, host string, port int, err error) {
	if kind == protocol.KindTCP {
		return protocol.ParseTCPAddress(raw)
	}
	return protocol.ParseWebAddress(raw)
}

func (a *Admin) webCreate(w http.ResponseWriter, r *http.Request, u *store.User) {
	var in webInput
	if !decode(w, r, &in) {
		return
	}
	if n := len(must(a.DB.WebResources(r.Context(), u.ID, store.RoleAdmin))); n >= maxWebResources {
		jsonErr(w, http.StatusUnprocessableEntity, "too many resources")
		return
	}
	res, ok := a.webValidate(w, r, in, nil)
	if !ok {
		return
	}
	id, err := a.DB.CreateWebResource(r.Context(), res)
	if err != nil {
		jsonErr(w, http.StatusInternalServerError, "internal error")
		return
	}
	res.ID = id
	a.audit(r, u, "web.create", "web", strconv.FormatInt(id, 10), res.Name, "ok", map[string]any{"server": res.ServerName, "address": res.Address, "kind": res.Kind, "operators": len(res.Access), "tls": res.TLSMode, "pin": res.TLSPin})
	a.Live.Publish("web", map[string]any{}) // the lists of the clients follow: what was given or taken away shows at once
	a.checkLater(id)
	a.webReply(w, r, u, id, http.StatusOK)
}

func (a *Admin) webUpdate(w http.ResponseWriter, r *http.Request, u *store.User) {
	id, ok := webID(w, r)
	if !ok {
		return
	}
	old, err := a.DB.WebResourceFor(r.Context(), id, u.ID, u.Role)
	if err != nil {
		jsonErr(w, http.StatusNotFound, "resource not found")
		return
	}
	var in webInput
	if !decode(w, r, &in) {
		return
	}
	res, ok := a.webValidate(w, r, in, old)
	if !ok {
		return
	}
	res.ID = id
	if err := a.DB.UpdateWebResource(r.Context(), res); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			jsonErr(w, http.StatusNotFound, "resource not found")
		} else {
			jsonErr(w, http.StatusInternalServerError, "internal error")
		}
		return
	}
	a.audit(r, u, "web.update", "web", strconv.FormatInt(id, 10), res.Name, "ok", map[string]any{"was": old.Name, "server": res.ServerName, "address": res.Address, "operators": len(res.Access),
		"tls": res.TLSMode, "pin": res.TLSPin, "was_tls": old.TLSMode, "was_pin": old.TLSPin})
	a.Live.Publish("web", map[string]any{}) // the lists of the clients follow: what was given or taken away shows at once
	if old.Address != res.Address || old.ServerID != res.ServerID || old.TLSMode != res.TLSMode || old.TLSPin != res.TLSPin {
		a.checkLater(id)
	}
	a.webReply(w, r, u, id, http.StatusOK)
}

func (a *Admin) webDelete(w http.ResponseWriter, r *http.Request, u *store.User) {
	id, ok := webID(w, r)
	if !ok {
		return
	}
	old, err := a.DB.WebResourceFor(r.Context(), id, u.ID, u.Role)
	if err != nil {
		jsonErr(w, http.StatusNotFound, "resource not found")
		return
	}
	if err := a.DB.DeleteWebResource(r.Context(), id); err != nil {
		jsonErr(w, http.StatusNotFound, "resource not found")
		return
	}
	a.audit(r, u, "web.delete", "web", strconv.FormatInt(id, 10), old.Name, "ok", map[string]any{"server": old.ServerName, "address": old.Address})
	a.Live.Publish("web", map[string]any{}) // the lists of the clients follow: what was given or taken away shows at once
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (a *Admin) webReply(w http.ResponseWriter, r *http.Request, u *store.User, id int64, code int) {
	res, err := a.DB.WebResourceFor(r.Context(), id, u.ID, u.Role)
	if err != nil {
		jsonErr(w, http.StatusNotFound, "resource not found")
		return
	}
	writeJSON(w, code, a.webViewOf(res, u))
}

// webFavorite marks or unmarks a resource for the user: the own display data, so it is not written to the audit.
func (a *Admin) webFavorite(on bool) func(http.ResponseWriter, *http.Request, *store.User) {
	return func(w http.ResponseWriter, r *http.Request, u *store.User) {
		res := a.webFor(w, r, u)
		if res == nil {
			return
		}
		if err := a.DB.SetWebFavorite(r.Context(), u.ID, res.ID, on); err != nil {
			jsonErr(w, http.StatusInternalServerError, "internal error")
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"id": res.ID, "favorite": on})
	}
}

// webOpen is called by the application when the person opens a resource: it is what the journal records (every connection
// of a page would fill it), and it answers with the resource and whether it can be opened now.
func (a *Admin) webOpen(w http.ResponseWriter, r *http.Request, u *store.User) {
	res := a.webFor(w, r, u)
	if res == nil {
		return
	}
	a.audit(r, u, "web.open", "web", strconv.FormatInt(res.ID, 10), res.Name, "ok", map[string]any{"server": res.ServerName, "address": res.Address})
	if res.Kind == protocol.KindTCP {
		a.tcpUse.start(u.ID, res.ID)
	}
	writeJSON(w, http.StatusOK, a.webViewOf(res, u))
}

// ---- the check ----

// errText names why a check had no answer: the words of the agent, or a short word for the connection.
func checkErrText(err error) string {
	var ae *AgentError
	switch {
	case errors.Is(err, ErrCallTimeout):
		return "timeout"
	case errors.As(err, &ae) && ae.Msg == protocol.ErrModuleDisabled:
		return "no_module"
	case errors.As(err, &ae):
		return ae.Msg
	}
	return "unreachable"
}

// runCheck asks the agent of a server to GET an address; offline is true when nothing could be asked (the result is not kept).
// For an https address the certificate it showed comes back too (nil when it showed none or the check failed); tlsMode and tlsPin are how
// the agent judges it ("" reads it and accepts whatever it is: the dialog of a resource asks for that).
func (a *Admin) runCheck(ctx context.Context, serverID, address, allow, tlsMode, tlsPin string) (c store.WebCheck, cert *protocol.ProxyCert, offline bool) {
	ctx, cancel := context.WithTimeout(ctx, webCheckTimeout)
	defer cancel()
	raw, err := a.Hub.Call(ctx, serverID, "proxy", "check", protocol.ProxyCheck{URL: address, Allow: protocol.SplitAllow(allow), TLSMode: tlsMode, TLSPin: tlsPin}, false, webCheckTimeout)
	if err != nil {
		if errors.Is(err, ErrOffline) || errors.Is(err, ErrAgentDisconect) || errors.Is(err, context.Canceled) {
			return store.WebCheck{}, nil, true
		}
		return store.WebCheck{State: "crit", Text: checkErrText(err)}, nil, false
	}
	var res protocol.ProxyCheckResult
	if json.Unmarshal(raw, &res) != nil {
		return store.WebCheck{State: "crit", Text: "unreachable"}, nil, false
	}
	state := "ok"
	if res.Code < 200 || res.Code >= 400 {
		state = "warn"
	}
	text := strings.TrimSpace(strconv.Itoa(res.Code) + " " + res.Status)
	return store.WebCheck{State: state, Code: &res.Code, Text: text, MS: &res.MS}, res.Cert, false
}

// runDial asks the agent of a server whether a TCP address accepts a connection; offline is as in runCheck.
func (a *Admin) runDial(ctx context.Context, serverID, address, allow string) (c store.WebCheck, offline bool) {
	_, host, port, err := protocol.ParseTCPAddress(address)
	if err != nil {
		return store.WebCheck{State: "crit", Text: "unreachable"}, false
	}
	ctx, cancel := context.WithTimeout(ctx, webCheckTimeout)
	defer cancel()
	raw, err := a.Hub.Call(ctx, serverID, "proxy", "dial", protocol.ProxyDial{Host: host, Port: port, Allow: protocol.SplitAllow(allow)}, false, webCheckTimeout)
	if err != nil {
		if errors.Is(err, ErrOffline) || errors.Is(err, ErrAgentDisconect) || errors.Is(err, context.Canceled) {
			return store.WebCheck{}, true
		}
		text := checkErrText(err)
		if text == "no_module" { // an agent from before TCP resources does not know the command
			text = "agent_old"
		}
		return store.WebCheck{State: "crit", Text: text}, false
	}
	var res protocol.ProxyDialResult
	if json.Unmarshal(raw, &res) != nil {
		return store.WebCheck{State: "crit", Text: "unreachable"}, false
	}
	return store.WebCheck{State: "ok", Text: "connected", MS: &res.MS}, false
}

// checkResource checks one resource and keeps the answer.
func (a *Admin) checkResource(ctx context.Context, t store.WebTarget) {
	var c store.WebCheck
	var offline bool
	if t.Kind == protocol.KindTCP {
		c, offline = a.runDial(ctx, t.ServerID, t.Address, t.Allow)
	} else {
		c, _, offline = a.runCheck(ctx, t.ServerID, t.Address, t.Allow, t.TLSMode, t.TLSPin)
	}
	if offline {
		return
	}
	if err := a.DB.SetWebCheck(ctx, t.ID, c); err != nil {
		a.Log.Warn("keep the check of a web resource", "err", err)
	}
}

// checkLater checks a new or changed resource in the background.
func (a *Admin) checkLater(id int64) {
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), webCheckTimeout+5*time.Second)
		defer cancel()
		targets, err := a.DB.WebTargets(ctx)
		if err != nil {
			return
		}
		for _, t := range targets {
			if t.ID == id {
				a.checkResource(ctx, t)
			}
		}
	}()
}

// checkAll checks the resources of the list (nil: every one whose server has the intermediary on) with a few at a time.
func (a *Admin) checkAll(ctx context.Context, only map[int64]bool) {
	targets, err := a.DB.WebTargets(ctx)
	if err != nil {
		return
	}
	sem := make(chan struct{}, webCheckWorkers)
	var wg sync.WaitGroup
	for _, t := range targets {
		if only != nil && !only[t.ID] {
			continue
		}
		if !a.Hub.Online(t.ServerID) {
			continue
		}
		sem <- struct{}{}
		wg.Add(1)
		go func() {
			defer func() { <-sem; wg.Done() }()
			a.checkResource(ctx, t)
		}()
	}
	wg.Wait()
}

// RunWebChecks checks the resources once a minute until ctx ends.
func (a *Admin) RunWebChecks(ctx context.Context) {
	t := time.NewTicker(webCheckEvery)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return
	case <-time.After(15 * time.Second):
	}
	for {
		a.checkAll(ctx, nil)
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}

// webCheckNow checks the resources the user may open and returns the list (the button "Check").
func (a *Admin) webCheckNow(w http.ResponseWriter, r *http.Request, u *store.User) {
	list, err := a.DB.WebResources(r.Context(), u.ID, u.Role)
	if err != nil {
		jsonErr(w, http.StatusInternalServerError, "internal error")
		return
	}
	only := map[int64]bool{}
	for _, x := range list {
		only[x.ID] = true
	}
	a.checkAll(r.Context(), only)
	a.webList(w, r, u)
}

// webCheckOne checks one resource the user may open.
func (a *Admin) webCheckOne(w http.ResponseWriter, r *http.Request, u *store.User) {
	res := a.webFor(w, r, u)
	if res == nil {
		return
	}
	if res.ProxyOn && a.Hub.Online(res.ServerID) {
		_, allow, _ := a.DB.ServerProxy(r.Context(), res.ServerID)
		a.checkResource(r.Context(), store.WebTarget{ID: res.ID, ServerID: res.ServerID, Address: res.Address, Allow: allow, TLSMode: res.TLSMode, TLSPin: res.TLSPin, Kind: res.Kind})
	}
	a.webReply(w, r, u, res.ID, http.StatusOK)
}

// webProbe checks an address that is not saved yet: the button "Check" of the dialog of a resource (administrators).
func (a *Admin) webProbe(w http.ResponseWriter, r *http.Request, _ *store.User) {
	var in struct {
		ServerID string `json:"server_id"`
		Address  string `json:"address"`
		Kind     string `json:"kind"`
	}
	if !decode(w, r, &in) {
		return
	}
	clean, _, _, err := parseResourceAddress(in.Kind, in.Address)
	if err != nil {
		jsonErr(w, http.StatusUnprocessableEntity, "invalid address")
		return
	}
	on, allow, err := a.DB.ServerProxy(r.Context(), in.ServerID)
	if err != nil {
		jsonErr(w, http.StatusUnprocessableEntity, "server not found")
		return
	}
	if !on {
		jsonErr(w, http.StatusUnprocessableEntity, "proxy_off")
		return
	}
	var c store.WebCheck
	var cert *protocol.ProxyCert
	var offline bool
	if in.Kind == protocol.KindTCP {
		c, offline = a.runDial(r.Context(), in.ServerID, clean, allow)
	} else {
		c, cert, offline = a.runCheck(r.Context(), in.ServerID, clean, allow, "", "")
	}
	if offline {
		jsonErr(w, http.StatusServiceUnavailable, "agent is offline")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"state": c.State, "code": c.Code, "text": c.Text, "ms": c.MS, "cert": cert})
}

// ---- the tunnel ----

// webTunnelSlot counts the open tunnels of a resource; delta +1 reserves, -1 releases.
func (a *Admin) webTunnelSlot(id int64, delta int) bool {
	a.termMu.Lock()
	defer a.termMu.Unlock()
	if a.tunnels == nil {
		a.tunnels = map[int64]int{}
	}
	if delta > 0 {
		if a.tunnels[id] >= webTunnelLimit {
			return false
		}
		a.tunnels[id]++
		return true
	}
	if a.tunnels[id] > 0 {
		a.tunnels[id]--
	}
	return true
}

// webTunnel is one TCP connection to the address of a resource, carried over a WebSocket (binary messages): the application
// opens one for every connection a page makes. The address is the one of the record of the resource, never one that came
// with the request.
func (a *Admin) webTunnel(w http.ResponseWriter, r *http.Request, u *store.User) {
	res := a.webFor(w, r, u)
	if res == nil {
		return
	}
	if !res.ProxyOn {
		jsonErr(w, http.StatusConflict, "proxy_off")
		return
	}
	if !a.Hub.Online(res.ServerID) {
		jsonErr(w, http.StatusServiceUnavailable, "agent is offline")
		return
	}
	_, host, port, err := parseResourceAddress(res.Kind, res.Address)
	if err != nil {
		jsonErr(w, http.StatusInternalServerError, "internal error")
		return
	}
	_, allow, _ := a.DB.ServerProxy(r.Context(), res.ServerID)
	if !a.webTunnelSlot(res.ID, +1) {
		jsonErr(w, http.StatusTooManyRequests, "too many connections")
		return
	}
	defer a.webTunnelSlot(res.ID, -1)
	ws, err := websocket.Accept(w, r, nil)
	if err != nil {
		return
	}
	defer func() { _ = ws.CloseNow() }()
	ws.SetReadLimit(1 << 20)
	ctx, cancel := context.WithCancel(context.WithoutCancel(r.Context()))
	defer cancel()
	defer a.hold(r, u, cancel, a.mayWeb(u.ID, res.ID))()
	sh, err := a.Hub.OpenStream(ctx, res.ServerID, "proxy", protocol.ProxyOpen{Host: host, Port: port, Allow: protocol.SplitAllow(allow)})
	if err != nil {
		_ = ws.Close(websocket.StatusInternalError, "cannot open the connection")
		return
	}
	defer sh.Close()
	var sent, received atomic.Int64
	if res.Kind == protocol.KindTCP {
		a.tcpUse.connect(u.ID, res.ID)
		defer func() { a.tcpUse.add(u.ID, res.ID, sent.Load(), received.Load()) }()
	}
	go func() { // application -> agent
		defer cancel()
		for {
			typ, b, err := ws.Read(ctx)
			if err != nil {
				return
			}
			if typ != websocket.MessageBinary {
				continue
			}
			sent.Add(int64(len(b)))
			for len(b) > 0 {
				n := min(len(b), 16<<10)
				if sh.Input(ctx, b[:n]) != nil {
					return
				}
				b = b[n:]
			}
		}
	}()
	for { // agent -> application
		select {
		case b := <-sh.Data:
			received.Add(int64(len(b)))
			if ws.Write(ctx, websocket.MessageBinary, b) != nil {
				return
			}
		case <-sh.Done():
			for { // what already arrived is still sent
				select {
				case b := <-sh.Data:
					_ = ws.Write(ctx, websocket.MessageBinary, b)
					continue
				default:
				}
				break
			}
			if reason := sh.Reason(); reason != "" {
				_ = ws.Close(websocket.StatusInternalError, truncate(reason, 120))
				return
			}
			_ = ws.Close(websocket.StatusNormalClosure, "")
			return
		case <-ctx.Done():
			return
		}
	}
}

// ---- the intermediary of a server ----

// serverProxySet turns the intermediary of a server on or off and sets its list of the allowed addresses (administrators).
func (a *Admin) serverProxySet(w http.ResponseWriter, r *http.Request, u *store.User) {
	var req struct {
		Enabled bool   `json:"enabled"`
		Allow   string `json:"allow"`
	}
	if !decode(w, r, &req) {
		return
	}
	s := a.serverOr404(w, r)
	if s == nil {
		return
	}
	lines := protocol.SplitAllow(req.Allow)
	if len(lines) > maxAllowLines {
		jsonErr(w, http.StatusUnprocessableEntity, "too many addresses in the list")
		return
	}
	for _, l := range lines {
		if len(l) > maxAllowLine || !protocol.ValidAllowEntry(l) {
			jsonErr(w, http.StatusUnprocessableEntity, "invalid entry: "+truncate(l, 60))
			return
		}
	}
	allow := strings.Join(lines, "\n")
	if err := a.DB.SetServerProxy(r.Context(), s.ID, req.Enabled, allow); err != nil {
		jsonErr(w, http.StatusNotFound, "server not found")
		return
	}
	a.audit(r, u, "server.proxy", "server", s.ID, s.Name, "ok", map[string]any{"enabled": req.Enabled, "allow": allow})
	if req.Enabled { // a new list may change what answers
		go func() { //nolint:gosec // detached from the request on purpose: the answer does not wait for the checks
			ctx, cancel := context.WithTimeout(context.Background(), 2*webCheckTimeout)
			defer cancel()
			a.checkAll(ctx, nil)
		}()
	}
	writeJSON(w, http.StatusOK, map[string]any{"enabled": req.Enabled, "allow": allow})
}

// must returns the list of a call that cannot fail in a way that matters here (a count).
func must[T any](v []T, _ error) []T { return v }
