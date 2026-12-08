package agent

import (
	"context"
	"crypto/subtle"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/bolgov0zero/linager/internal/protocol"
)

// The intermediary: web interfaces that only this server can reach (Grafana on 127.0.0.1, a router of the office) are
// opened by the person through the Linager server and this agent. A stream carries one TCP connection to the address of a
// resource, and a command asks whether the address answers. The address always comes from the Linager server, which keeps
// the resources; the optional list of the allowed addresses (set by the administrator of the server) is checked here too.

const (
	proxyDialTimeout  = 8 * time.Second
	proxyCheckTimeout = 8 * time.Second
)

// lookupIPs resolves a name for the list of the allowed addresses; nothing resolves to nothing.
func lookupIPs(host string) []net.IP {
	ips, err := net.LookupIP(host)
	if err != nil {
		return nil
	}
	return ips
}

// dialAllowed checks the address against the list and connects to the very address that was checked: a name is resolved
// once, so the answer of a DNS server cannot send the connection somewhere else than what was allowed.
func dialAllowed(ctx context.Context, allow []string, host string, port int) (net.Conn, error) {
	if port < 1 || port > 65535 || host == "" {
		return nil, errors.New("invalid address")
	}
	target := host
	if len(allow) > 0 {
		if !protocol.ProxyAllowed(allow, host, port, lookupIPs) {
			return nil, errors.New(protocol.ErrProxyDenied)
		}
		if ip := net.ParseIP(host); ip == nil {
			ips := lookupIPs(host)
			if len(ips) == 0 {
				return nil, errors.New("cannot resolve " + host)
			}
			target = ips[0].String()
		}
	}
	d := net.Dialer{Timeout: proxyDialTimeout}
	return d.DialContext(ctx, "tcp", net.JoinHostPort(target, strconv.Itoa(port)))
}

// proxyStream carries a connection to the address of a resource.
func proxyStream(ctx context.Context, raw json.RawMessage, sio *StreamIO) error {
	var p protocol.ProxyOpen
	if err := json.Unmarshal(raw, &p); err != nil {
		return errors.New("bad request")
	}
	conn, err := dialAllowed(ctx, p.Allow, p.Host, p.Port)
	if err != nil {
		return err
	}
	return pumpConn(ctx, conn, sio, "the connection to the resource was closed")
}

// proxyDial says whether the address of a TCP resource accepts a connection; nothing is sent to it.
func proxyDial(ctx context.Context, raw json.RawMessage, _ bool) (any, error) {
	var p protocol.ProxyDial
	if err := json.Unmarshal(raw, &p); err != nil {
		return nil, errors.New("bad request")
	}
	start := time.Now()
	conn, err := dialAllowed(ctx, p.Allow, p.Host, p.Port)
	if err != nil {
		if err.Error() == protocol.ErrProxyDenied {
			return nil, err
		}
		return nil, errors.New(shortNetError(err))
	}
	_ = conn.Close()
	return protocol.ProxyDialResult{MS: int(time.Since(start).Milliseconds())}, nil
}

// proxyCheck makes a GET of an address and says what answered. A redirect is an answer, it is not followed.
func proxyCheck(ctx context.Context, raw json.RawMessage, _ bool) (any, error) {
	var p protocol.ProxyCheck
	if err := json.Unmarshal(raw, &p); err != nil {
		return nil, errors.New("bad request")
	}
	clean, host, port, err := protocol.ParseWebAddress(p.URL)
	if err != nil {
		return nil, err
	}
	if !protocol.ProxyAllowed(p.Allow, host, port, lookupIPs) {
		return nil, errors.New(protocol.ErrProxyDenied)
	}
	var cert *protocol.ProxyCert
	cl := &http.Client{
		Timeout:       proxyCheckTimeout,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		Transport: &http.Transport{
			DialContext:       func(ctx context.Context, _, _ string) (net.Conn, error) { return dialAllowed(ctx, p.Allow, host, port) },
			TLSClientConfig:   checkTLS(host, p.TLSMode, p.TLSPin, &cert),
			DisableKeepAlives: true,
		},
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, clean, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Linager-check")
	start := time.Now()
	resp, err := cl.Do(req)
	if err != nil {
		return nil, errors.New(shortNetError(err))
	}
	defer func() { _ = resp.Body.Close() }()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4<<10))
	return protocol.ProxyCheckResult{Code: resp.StatusCode, Status: strings.TrimSpace(strings.TrimPrefix(resp.Status, strconv.Itoa(resp.StatusCode))), MS: int(time.Since(start).Milliseconds()), Cert: cert}, nil
}

