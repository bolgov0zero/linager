package server

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/bolgov0zero/linager/internal/pki"
	"github.com/bolgov0zero/linager/internal/qsfile"
	"github.com/bolgov0zero/linager/server/store"
)

const maxQSLabel = 64

// qsProgramForTests replaces the program of the release in the tests, which have no release.
var qsProgramForTests func() ([]byte, error)

// SetQuickSupportProgram is that replacement for tests in other packages; call it before the server starts.
func SetQuickSupportProgram(f func() ([]byte, error)) { qsProgramForTests = f }

var qsAndroidForTests func() ([]byte, error)

// SetQuickSupportAndroid is the same replacement for the package for Android (and for a local server without a release).
func SetQuickSupportAndroid(f func() ([]byte, error)) { qsAndroidForTests = f }

// qsComputerView is a connected computer as the Console lists it.
type qsComputerView struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	User    string `json:"user"`
	OS      string `json:"os"`
	Version string `json:"version"`
	Address string `json:"address"`
	// FilesTerminal: the person switched the terminal and the files on.
	FilesTerminal bool           `json:"files_terminal"`
	Since         int64          `json:"since"`
	Label         string         `json:"label"`
	Tags          []store.TagRef `json:"tags"`
	// Busy is the login of the operator whose Assistant is open, or empty.
	Busy string `json:"busy"`
}

// qsComputers lists the connected computers the user may reach.
func (a *Admin) qsComputers(w http.ResponseWriter, r *http.Request, u *store.User) {
	out := []qsComputerView{}
	files := map[int64]*store.QSFile{}
	logins := map[int64]string{}
	for _, c := range a.Hub.qsList() {
		if !a.qsPermitted(r.Context(), u.ID, u.Role, c) {
			continue
		}
		f := files[c.FileID]
		if f == nil {
			var err error
			if f, err = a.DB.QSFileByID(r.Context(), c.FileID); err != nil {
				continue
			}
			files[c.FileID] = f
		}
		v := qsComputerView{ID: c.ID, Name: c.Host, User: c.User, OS: c.OS, Version: c.Version, Address: c.Address, FilesTerminal: c.FilesTerminal,
			Since: c.Since.Unix(), Label: f.Label, Tags: f.Tags}
		a.Hub.mu.RLock()
		holder := int64(0)
		if c.holds > 0 {
			holder = c.holder
		}
		a.Hub.mu.RUnlock()
		if holder != 0 {
			if _, ok := logins[holder]; !ok {
				if rows, err := a.DB.ListUsers(r.Context()); err == nil {
					for _, x := range rows {
						logins[x.ID] = x.Login
					}
				}
			}
			v.Busy = logins[holder]
		}
		out = append(out, v)
	}
	writeJSON(w, http.StatusOK, map[string]any{"computers": out})
}

type qsFileView struct {
	*store.QSFile
	Connected int `json:"connected"`
}

// qsAddresses are the addresses a file can carry: the external one and the local one, each with the port of the agents.
func (a *Admin) qsAddresses(r *http.Request) []map[string]string {
	port := a.agentPort()
	ext, loc := joinHosts(a.Cfg, r.Host)
	out := []map[string]string{}
	if port == "" {
		return out
	}
	if ext != "" {
		out = append(out, map[string]string{"kind": "external", "address": net.JoinHostPort(ext, port)})
	}
	if loc != "" {
		out = append(out, map[string]string{"kind": "local", "address": net.JoinHostPort(loc, port)})
	}
	return out
}

func (a *Admin) qsFiles(w http.ResponseWriter, r *http.Request, _ *store.User) {
	files, err := a.DB.QSFiles(r.Context())
	if err != nil {
		jsonErr(w, http.StatusInternalServerError, "internal error")
		return
	}
	n := map[int64]int{}
	for _, c := range a.Hub.qsList() {
		n[c.FileID]++
	}
	out := make([]qsFileView, 0, len(files))
	for _, f := range files {
		out = append(out, qsFileView{f, n[f.ID]})
	}
	writeJSON(w, http.StatusOK, map[string]any{"files": out, "addresses": a.qsAddresses(r)})
}

type qsFileReq struct {
	Label   string  `json:"label"`
	Tags    []int64 `json:"tags"`
	Address string  `json:"address"` // "external" or "local"
}

func cleanQSLabel(s string) (string, bool) {
	s = strings.Join(strings.Fields(s), " ")
	if s == "" || !utf8.ValidString(s) || utf8.RuneCountInString(s) > maxQSLabel {
		return "", false
	}
	for _, c := range s {
		if unicode.IsControl(c) {
			return "", false
		}
	}
	return s, true
}

