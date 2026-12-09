package server

import (
	"net"
	"net/http"
	"net/netip"
)

// remoteAddr is the address of the connection. The application port is a direct TLS connection by design: nothing stands in
// front of it, the forwarding headers are dropped before the handler (stripForwarded), so this is the address of the client.
func remoteAddr(r *http.Request) netip.Addr {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	a, _ := netip.ParseAddr(host)
	return a
}

// loginNet is the network a sign-in comes from, the part of the address that is the same for one site: the /24 of an IPv4 address, the
// /64 of an IPv6 one. Failed sign-ins are counted per login and network (see store.RecordLoginFail).
func loginNet(r *http.Request) string { return netOf(remoteAddr(r)) }

// netOf is the network of an address: the /24 of an IPv4 address, the /64 of an IPv6 one ("unknown" for none).
func netOf(a netip.Addr) string {
	a = a.Unmap()
	if !a.IsValid() {
		return "unknown"
	}
	bits := 64
	if a.Is4() {
		bits = 24
	}
	p, err := a.Prefix(bits)
	if err != nil {
		return a.String()
	}
	return p.String()
}

// netOfText is netOf for an address that was kept as text (what is not an address stands for itself).
func netOfText(s string) string {
	a, err := netip.ParseAddr(s)
	if err != nil {
		return s
	}
	return netOf(a)
}

// clientIP is remoteAddr as the text the audit, the sessions and the ban lists keep.
func clientIP(r *http.Request) string { return remoteAddr(r).Unmap().String() }
