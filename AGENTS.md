# Agent instructions for `openrct2-cli`

## Commands and workflow

- **Verify before completion**: Run `make check` to run formatting, tidy checks, cross-OS `go vet`, `golangci-lint`
  (`.golangci.yml`, with `revive` fallback), and `desktop-file-validate`. It also runs `docs-lint` (`rct-dev lint .`
  and optional `tw-lint`), race-enabled tests (`-race -shuffle=on`), and the path audit. Run `govulncheck ./...` when
  installed.
- **Fuzzing, mutation testing, and test hygiene**:
  - `rct-dev lint .` enforces AST test-hygiene checks across `*_test.go` files.
  - Keep native `Fuzz*` suites with seed-reachability tests for parsers and containment invariants.
  - Calibrated per-package mutation floors live in `.gremlins.yaml` and run via `.github/workflows/mutation.yml`.
  - Stop clean-room security audits once Critical and High findings hit zero.
- **Cross-platform test hygiene**: Compare resolved paths via `os.SameFile` instead of raw string checks against
  `t.TempDir()`. Cover symlinked roots in discovery and archive tests so macOS and Windows quirks fail on Linux.
- **Catalog and template maintenance**: After editing `catalog/*.json`, run `make build-docs` (`go run ./cmd/rct-dev
  build .`) to synchronize `docs/reference.md`. Use `go run ./cmd/rct-dev cfg sync` for template reverse-syncing.
- **Pure headless CLI**: Keep `openrct2-cli` free of TUI dependencies. `github.com/spf13/cobra` is the sole direct
  runtime dependency (`github.com/spf13/pflag` is direct only for `cmd/rct/doc_parity_test.go`).
- **Documentation parity**: Update player docs (`README.md`, `docs/`, and `skills/openrct2-cli/SKILL.md`) together with
  contributor files (`CONTRIBUTING.md`, `AGENTS.md`, `.agents/rules/`, and `llms.txt`) whenever CLI surfaces change.
  Encode user corrections into `AGENTS.md` or `.agents/rules/*.md` before concluding.

## Scoped domain rules

Read the matching rule file before editing its area:

- **Catalog and downloads**: [catalog-curation.md](.agents/rules/catalog-curation.md) covers `kebab-case` schemas,
  SHA-256 pinning, shadow protection, asset packs versus plugins, and fail-closed engine updates.
- **Documentation and prose**: [documentation-style.md](.agents/rules/documentation-style.md) covers Diátaxis layout,
  player-only boundaries, typography, wrapping limits, and parity checks.

## Architecture and invariants

- **Single root embed**: Embed curated assets once in `embed.go` (`openrct2cli.FS`): `catalog/*.json`,
  `configs/openrct2/*`, `configs/desktop/*`, and `skills/openrct2-cli/SKILL.md`.
- **Maintainer and player split**: Keep repo linting, doc generation, and template reverse-sync inside `cmd/rct-dev`.
  `cmd/rct` must have zero hidden commands and neither `cmd/rct` nor sibling `internal/*` packages may import
  `internal/repolint`.
- **Strict kebab-case and zero legacy shims**: Use hyphenated `kebab-case` across `config.json`, `catalog/*.json`,
  `catalog.d/*.json`, `engine-receipt.json`, and `addon-receipts.json`. Keep external formats untouched (OpenRCT2
  `config.ini` keys and GitHub Releases API fields).
- **Single app env var with XDG state separation**: `RCT_CONFIG_DIR` is the sole app-specific environment variable and
  relocates `ConfigDir`, `CatalogDir`, `UserCfgDir` (`rctcfg/`), and `StateDir` (`state/`). On Linux without
  `RCT_CONFIG_DIR`, `StateDir` uses `$XDG_STATE_HOME/openrct2-cli`.
- **Pinned-by-default engine installs**: `rct setup` and `rct engine install` use curated `pinned` SHA-256 builds by
  default without hitting the GitHub API. `--latest` and `rct engine update` query GitHub Releases and fail closed if
  no valid 64-character SHA-256 digest is present.
- **4-step setup and add-on scoping**: `rct setup` runs discovery (`--from`), config deployment, pinned engine install,
  and `--addons` (default `packs` for official asset packs; `all`, `none`, or comma-separated IDs).
- **Exact lookup for mutations**: `rct addons show` and `rct addons install` use `FindAddon` (aliases and acronyms).
  Destructive `rct addons remove` uses `FindAddonExact` and protects curated catalog entries.
- **Portable config overlays**: `<ConfigDir>/rctcfg/{config.ini,shortcuts.json}` layers user tweaks over curated
  templates on deploy and diff (`rct config save` and `reset`), stripping machine-specific display, path, player-name,
  and audio-device keys.
- **Destructive safety and confinement**:
  - Never commit personal paths, resolutions, or usernames. Keep tokens in `configs/openrct2/config.ini` and
    `configs/desktop/OpenRCT2.desktop`.
  - Write files atomically through `fsutil` with change-detected `.bak.<timestamp>` backups (`MaxBackupsPerFile = 3`).
  - Preserve user saves, scenarios, tracks, and screenshots on `rct config uninstall`.
  - Validate download URLs with `fsutil.ValidateDownloadURL`, reject HTTPS downgrades, verify SHA-256 digests, and
    extract ZIP bundles inside `os.OpenRoot`.
  - Narrow Steam `libraryfolders.vdf` paths strictly to `steamapps/common` and guard recursive scans with depth and
    symlink-cycle limits.
- **Binary naming and controls**: Name the CLI binary `rct` to avoid colliding with upstream `openrct2` and
  `openrct2-cli`. Preserve WASD panning, `Q` and `E` rotation, and `PageUp` and `PageDown` zoom. Keep `SOFTWARE_HWD`,
  `uncap_fps = true`, `use_vsync = true`, `landscape_smoothing = true`, and `enabled_asset_packs = ""`.

## Package layout

- `cmd/rct/`: Player CLI (`rct`, `setup`, `engine`, `games`, `addons`, `config`, `skill`, and `completion`) plus
  `doc_parity_test.go`.
- `cmd/rct-dev/`: Maintainer CLI (`lint`, `build`, `cfg sync`).
- `internal/fsutil/`: Atomic writes, backups, `CleanRel`, `SafeJoin`, ZIP extraction, and verified HTTPS downloads.
- `internal/config/`: Platform paths (`ResolveFor`, `UserCfgDir`, `StateDir`) and strict `kebab-case` `config.json`.
- `internal/catalog/`: Strict entity decoder, shadow-safe two-layer `catalog.d` loader, `FindAddon` and
  `FindAddonExact`, user store.
- `internal/display/`: Bounded primary monitor probing and HiDPI `window_scale` calculation.
- `internal/gamedata/`: Bounded VDF parser, cross-platform storefront discovery, Wine/Bottles/Lutris/CrossOver/Whisky
  scanning, RCT2/Classic/RCT1 validators.
- `internal/rctcfg/`: Deterministic INI editor, template renderer, portable `rctcfg/` overlays, FreeDesktop deployer,
  LCS diff, reverse sanitizer, uninstaller.
- `internal/engine/`: Pinned-default and fail-closed live GitHub Releases installer, `.app`/`.zip` extractor, receipt
  tracker, launcher.
- `internal/content/`: SHA-256-verified asset pack and plugin installer and uninstaller with superseded file pruning.
- `internal/repolint/`: Catalog, template, docs, frontmatter, import-boundary, and test-hygiene linter with
  `docs/reference.md` parity checks.
- `skills/openrct2-cli/`: Embedded player-facing Agent Skill.
