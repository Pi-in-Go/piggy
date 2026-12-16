GOWORK := off
export GOWORK

INSTALL_DIR ?= $(HOME)/.local/bin
DIST_DIR ?= dist

TARGETS := darwin/arm64 darwin/amd64 linux/amd64 linux/arm64 windows/amd64

.PHONY: build build-all test test-e2e vet portmap-check install clean

build:
	mkdir -p $(DIST_DIR)
	CGO_ENABLED=0 go build -trimpath -o $(DIST_DIR)/piggy-cli ./cmd/piggy
	cd cmd/piggy-desktop && CGO_ENABLED=0 go build -trimpath -o ../../$(DIST_DIR)/piggy .

build-all:
	mkdir -p $(DIST_DIR)
	@set -eu; \
	for target in $(TARGETS); do \
		goos=$${target%/*}; \
		goarch=$${target#*/}; \
		ext=""; \
		if [ "$$goos" = "windows" ]; then ext=".exe"; fi; \
		echo "Building $$goos/$$goarch..."; \
		CGO_ENABLED=0 GOOS="$$goos" GOARCH="$$goarch" go build -trimpath -o "$(DIST_DIR)/piggy-cli-$$goos-$$goarch$$ext" ./cmd/piggy; \
		(cd cmd/piggy-desktop && CGO_ENABLED=0 GOOS="$$goos" GOARCH="$$goarch" go build -trimpath -o "../../$(DIST_DIR)/piggy-$$goos-$$goarch$$ext" .); \
	done

vet:
	go vet ./...
	cd cmd/piggy-desktop && go vet .

portmap-check:
	python3 scripts/check-portmap.py

test:
	go test -count=1 -race ./internal/fleet ./internal/runtime ./internal/server
	cd cmd/piggy-desktop && go test -count=1 -race .

test-e2e:
	@set -eu; \
	CHROME="$${CHROME_BIN:-}"; \
	if [ -z "$$CHROME" ]; then \
		for p in "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome" "$$(command -v google-chrome 2>/dev/null || true)" "$$(command -v chromium 2>/dev/null || true)" "$$(command -v chromium-browser 2>/dev/null || true)"; do \
			if [ -n "$$p" ] && [ -x "$$p" ]; then CHROME="$$p"; break; fi; \
		done; \
	fi; \
	if [ -z "$$CHROME" ] || ! command -v bun >/dev/null 2>&1; then \
		echo "SKIP test-e2e: missing Chrome/Chromium (CHROME_BIN) or bun"; \
		exit 0; \
	fi; \
	export CHROME_BIN="$$CHROME"; \
	bun internal/server/testdata/move_drag_transcript_e2e.mjs; \
	bun internal/server/testdata/things_views_e2e.mjs; \
	bun internal/server/testdata/remote_browser_e2e.mjs

install:
	mkdir -p $(INSTALL_DIR)
	cd cmd/piggy-desktop && CGO_ENABLED=0 go build -trimpath -o $(INSTALL_DIR)/piggy.tmp .
	mv -f $(INSTALL_DIR)/piggy.tmp $(INSTALL_DIR)/piggy

clean:
	rm -rf $(DIST_DIR)
