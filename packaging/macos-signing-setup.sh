#!/bin/sh
# Run once, by the owner of the repository, on a Mac: makes the certificate that signs the macOS agent, keeps a copy in
# ~/.linager-signing (readable by you only) and puts it into the secrets of the GitHub repository for the release.
#
# KEEP THE COPY. Every Mac gives its permissions to this certificate: with another one they must all be given again.
set -eu
umask 077
cd "$(dirname "$0")/.."
dir="${LINAGER_SIGNING_DIR:-$HOME/.linager-signing}"
p12="$dir/linager-macos.p12"
pass="$dir/password"

die() { printf 'Error: %s\n' "$*" >&2; exit 1; }

command -v gh >/dev/null 2>&1 || die "the GitHub CLI (gh) is needed"
secrets=$(gh secret list) || die "cannot read the secrets of the repository: run 'gh auth login'"

if [ ! -f "$p12" ] || [ ! -f "$pass" ]; then
  if printf '%s\n' "$secrets" | grep -q '^MACOS_SIGN_P12'; then
    die "GitHub already has a certificate and there is no copy in $dir. Bring the copy back: a new certificate would take the permissions away on every Mac."
  fi
  mkdir -p "$dir"
  chmod 700 "$dir"
  tmp=$(mktemp -d)
  trap 'rm -rf "$tmp"' EXIT INT TERM
  cat > "$tmp/cert.cnf" <<'CNF'
[req]
distinguished_name = dn
x509_extensions = ext
prompt = no
[dn]
CN = Linager macOS agent
[ext]
basicConstraints = critical, CA:false
keyUsage = critical, digitalSignature
extendedKeyUsage = critical, codeSigning
CNF
  /usr/bin/openssl rand -hex 24 > "$pass"
  /usr/bin/openssl req -x509 -newkey rsa:3072 -nodes -days 7300 -config "$tmp/cert.cnf" -keyout "$tmp/key.pem" -out "$dir/certificate.pem" 2>/dev/null
  /usr/bin/openssl pkcs12 -export -inkey "$tmp/key.pem" -in "$dir/certificate.pem" -out "$p12" -passout "file:$pass"
  rm -rf "$tmp"
  trap - EXIT INT TERM
  echo "A new certificate is in $dir"
else
  echo "Using the certificate that is in $dir"
fi

encoded=$(base64 < "$p12" | tr -d '\n')
password=$(cat "$pass")

# a trial signature before anything leaves this Mac
probe=$(mktemp -d)
trap 'rm -rf "$probe"' EXIT INT TERM
cp /usr/bin/true "$probe/probe"
MACOS_SIGN_P12="$encoded" MACOS_SIGN_PASSWORD="$password" sh packaging/macos-sign.sh "$probe/probe"

printf '%s' "$encoded" | gh secret set MACOS_SIGN_P12
printf '%s' "$password" | gh secret set MACOS_SIGN_PASSWORD

echo
echo "Done. Copy the folder $dir to a safe place (a password manager, an encrypted disk)."