// checkTLS is the TLS side of a check. The certificate of the resource is always read (the administrator is shown it, to accept it or not);
// what is done with it depends on the mode of the resource: "pin" lets in only the certificate with the accepted fingerprint, "verify" only
// one that is valid for the name, and with "off" (or none) every certificate passes, as an internal interface with a certificate of its own
// needs. The chain is verified here by hand, so that the answer can say whether it was valid even when the mode does not ask for it.
func checkTLS(host, mode, pin string, got **protocol.ProxyCert) *tls.Config {
	return &tls.Config{ServerName: host, MinVersion: tls.VersionTLS12,
		InsecureSkipVerify: true, //nolint:gosec // the verification is done in VerifyConnection, by the mode of the resource
		VerifyConnection: func(cs tls.ConnectionState) error {
			if len(cs.PeerCertificates) == 0 {
				return errors.New(protocol.ErrCertUntrusted)
			}
			c := certInfo(cs.PeerCertificates, host)
			*got = &c
			switch mode {
			case protocol.TLSPin:
				if pin == "" || subtle.ConstantTimeCompare([]byte(c.Pin), []byte(pin)) != 1 {
					return errors.New(protocol.ErrCertChanged)
				}
			case protocol.TLSVerify:
				if !c.Valid {
					return errors.New(protocol.ErrCertUntrusted)
				}
			}
			return nil
		}}
}

// certInfo describes the certificate that a resource showed: the leaf, and whether the chain leads to an authority of the system for the name.
func certInfo(chain []*x509.Certificate, host string) protocol.ProxyCert {
	leaf := chain[0]
	inter := x509.NewCertPool()
	for _, c := range chain[1:] {
		inter.AddCert(c)
	}
	_, err := leaf.Verify(x509.VerifyOptions{DNSName: host, Intermediates: inter})
	return protocol.ProxyCert{Pin: protocol.CertPin(leaf.Raw), Subject: leaf.Subject.String(), Issuer: leaf.Issuer.String(),
		NotAfter: leaf.NotAfter.UTC().Format(time.RFC3339), Valid: err == nil}
}

// shortNetError names what went wrong in a few words ("connection refused", "timeout"), without the address.
func shortNetError(err error) string {
	switch {
	case strings.Contains(err.Error(), protocol.ErrProxyDenied):
		return protocol.ErrProxyDenied
	case strings.Contains(err.Error(), protocol.ErrCertChanged):
		return protocol.ErrCertChanged
	case strings.Contains(err.Error(), protocol.ErrCertUntrusted):
		return protocol.ErrCertUntrusted
	case errors.Is(err, context.DeadlineExceeded):
		return "timeout"
	}
	var ne net.Error
	if errors.As(err, &ne) && ne.Timeout() {
		return "timeout"
	}
	msg := err.Error()
	// the same things as the words of Windows (Winsock) say them
	for _, k := range []struct{ in, out string }{
		{"connection refused", "connection refused"}, {"actively refused", "connection refused"},
		{"no route to host", "no route to host"}, {"unreachable host", "no route to host"},
		{"network is unreachable", "network is unreachable"}, {"unreachable network", "network is unreachable"},
		{"no such host", "no such host"},
		{"connection reset", "connection reset"}, {"forcibly closed", "connection reset"},
		{"tls:", "tls"}, {"EOF", "EOF"},
	} {
		if strings.Contains(msg, k.in) {
			return k.out
		}
	}
	return "unreachable"
}
