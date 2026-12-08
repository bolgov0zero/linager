#!/bin/sh
# Tests and builds the applications for Android (the client and Quick Support) and puts the packages into android/dist. The tests of
# the client need python3 and openssl, the core of Quick Support needs Go.
# Needed once: brew install openjdk@17 && brew install --cask android-commandlinetools, then with its sdkmanager (it asks to accept the licence):
#   sdkmanager --sdk_root="$HOME/Library/Android/sdk" "platform-tools" "platforms;android-37.2" "build-tools;37.0.0" "ndk;28.2.13676358"
# and for the RDP library: rustup with `rustup target add aarch64-linux-android armv7-linux-androideabi`.
# A local build takes the version in app/build.gradle.kts; LINAGER_VERSION=1.14.1 chooses another one.
set -eu
cd "$(dirname "$0")"
export JAVA_HOME="${JAVA_HOME:-/opt/homebrew/opt/openjdk@17}"
export ANDROID_HOME="${ANDROID_HOME:-$HOME/Library/Android/sdk}"
export LINAGER_ANDROID_BUILD="${LINAGER_ANDROID_BUILD:-$HOME/.cache/linager-android}"

[ -x "$JAVA_HOME/bin/java" ] || { echo "JDK 17 is needed: brew install openjdk@17" >&2; exit 1; }
[ -d "$ANDROID_HOME/platforms" ] || { echo "the Android SDK is needed in $ANDROID_HOME (see the head of this script)" >&2; exit 1; }

python3 tools/gen.py
# the RDP core in Rust (see rdp/build.sh)
sh rdp/build.sh
# the core of Quick Support in Go (see qs/core.sh)
sh qs/core.sh
./gradlew --project-cache-dir "$LINAGER_ANDROID_BUILD/project-cache" testDebugUnitTest :qs:testFullDebugUnitTest assembleRelease

version=$(sed -n 's/.*"versionName": "\(.*\)".*/\1/p' "$LINAGER_ANDROID_BUILD/app/outputs/apk/release/output-metadata.json")
mkdir -p dist
cp "$LINAGER_ANDROID_BUILD/app/outputs/apk/release/app-release.apk" "dist/Linager-$version.apk"
cp "$LINAGER_ANDROID_BUILD/qs/outputs/apk/full/release/qs-full-release.apk" "dist/Linager_QS-$version.apk"
cp "$LINAGER_ANDROID_BUILD/qs/outputs/apk/view/release/qs-view-release.apk" "dist/Linager_QS_screen-$version.apk"
# On the owner's Mac the key of the project is at hand (packaging/android-signing-setup.sh): the package then installs over a release.
keys="${LINAGER_SIGNING_DIR:-$HOME/.linager-signing}"
if [ -f "$keys/linager-android.p12" ]; then
  ANDROID_SIGN_P12=$(base64 < "$keys/linager-android.p12") ANDROID_SIGN_PASSWORD=$(cat "$keys/android-password") \
    sh ../packaging/android-sign.sh "dist/Linager-$version.apk"
  ANDROID_SIGN_P12=$(base64 < "$keys/linager-android.p12") ANDROID_SIGN_PASSWORD=$(cat "$keys/android-password") \
    sh ../packaging/android-sign.sh "dist/Linager_QS-$version.apk"
  ANDROID_SIGN_P12=$(base64 < "$keys/linager-android.p12") ANDROID_SIGN_PASSWORD=$(cat "$keys/android-password") \
    sh ../packaging/android-sign.sh "dist/Linager_QS_screen-$version.apk"
fi
echo "dist/Linager-$version.apk"
echo "dist/Linager_QS-$version.apk"
echo "dist/Linager_QS_screen-$version.apk"
