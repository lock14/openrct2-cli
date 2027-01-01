# Contributing to `openrct2-cli`

Thank you for contributing to `openrct2-cli`. This guide covers building the `rct` binary from source, the repository
layout, curated catalog conventions, maintainer tooling (`rct-dev`), and the local verification workflow.

## Prerequisites

- Go 1.27 or newer, verified with `go version`.
- GNU Make for optional convenience targets on Linux and macOS.
- `golangci-lint`, `gremlins`, and `govulncheck` are pinned in `tools.mod` and run via `go tool -modfile=tools.mod`.
- `desktop-file-validate` on Linux, provided by `desktop-file-utils` and enforced in CI.

## Building and testing locally

```bash
make build
make test
make bench
make check
```

| Target | Description |
| :--- | :--- |
| `make build` | Compiles the static `bin/rct` binary with version metadata |
| `make install` | Builds and copies `rct` into `$(PREFIX)` (`~/.local/bin` by default) |
| `make test` | Runs all unit tests with `-race` and `-shuffle=on` |
| `make bench` | Runs Go benchmarks with `-benchmem` allocation tracking |
| `make lint` | Runs cross-OS `go vet`, pinned `tools.mod` `golangci-lint`, and `desktop-file-validate` |
| `make docs-lint` | Runs `go run ./cmd/rct-dev lint .` and optional `tw-lint docs .` |
| `make vulncheck` | Runs pinned `tools.mod` `govulncheck` vulnerability scan |
| `make mutation` | Runs pinned `tools.mod` `gremlins` mutation tests |
| `make build-docs` | Regenerates the curated add-ons table in `docs/reference.md` from `catalog/*.json` |
| `make format` | Formats all Go source files with `gofmt -s -w .` |
| `make format-check` | Fails if any Go file differs from `gofmt -s` output |
| `make tidy` | Runs `go mod verify` and `go mod download` |
| `make tidy-check` | Verifies `go.mod` and `go.sum` match `go mod tidy` with a clean diff |
| `make check` | Runs `format-check`, `tidy-check`, `lint`, `docs-lint`, `test`, and the personal path audit |
| `make clean` | Removes generated `bin/` build artifacts |
| `make help` | Prints available developer targets and common CLI commands |

## Project architecture

| Path | Purpose |
| :--- | :--- |
| `embed.go` | Single root `embed.FS` bundling `catalog/*.json`, `configs/`, and `skills/openrct2-cli/SKILL.md` |
| `catalog/` | Declarative `kebab-case` JSON definitions for channels and add-ons |
| `docs/` | End-user docs (`docs/guide.md`, `docs/customization.md`, `docs/reference.md`) |
| `skills/openrct2-cli/` | Embedded player-facing Agent Skill (`SKILL.md`) |
| `configs/openrct2/` | Tokenized `config.ini` template and WASD `shortcuts.json` |
| `configs/desktop/` | FreeDesktop `OpenRCT2.desktop` template and 256x256 `openrct2.png` icon |
| `cmd/rct/` | Player Cobra CLI subcommands and `doc_parity_test.go` |
| `cmd/rct-dev/` | Maintainer CLI (`lint`, `build`, `cfg sync`) isolated from player builds |
| `internal/catalog/` | Strict JSON entity decoder, shadow-safe `catalog.d` loader, and query matchers |
| `internal/config/` | Platform path resolution (`ResolveFor`, `UserCfgDir`, `StateDir`) and `kebab-case` `config.json` |
| `internal/content/` | SHA-256-verified asset pack and plugin installer and uninstaller |
| `internal/display/` | Native display resolution detection and HiDPI `window_scale` calculation |
| `internal/engine/` | Pinned-default and fail-closed live GitHub Releases installer, extractor, receipts, and launcher |
| `internal/fsutil/` | Atomic writes, backups, `CleanRel`, `SafeJoin`, ZIP extraction, and verified HTTPS downloads |
| `internal/gamedata/` | Bounded VDF parser, cross-platform storefront discovery, and RCT1/RCT2 validators |
| `internal/rctcfg/` | Deterministic INI editor, portable `rctcfg/` overlays, FreeDesktop deployer, diff, and sanitizer |
| `internal/repolint/` | Linter for catalog, templates, and docs; enforces frontmatter, AST, test, and reference parity |

