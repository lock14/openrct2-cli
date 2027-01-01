BIN ?= bin/rct
PREFIX ?= $(HOME)/.local/bin
GOLANGCI_LINT ?= golangci-lint
TW_LINT ?= tw-lint
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
COMMIT ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo "none")
DATE ?= $(shell date -u +"%Y-%m-%dT%H:%M:%SZ")
LDFLAGS ?= -s -w -X main.version=$(VERSION) -X main.commit=$(COMMIT) -X main.date=$(DATE)

.PHONY: all build build-docs install test bench check lint docs-lint vulncheck mutation format tidy clean help format-check tidy-check

all: build

help:
	@echo "openrct2-cli developer targets:"
	@echo "  make build        - Compile bin/rct static binary"
	@echo "  make install      - Install binary to $(PREFIX)/rct"
	@echo "  make test         - Run full Go test suite with -race and -shuffle=on"
	@echo "  make bench        - Run performance benchmarks with allocation tracking"
	@echo "  make lint         - Run cross-OS go vet, pinned golangci-lint, and desktop-file-validate"
	@echo "  make docs-lint    - Run rct-dev lint and optional tw-lint docs verification"
	@echo "  make vulncheck    - Run pinned govulncheck (tools.mod)"
	@echo "  make mutation     - Run pinned gremlins mutation testing (tools.mod)"
	@echo "  make build-docs   - Regenerate docs/reference.md add-ons table from catalog/*.json"
	@echo "  make format       - Run gofmt -s to format all Go source files"
	@echo "  make format-check - Verify Go source files are formatted cleanly"
	@echo "  make tidy         - Verify module checksums and download dependencies"
	@echo "  make tidy-check   - Verify go.mod and go.sum are tidy with zero diff"
	@echo "  make check        - Run formatting, tidy, lint, docs-lint, tests, and path audit"
	@echo "  make clean        - Remove build artifacts"
	@echo ""
	@echo "For OpenRCT2 setup and playing, use the CLI:"
	@echo "  rct setup         - 4-step setup (discovery, configs, pinned engine, asset packs)"
	@echo "  rct               - Launch OpenRCT2 directly (or 'rct <park-or-save>')"
	@echo "  rct addons        - Manage official audio and music packs and JavaScript plugins"
	@echo "  rct --help        - View all available commands and flags"

build:
	@mkdir -p bin
	go build -ldflags "$(LDFLAGS)" -o $(BIN) ./cmd/rct

install: build
	@mkdir -p $(PREFIX)
	cp $(BIN) $(PREFIX)/rct
	@echo "✓ Successfully installed rct to $(PREFIX)/rct"

format:
	@echo "Formatting Go source files..."
	@gofmt -s -w .

tidy:
	@echo "Verifying module hygiene..."
	@go mod verify
	@go mod download

lint:
	@echo "Running cross-OS go vet..."
	@GOOS=linux GOARCH=amd64 go vet ./...
	@GOOS=darwin GOARCH=arm64 go vet ./...
	@GOOS=windows GOARCH=amd64 go vet ./...
	@echo "Running golangci-lint..."
	@go tool -modfile=tools.mod golangci-lint run ./...
	@if command -v desktop-file-validate >/dev/null 2>&1; then \
		echo "Validating FreeDesktop launcher..."; \
		desktop-file-validate configs/desktop/OpenRCT2.desktop; \
	fi

vulncheck:
	@echo "Running govulncheck..."
	@go tool -modfile=tools.mod govulncheck ./...

mutation:
	@echo "Running gremlins mutation testing..."
	@go tool -modfile=tools.mod gremlins unleash --schemata --test-memory-limit 512M --timeout-max 15s ./internal/... ./cmd/rct

docs-lint:
	@echo "Running catalog and documentation lint..."
	@go run ./cmd/rct-dev lint .
	@if command -v $(TW_LINT) >/dev/null 2>&1; then \
		echo "Running tw-lint..."; \
		$(TW_LINT) docs .; \
	else \
		echo "Skipping tw-lint (not found on PATH; set TW_LINT=/path/to/tw-lint to enable)"; \
	fi

build-docs:
	@echo "Synchronizing docs/reference.md add-ons table..."
	@go run ./cmd/rct-dev build .

test:
	go test -v -race -shuffle=on ./...

bench:
	go test -run='^$$' -bench=. -benchmem ./...

check: format-check tidy-check lint docs-lint test
	@echo "Auditing path invariants..."
	@! grep -rE '/home/[a-zA-Z0-9_-]+' internal/ catalog/ configs/ cmd/ skills/
	@echo "✓ All checks, linters, and tests passed!"

format-check:
	@echo "Checking formatting..."
	@if [ -n "$$(gofmt -s -l .)" ]; then \
		echo "The following files are not formatted properly:"; \
		gofmt -s -l .; \
		echo "Run 'make format' or 'gofmt -s -w .' locally."; \
		exit 1; \
	fi

tidy-check:
	@echo "Checking go mod tidy..."
	@go mod verify
	@go mod tidy
	@git diff --exit-code go.mod go.sum

clean:
	rm -rf bin/
