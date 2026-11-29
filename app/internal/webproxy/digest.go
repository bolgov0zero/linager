package webproxy

import (
	"crypto/md5" //nolint:gosec // HTTP Digest is defined with MD5 (RFC 7616); the server picks the algorithm, not us
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"hash"
	"net/http"
	"strings"
)

// HTTP Digest authentication (RFC 7616: MD5, MD5-sess, SHA-256, SHA-256-sess, qop "auth"). A web view that does not ask for the
// name and the password of a page in a frame does not do Digest either, so the proxy does it for the resource: the name and the
// password are asked by the form of the proxy (basicauth.go) and every request that goes to the resource is signed here.

// digest is the challenge of the resource: what the next requests are signed with.
type digest struct {
	realm, nonce, opaque, algorithm string
	qop                             bool // the server offered qop="auth"
	nc                              uint32
}

// challenge is what an answer 401 asks for: the kind ("digest", "basic" or "" for anything else), the realm and, for Digest, the details.
func challenge(h http.Header) (kind, realm string, dg *digest, stale bool) {
	var basic string
	for _, v := range h.Values("Www-Authenticate") {
		switch {
		case len(v) >= 6 && strings.EqualFold(v[:6], "digest"):
			p := authParams(v[6:])
			algo := strings.ToUpper(p["algorithm"])
			if algo == "" {
				algo = "MD5"
			}
			if _, ok := hashOf(algo); !ok || p["nonce"] == "" {
				continue // an algorithm we do not know: another challenge may be offered
			}
			qop := false
			for _, q := range strings.Split(p["qop"], ",") {
				qop = qop || strings.TrimSpace(q) == "auth"
			}
			if p["qop"] != "" && !qop {
				continue // auth-int only
			}
			return "digest", p["realm"], &digest{realm: p["realm"], nonce: p["nonce"], opaque: p["opaque"], algorithm: algo, qop: qop}, strings.EqualFold(p["stale"], "true")
		case len(v) >= 5 && strings.EqualFold(v[:5], "basic") && basic == "":
			basic = authParams(v[5:])["realm"]
			kind = "basic"
		}
	}
	if kind == "basic" {
		return "basic", basic, nil, false
	}
	return "", "", nil, false
}

// authParams reads the parameters of a challenge: name=token or name="quoted string", separated by commas.
func authParams(s string) map[string]string {
	out := map[string]string{}
	for s = strings.TrimSpace(s); s != ""; {
		eq := strings.IndexByte(s, '=')
		if eq < 0 {
			break
		}
		name := strings.ToLower(strings.Trim(strings.TrimSpace(s[:eq]), ","))
		s = strings.TrimLeft(s[eq+1:], " ")
		var val string
		if strings.HasPrefix(s, `"`) {
			var b strings.Builder
			j := 1
			for ; j < len(s) && s[j] != '"'; j++ {
				if s[j] == '\\' && j+1 < len(s) {
					j++
				}
				b.WriteByte(s[j])
			}
			val, s = b.String(), strings.TrimLeft(strings.TrimLeft(s[min(j+1, len(s)):], " "), ",")
		} else {
			j := strings.IndexByte(s, ',')
			if j < 0 {
				j = len(s)
			}
			val, s = strings.TrimSpace(s[:j]), strings.TrimLeft(s[min(j+1, len(s)):], " ")
		}
		out[name] = val
	}
	return out
}

func hashOf(algo string) (func() hash.Hash, bool) {
	switch strings.TrimSuffix(algo, "-SESS") {
	case "MD5":
		return md5.New, true
	case "SHA-256":
		return sha256.New, true
	}
	return nil, false
}

func hex1(n func() hash.Hash, s string) string {
	h := n()
	_, _ = h.Write([]byte(s))
	return hex.EncodeToString(h.Sum(nil))
}

// response is the proof of the password for one request.
func (d *digest) response(user, pass, method, uri, nc, cnonce string) string {
	n, _ := hashOf(d.algorithm)
	ha1 := hex1(n, user+":"+d.realm+":"+pass)
	if strings.HasSuffix(d.algorithm, "-SESS") {
		ha1 = hex1(n, ha1+":"+d.nonce+":"+cnonce)
	}
	ha2 := hex1(n, method+":"+uri)
	if d.qop {
		return hex1(n, ha1+":"+d.nonce+":"+nc+":"+cnonce+":auth:"+ha2)
	}
	return hex1(n, ha1+":"+d.nonce+":"+ha2)
}

// header signs a request: method and uri as they go to the resource.
func (d *digest) header(user, pass, method, uri string) string {
	d.nc++
	nc := fmt.Sprintf("%08x", d.nc)
	cb := make([]byte, 8)
	_, _ = rand.Read(cb)
	cnonce := hex.EncodeToString(cb)
	q := func(s string) string { return `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(s) + `"` }
	out := "Digest username=" + q(user) + ", realm=" + q(d.realm) + ", nonce=" + q(d.nonce) + ", uri=" + q(uri) + ", algorithm=" + d.algorithm + ", response=" + q(d.response(user, pass, method, uri, nc, cnonce))
	if d.opaque != "" {
		out += ", opaque=" + q(d.opaque)
	}
	if d.qop {
		out += ", qop=auth, nc=" + nc + ", cnonce=" + q(cnonce)
	}
	return out
}
