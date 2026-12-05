#!/bin/sh
# Builds the RDP library of the Android application for the two kinds of processors it is made for and puts it where Gradle takes it.
# Needs rustup with the Android targets and the Android NDK (docs/en/android.md).
set -eu
cd "$(dirname "$0")"

NDK_VERSION="${LINAGER_NDK:-28.2.13676358}"
SDK="${ANDROID_HOME:-$HOME/Library/Android/sdk}"
NDK="${ANDROID_NDK_HOME:-$SDK/ndk/$NDK_VERSION}"
[ -d "$NDK" ] || { echo "no Android NDK at $NDK: install ndk;$NDK_VERSION with sdkmanager" >&2; exit 1; }
BIN=$(echo "$NDK"/toolchains/llvm/prebuilt/*/bin)
command -v rustup >/dev/null || { echo "rustup is needed (the Android targets of Rust)" >&2; exit 1; }
RUSTC=$(rustup which --toolchain stable rustc)
CARGO=$(rustup which --toolchain stable cargo)
export RUSTC
# the build of the sources stays out of the working tree, as the one of Gradle
export CARGO_TARGET_DIR="${CARGO_TARGET_DIR:-$HOME/.cache/linager-android/rdp}"

OUT=../app/src/main/jniLibs
for pair in "aarch64-linux-android:arm64-v8a:aarch64-linux-android26" "armv7-linux-androideabi:armeabi-v7a:armv7a-linux-androideabi26"; do
	target=${pair%%:*}
	rest=${pair#*:}
	abi=${rest%%:*}
	clang=${rest#*:}
	rustup target list --toolchain stable --installed | grep -qx "$target" || { echo "run: rustup target add $target" >&2; exit 1; }
	name=$(echo "$target" | tr 'a-z-' 'A-Z_')
	under=$(echo "$target" | tr '-' '_')
	env "CARGO_TARGET_${name}_LINKER=$BIN/$clang-clang" "CC_${under}=$BIN/$clang-clang" "AR_${under}=$BIN/llvm-ar" \
		"CARGO_TARGET_${name}_RUSTFLAGS=-C link-arg=-Wl,-z,max-page-size=16384" \
		"$CARGO" build --release --target "$target"
	mkdir -p "$OUT/$abi"
	cp "$CARGO_TARGET_DIR/$target/release/liblinager_rdp_jni.so" "$OUT/$abi/"
done
ls -l "$OUT"/*/liblinager_rdp_jni.so
