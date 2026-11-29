package webproxy

import (
	"bytes"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// A resource is reached through a tunnel to one address and one port, the ones that were saved. When it sends the page to the same
// host with another scheme or port (http that goes to https, the usual case), the tunnel cannot follow: the redirect would come back
// to this address and go round forever. The proxy says so on the page, with the address to put into the resource.

// movedTo reports where a redirect of a page leads when it is to the same host but not to the address of the resource.
func (i *Instance) movedTo(resp *http.Response) (string, bool) {
	if resp.StatusCode < 300 || resp.StatusCode > 399 {
		return "", false
	}
	loc, err := resp.Location()
	if err != nil || (loc.Scheme != "http" && loc.Scheme != "https") || !strings.EqualFold(loc.Hostname(), i.target.Hostname()) {
		return "", false
	}
	if loc.Scheme == i.target.Scheme && portOfURL(loc) == portOfURL(i.target) {
		return "", false
	}
	return loc.Scheme + "://" + loc.Host + "/", true
}

func portOfURL(u *url.URL) string {
	if p := u.Port(); p != "" {
		return p
	}
	if u.Scheme == "https" {
		return "443"
	}
	return "80"
}

// showMoved replaces the redirect by the note.
func (i *Instance) showMoved(resp *http.Response, to string) {
	ru := strings.HasPrefix(strings.ToLower(strings.TrimSpace(resp.Request.Header.Get("Accept-Language"))), "ru")
	title, text := "The resource is at another address", "The resource sends the page to %s, and the tunnel goes to the address that was saved. Edit the resource (the pencil in the route) and put this address into it."
	if ru {
		title, text = "Ресурс живёт по другому адресу", "Ресурс отправляет страницу на %s, а туннель идёт по сохранённому адресу. Измените ресурс (карандаш в маршруте): укажите этот адрес."
	}
	body := []byte(fmt.Sprintf(`<!doctype html><meta charset="utf-8"><title>%s</title><style>%s</style><body><div style="width:340px"><h3>%s</h3><p>%s</p></div>`,
		html.EscapeString(title), pageCSS, html.EscapeString(title), strings.Replace(html.EscapeString(text), "%s", "<b>"+html.EscapeString(to)+"</b>", 1)))
	_ = resp.Body.Close()
	resp.Body = io.NopCloser(bytes.NewReader(body))
	resp.StatusCode, resp.Status = http.StatusOK, "200 OK"
	resp.ContentLength = int64(len(body))
	for _, h := range []string{"Location", "Content-Encoding", "Content-Range", "Etag", "Content-Md5", "Last-Modified"} {
		resp.Header.Del(h)
	}
	resp.Header.Set("Content-Type", "text/html; charset=utf-8")
	resp.Header.Set("Content-Length", strconv.Itoa(len(body)))
	resp.Header.Set("Cache-Control", "no-store")
}
