# Agent instructions for `openrct2-cli`

## Repository design principles

- **Declarative entity catalog and single source of truth**:
  - `catalog/*.json` (`channel.<id>.json` and `addon.<id>.json`) is the sole source of truth for curated OpenRCT2
    release channels (`release` and `develop`), official asset packs, and community JavaScript plugins.
  - **Single root embed**: Embed all curated assets once at the repository root in `embed.go` (`openrct2cli.FS`). Don't
    create duplicate asset copies inside `internal/`.
  - **Synchronize and lint**: Run `rct addons build` to synchronize `catalog/*.json` into `docs/reference.md`. Run
    `rct addons lint` to validate JSON schemas, SHA-256 digests, template placeholders, personal path rules, and
    curated catalog table parity.
  - **Parity verification**: Run `make check` to verify formatting, module hygiene, and static analysis (`go vet`,
    `revive`, and `desktop-file-validate`). It also runs race-enabled unit tests and audits path invariants.

- **Portability and path invariants**:
  - **Never commit personal paths, resolutions, or player names**: Keep absolute user paths (`/home/<username>/`,
    `/Users/<username>/`, or `C:\Users\<username>\`) out of the repository. Never commit monitor-specific resolutions or
    personal player names into templates, catalogs, documentation, or Go code.
  - **Use standard placeholder tokens**:
    - In `configs/openrct2/config.ini`, keep display tokens (`__FULLSCREEN_WIDTH__`, `__FULLSCREEN_HEIGHT__`,
      `__WINDOW_WIDTH__`, `__WINDOW_HEIGHT__`, and `__WINDOW_SCALE__`). Also keep path and player tokens
      (`"__GAME_PATH__"`, `"__RCT1_PATH__"`, `"__SAVE_DIR__"`, and `"__USER__"`).
    - In `configs/desktop/OpenRCT2.desktop`, keep `Exec=__OPENRCT2_EXEC__ %u` and `Icon=openrct2`.
    - Deployment (`rct config install` and `rct setup`) substitutes placeholders via display probing and Steam or GOG
      discovery. Reverse synchronization (`rct config sync`) sanitizes live values back to placeholders.
  - **Respect platform standard directories**: Follow XDG Base Dir v0.8, Apple, and Microsoft
    `FOLDERID_UserProgramFiles` conventions:
    - **OpenRCT2 user directory**: `~/.config/OpenRCT2/` on Linux (`$XDG_CONFIG_HOME/OpenRCT2`),
      `~/Library/Application Support/OpenRCT2/` on macOS, and `%USERPROFILE%\Documents\OpenRCT2\` on Windows.
    - **CLI configuration and user catalog**: `~/.config/openrct2-cli/` on Linux (`$XDG_CONFIG_HOME/openrct2-cli`),
      `~/Library/Application Support/openrct2-cli/` on macOS, and `%LOCALAPPDATA%\openrct2-cli\` on Windows (overridable
      via `RCT_CONFIG_DIR`). Store human-edited `config.json` and `catalog.d/*.json` here. Never write install receipts
      into `ConfigDir`.
    - **CLI state and receipts**: `~/.local/state/openrct2-cli/` on Linux (`$XDG_STATE_HOME/openrct2-cli`),
      `~/Library/Application Support/openrct2-cli/state/` on macOS, and `%LOCALAPPDATA%\openrct2-cli\state\` on Windows
      (overridable via `RCT_STATE_DIR`). Store `engine-receipt.json` and `addon-receipts.json` here.
    - **Engine payloads versus PATH entrypoints**:
      - **Linux**: Store the AppImage in `~/.local/share/openrct2-cli/engine/OpenRCT2.AppImage` under `$XDG_DATA_HOME`,
        and expose `~/.local/bin/openrct2` as an atomic symlink alongside `~/.local/bin/rct` so `.bak.*` files don't
        pollute `$PATH`.
      - **macOS**: Extract `~/Applications/OpenRCT2.app` and expose `~/.local/bin/openrct2` as a POSIX wrapper alongside
        `~/.local/bin/rct`.
      - **Windows**: Use `%LOCALAPPDATA%\Programs\OpenRCT2\engine\` and `%LOCALAPPDATA%\Programs\OpenRCT2\bin\` instead
        of custom folders under `%USERPROFILE%`.
    - **FreeDesktop integration on Linux**: Write `~/.local/share/applications/OpenRCT2.desktop` and
      `~/.local/share/icons/hicolor/256x256/apps/openrct2.png` under `$XDG_DATA_HOME`. Don't write duplicate icons to
      the top-level `icons/` root.

- **Destructive safety, idempotence, and security policy**:
  - **Mandatory atomic writes and change-detected backups**: Write configuration, catalog, and receipt files through
    `fsutil.WriteFileAtomic`, `fsutil.WriteFileAtomicIfChanged`, `fsutil.WriteTextAtomicIfChanged`, or
    `fsutil.WriteJSONAtomicIfChanged`. Create `.bak.<timestamp>` backups (retaining at most `MaxBackupsPerFile = 3`)
    only when existing file content differs.
  - **Non-clobbering INI updates**: When `config.ini` exists and `--force` isn't passed, `rctcfg.Deploy` preserves user
    settings and backfills only missing or invalid `game_path` and `rct1_path` entries. `SaveConfig` preserves unknown
    top-level keys in `config.json`.
  - **Clean uninstallation**: `rct config uninstall` removes deployed `config.ini`, `shortcuts.json`,
    `OpenRCT2.desktop`, and icons. It preserves user `save/`, `scenario/`, `track/`, and screenshots. Passing `--all`
    delegates managed engine cleanup to `engine.Uninstall`.
  - **Verified HTTP downloads and archive jailing**: Route downloads in `engine.Installer` and `content.Installer`
    through `fsutil.DownloadVerifiedContext` with `fsutil.UserAgent`. Enforce `MaxDownloadBytes`, reject HTTPS downgrade
    redirects, and verify 64-character hex SHA-256 digests before renaming. Extract ZIP bundles via `fsutil.ExtractZip`
    or `fsutil.ExtractZipFiles` inside `os.OpenRoot`, enforcing `CleanRel`, `MaxExtractFileBytes`,
    `MaxExtractTotalBytes`, and `MaxZipEntries`.

- **OpenRCT2 configuration and add-on standards**:
  - **Control scheme**: Preserve curated W, A, S, and D (WASD) viewport panning, `Q` and `E` camera rotation, and
    `PageUp` and `PageDown` zoom bindings in `configs/openrct2/shortcuts.json`.
  - **Visual and audio defaults**: Maintain `drawing_engine = SOFTWARE_HWD`, `uncap_fps = true`, `use_vsync = true`,
    `landscape_smoothing = true`, and `enabled_asset_packs = ""` in `configs/openrct2/config.ini`. Additive `OpenMusic`
    bonus ride tracks work out of the box while authentic RCT1 and RCT2 base audio stays active until toggled in-game.
  - **Binary naming**: Upstream OpenRCT2 ships `openrct2` (GUI) and `openrct2-cli` (headless tool). Name this CLI binary
    `rct` so it never collides with upstream executables on `$PATH`.

- **Documentation boundaries and continuous learning**:
  - **Mandatory synchronization**: Update `README.md`, `docs/`, `CONTRIBUTING.md`, `AGENTS.md`, and `llms.txt` together
    whenever CLI behavior or catalog layouts change.
  - **Progressive Diátaxis split**: Keep `README.md` as a concise tutorial on-ramp (`<= 300` lines) with quick start,
    installation, a first-5-minutes tour, a documentation map, and troubleshooting. Place workflow recipes in
    `docs/guide.md`, unified lookup tables and the generated add-ons catalog in `docs/reference.md`, and contributor
    internals in `CONTRIBUTING.md`. Never leak maintainer internals or agent rules into `README.md` or `docs/`.
  - **Typography hygiene**: Avoid decorative emojis, horizontal rules, bolded first-column table cells, and stacked
    formatting spans. Also avoid prose slashes, Latin abbreviations, and raw ASCII arrows outside inline or fenced code,
    and keep domain proper nouns in `.tw-lint.yaml`.
  - **Persist corrections**: Whenever a user or reviewer corrects a repository convention, encode the principle into
    `AGENTS.md` before concluding.

## Package structure and architecture conventions

- `embed.go`: Root `embed.FS` (`openrct2cli.FS`) embedding `catalog/*.json`, `configs/openrct2/*`, and
  `configs/desktop/*`.
- `catalog/`: Curated JSON entities (`channel.release.json`, `channel.develop.json`, and `addon.*.json`).
- `configs/`: Tokenized `config.ini`, WASD `shortcuts.json`, `OpenRCT2.desktop`, and `openrct2.png`.
- `cmd/rct/`: Modular Cobra CLI (`main.go`, `completions.go`, `setup.go`, `engine.go`, `games.go`, and `addons.go` plus
  `config.go`).
- `internal/fsutil/`: Atomic writes for files, JSON, and symlinks alongside change-detected backups. Also provides
  `CleanRel`, `SafeJoin`, `os.OpenRoot` bounded ZIP extraction, and SHA-256-verified HTTP downloads.
- `internal/config/`: Platform path resolution (`ResolveFor`) and schema-driven `config.json` persistence (`AppConfig`).
- `internal/display/`: Injectable primary monitor resolution probing and HiDPI `window_scale` calculation.
- `internal/catalog/`: Strict entity validator and codec, two-layer `catalog.d` loader with quarantine, defensive-copy
  query resolver, and user catalog store.
- `internal/gamedata/`: Steam `libraryfolders.vdf` parser and GOG, Wine, and local scanner. Validates RollerCoaster
  Tycoon 2 (`g1.dat`), RollerCoaster Tycoon Classic, and RollerCoaster Tycoon 1 (`csg1.dat`) directories.
- `internal/rctcfg/`: Deterministic section-preserving INI parser and merger, template renderer, FreeDesktop deployer,
  longest common subsequence (LCS) line diff, reverse sanitizer (`SyncConfigs`), and safe uninstaller.
- `internal/engine/`: GitHub Releases resolver (`OpenRCT2/OpenRCT2` and `OpenRCT2/OpenRCT2-binaries`), `os.OpenRoot`
  macOS `.app` and Windows portable `.zip` installer and uninstaller, receipt tracker, and launcher (`PrepareLaunch`).
- `internal/content/`: SHA-256-verified asset pack and JavaScript plugin installer and uninstaller with per-addon file
  receipts and superseded file pruning on upgrade.
- `internal/repolint/`: Catalog, template, documentation, link and anchor, and `docs/reference.md` table parity linter.

## Verification checklist

Before completing any change:

1. Run `./bin/rct addons build` if any `catalog/addon.*.json` metadata changed.
2. Run `make check` to verify formatting, `go mod tidy`, static analysis (`go vet`, `revive`, and
   `desktop-file-validate`), and race-enabled unit tests. Confirm the path invariant audit passes.
3. Run `./bin/rct addons lint` to verify catalog digests, template tokens, documentation links, and catalog parity.
4. Verify `git diff` contains zero hardcoded personal paths or usernames.
