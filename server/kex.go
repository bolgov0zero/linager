package server

import "net/http"

// keyExchange names the TLS key exchange of the connection of a request, as Go names it: "X25519MLKEM768" is the hybrid
// post-quantum one, "X25519" the classical one. Empty without TLS. The server tells it to the applications, which show
// which connections are protected against a recording that is decrypted later; it says nothing about the signatures.
func keyExchange(r *http.Request) string {
	if r.TLS == nil || r.TLS.CurveID == 0 {
		return ""
	}
	return r.TLS.CurveID.String()
}