func (a *Admin) qsFileCreate(w http.ResponseWriter, r *http.Request, u *store.User) {
	var req qsFileReq
	if !decode(w, r, &req) {
		return
	}
	label, ok := cleanQSLabel(req.Label)
	if !ok || len(req.Tags) > maxTags {
		jsonErr(w, http.StatusUnprocessableEntity, "a name of up to 64 characters is needed, and up to 20 tags")
		return
	}
	address := ""
	for _, x := range a.qsAddresses(r) {
		if x["kind"] == req.Address || (req.Address == "" && address == "") {
			address = x["address"]
		}
	}
	if address == "" {
		jsonErr(w, http.StatusUnprocessableEntity, "no address of this server is usable from another host; list it in agents.hosts")
		return
	}
	nonce := make([]byte, 16)
	if _, err := rand.Read(nonce); err != nil {
		jsonErr(w, http.StatusInternalServerError, "internal error")
		return
	}
	f, err := a.DB.CreateQSFile(r.Context(), label, address, nonce, u.Login, req.Tags)
	switch {
	case errors.Is(err, store.ErrUnknownTag):
		jsonErr(w, http.StatusUnprocessableEntity, "unknown tag")
		return
	case err != nil:
		a.Log.Error("create a quick support file", "err", err)
		jsonErr(w, http.StatusInternalServerError, "internal error")
		return
	}
	a.audit(r, u, "quicksupport.file.create", "quicksupport_file", strconv.FormatInt(f.ID, 10), f.Label, "ok",
		map[string]any{"tags": tagNames(f.Tags), "server": f.Server})
	// the first download should not wait for the release
	if a.Updates != nil {
		go func() { //nolint:gosec // a download that outlives the request on purpose
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
			defer cancel()
			_, _ = a.Updates.CurrentRelease(ctx)
		}()
	}
	writeJSON(w, http.StatusOK, qsFileView{f, 0})
}

func (a *Admin) qsFileOr404(w http.ResponseWriter, r *http.Request) *store.QSFile {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err == nil {
		if f, ferr := a.DB.QSFileByID(r.Context(), id); ferr == nil {
			return f
		}
	}
	jsonErr(w, http.StatusNotFound, "file not found")
	return nil
}

func (a *Admin) qsFileUpdate(w http.ResponseWriter, r *http.Request, u *store.User) {
	f := a.qsFileOr404(w, r)
	if f == nil {
		return
	}
	var req qsFileReq
	if !decode(w, r, &req) {
		return
	}
	label, ok := cleanQSLabel(req.Label)
	if !ok || len(req.Tags) > maxTags {
		jsonErr(w, http.StatusUnprocessableEntity, "a name of up to 64 characters is needed, and up to 20 tags")
		return
	}
	if err := a.DB.UpdateQSFile(r.Context(), f.ID, label, req.Tags); err != nil {
		if errors.Is(err, store.ErrUnknownTag) {
			jsonErr(w, http.StatusUnprocessableEntity, "unknown tag")
			return
		}
		jsonErr(w, http.StatusInternalServerError, "internal error")
		return
	}
	a.recheckQS()
	a.audit(r, u, "quicksupport.file.update", "quicksupport_file", strconv.FormatInt(f.ID, 10), label, "ok", map[string]any{"tags": len(req.Tags)})
	a.Live.Publish("quicksupport", map[string]any{})
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (a *Admin) qsFileRevoke(w http.ResponseWriter, r *http.Request, u *store.User) {
	f := a.qsFileOr404(w, r)
	if f == nil {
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
	if err := a.DB.RevokeQSFile(r.Context(), f.ID, u.Login); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			jsonErr(w, http.StatusConflict, "the file is already revoked")
			return
		}
		jsonErr(w, http.StatusInternalServerError, "internal error")
		return
	}
	n := a.Hub.kickQSFile(f.ID)
	a.audit(r, u, "quicksupport.file.revoke", "quicksupport_file", strconv.FormatInt(f.ID, 10), f.Label, "ok", map[string]any{"disconnected": n})
	a.Live.Publish("quicksupport", map[string]any{})
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "disconnected": n})
}

// qsLogView is an entry of the log of a file as the application shows it.
type qsLogView struct {
	Host    string    `json:"host"`
	User    string    `json:"user"`
	Address string    `json:"address"`
	Started time.Time `json:"started_at"`
	Seconds int64     `json:"seconds"`
	Live    bool      `json:"live"`
}

