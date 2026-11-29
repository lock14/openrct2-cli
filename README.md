# `openrct2-cli`

[![Go Version](https://img.shields.io/github/go-mod/go-version/lock14/openrct2-cli)](https://go.dev/)
[![CI](https://img.shields.io/github/actions/workflow/status/lock14/openrct2-cli/ci.yml?branch=main&label=CI)](https://github.com/lock14/openrct2-cli/actions/workflows/ci.yml)
[![Benchmarks](https://img.shields.io/github/actions/workflow/status/lock14/openrct2-cli/benchmark.yml?branch=main&label=Benchmarks)](https://github.com/lock14/openrct2-cli/actions/workflows/benchmark.yml)
[![Security](https://img.shields.io/github/actions/workflow/status/lock14/openrct2-cli/security.yml?branch=main&label=Security)](https://github.com/lock14/openrct2-cli/actions/workflows/security.yml)
[![Coverage](https://img.shields.io/codecov/c/github/lock14/openrct2-cli)](https://codecov.io/gh/lock14/openrct2-cli)
[![License](https://img.shields.io/badge/License-Apache_2.0-blue.svg)](LICENSE)

`openrct2-cli` (`rct`) installs, configures, and launches [OpenRCT2](https://openrct2.io/) across Linux, macOS, and
Windows. It automates base-game discovery, display-aware templates, release-channel updates, official asset packs, and
community JavaScript plugins.

## Table of contents

- [Quick start](#quick-start)
- [Installation](#installation)
  - [Linux and macOS](#linux-and-macos)
  - [Windows](#windows)
- [Automated setup (`rct setup`)](#automated-setup-rct-setup)
- [CLI command reference](#cli-command-reference)
  - [Core commands](#core-commands)
  - [Engine lifecycle and channels](#engine-lifecycle-and-channels)
  - [Base game asset discovery (`rct games`)](#base-game-asset-discovery-rct-games)
  - [Asset packs and plugins (`rct addons`)](#asset-packs-and-plugins-rct-addons)
  - [Configuration management (`rct config`)](#configuration-management-rct-config)
  - [Shell autocompletion](#shell-autocompletion)
- [Keybindings cheat sheet](#keybindings-cheat-sheet)
- [Engine profile and visual defaults](#engine-profile-and-visual-defaults)
- [Curated asset packs and plugins](#curated-asset-packs-and-plugins)
- [Extensibility](#extensibility)
  - [CLI settings (`config.json`)](#cli-settings-configjson)
  - [Add custom plugins and asset packs (`catalog.d/*.json`)](#add-custom-plugins-and-asset-packs-catalogdjson)
- [Environment variables](#environment-variables)
- [Directory layouts](#directory-layouts)
- [Troubleshooting](#troubleshooting)
- [Contributing](#contributing)
- [Security](#security)
- [License](#license)

## Quick start

Go from a fresh clone to launching OpenRCT2 in three commands:

```bash
# 1. Install rct CLI to ~/.local/bin/rct
make install

# 2. Run turnkey setup (Steam and GOG discovery, configs, engine, asset packs, and plugins)
rct setup

# 3. Launch OpenRCT2 directly (or pass a .park or .sv6 file)
rct
```

## Installation

> [!NOTE]
> The CLI installs as `rct` so it never collides with upstream's `openrct2` GUI binary or `openrct2-cli` headless
> server executable on `$PATH`.

### Linux and macOS

Build and install from a local clone:

```bash
# Clone the repository
git clone https://github.com/lock14/openrct2-cli.git
cd openrct2-cli

# Compile and install the static rct binary to ~/.local/bin/rct
make install
```

Or install directly with Go:

```bash
go install github.com/lock14/openrct2-cli/cmd/rct@latest
```

> [!TIP]
> Ensure `~/.local/bin` is on your `$PATH` in `~/.bashrc` or `~/.zshrc`:
>
> ```bash
> export PATH="$HOME/.local/bin:$PATH"
> ```

### Windows

In PowerShell or Windows Terminal:

```powershell
# Clone the repository
git clone https://github.com/lock14/openrct2-cli.git
cd openrct2-cli

# Compile rct.exe to your Go bin path
go install ./cmd/rct

# Or compile directly to the standard Windows per-user application binary folder
go build -o "$env:LOCALAPPDATA\Programs\OpenRCT2\bin\rct.exe" ./cmd/rct
```

## Automated setup (`rct setup`)

Configure base-game paths, display-tuned templates, the OpenRCT2 engine, asset packs, and JavaScript plugins in one
command:

```bash
rct setup
```

Pass `--force` to re-download and overwrite existing files, `--channel develop` to install continuous development
builds, or `--skip-addons` to skip downloading asset packs and plugins.

`rct setup` executes five automated steps:

1. **Discover official RCT2 and RCT1 installations**: Scans Steam (`libraryfolders.vdf`), GOG, Wine prefixes, and local
   game folders for *RollerCoaster Tycoon 2*, *RollerCoaster Tycoon Classic*, and *RollerCoaster Tycoon Deluxe*. It
   validates `Data/g1.dat` (or `Assets/g1.dat`) and `Data/csg1.dat`.
2. **Deploy OpenRCT2 configurations and desktop integration**: Installs curated `config.ini` and W, A, S, and D (WASD)
   `shortcuts.json` files while detecting primary monitor resolution and HiDPI `window_scale`. Existing `config.ini`
   tweaks remain intact unless you pass `--force`. On Linux, this step also installs a FreeDesktop-compliant
   `OpenRCT2.desktop` launcher (`PrefersNonDefaultGPU=true`, `openrct2://` URI handler) and `hicolor` icons.
3. **Install portable OpenRCT2 in user-space**: Downloads and SHA-256-verifies the current portable OpenRCT2 build
   (`.AppImage` on Linux, universal `OpenRCT2.app` on macOS, or portable `.zip` on Windows) without requiring `sudo` or
   `/opt` permissions. Pass `--channel develop` to track continuous builds instead of stable releases.
4. **Install official OpenRCT2 asset packs**: Downloads and extracts verified `OpenMusic` (`v1.6.1`),
   `OpenSoundEffects` (`v1.0.6`), and `title-sequences` (`v0.5.6`).
5. **Install curated JavaScript plugins**: Downloads and verifies community OpenRCT2 plugins into your `plugin/`
   directory.

## CLI command reference

### Core commands

Run `rct` directly to launch OpenRCT2, passing `--headless` for dedicated server mode, `--dry-run` to preview the
command, or `--version` (`-v`) to print build metadata. Use `rct setup` with `--force`, `--channel`, or `--skip-addons`
for turnkey provisioning:

| Command | Description |
| :--- | :--- |
| `rct [file\|uri] [flags]` | Launches OpenRCT2 directly and forwards extra engine flags |
| `rct --headless <park> [flags]` | Launches OpenRCT2 in headless server mode |
| `rct --dry-run [file] [flags]` | Prints the synthesized OpenRCT2 command without launching |
| `rct --version` | Prints `rct` version, commit, and build timestamp |
| `rct setup` | Runs five-step turnkey setup for games, configs, engine, asset packs, and plugins |
| `rct setup --force` | Re-downloads and overwrites existing engine, configurations, and add-ons |
| `rct setup --channel develop` | Runs turnkey setup targeting the continuous `develop` build channel |
| `rct setup --skip-addons` | Runs turnkey setup without downloading asset packs or plugins |

### Engine lifecycle and channels

Manage portable user-space OpenRCT2 binaries and switch between stable `release` builds (`OpenRCT2/OpenRCT2`) and
continuous `develop` builds (`OpenRCT2/OpenRCT2-binaries`). Pass `--channel` to target a channel directly, `--force` to
re-download over an existing install, or `--install` when switching channels:

| Command | Description |
| :--- | :--- |
| `rct engine` | Displays installed OpenRCT2 binary status, receipt tag, and active channel |
| `rct engine status` | Displays installed OpenRCT2 binary status, receipt tag, and active channel |
| `rct engine install [--channel release\|develop] [--force]` | Downloads and installs portable OpenRCT2 for the selected channel |
| `rct engine update [--channel release\|develop] [--force]` | Compares the local receipt against GitHub Releases and updates when a newer build exists |
| `rct engine channel [release\|develop] [--install]` | Displays or switches the active release channel and downloads immediately with `--install` |

### Base game asset discovery (`rct games`)

Inspect and link authentic RCT2, RCT Classic, and RCT1 game asset directories. Pass `--root` (repeatable) to scan
additional folders, `--dry-run` to preview discovered paths without editing `config.ini`, or `--rct2` and `--rct1` to
validate and persist explicit paths:

| Command | Description |
| :--- | :--- |
| `rct games` | Displays configured `game_path` (RCT2) and `rct1_path` (RCT1) with asset validation status |
| `rct games status` | Displays configured `game_path` (RCT2) and `rct1_path` (RCT1) with asset validation status |
| `rct games scan [--root <dir>] [--dry-run]` | Scans Steam, GOG, Wine, and local libraries and links discovered RCT2 and RCT1 paths |
| `rct games set --rct2 <dir> [--rct1 <dir>]` | Validates and sets custom RCT2 or RCT1 asset directories |

### Asset packs and plugins (`rct addons`)

Manage curated and custom OpenRCT2 asset packs and JavaScript plugins (`rct plugins`, `rct addon`, and `rct plugin` are
aliases for `rct addons`). Filter listings or bulk installs with `--type`, re-download with `--force`, and remove user
catalog entries alongside plugin files with `--purge-catalog`:

| Command | Description |
| :--- | :--- |
| `rct addons` | Lists all curated and custom add-ons with `[✓ Installed]` or `[✗ Missing]` status |
| `rct addons list [--type plugin\|assetpack]` | Lists add-ons filtered by type |
| `rct addons show <id>` | Displays metadata, homepage, download URL, SHA-256 digest, and target paths (accepts aliases such as `rve`) |
| `rct addons install [id\|all] [--force] [--type plugin\|assetpack]` | Downloads, SHA-256-verifies, and installs one or all matching add-ons |
| `rct addons remove <id> [--purge-catalog]` | Removes installed add-on files using tracked file receipts and deletes custom `catalog.d` entries |
| `rct addons add <id> --url <url> [flags]` | Registers a custom plugin or asset pack in `<ConfigDir>/catalog.d/addon.<id>.json` |
| `rct addons lint [root]` | Validates user `catalog.d` schemas along with repository catalog digests, templates, and docs |

### Configuration management (`rct config`)

Inspect platform directories, manage `config.json` overrides, deploy or diff OpenRCT2 templates, reverse-sync live
in-game changes back into a repository checkout with `--repo`, or uninstall managed files cleanly. Use `--only` to
deploy a single component (`all`, `configs`, `config`, `shortcuts`, `desktop`, or `icons`) and `--all` on uninstall to
also remove the managed OpenRCT2 engine:

| Command | Description |
| :--- | :--- |
| `rct config` | Displays resolved platform paths and active CLI settings with provenance |
| `rct config show` | Displays resolved platform paths and active CLI settings with provenance |
| `rct config get [key]` | Prints an effective CLI configuration value such as `channel`, `openrct2_dir`, or `bin_dir` |
| `rct config set <key> <value>` | Persists a CLI setting in `<ConfigDir>/config.json` |
| `rct config install [--force] [--only <component>]` | Deploys `config.ini`, WASD `shortcuts.json`, and Linux FreeDesktop launcher and icons |
| `rct config diff` | Compares live system OpenRCT2 configurations against rendered templates |
| `rct config sync [--repo <dir>]` | Pulls live in-game tweaks into repository `configs/`, sanitizing personal paths to tokens |
| `rct config uninstall [--all]` | Removes deployed configs and desktop entries while preserving saves, scenarios, and tracks |

### Shell autocompletion

Generate shell completion scripts for dynamic channel, configuration key, component, and add-on ID completion:

```bash
# Bash
rct completion bash | sudo tee /etc/bash_completion.d/rct > /dev/null

# Zsh
rct completion zsh > "${fpath[1]}/_rct"

# Fish
rct completion fish > ~/.config/fish/completions/rct.fish

# PowerShell
rct completion powershell | Out-String | Invoke-Expression
```

## Keybindings cheat sheet

The curated `shortcuts.json` layout maps viewport navigation to `W`, `A`, `S`, and `D` while keeping function and
letter keys free for builder tools. Camera rotation uses `Q` and `E`, and zoom uses `PageDown` and `PageUp`. Deploy
only the keybindings at any time with `rct config install --only shortcuts`:

| Category | Shortcut | Action |
| :--- | :--- | :--- |
| Camera | `W`, `A`, `S`, `D` | Pan camera up, left, down, and right |
| Camera | `Q`, `E` | Rotate view anti-clockwise and clockwise |
| Camera | `PageDown`, `PageUp` | Zoom in and zoom out |
| Construction and tools | `Space` | Rotate construction piece |
| Construction and tools | `P` | Pick scenery under cursor |
| Construction and tools | `Escape`, `SHIFT+Escape` | Cancel construction or close top window, and close all windows |
| Windows | `Tab` | Park window |
| Windows | `F1`, `SHIFT+R` | New ride construction and rides overview |
| Windows | `F2`, `SHIFT+/` | Options window and keyboard shortcuts |
| Windows | `F4`, `F5`, `F6`, `F7`, `F9` | Scenery, footpaths, land, water, and clear scenery tools |
| Windows | `F`, `R`, `G`, `Z`, `M`, `T` | Finances, research, guests, staff, map, and messages |
| Windows | `CTRL+T`, `CTRL+ALT+C` | Transparency options and cheats menu |
| View modes | `C`, `I`, `X` | Underground view, hide supports, and highlight path issues |
| View modes | `B`, `N`, `V` | Transparent paths, transparent rides, and transparent scenery |
| Game speed | `0`, `1`, `2` | Pause game, decrease speed, and increase speed |
| System | `CTRL+S`, `CTRL+L` | Save game and load game |
| System | `F11`, `SHIFT+F11` | Screenshot and giant screenshot |
| System | `ALT+Return`, `` ` `` | Toggle fullscreen window mode and open debug console |

## Engine profile and visual defaults

The curated `config.ini` template balances crisp isometric rendering with builder ergonomics:

- **Smooth frame pacing**: `uncap_fps = true`, `use_vsync = true`, `multithreading = true`, and hardware-accelerated
  software drawing (`drawing_engine = SOFTWARE_HWD`) deliver tear-free isometric rendering.
- **Automatic HiDPI scaling**: Native monitor probing configures `fullscreen_width`, `fullscreen_height`, and
  `window_scale`. Displays up to 1920 by 1080 use `1.0`, wider or taller displays up to 1600 pixels tall and under 3400
  pixels wide use `1.5`, and displays taller than 1600 pixels or at least 3400 pixels wide use `2.0`.
- **Builder quality of life**: Defaults enable `always_show_gridlines`, `landscape_smoothing`, `zoom_to_cursor`,
  `invisible_supports` (toggled with `I`), `debugging_tools`, and `autosave = 1` retaining 10 autosaves.
- **Base audio with bonus ride music**: `OpenMusic` installs additive bonus ride music styles (*Galaxy*, *Acid*,
  *Blizzard*, *Progressive*, and *Ragtime 2*) plus OpenRCT2 title music that work immediately. Because
  `enabled_asset_packs` defaults to `""`, authentic RCT1 and RCT2 base audio plays until you enable replacement packs in
  **Options** under **Asset Packs**.

## Curated asset packs and plugins

`rct setup` verifies each curated asset pack and JavaScript plugin in `catalog/addon.*.json` by
SHA-256 checksum and installs it automatically. Install a single item with `rct addons install <id>`:

| Add-on | ID | Type | Category | Author | Version | Description |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| [OpenMusic](https://github.com/OpenRCT2/OpenMusic) | `openmusic` | Asset pack | Audio and music | OpenRCT2 Team | `v1.6.1` | Official OpenRCT2 bonus ride music styles and copyright-safe soundtrack packs |
| [OpenSoundEffects](https://github.com/OpenRCT2/OpenSoundEffects) | `opensound` | Asset pack | Audio and music | OpenRCT2 Team | `v1.0.6` | Official OpenRCT2 replacement sound effects asset pack and audio objects |
| [Official Title Sequences](https://github.com/OpenRCT2/title-sequences) | `title-sequences` | Asset pack | Presentation | OpenRCT2 Team | `v0.5.6` | Official OpenRCT2, RCT1, Corkscrew Follies, Loopy Landscapes, and RCT2 title sequences |
| [Advanced Track](https://github.com/oli414/AdvancedTrack) | `advanced-track` | Plugin | Rides and track | oli414 | `1.3.6` | Transform, curve, bank, and fine-tune custom coaster track segments freely |
| [Benchwarmer](https://github.com/tubbo/openrct2-benchwarmer) | `benchwarmer` | Plugin | Footpaths and guests | tubbo | `v1.2.0` | Automatically populate footpaths with benches, bins, lamps, and queue TVs |
| [Park Rating Inspector](https://github.com/Basssiiie/OpenRCT2-ParkRatingInspector) | `park-rating-inspector` | Plugin | Park management | Basssiiie | `v0.3` | Inspect the exact bonuses and penalties contributing to your current park rating |
| [Peep Editor](https://github.com/Manticore-007/OpenRCT2-PeepEditor) | `peep-editor` | Plugin | Footpaths and guests | Manticore-007 | `v26.9.18` | Inspect and customize guest and staff stats, inventory, clothing, and behavior |
| [Ride Price Manager](https://github.com/mgovea/openrct2-ride-price-manager) | `ride-price-manager` | Plugin | Park management | mgovea | `v1.3.2` | Automatically calculate and maintain optimal ticket prices as rides age |
| [Ride Vehicle Editor](https://github.com/Basssiiie/OpenRCT2-RideVehicleEditor) | `ride-vehicle-editor` | Plugin | Rides and track | Basssiiie | `v2.2` | Edit ride vehicles, capacities, masses, spacing, and ratings live in-game |
| [Scenery Manager](https://github.com/Sadret/openrct2-scenery-manager) | `scenery-manager` | Plugin | Scenery and building | Sadret | `v2.0.9` | Copy, paste, scatter, replace, and organize custom scenery across parks |
| [Soft Guest Cap Calculator](https://github.com/Sadret/openrct2-soft-guest-cap-calculator) | `soft-guest-cap-calculator` | Plugin | Park management | Sadret | `v2.0.3` | Display per-ride soft guest cap contributions and total guest generation thresholds |

## Extensibility

### CLI settings (`config.json`)

Store persistent CLI overrides in `<ConfigDir>/config.json` or update them with `rct config set <key> <value>`. Unknown
top-level JSON keys remain untouched across saves:

| Key | Default | Description |
| :--- | :--- | :--- |
| `channel` | `release` | Active OpenRCT2 release channel (`release` or `develop`) |
| `openrct2_dir` | Platform user data path | Overrides the OpenRCT2 user directory (`config.ini`, `save/`, `plugin/`, `assetpack/`, `sequence/`) |
| `bin_dir` | Platform user bin path | Overrides the directory holding `openrct2` entrypoints on Linux and macOS |
| `engine_dir` | Platform engine path | Overrides the directory holding the managed OpenRCT2 AppImage, `.app` bundle, or Windows portable files |
| `apps_dir` | `~/Applications` | Overrides the macOS app bundle parent directory (`<apps_dir>/OpenRCT2.app`) |
| `rct2_path` | Auto-discovered | Explicit RollerCoaster Tycoon 2 or RCT Classic asset directory |
| `rct1_path` | Auto-discovered | Explicit RollerCoaster Tycoon Deluxe asset directory |

Example `<ConfigDir>/config.json`:

```json
{
  "channel": "develop",
  "openrct2_dir": "/mnt/games/OpenRCT2User",
  "rct2_path": "/mnt/games/SteamLibrary/steamapps/common/Roller Coaster Tycoon 2",
  "rct1_path": "/mnt/games/SteamLibrary/steamapps/common/RollerCoaster Tycoon Deluxe"
}
```

### Add custom plugins and asset packs (`catalog.d/*.json`)

Register third-party JavaScript plugins or `.parkap`, `.parkobj`, `.parkseq`, and `.zip` archives with `rct addons add`,
or place a JSON definition directly in `<ConfigDir>/catalog.d/addon.<id>.json`:

```bash
rct addons add ride-painter \
  --name "Ride Painter" \
  --url "https://example.com/ride-painter.js" \
  --version-tag "v1.0.0"

rct addons install ride-painter
```

Use `--type assetpack`, `--mode zip`, `--target-path`, or `--target-dir` to customize the extraction layout. Pass
`--target`, `--sha256`, or `--description` to configure readiness checks, checksum verification, and catalog metadata.

## Environment variables

Override default CLI directories with `RCT_CONFIG_DIR` and `RCT_STATE_DIR`. Setting `RCT_CONFIG_DIR` also redirects
`StateDir` to `<RCT_CONFIG_DIR>/state` unless `RCT_STATE_DIR` is explicitly set. On Linux, `rct` respects standard XDG
Base Directory variables:

| Variable | Description |
| :--- | :--- |
| `RCT_CONFIG_DIR` | Overrides the CLI configuration directory (`config.json` and `catalog.d/`) |
| `RCT_STATE_DIR` | Overrides the CLI state directory (`engine-receipt.json` and `addon-receipts.json`) |
| `XDG_CONFIG_HOME` | Controls default Linux locations for `~/.config/OpenRCT2` and `~/.config/openrct2-cli` |
| `XDG_DATA_HOME` | Controls default Linux locations for `~/.local/share/openrct2-cli/engine`, `applications`, and `icons` |
| `XDG_STATE_HOME` | Controls the default Linux location for `~/.local/state/openrct2-cli` |

## Directory layouts

`rct` follows XDG Base Directory v0.8 on Linux, Apple `Application Support` on macOS, and Windows
`FOLDERID_UserProgramFiles` (`%LOCALAPPDATA%\Programs`):

| Component | Linux (XDG) | macOS | Windows |
| :--- | :--- | :--- | :--- |
| OpenRCT2 user data | `~/.config/OpenRCT2/` | `~/Library/Application Support/OpenRCT2/` | `%USERPROFILE%\Documents\OpenRCT2\` |
| Installed plugins | `<OpenRCT2Dir>/plugin/*.js` | `<OpenRCT2Dir>/plugin/*.js` | `<OpenRCT2Dir>\plugin\*.js` |
| Installed asset packs | `<OpenRCT2Dir>/assetpack/*.parkap` | `<OpenRCT2Dir>/assetpack/*.parkap` | `<OpenRCT2Dir>\assetpack\*.parkap` |
| CLI settings and `catalog.d` | `~/.config/openrct2-cli/` | `~/Library/Application Support/openrct2-cli/` | `%LOCALAPPDATA%\openrct2-cli\` |
| CLI install receipts | `~/.local/state/openrct2-cli/` | `~/Library/Application Support/openrct2-cli/state/` | `%LOCALAPPDATA%\openrct2-cli\state\` |
| CLI and PATH entrypoints | `~/.local/bin/{rct,openrct2}` | `~/.local/bin/{rct,openrct2}` | `%LOCALAPPDATA%\Programs\OpenRCT2\bin\` |
| Portable OpenRCT2 engine | `~/.local/share/openrct2-cli/engine/` | `~/Applications/OpenRCT2.app` | `%LOCALAPPDATA%\Programs\OpenRCT2\engine\` |
| FreeDesktop launcher and icon | `~/.local/share/{applications,icons/hicolor}` | N/A (`OpenRCT2.app` bundle) | N/A |

## Troubleshooting

- **Command not found** (`rct`): Add `~/.local/bin` on Linux and macOS, or `%LOCALAPPDATA%\Programs\OpenRCT2\bin` on
  Windows, to your shell `PATH`, then open a new terminal session.
- **RCT2 assets not detected automatically**: Run `rct games status` to inspect current paths. Scan an extra drive or
  library with `rct games scan --root /path/to/library`, or set the folder directly with
  `rct games set --rct2 /path/to/RCT2`.
- **Malformed custom catalog warning** (`catalog.d`): `rct` quarantines invalid custom JSON files and prints a warning
  to stderr so built-in commands stay usable. Run `rct addons lint` to see the exact schema error.
- **Restoring curated defaults after manual edits**: Run `rct config diff` to inspect drift from the embedded templates,
  then run `rct config install --force` to reset `config.ini` and `shortcuts.json`. The CLI preserves previous files as
  timestamped `.bak.<timestamp>` backups alongside each updated file.

## Contributing

Contributions are welcome. Read [CONTRIBUTING.md](CONTRIBUTING.md) for local build instructions, catalog schemas, and
linting rules.

## Security

To report a vulnerability privately, follow the instructions in [SECURITY.md](SECURITY.md).

## License

Licensed under the Apache License, Version 2.0. See [LICENSE](LICENSE) for full text.
