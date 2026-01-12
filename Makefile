.PHONY: help test lint fmt build clean release prerelease release-local

# Default target
.DEFAULT_GOAL := help

# Binary name
BINARY := goshlink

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
	rm -rf $(BINARY) dist/ *.test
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
