# Contributing to `openrct2-cli`

Thank you for contributing to `openrct2-cli`. This guide covers building the `rct` binary from source, the repository
layout, curated catalog conventions, configuration template hygiene, and the local verification workflow.

## Prerequisites

- Go 1.27 or newer, verified with `go version`.
- GNU Make for optional convenience targets on Linux and macOS.
- `revive` for static analysis, installed with `go install github.com/mgechev/revive@latest` and enforced in CI.
- `desktop-file-validate` on Linux, provided by `desktop-file-utils` and enforced in CI.

## Building and testing locally

Run these common `Makefile` targets during local development:

```bash
# Compile static binary to bin/rct
make build

# Run full unit test suite with race detector and test shuffling
make test

# Run benchmarks with allocation tracking
make bench

# Format, verify module hygiene, lint, test, and audit path invariants
make check
```

Every `Makefile` target supports repeatable local builds and CI parity:

| Target | Description |
| :--- | :--- |
| `make build` | Compiles the static `bin/rct` binary with version metadata |
| `make install` | Builds and copies `rct` into `$(PREFIX)` (`~/.local/bin` by default) |
| `make test` | Runs all unit tests with `-race` and `-shuffle=on` |
| `make bench` | Runs Go benchmarks with `-benchmem` allocation tracking |
| `make lint` | Runs `go vet`, `revive`, and `desktop-file-validate` |
| `make format` | Formats all Go source files with `gofmt -s -w .` |
| `make format-check` | Fails if any Go file differs from `gofmt -s` output |
| `make tidy` | Runs `go mod verify` and `go mod download` |
| `make tidy-check` | Verifies `go.mod` and `go.sum` match `go mod tidy` with a clean diff |
| `make check` | Runs `format-check`, `tidy-check`, `lint`, `test`, and the personal path audit |
| `make clean` | Removes generated `bin/` build artifacts |
| `make help` | Prints available developer targets and common CLI commands |

## Project architecture

The repository keeps all embedded templates and catalog entities at the root and separates CLI command wiring from
reusable domain packages under `internal/`:

| Path | Purpose |
| :--- | :--- |
| `embed.go` | Single root `embed.FS` bundling `catalog/*.json`, `configs/openrct2/*`, and `configs/desktop/*` |
| `catalog/` | Declarative JSON definitions for release channels (`channel.*.json`) and add-ons (`addon.*.json`) |
| `docs/` | End-user workflow guide (`docs/guide.md`) and unified lookup tables (`docs/reference.md`) |
| `configs/openrct2/` | Tokenized `config.ini` template and W, A, S, and D (WASD) `shortcuts.json` |
| `configs/desktop/` | FreeDesktop-compliant `OpenRCT2.desktop` template and 256x256 `openrct2.png` icon |
| `cmd/rct/` | Cobra CLI command tree (`rct`, `setup`, `engine`, `games`, `addons`, and `config`) |
| `internal/catalog/` | Strict JSON entity decoder, two-layer `catalog.d` loader, and shorthand query matcher |
| `internal/config/` | XDG Base Dir, macOS `Application Support`, and Windows `Programs` path resolution plus `config.json` |
| `internal/content/` | Verified downloader and `os.OpenRoot` extractor for `.parkap`, `.parkobj`, `.parkseq`, and `.js` |
| `internal/display/` | Native display resolution detection and HiDPI `window_scale` calculation |
| `internal/engine/` | GitHub Releases installer for `release` and `develop`, `.app` and `.zip` extractor, and launcher |
| `internal/fsutil/` | Atomic file, JSON, and symlink writes, change-detected backups, jailed ZIP extraction, and SHA-256 downloads |
| `internal/gamedata/` | Steam `libraryfolders.vdf` parser and case-insensitive RCT2, *RollerCoaster Tycoon Classic*, and RCT1 asset validators |
| `internal/rctcfg/` | Non-clobbering INI editor, template renderer, FreeDesktop deployer, diff, and reverse sync |
| `internal/repolint/` | Catalog, template, documentation, and `docs/reference.md` table parity linter |

## Adding or updating curated add-ons

Define each curated asset pack or JavaScript plugin in `catalog/addon.<id>.json` with a verified 64-character lowercase
SHA-256 hex digest:

```json
{
  "schema_version": 1,
  "kind": "addon",
  "id": "benchwarmer",
  "display_name": "Benchwarmer",
  "addon_type": "plugin",
  "category": "Footpaths and guests",
  "author": "tubbo",
  "version": "v1.2.0",
  "description": "Automatically populate footpaths with benches, bins, lamps, and queue TVs",
  "aliases": [
    "benches"
  ],
  "homepage": "https://github.com/tubbo/openrct2-benchwarmer",
  "source": {
    "repo": "tubbo/openrct2-benchwarmer",
    "url": "https://github.com/tubbo/openrct2-benchwarmer/releases/download/v1.2.0/benchwarmer.js",
    "sha256": "8d2ffac0a2657ed1f16efb5bbd655293442795eb1e615ed6f095e6c8fb89fd74",
    "mode": "file",
    "target_path": "plugin/benchwarmer.js"
  },
  "targets": [
    "plugin/benchwarmer.js"
  ]
}
```

After adding or updating any `catalog/addon.*.json` file, rebuild and synchronize `docs/reference.md`:

```bash
# 1. Rebuild the binary so embedded catalog assets include your changes
make build

# 2. Regenerate the curated add-ons table in docs/reference.md
./bin/rct addons build

# 3. Validate catalog schemas, SHA-256 digests, and reference table parity
./bin/rct addons lint
```

## Updating OpenRCT2 configuration templates

Never commit personal usernames, home directory paths, or monitor-specific resolutions into `configs/`. To pull in-game
tweaks back into repository templates safely, run:

```bash
# Pulls live config.ini, shortcuts.json, and OpenRCT2.desktop while sanitizing personal values to tokens
./bin/rct config sync

# Inspect git diff and run validation
git diff configs/
make check
```

## Coding standards

- Keep Go source lines and Markdown documentation lines at or below 120 characters (`revive.toml` and `.tw-lint.yaml`),
  and wrap Go doc comments and prose implementation comments at 80 columns.
- Document every exported Go package, type, constant, variable, function, and method with a complete sentence starting
  with the symbol name.
- Write command output through `cmd.OutOrStdout()` and diagnostics through `cmd.ErrOrStderr()` so CLI commands stay
  testable in-memory without subprocesses.
- Never perform unverified HTTP downloads or unjailed ZIP extractions. Route downloads through
  `fsutil.DownloadVerifiedContext` and archive extraction through `fsutil.ExtractZip` or `fsutil.ExtractZipFiles`.
- Add table-driven unit tests for new or modified package behavior using `t.TempDir()` and `httptest.Server`.

## Pull request checklist

Before opening a pull request:

1. Run `make check` to verify formatting, `go mod tidy`, static analysis (`go vet`, `revive`, and
   `desktop-file-validate`), and race-enabled tests. Confirm the personal path audit also passes.
2. Run `./bin/rct addons lint` after rebuilding `bin/rct` if you touched `catalog/`, `configs/`, or documentation.
3. Update `README.md`, `docs/`, `CONTRIBUTING.md`, `AGENTS.md`, and `llms.txt` in the same pull request whenever CLI
   surfaces or package structures change.
4. Keep your pull request description structured under `## Summary` and `## Verification` matching
   `.github/PULL_REQUEST_TEMPLATE.md`.
