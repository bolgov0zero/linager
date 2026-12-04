#!/bin/sh
# The version of a local build: the one that follows the newest tag. After a beta comes the next beta, after a stable release
# the next stable one. With a tag given as the argument it answers for that tag (for a check of the rule).
set -eu
tag="${1:-$(git -C "$(dirname "$0")" -c versionsort.suffix=- tag --list 'v*' --sort=-v:refname 2>/dev/null | head -1)}"
v="${tag#v}"
case "$v" in
  [0-9]*.[0-9]*.[0-9]*-beta.[0-9]*) echo "${v%.*}.$((${v##*.} + 1))" ;;
  *-*) echo "a tag of an unknown shape: $tag" >&2; exit 1 ;;
  [0-9]*.[0-9]*.[0-9]*) echo "${v%.*}.$((${v##*.} + 1))" ;;
  *) echo "no version tag: set LINAGER_VERSION" >&2; exit 1 ;;
esac
