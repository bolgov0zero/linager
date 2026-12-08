#!/bin/sh
# Signs the Android application with the key of the project:  android-sign.sh <apk>
# ANDROID_SIGN_P12 is the base64 of the PKCS#12 file, ANDROID_SIGN_PASSWORD its password (packaging/android-signing-setup.sh
# makes both). The signature of the build is replaced; the APK changes only when the certificate of the result is the one
# in android/signing-cert.sha256, so a release cannot go out with another key and lock the phones out of updates.
set -eu
apk="${1:?usage: android-sign.sh <apk>}"
: "${ANDROID_SIGN_P12:?the key is not set: run packaging/android-signing-setup.sh}" "${ANDROID_SIGN_PASSWORD:?the password of the key is not set}"
cert_file="${LINAGER_ANDROID_CERT_FILE:-$(dirname "$0")/../android/signing-cert.sha256}"
apksigner="${APKSIGNER:-${ANDROID_HOME:-$HOME/Library/Android/sdk}/build-tools/37.0.0/apksigner}"

die() { printf 'Error: %s\n' "$*" >&2; exit 1; }

[ -f "$apk" ] || die "no such file: $apk"
[ -s "$cert_file" ] || die "no fingerprint of the key in $cert_file: run packaging/android-signing-setup.sh and commit the file"
want=$(tr -d ' \r\n' < "$cert_file")

umask 077
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT INT TERM
printf '%s' "$ANDROID_SIGN_P12" | base64 -d > "$tmp/key.p12"
export ANDROID_SIGN_PASSWORD
"$apksigner" sign --ks "$tmp/key.p12" --ks-type PKCS12 --ks-key-alias linager --ks-pass env:ANDROID_SIGN_PASSWORD \
  --v4-signing-enabled false --out "$tmp/signed.apk" "$apk"
certs=$("$apksigner" verify --print-certs "$tmp/signed.apk") || die "the signature does not verify"
got=$(printf '%s\n' "$certs" | sed -n 's/.*certificate SHA-256 digest: *//p' | sort -u)
[ "$got" = "$want" ] || die "signed with another certificate: ${got:-none}, expected $want"

cp "$tmp/signed.apk" "$apk"
chmod 644 "$apk"
echo "signed: $apk ($want)"
