#!/bin/sh
# Builds the core of Quick Support (cmd/linager-quicksupport) for the phones, as a native library of the package: Android starts
# programs from there only. Needs Go and the NDK of the project. LINAGER_VERSION chooses the version it reports.
set -eu
cd "$(dirname "$0")/../.."
sdk="${ANDROID_HOME:-$HOME/Library/Android/sdk}"
ndk="$sdk/ndk/28.2.13676358"
bin=$(ls -d "$ndk"/toolchains/llvm/prebuilt/*/bin | head -1)
[ -d "$bin" ] || { echo "the NDK is needed in $ndk" >&2; exit 1; }
out="${LINAGER_ANDROID_BUILD:-$HOME/.cache/linager-android}/qs-core"
version="${LINAGER_VERSION:-1.18.0}"
ldflags="-s -w -X github.com/bolgov0zero/linager/internal/version.Version=v${version#v}"

build() { # <abi> <GOARCH> <compiler>
  mkdir -p "$out/$1"
  CGO_ENABLED=1 GOOS=android GOARCH="$2" GOARM=7 CC="$bin/$3" \
    go build -trimpath -ldflags "$ldflags" -o "$out/$1/liblinagerqs.so" ./cmd/linager-quicksupport
}
build arm64-v8a arm64 aarch64-linux-android33-clang
build armeabi-v7a arm armv7a-linux-androideabi33-clang
