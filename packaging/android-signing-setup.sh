#!/bin/sh
# Run once, by the owner of the repository, on a Mac: makes the key that signs the Android application, keeps a copy in
# ~/.linager-signing (readable by you only), puts it into the secrets of the GitHub repository for the release and
# writes the fingerprint of its certificate to android/signing-cert.sha256 (public, commit it).
#
# KEEP THE COPY. A phone takes an update only from the same key: without it everybody removes the application and
# installs it again, and a secret of GitHub cannot be read back.
set -eu
umask 077
cd "$(dirname "$0")/.."
dir="${LINAGER_SIGNING_DIR:-$HOME/.linager-signing}"
p12="$dir/linager-android.p12"
pass="$dir/android-password"
fingerprint="android/signing-cert.sha256"
keytool="${JAVA_HOME:-/opt/homebrew/opt/openjdk@17}/bin/keytool"

die() { printf 'Error: %s\n' "$*" >&2; exit 1; }

command -v gh >/dev/null 2>&1 || die "the GitHub CLI (gh) is needed"
[ -x "$keytool" ] || die "JDK 17 is needed: brew install openjdk@17"
secrets=$(gh secret list) || die "cannot read the secrets of the repository: run 'gh auth login'"

if [ ! -f "$p12" ] || [ ! -f "$pass" ]; then
  if [ -f "$fingerprint" ] || printf '%s\n' "$secrets" | grep -q '^ANDROID_SIGN_P12'; then
    die "the project already has an Android key and there is no copy in $dir. Bring the copy back: with a new key no phone takes the next update."
  fi
  mkdir -p "$dir"
  chmod 700 "$dir"
  openssl rand -hex 24 > "$pass"
  LINAGER_KEY_PASSWORD=$(cat "$pass") "$keytool" -genkeypair -storetype PKCS12 -keystore "$p12" -storepass:env LINAGER_KEY_PASSWORD \
    -alias linager -keyalg RSA -keysize 4096 -sigalg SHA256withRSA -validity 10950 -dname "CN=Linager Android"
  echo "A new key is in $dir"
else
  echo "Using the key that is in $dir"
fi

password=$(cat "$pass")

# the certificate is read with the password before anything leaves this Mac
certificate=$(mktemp)
trap 'rm -f "$certificate"' EXIT INT TERM
LINAGER_KEY_PASSWORD="$password" "$keytool" -exportcert -keystore "$p12" -storepass:env LINAGER_KEY_PASSWORD -alias linager -file "$certificate" >/dev/null 2>&1 ||
  die "the key in $dir cannot be read with its password"
sum=$(openssl dgst -sha256 -r "$certificate" | cut -d ' ' -f 1)
[ "${#sum}" -eq 64 ] || die "cannot count the fingerprint of the certificate"
if [ -f "$fingerprint" ] && [ "$(tr -d ' \r\n' < "$fingerprint")" != "$sum" ]; then
  die "the key in $dir is not the one of the project ($fingerprint)"
fi

base64 < "$p12" | tr -d '\n' | gh secret set ANDROID_SIGN_P12
printf '%s' "$password" | gh secret set ANDROID_SIGN_PASSWORD
printf '%s\n' "$sum" > "$fingerprint"
chmod 644 "$fingerprint"

echo
echo "Done. Copy $p12 and $pass to a safe place (a password manager, an encrypted disk)."
echo "Commit $fingerprint: the release checks the APK against it."
