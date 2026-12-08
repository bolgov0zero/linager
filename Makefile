VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
COMMIT  ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo none)
DATE    ?= $(shell date -u +%Y-%m-%dT%H:%M:%SZ)
PKG     := github.com/bolgov0zero/linager/internal/version
LDFLAGS := -s -w -X $(PKG).Version=$(VERSION) -X $(PKG).Commit=$(COMMIT) -X $(PKG).Date=$(DATE)

# Architectures of the release binaries (GOARCH values); `make build ARCHES=amd64` builds one.
ARCHES ?= amd64 arm64

.PHONY: all build build-windows build-macos test lint clean ios-test ios-ipa android-apk

all: build

build:
	mkdir -p bin
	for arch in $(ARCHES); do \
		GOOS=linux GOARCH=$$arch CGO_ENABLED=0 go build -trimpath -ldflags "$(LDFLAGS)" -o bin/linager_linux_$$arch ./cmd/linager || exit 1; \
	done

# The Windows agent: no server inside.
build-windows:
	mkdir -p bin
	GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags "$(LDFLAGS)" -o bin/linager-agent_windows_amd64.exe ./cmd/linager
	GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags "-H=windowsgui $(LDFLAGS)" -o bin/linager-quicksupport_windows_amd64.exe ./cmd/linager-quicksupport

# The macOS agent (Apple silicon). It is built on a Mac: reading the screen and the figures of the system need cgo.
# The signature is the ad-hoc one with a fixed identifier.
build-macos:
	mkdir -p bin
	GOOS=darwin GOARCH=arm64 CGO_ENABLED=1 MACOSX_DEPLOYMENT_TARGET=14.0 go build -trimpath -ldflags "$(LDFLAGS)" -o bin/linager-agent_macos_arm64 ./cmd/linager
	codesign --force --sign - --identifier app.linager.agent bin/linager-agent_macos_arm64

test:
	go vet ./... && go test -race ./...

# The iOS client (ios/): the tests of its logic run on the Mac, the IPA is built without a signature and installed by a sideloading tool.
ios-test:
	cd ios && swift test

ios-ipa:
	ios/build-ipa.sh

# The Android client (android/); the release builds it with the same script (.github/workflows/android-release.yml).
android-apk:
	android/build-apk.sh

lint:
	golangci-lint run
	shellcheck install.sh

clean:
	rm -rf bin ios/build
