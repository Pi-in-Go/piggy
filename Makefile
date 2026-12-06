GOWORK := off
export GOWORK

INSTALL_DIR ?= $(HOME)/.local/bin
DIST_DIR ?= dist

TARGETS := darwin/arm64 darwin/amd64 linux/amd64 linux/arm64 windows/amd64

.PHONY: build build-all test vet install clean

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

test:
	go test -count=1 -race ./internal/fleet ./internal/runtime ./internal/server
	cd cmd/piggy-desktop && go test -count=1 -race .

install:
	mkdir -p $(INSTALL_DIR)
	cd cmd/piggy-desktop && CGO_ENABLED=0 go build -trimpath -o $(INSTALL_DIR)/piggy.tmp .
	mv -f $(INSTALL_DIR)/piggy.tmp $(INSTALL_DIR)/piggy

clean:
	rm -rf $(DIST_DIR)
