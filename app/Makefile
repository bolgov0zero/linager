# The desktop application. It is a separate Go module (the server and the agent must build without a web view).
VERSION ?= dev
# macOS: the framework needs 12 or newer; without it the linker warns about every object file
export MACOSX_DEPLOYMENT_TARGET ?= 12.0

.PHONY: frontend test build bundle zip run headless clean

frontend:
	cd frontend && npm ci && npm run build && touch dist/.gitkeep

test: frontend
	cd frontend && npm run check && node --test src/lib/*.test.mjs src/lib/settings/*.test.mjs src/lib/assistant/*.test.mjs src/lib/console/*.test.mjs src/lib/desktop/*.test.mjs src/lib/editor/*.test.mjs src/lib/keys/*.test.mjs src/lib/server/*.test.mjs ../internal/webproxy/*.test.mjs
	go vet ./... && go test ./internal/...

build: frontend
	mkdir -p bin && go build -ldflags "-X main.version=$(VERSION)" -o bin/linager-app .

# macOS: bin/Linager.app (ad-hoc signed, not by a developer: see docs/ru/app.md) and a zip to hand over
bundle: build
	./build/macos/bundle.sh $(VERSION)

zip: bundle
	cd bin && ditto -c -k --norsrc --noextattr --noqtn --noacl --keepParent Linager.app linager-desktop_macos_$$(uname -m).zip

# the window of the application (a connection to a server is asked for on the first start)
run: build
	./bin/linager-app

# the interface on a local address, without a window: open the printed address in a browser (development, tests)
headless: build
	./bin/linager-app -headless

clean:
	rm -rf bin frontend/dist/* && touch frontend/dist/.gitkeep
