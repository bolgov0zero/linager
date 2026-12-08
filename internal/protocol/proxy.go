package protocol

import (
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"net"
	"net/url"
	"strconv"
	"strings"
)

// The intermediary ("proxy" module of the agent) opens web interfaces that only the server can reach. The address of a
// resource is kept by the Linager server and sent to the agent by the server alone: no client ever types one into a stream.

// ErrProxyDenied is what the agent answers when the address is not in the list of the allowed ones (the list is optional:
// without it every address is allowed, it is for the administrator to restrict).
const ErrProxyDenied = "proxy_denied"

// ProxyOpen are the parameters of the stream "proxy": one TCP connection to Host:Port as the agent sees the network.
type ProxyOpen struct {
	Host  string   `json:"host"`
	Port  int      `json:"port"`
	Allow []string `json:"allow,omitempty"`
}

// How the certificate of an https resource is judged (the field tls_mode of a resource).
const (
	TLSOff    = "off"    // not at all: the interface of a device with a certificate of its own, on a network that is trusted
	TLSPin    = "pin"    // only the certificate with the fingerprint that the administrator accepted
	TLSVerify = "verify" // a certificate that is valid for the name of the resource
)

// ValidTLSMode reports whether m is one of the modes.
func ValidTLSMode(m string) bool { return m == TLSOff || m == TLSPin || m == TLSVerify }

// ErrCertChanged and ErrCertUntrusted are what a check answers when the certificate is not the accepted one or is not valid.
const (
	ErrCertChanged   = "cert_changed"
	ErrCertUntrusted = "cert_untrusted"
)

// ProxyCheck are the parameters of the command proxy.check: a GET of URL from the server of the agent. TLSMode and TLSPin say how the
// certificate of an https address is judged ("" or "off": it is only read).
type ProxyCheck struct {
	URL     string   `json:"url"`
	Allow   []string `json:"allow,omitempty"`
	TLSMode string   `json:"tls_mode,omitempty"`
	TLSPin  string   `json:"tls_pin,omitempty"`
}

// ProxyCert is the certificate that an https resource showed to the agent, for the administrator who decides whether to accept it.
type ProxyCert struct {
	Pin      string `json:"pin"` // SHA256:<base64> of the certificate (the same form as the fingerprints of the server)
	Subject  string `json:"subject"`
	Issuer   string `json:"issuer"`
	NotAfter string `json:"not_after"` // RFC 3339
	Valid    bool   `json:"valid"`     // a chain to the authorities of the system and the name of the address
}

// ProxyCheckResult is the answer of a check: the status line of the answer of the resource and how long it took, and for an https address
// the certificate it showed.
type ProxyCheckResult struct {
	Code   int        `json:"code"`
	Status string     `json:"status"`
	MS     int        `json:"ms"`
	Cert   *ProxyCert `json:"cert,omitempty"`
}

// CertPin is the fingerprint of a certificate in DER form, the way the fingerprints of the server are written.
func CertPin(der []byte) string {
	h := sha256.Sum256(der)
	return "SHA256:" + strings.TrimRight(base64.StdEncoding.EncodeToString(h[:]), "=")
}

// MaxWebAddress is the longest address of a resource.
const MaxWebAddress = 2048

// ParseWebAddress checks the address of a resource: http or https, a host, an optional port, no user name and password.
// It returns the address in its clean form, the host and the port (the default one of the scheme when there is none).
func ParseWebAddress(raw string) (clean, host string, port int, err error) {
	raw = strings.TrimSpace(raw)
	if raw == "" || len(raw) > MaxWebAddress || strings.ContainsAny(raw, " \t\r\n\x00") {
		return "", "", 0, errors.New("invalid address")
	}
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" || u.User != nil || u.Opaque != "" {
		return "", "", 0, errors.New("the address must look like http://host:port/")
	}
	host = u.Hostname()
	port = 80
	if u.Scheme == "https" {
		port = 443
	}
	if p := u.Port(); p != "" {
		n, err := strconv.Atoi(p)
		if err != nil || n < 1 || n > 65535 {
			return "", "", 0, errors.New("invalid port")
		}
		port = n
	}
	u.Fragment = ""
	return u.String(), host, port, nil
}

// The kinds of a resource.
const (
	KindWeb = "web" // a web interface, shown as a page
	KindTCP = "tcp" // a TCP port, opened as a port of the computer of the person
)

