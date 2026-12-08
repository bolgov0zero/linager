#!/bin/sh
# Run once, by the owner of the repository, on a Mac: makes the post-quantum key (SLH-DSA, minisign 2) that signs the
# releases beside the Ed25519 one, keeps a copy in ~/.linager-signing (readable by you only), puts the secret key into the
# secrets of the GitHub repository and writes the public key to packaging/release-pq.pub (public, commit it; the same
# line is built into the server, the agent and the desktop application).
#
# KEEP THE COPY. The installed programs take updates only when both signatures are good: without this key no installed
# program can be updated any more, and a secret of GitHub cannot be read back.
set -eu
umask 077
cd "$(dirname "$0")/.."
dir="${LINAGER_SIGNING_DIR:-$HOME/.linager-signing}"
key="$dir/linager-release-pq.key"
pub="$dir/linager-release-pq.pub"
public="packaging/release-pq.pub"

die() { printf 'Error: %s\n' "$*" >&2; exit 1; }

command -v gh >/dev/null 2>&1 || die "the GitHub CLI (gh) is needed"
command -v minisign >/dev/null 2>&1 || die "minisign 2 is needed: brew install minisign"
case "$(minisign -v 2>&1)" in
  "minisign 0."* | "minisign 1."*) die "minisign 2 is needed: brew upgrade minisign" ;;
esac
secrets=$(gh secret list) || die "cannot read the secrets of the repository: run 'gh auth login'"

if [ ! -f "$key" ] || [ ! -f "$pub" ]; then
  if [ -f "$public" ] || printf '%s\n' "$secrets" | grep -q '^MINISIGN_PQ_KEY'; then
    die "the project already has a post-quantum key and there is no copy in $dir. Bring the copy back: installed programs would take no update signed with another one."
  fi
  mkdir -p "$dir"
  chmod 700 "$dir"
  # -W: without a password. It would lie next to the key in the same secrets and protect nothing.
  minisign -G -W -p "$pub" -s "$key" >/dev/null
  echo "A new key is in $dir"
else
  echo "Using the key that is in $dir"
fi

line=$(sed -n '2p' "$pub" | tr -d ' \r')
case "$line" in U0*) ;; *) die "$pub is not an SLH-DSA key (it starts with U0)" ;; esac
if [ -f "$public" ] && [ "$(sed -n '2p' "$public" | tr -d ' \r')" != "$line" ]; then
  die "the key in $dir is not the one of the project ($public)"
fi

# a trial signature before anything leaves this Mac
probe=$(mktemp -d)
trap 'rm -rf "$probe"' EXIT INT TERM
echo probe > "$probe/file"
minisign -S -s "$key" -m "$probe/file" -x "$probe/file.minisig2" >/dev/null
minisign -V -p "$pub" -m "$probe/file" -x "$probe/file.minisig2" >/dev/null || die "the trial signature does not verify"

gh secret set MINISIGN_PQ_KEY < "$key"
cp "$pub" "$public"
chmod 644 "$public"

echo
echo "Done. Copy $key and $pub to a safe place (a password manager, an encrypted disk)."
echo "Commit $public."