// qsFileLog lists who ran the program of a file: when, from where and for how long.
func (a *Admin) qsFileLog(w http.ResponseWriter, r *http.Request, _ *store.User) {
	f := a.qsFileOr404(w, r)
	if f == nil {
		return
	}
	rows, err := a.DB.QSLog(r.Context(), f.ID)
	if err != nil {
		jsonErr(w, http.StatusInternalServerError, "internal error")
		return
	}
	out := make([]qsLogView, 0, len(rows))
	for _, c := range rows {
		end := time.Now()
		if c.EndedAt != nil {
			end = *c.EndedAt
		}
		out = append(out, qsLogView{Host: c.Host, User: c.User, Address: c.Address, Started: c.StartedAt, Seconds: max(int64(end.Sub(c.StartedAt).Seconds()), 0), Live: c.EndedAt == nil})
	}
	writeJSON(w, http.StatusOK, map[string]any{"entries": out})
}

// The Quick Support programs of a release, as the download names them.
const (
	qsWindows     = "windows"
	qsAndroid     = "android"      // with the control of the phone
	qsAndroidView = "android-view" // the screen only
)

// quickSupportProgram reads a Quick Support program of the release of this server.
func (a *Admin) quickSupportProgram(ctx context.Context, platform string) ([]byte, error) {
	android := platform != qsWindows
	if android && qsAndroidForTests != nil {
		return qsAndroidForTests()
	}
	if !android && qsProgramForTests != nil {
		return qsProgramForTests()
	}
	if a.Updates == nil {
		return nil, errors.New("releases are not available")
	}
	c, err := a.Updates.CurrentRelease(ctx)
	if err != nil {
		return nil, err
	}
	qa, ok := c.Manifest.QuickSupport()
	switch platform {
	case qsAndroid:
		qa, ok = c.Manifest.QuickSupportAndroid()
	case qsAndroidView:
		qa, ok = c.Manifest.QuickSupportView()
	}
	if !ok {
		return nil, errors.New("the release of this server has no Quick Support program")
	}
	path, err := a.Updates.ReleaseFile(ctx, c, qa)
	if err != nil {
		return nil, err
	}
	return os.ReadFile(path) //nolint:gosec // a file checked against the signed manifest, its name from there
}

// qsFileDelete takes a revoked file out of the list. Its secret stays useless: the file it was made for no longer exists, and the
// journal keeps what happened to it.
func (a *Admin) qsFileDelete(w http.ResponseWriter, r *http.Request, u *store.User) {
	f := a.qsFileOr404(w, r)
	if f == nil {
		return
	}
	var req confirmReq
	if !decode(w, r, &req) {
		return
	}
	if f.RevokedAt == nil {
		jsonErr(w, http.StatusConflict, "revoke the file first")
		return
	}
	if !req.Confirm {
		needConfirm(w)
		return
	}
	if err := a.DB.DeleteQSFile(r.Context(), f.ID); err != nil {
		jsonErr(w, http.StatusInternalServerError, "internal error")
		return
	}
	a.audit(r, u, "quicksupport.file.delete", "quicksupport_file", strconv.FormatInt(f.ID, 10), f.Label, "ok", nil)
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

// The names the downloaded programs get.
const (
	qsFileName    = "Linager_QS.exe"
	qsAPKName     = "Linager_QS.apk"
	qsViewAPKName = "Linager_QS_screen.apk"
)

// qsFileDownload gives the program of a file: the executable of the release with the connection of the file after its end, or,
// with ?platform=android or android-view, a package for Android with the connection in its signing block.
func (a *Admin) qsFileDownload(w http.ResponseWriter, r *http.Request, u *store.User) {
	f := a.qsFileOr404(w, r)
	if f == nil {
		return
	}
	if f.RevokedAt != nil {
		jsonErr(w, http.StatusConflict, "the file is revoked")
		return
	}
	platform := r.URL.Query().Get("platform")
	if platform == "" {
		platform = qsWindows
	}
	if platform != qsWindows && platform != qsAndroid && platform != qsAndroidView {
		jsonErr(w, http.StatusUnprocessableEntity, "the platform is windows, android or android-view")
		return
	}
	android := platform != qsWindows
	exe, err := a.quickSupportProgram(r.Context(), platform)
	if err != nil {
		a.Log.Warn("quick support program is not available", "err", err)
		jsonErr(w, http.StatusServiceUnavailable, err.Error())
		return
	}
	pub := a.Keys.CmdPubkey
	conf := qsfile.Config{Server: f.Server, ServerFP: pki.Fingerprint(a.Keys.TLSDER), CmdPubkey: pub, Token: qsToken(a.Keys.CmdKey, f.ID, f.Nonce)}
	name, kind, build := qsFileName, "application/vnd.microsoft.portable-executable", qsfile.Append
	if android {
		name, kind, build = qsAPKName, "application/vnd.android.package-archive", qsfile.AppendAPK
		if platform == qsAndroidView {
			name = qsViewAPKName
		}
	}
	out, err := build(exe, conf)
	if err != nil {
		jsonErr(w, http.StatusInternalServerError, "internal error")
		return
	}
	var details map[string]any
	if android {
		details = map[string]any{"platform": platform}
	}
	a.audit(r, u, "quicksupport.file.download", "quicksupport_file", strconv.FormatInt(f.ID, 10), f.Label, "ok", details)
	h := w.Header()
	h.Set("Content-Type", kind)
	h.Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, name))
	h.Set("Content-Length", strconv.Itoa(len(out)))
	h.Set("Cache-Control", "no-store")
	_, _ = w.Write(out)
}

