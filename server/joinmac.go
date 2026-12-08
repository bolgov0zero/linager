package server

import (
	"fmt"
	"net"
	"net/http"

	"github.com/bolgov0zero/linager/internal/pki"
	"github.com/bolgov0zero/linager/internal/release"
	"github.com/bolgov0zero/linager/internal/version"
	"github.com/bolgov0zero/linager/update"
)

// Install of the macOS agent by a link. The Mac runs one line in Terminal: curl checks the key of this server, the
// script downloads the agent over the same pinned connection, compares it with the signed release and installs it.

// macInstallCommand is the line a person runs on the Mac; sudo asks for their password.
func macInstallCommand(host, port, pin, secret string) string {
	return "curl -fsS --insecure --pinnedpubkey " + shq(pin) + " " + shq("https://"+net.JoinHostPort(host, port)+"/v1/join/"+secret+"/macos") + " | sudo sh"
}

// joinMacScriptText is what the command runs. The pin is of the certificate a client without Ed25519 is given (curl of
// macOS), the fingerprint is of the one the agent is given.
func joinMacScriptText(server, fp, pin, token, sum string) string {
	return fmt.Sprintf(`#!/bin/sh
# Linager: install the agent on a Mac by a link made in the application.
# The script comes from your Linager server; read it before you run it.
set -eu

SERVER=%s
FP=%s
PIN=%s
TOKEN=%s
WANT=%s

die() { printf 'Error: %%s\n' "$*" >&2; exit 1; }

[ "$(id -u)" -eq 0 ] || die "run with sudo"
[ "$(uname -s)" = Darwin ] || die "this command is for macOS"
[ "$(sysctl -n hw.optional.arm64 2>/dev/null || echo 0)" = 1 ] || die "only Macs with Apple silicon are supported"
ver=$(sw_vers -productVersion)
[ "${ver%%%%.*}" -ge 14 ] || die "macOS 14 or newer is required (this one is $ver)"

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT INT TERM

printf 'Downloading the agent from %%s ...\n' "$SERVER"
curl -fsS --insecure --pinnedpubkey "$PIN" -o "$tmp/linager" "https://$SERVER/v1/join/$TOKEN/binary?arch=%s" || die "download failed"
got=$(shasum -a 256 "$tmp/linager" | cut -d' ' -f1)
[ -z "$WANT" ] || [ "$got" = "$WANT" ] || die "the binary does not match the signed release"
chmod 0755 "$tmp/linager"

"$tmp/linager" agent install --server "$SERVER" --fingerprint "$FP" --join-token "$TOKEN" </dev/null

printf '\nDone. The agent runs as a service of macOS.\n'
printf 'To show the screen of this Mac and to let it be controlled, switch linager on in\n'
printf 'System Settings > Privacy & Security: "Screen & System Audio Recording" and "Accessibility"\n'
printf '(add /usr/local/bin/linager with "+" if it is not in a list). "Full Disk Access" opens all folders to the file manager.\n'
`, shq(server), shq(fp), shq(pin), shq(token), shq(sum), release.DarwinKey)
}

// joinMacScript serves the shell script of the install command. It is plain text a person can read first.
func (a *AgentPort) joinMacScript(w http.ResponseWriter, r *http.Request) {
	if _, ok := a.joinToken(w, r); !ok {
		return
	}
	pin, err := spkiPin(a.Keys.TLSAltDER)
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	// the checksum comes from the cached release only: the script must not wait for a download
	sum := ""
	if a.Updates != nil {
		if c, err := update.LoadCached(a.Updates.Key, a.Updates.Cache, version.Version); err == nil {
			da, ok := c.Manifest.DarwinAsset()
			if !ok {
				http.Error(w, "this release has no macOS agent", http.StatusNotFound)
				return
			}
			sum = da.SHA256
		}
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = fmt.Fprint(w, joinMacScriptText(a.serverAddr(r), pki.Fingerprint(a.Keys.TLSDER), pin, r.PathValue("token"), sum)) //nolint:gosec // plain text for a shell: the token is checked above, the address is made safe by serverAddr
}