// ProxyDial are the parameters of the command proxy.dial: whether a TCP connection to Host:Port can be made from the agent.
type ProxyDial struct {
	Host  string   `json:"host"`
	Port  int      `json:"port"`
	Allow []string `json:"allow,omitempty"`
}

// ProxyDialResult says how long the connection took.
type ProxyDialResult struct {
	MS int `json:"ms"`
}

// ParseTCPAddress checks the address of a TCP resource, host:port (an IPv6 address in brackets), and returns its clean form.
func ParseTCPAddress(raw string) (clean, host string, port int, err error) {
	raw = strings.TrimSpace(raw)
	bad := errors.New("the address must look like host:port")
	if raw == "" || len(raw) > MaxWebAddress || strings.ContainsAny(raw, " \t\r\n\x00/?#@") {
		return "", "", 0, bad
	}
	h, p, err := net.SplitHostPort(raw)
	if err != nil || h == "" {
		return "", "", 0, bad
	}
	n, err := strconv.Atoi(p)
	if err != nil || n < 1 || n > 65535 {
		return "", "", 0, errors.New("invalid port")
	}
	if net.ParseIP(h) == nil {
		for _, c := range strings.ToLower(h) {
			if (c < 'a' || c > 'z') && (c < '0' || c > '9') && c != '-' && c != '.' && c != '_' {
				return "", "", 0, bad
			}
		}
	}
	return net.JoinHostPort(h, strconv.Itoa(n)), h, n, nil
}

// SplitAllow turns the text of the list (one entry per line, "#" starts a comment) into entries.
func SplitAllow(text string) []string {
	var out []string
	for _, l := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
		if i := strings.Index(l, "#"); i >= 0 {
			l = l[:i]
		}
		if l = strings.TrimSpace(l); l != "" {
			out = append(out, l)
		}
	}
	return out
}

type allowEntry struct {
	cidr *net.IPNet
	ip   net.IP
	host string
	port int // 0: any port
}

func parseAllow(e string) (allowEntry, bool) {
	if _, n, err := net.ParseCIDR(e); err == nil {
		return allowEntry{cidr: n}, true
	}
	if ip := net.ParseIP(e); ip != nil {
		return allowEntry{ip: ip}, true
	}
	h, p, err := net.SplitHostPort(e)
	if err != nil {
		h, p = e, ""
	}
	a := allowEntry{}
	if p != "" {
		n, err := strconv.Atoi(p)
		if err != nil || n < 1 || n > 65535 {
			return a, false
		}
		a.port = n
	}
	if ip := net.ParseIP(h); ip != nil {
		a.ip = ip
		return a, true
	}
	h = strings.ToLower(strings.TrimSuffix(h, "."))
	if h == "" {
		return a, false
	}
	for _, c := range h {
		if (c < 'a' || c > 'z') && (c < '0' || c > '9') && c != '-' && c != '.' && c != '_' {
			return a, false
		}
	}
	a.host = h
	return a, true
}

// ValidAllowEntry reports whether a line of the list is something the agent understands: host:port, host, an address or
// a network like 10.0.0.0/24.
func ValidAllowEntry(e string) bool {
	_, ok := parseAllow(e)
	return ok
}

// ProxyAllowed reports whether host:port is allowed by the list; an empty list allows everything. lookup resolves a name
// (nil: names are compared as they are, a network entry then matches addresses only).
func ProxyAllowed(entries []string, host string, port int, lookup func(string) []net.IP) bool {
	if len(entries) == 0 {
		return true
	}
	host = strings.ToLower(strings.TrimSuffix(host, "."))
	ip := net.ParseIP(host)
	var ips []net.IP
	if ip != nil {
		ips = []net.IP{ip}
	} else if lookup != nil {
		ips = lookup(host)
	}
	for _, e := range entries {
		a, ok := parseAllow(e)
		if !ok {
			continue
		}
		if a.port != 0 && a.port != port {
			continue
		}
		switch {
		case a.cidr != nil:
			for _, x := range ips {
				if a.cidr.Contains(x) {
					return true
				}
			}
		case a.ip != nil:
			for _, x := range ips {
				if a.ip.Equal(x) {
					return true
				}
			}
		case ip == nil && a.host == host:
			return true
		}
	}
	return false
}
