#!/bin/sh
# Signs the macOS agent with the project's own certificate:  macos-sign.sh <binary>
# MACOS_SIGN_P12 is the base64 of the PKCS#12 file, MACOS_SIGN_PASSWORD its password (packaging/macos-signing-setup.sh
# makes both). The certificate is self-signed: it does not make macOS trust the program, it gives every version the
# same identity, so the permissions a person gave to the agent (screen recording, accessibility) survive its updates.
set -eu
BIN="${1:?usage: macos-sign.sh <binary>}"
: "${MACOS_SIGN_P12:?the certificate is not set}" "${MACOS_SIGN_PASSWORD:?the password of the certificate is not set}"
umask 077
tmp=$(mktemp -d)
kc="$tmp/sign.keychain-db"
trap 'security delete-keychain "$kc" >/dev/null 2>&1 || true; rm -rf "$tmp"' EXIT INT TERM
printf '%s' "$MACOS_SIGN_P12" | base64 -d > "$tmp/cert.p12"
kpass=$(/usr/bin/openssl rand -hex 16)
security create-keychain -p "$kpass" "$kc"
security unlock-keychain -p "$kpass" "$kc"
security import "$tmp/cert.p12" -k "$kc" -P "$MACOS_SIGN_PASSWORD" -T /usr/bin/codesign >/dev/null
security set-key-partition-list -S apple-tool:,apple: -s -k "$kpass" "$kc" >/dev/null
# A build machine is thrown away after the job; on a person's Mac the list of keychains is not touched.
if [ -n "${CI:-}" ]; then
  # shellcheck disable=SC2046
  security list-keychains -d user -s "$kc" $(security list-keychains -d user | tr -d '"')
fi
id=$(security find-identity -p codesigning "$kc" | awk '$2 ~ /^[0-9A-F]+$/ && length($2) == 40 {print $2; exit}')
[ -n "$id" ] || { echo "no signing identity in the certificate" >&2; exit 1; }
codesign --force --sign "$id" --keychain "$kc" --identifier app.linager.agent "$BIN"
codesign --verify --strict "$BIN"
requirement=$(codesign -d -r- "$BIN" 2>&1 | grep designated || true)
case "$requirement" in
  *'identifier "app.linager.agent" and certificate leaf'*) echo "signed: $requirement" ;;
  *) echo "unexpected identity of the signed program: $requirement" >&2; exit 1 ;;
esac
