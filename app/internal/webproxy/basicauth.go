package webproxy

import (
	"bytes"
	"context"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// HTTP Basic authentication. A web view does not always ask for the name and the password of a page in a frame (the one of the macOS
// has no window for it), and the page ends as the bare "Unauthorized". So the proxy asks itself: an answer 401 with a Basic challenge
// to a page is replaced by a small form, what is typed is kept in the memory of this proxy only and goes to the resource on every
// request, as a browser does after the first prompt.

// authPath is where the form is sent to.
const authPath = "/__lgr/auth"

// pageCSS is the look of the small pages of the proxy (the form of the sign-in, the note about a move).
const pageCSS = `:root{color-scheme:light dark}body{margin:0;min-height:100vh;display:grid;place-items:center;font:14px system-ui,sans-serif;background:Canvas;color:CanvasText}` +
	`form{width:300px;display:flex;flex-direction:column;gap:10px}h3{margin:0 0 2px;font-size:16px}p{margin:0;opacity:.7;line-height:1.4;word-break:break-word}` +
	`.bad{color:#d44;opacity:1}label{display:flex;flex-direction:column;gap:4px;font-size:12px;opacity:.85}` +
	`input{font:inherit;padding:7px 9px;border:1px solid GrayText;border-radius:6px;background:Field;color:FieldText}` +
	`button{font:inherit;font-weight:600;padding:8px;border:0;border-radius:6px;background:#3b82f6;color:#fff;cursor:pointer}`

type authTexts struct{ title, realm, login, pass, button, wrong string }

func authLang(r *http.Request) authTexts {
	if strings.HasPrefix(strings.ToLower(strings.TrimSpace(r.Header.Get("Accept-Language"))), "ru") {
		return authTexts{"Нужен вход", "Ресурс %s просит имя и пароль", "Имя", "Пароль", "Войти", "Имя или пароль не подошли"}
	}
	return authTexts{"Sign-in needed", "%s asks for a name and a password", "Name", "Password", "Sign in", "The name or the password was not accepted"}
}

// authPage is the form that stands in the frame in place of the answer 401.
func authPage(tx authTexts, host, realm, next string, wrong bool) []byte {
	who := html.EscapeString(host)
	if realm != "" {
		who += " (" + html.EscapeString(realm) + ")"
	}
	bad := ""
	if wrong {
		bad = `<p class="bad">` + html.EscapeString(tx.wrong) + `</p>`
	}
	var b bytes.Buffer
	fmt.Fprintf(&b, `<!doctype html><meta charset="utf-8"><title>%s</title><style>%s</style><body><form method="post" action="%s">`, html.EscapeString(tx.title), pageCSS, authPath)
	fmt.Fprintf(&b, `<h3>%s</h3><p>%s</p>%s`, html.EscapeString(tx.title), strings.Replace(html.EscapeString(tx.realm), "%s", who, 1), bad)
	fmt.Fprintf(&b, `<input type="hidden" name="next" value="%s">`, html.EscapeString(next))
	fmt.Fprintf(&b, `<label>%s<input name="user" autocomplete="username" autofocus required></label>`, html.EscapeString(tx.login))
	fmt.Fprintf(&b, `<label>%s<input name="pass" type="password" autocomplete="current-password"></label><button type="submit">%s</button></form>`, html.EscapeString(tx.pass), html.EscapeString(tx.button))
	// the script of the login form is here too: the key button of the application finds this form and fills it, as in any other
	b.Write(scriptEl)
	return b.Bytes()
}

// askAuth replaces an answer 401 to a page by the form. A name that was sent and refused is forgotten, and the form says so.
func (i *Instance) askAuth(resp *http.Response) {
	_, realm, _, _ := challenge(resp.Header)
	i.mu.Lock()
	wrong := i.hasAuth
	i.hasAuth, i.user, i.pass = false, "", ""
	i.mu.Unlock()
	_ = resp.Body.Close()
	body := authPage(authLang(resp.Request), i.target.Host, realm, resp.Request.URL.RequestURI(), wrong)
	resp.Body = io.NopCloser(bytes.NewReader(body))
	resp.ContentLength = int64(len(body))
	for _, h := range []string{"Www-Authenticate", "Content-Encoding", "Content-Range", "Etag", "Content-Md5", "Last-Modified"} {
		resp.Header.Del(h)
	}
	for _, h := range headCSP { // the policy of the resource was written for its own page, not for this one
		resp.Header.Del(h)
	}
	resp.Header.Set("Content-Type", "text/html; charset=utf-8")
	resp.Header.Set("Content-Length", strconv.Itoa(len(body)))
	resp.Header.Set("Cache-Control", "no-store")
}

// takeAuth is the request of the form: it keeps the name and the password and sends the page back to where it was.
func (i *Instance) takeAuth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 16<<10)
	if err := r.ParseForm(); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	i.mu.Lock()
	i.hasAuth, i.user, i.pass = true, r.PostForm.Get("user"), r.PostForm.Get("pass")
	i.mu.Unlock()
	next := r.PostForm.Get("next")
	if u, err := url.Parse(next); err != nil || !strings.HasPrefix(next, "/") || strings.HasPrefix(next, "//") || u.IsAbs() {
		next = "/"
	}
	http.Redirect(w, r, next, http.StatusSeeOther) //nolint:gosec // a relative address on this very listener
}

// authorize signs a request that has no authorization of its own with the kept name and password: Digest when the resource asked
// for it, Basic otherwise.
func (i *Instance) authorize(out *http.Request) {
	i.mu.Lock()
	defer i.mu.Unlock()
	if !i.hasAuth || out.Header.Get("Authorization") != "" {
		return
	}
	if i.dg != nil {
		out.Header.Set("Authorization", i.dg.header(i.user, i.pass, out.Method, out.URL.RequestURI()))
		return
	}
	out.SetBasicAuth(i.user, i.pass)
}

// noteChallenge keeps what the resource asked for, so that the next requests are signed with it.
func (i *Instance) noteChallenge(kind string, dg *digest) {
	i.mu.Lock()
	defer i.mu.Unlock()
	if kind == "digest" {
		i.dg = dg
	} else {
		i.dg = nil
	}
}

type retried struct{}

// retryStale signs the request again with the new nonce when the old one has run out (stale=true): a person typed nothing wrong, and
// a page must not ask for the password again. Only a request without a body can be sent twice.
func (i *Instance) retryStale(resp *http.Response) bool {
	req := resp.Request
	if req.Context().Value(retried{}) != nil {
		return false // once is enough
	}
	i.mu.Lock()
	ok := i.hasAuth && i.dg != nil && (req.Method == http.MethodGet || req.Method == http.MethodHead) && (req.Body == nil || req.Body == http.NoBody)
	i.mu.Unlock()
	if !ok {
		return false
	}
	again := req.Clone(context.WithValue(req.Context(), retried{}, true))
	again.Header.Del("Authorization")
	i.authorize(again)
	r2, err := i.tr.RoundTrip(again)
	if err != nil {
		return false
	}
	_ = resp.Body.Close()
	*resp = *r2
	return true
}