// ---- tags ----

func (a *Admin) qsTagsList(w http.ResponseWriter, r *http.Request, _ *store.User) {
	tags, err := a.DB.QSTags(r.Context())
	if err != nil {
		jsonErr(w, http.StatusInternalServerError, "internal error")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"tags": tags, "colors": store.TagColors})
}

type qsTagReq struct {
	Name  string `json:"name"`
	Color string `json:"color"`
}

func readQSTag(w http.ResponseWriter, r *http.Request) (string, string, bool) {
	var req qsTagReq
	if !decode(w, r, &req) {
		return "", "", false
	}
	names, ok := cleanTags([]string{req.Name})
	if req.Color == "" {
		req.Color = store.DefaultTagColor
	}
	if !ok || len(names) != 1 || !store.ValidTagColor(req.Color) {
		jsonErr(w, http.StatusUnprocessableEntity, "a tag is up to 32 characters with a colour of the palette")
		return "", "", false
	}
	return names[0], req.Color, true
}

func qsTagError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, store.ErrTagExists):
		jsonErr(w, http.StatusConflict, "a tag with this name already exists")
	case errors.Is(err, store.ErrTooManyTags):
		jsonErr(w, http.StatusUnprocessableEntity, "too many different tags")
	case errors.Is(err, store.ErrNotFound):
		jsonErr(w, http.StatusNotFound, "tag not found")
	default:
		jsonErr(w, http.StatusInternalServerError, "internal error")
	}
}

func (a *Admin) qsTagCreate(w http.ResponseWriter, r *http.Request, u *store.User) {
	name, color, ok := readQSTag(w, r)
	if !ok {
		return
	}
	t, err := a.DB.CreateQSTag(r.Context(), name, color)
	if err != nil {
		qsTagError(w, err)
		return
	}
	a.audit(r, u, "quicksupport.tag.create", "quicksupport_tag", strconv.FormatInt(t.ID, 10), name, "ok", map[string]any{"color": color})
	writeJSON(w, http.StatusOK, t)
}

func (a *Admin) qsTagUpdate(w http.ResponseWriter, r *http.Request, u *store.User) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		jsonErr(w, http.StatusNotFound, "tag not found")
		return
	}
	name, color, ok := readQSTag(w, r)
	if !ok {
		return
	}
	if err := a.DB.UpdateQSTag(r.Context(), id, name, color); err != nil {
		qsTagError(w, err)
		return
	}
	a.audit(r, u, "quicksupport.tag.update", "quicksupport_tag", strconv.FormatInt(id, 10), name, "ok", map[string]any{"color": color})
	a.Live.Publish("quicksupport", map[string]any{})
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (a *Admin) qsTagDelete(w http.ResponseWriter, r *http.Request, u *store.User) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		jsonErr(w, http.StatusNotFound, "tag not found")
		return
	}
	name, err := a.DB.DeleteQSTag(r.Context(), id)
	if err != nil {
		qsTagError(w, err)
		return
	}
	a.recheckQS()
	a.audit(r, u, "quicksupport.tag.delete", "quicksupport_tag", strconv.FormatInt(id, 10), name, "ok", nil)
	a.Live.Publish("quicksupport", map[string]any{})
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}
