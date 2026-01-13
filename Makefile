.PHONY: help test lint fmt build clean release prerelease release-local licenses check-headers

# Default target
.DEFAULT_GOAL := help

# Binary name
BINARY := goshlink
MOD := $(shell go list -m)

# Read version from VERSION file and append -dev for local builds
VERSION := $(shell cat VERSION 2>/dev/null || echo "dev")
GIT_SHA := $(shell git rev-parse --short HEAD 2>/dev/null || echo "unknown")
DEV_VERSION := $(VERSION)-dev-$(GIT_SHA)

help:
	@echo "Available targets:"
	@echo "  help          - Show this help message (default)"
	@echo "  test          - Run lint and all tests"
	@echo "  lint          - Check code formatting"
	@echo "  fmt           - Fix code formatting"
	@echo "  build         - Build the goshlink binary with version"
	@echo "  clean         - Remove build artifacts"
	@echo "  release       - Trigger release workflow (requires gh CLI)"
	@echo "  prerelease    - Trigger prerelease workflow with auto-increment (requires gh CLI)"
	@echo "  release-local - Test release build locally (requires goreleaser)"
	@echo "  licenses      - Collect third-party licenses into LICENSES/ (requires go-licenses)"
	@echo "  check-headers - Verify SPDX license headers in Go files"

lint:
	@echo "Checking code formatting..."
	@test -z "$$(gofmt -l .)" || { echo "Files need formatting:"; gofmt -l .; exit 1; }

fmt:
	gofmt -w .

test: lint
	go test ./...

build:
	go build -ldflags "-X main.version=$(DEV_VERSION)" -o $(BINARY) ./cmd/goshlink

clean:
	rm -rf $(BINARY) dist/ LICENSES/ *.test
	go clean

release:
	@command -v gh >/dev/null 2>&1 || { echo "Error: gh CLI not installed. See: https://cli.github.com/"; exit 1; }
	@echo "Triggering release workflow for version $(VERSION)..."
	gh workflow run release.yaml

prerelease:
	@command -v gh >/dev/null 2>&1 || { echo "Error: gh CLI not installed. See: https://cli.github.com/"; exit 1; }
	@VERSION=$$(cat VERSION); \
	LAST_RC=$$(gh release list --json tagName -q '.[].tagName' 2>/dev/null | grep "^v$${VERSION}-rc" | sed 's/.*-rc//' | sort -n | tail -1); \
	NEXT_RC=$$(( $${LAST_RC:-0} + 1 )); \
	echo "Creating prerelease: v$${VERSION}-rc$${NEXT_RC}"; \
	gh workflow run release.yaml -f prerelease_suffix="-rc$${NEXT_RC}"

release-local:
	@command -v goreleaser >/dev/null 2>&1 || { echo "Error: goreleaser not installed. See: https://goreleaser.com/install/"; exit 1; }
	goreleaser release --snapshot --clean --skip=publish

# Collect third-party license texts under LICENSES/
licenses:
	@command -v go-licenses >/dev/null 2>&1 || { echo "Error: go-licenses not installed. Install with: go install github.com/google/go-licenses@latest"; exit 1; }
	@echo "Collecting third-party licenses to LICENSES/ ..."
	rm -rf LICENSES
	go-licenses save ./cmd/goshlink --save_path=LICENSES --ignore $(MOD)
	@echo "Done. Include LICENSES/ in releases (configured in .goreleaser.yaml)."

# Check all Go files include SPDX header for GPL-3.0-only
check-headers:
	@command -v rg >/dev/null 2>&1 || { echo "Error: ripgrep (rg) not installed. Install from https://github.com/BurntSushi/ripgrep"; exit 1; }
	@missing=$$(rg --files-without-match "^// SPDX-License-Identifier: GPL-3.0-only" --glob '!**/vendor/**' --glob '!**/LICENSES/**' --glob '*.go' || true); \
	if [ -n "$$missing" ]; then \
	  echo "Missing SPDX headers in:"; echo "$$missing"; exit 1; \
	else \
	  echo "All Go files contain SPDX GPL-3.0-only headers."; \
	fi