## Adding or updating curated add-ons

Define each curated asset pack or plugin in `catalog/addon.<id>.json` using strict `kebab-case` keys and a verified
64-character lowercase SHA-256 hex digest:

```json
{
  "schema-version": 1,
  "kind": "addon",
  "id": "benchwarmer",
  "display-name": "Benchwarmer",
  "addon-type": "plugin",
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
    "target-path": "plugin/benchwarmer.js"
  },
  "targets": [
    "plugin/benchwarmer.js"
  ]
}
```

After updating `catalog/*.json`, regenerate and lint `docs/reference.md`:

```bash
make build-docs
make docs-lint
```

## Updating OpenRCT2 configuration templates

Never commit personal usernames, home directory paths, or monitor-specific resolutions into `configs/`. Pull live
in-game tweaks back into repository templates with the maintainer CLI:

```bash
go run ./cmd/rct-dev cfg sync .
git diff configs/
make check
```

## Coding standards

- Keep Go source lines and Markdown lines at or below 120 columns (`.golangci.yml`, `revive.toml`, and `.tw-lint.yaml`),
  and wrap Go comments at 80 columns.
- Keep `internal/repolint` test-hygiene AST checks green via `rct-dev lint .`, using
  `// testlint:ignore <rule>: <reason>` only for justified exceptions.
- Maintain native `Fuzz*` suites with seed-reachability tests for parsers and containment invariants (run nightly in
  `.github/workflows/fuzz.yml`).
- Calibrated per-package mutation floors live in `.gremlins.yaml` and run via `.github/workflows/mutation.yml` and
  `make mutation`. Pull requests fail CI if `.gremlins.yaml` floors drop, `.golangci.yml` checks are weakened, or new
  lint suppressions are added unless labeled `allow-gate-change`.
- Keep `api/cli.txt` synchronized with `cmd/rct/cli_golden_test.go` (regenerate intentional changes with
  `UPDATE_CLI_GOLDEN=1 go test ./cmd/rct -run TestCLISurfaceGolden`).
- Release tags run a `verify` job before GoReleaser attaches Syft SPDX SBOMs and `actions/attest` provenance.
  - Job checks: SemVer tag validation, `go mod verify`, `gofmt`, `go mod tidy`, and cross-OS `go vet`.
  - Linting and tests: `rct-dev lint`, `golangci-lint`, race-enabled tests, and `govulncheck`.
- Document every exported Go symbol with a complete sentence starting with the symbol name.
- Keep `github.com/spf13/cobra` as the sole direct runtime Go dependency (`github.com/spf13/pflag` is direct for doc
  parity tests).
- Never import `internal/repolint` from `cmd/rct` or sibling `internal/*` packages.
- Write command output through `cmd.OutOrStdout()` and diagnostics through `cmd.ErrOrStderr()`.
- Route downloads through `fsutil.DownloadVerifiedContext` and ZIP extraction through `fsutil.ExtractZip` or
  `fsutil.ExtractZipFiles`.
- Compare resolved filesystem paths in tests with `os.SameFile` rather than raw string equality against `t.TempDir()`,
  and cover symlinked roots in discovery and archive tests so macOS and Windows path quirks fail locally on Linux.

## Pull request checklist

1. Run `make build-docs` if you modified `catalog/*.json`.
2. Run `make check` and confirm formatting, tidy, static analysis, `docs-lint`, race-enabled tests, and path audits
   pass.
3. Update `README.md`, `docs/`, `skills/openrct2-cli/SKILL.md`, and `CONTRIBUTING.md` in the same pull request whenever
   CLI behavior changes. Keep `AGENTS.md`, `.agents/rules/`, and `llms.txt` in sync too.
4. Structure your PR description under `## Summary` and `## Verification` matching `.github/PULL_REQUEST_TEMPLATE.md`.
