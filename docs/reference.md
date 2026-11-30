# Reference

Lookup tables for `rct` commands, keybindings, curated add-ons, configuration keys, environment variables, and platform
directory paths. For step-by-step workflows and examples, see the [User guide](guide.md).

## CLI commands

### Core commands

| Command | Description |
| :--- | :--- |
| `rct [file\|uri] [flags]` | Launches OpenRCT2 directly and forwards extra engine flags |
| `rct --headless <park> [flags]` | Launches OpenRCT2 in headless server mode |
| `rct --dry-run [file] [flags]` | Prints the synthesized OpenRCT2 command without launching |
| `rct --version`, `rct -v` | Prints `rct` version, commit, and build timestamp |
| `rct setup` | Runs five-step turnkey setup for games, configs, engine, asset packs, and plugins |
| `rct setup --force` | Re-downloads and overwrites existing engine, configurations, and add-ons |
| `rct setup --channel develop` | Runs turnkey setup targeting the continuous `develop` build channel |
| `rct setup --skip-addons` | Runs turnkey setup without downloading asset packs or plugins |
| `rct completion <shell>` | Outputs completion scripts for `bash`, `zsh`, `fish`, or `powershell` |

### Engine lifecycle and channels

| Command | Description |
| :--- | :--- |
| `rct engine` | Displays installed OpenRCT2 binary status, receipt tag, and active channel (`rct engines` alias) |
| `rct engine status` | Displays installed OpenRCT2 binary status, receipt tag, and active channel (`rct engine list` alias) |
| `rct engine install [--channel release\|develop] [--force]` | Downloads and installs portable OpenRCT2 for the selected channel |
| `rct engine update [--channel release\|develop] [--force]` | Compares the local receipt against GitHub Releases and updates when a newer build exists |
| `rct engine channel [release\|develop] [--install]` | Displays or switches the active release channel and downloads immediately with `--install` |

### Base game asset discovery

| Command | Description |
| :--- | :--- |
| `rct games` | Displays configured `game_path` for RCT2 and `rct1_path` for RCT1 (`rct game` and `rct gamedata` aliases) |
| `rct games status` | Displays configured `game_path` for RCT2 and `rct1_path` for RCT1 with asset validation status |
| `rct games scan [--root <dir>] [--dry-run]` | Scans Steam, GOG, Wine, and local libraries and links discovered RCT2 and RCT1 paths |
| `rct games set --rct2 <dir> [--rct1 <dir>]` | Validates and sets custom RCT2 or RCT1 asset directories |

### Asset packs and plugins

| Command | Description |
| :--- | :--- |
| `rct addons` | Lists curated and custom add-ons with readiness status (`rct plugins`, `rct addon`, and `rct plugin` aliases) |
| `rct addons list [--type plugin\|assetpack]` | Lists add-ons filtered by type |
| `rct addons show <id>` | Displays metadata, homepage, download URL, SHA-256 digest, and target paths for an ID or alias such as `rve` |
| `rct addons install [id\|all] [--force] [--type plugin\|assetpack]` | Downloads, SHA-256-verifies, and installs one or all matching add-ons (`rct addons fetch` alias) |
| `rct addons remove <id> [--purge-catalog]` | Removes installed add-on files via receipts and deletes custom `catalog.d` entries (`uninstall` and `rm` aliases) |
| `rct addons add <id> --url <url> [flags]` | Registers a custom plugin or asset pack in `<ConfigDir>/catalog.d/addon.<id>.json` |
| `rct addons lint [root]` | Validates user `catalog.d` schemas along with repository catalog digests, templates, and docs |

#### Custom add-on registration flags

| Flag | Default | Description |
| :--- | :--- | :--- |
| `--url <url>` | Required | Download URL for the `.js` plugin or `.zip`, `.parkap`, `.parkobj`, or `.parkseq` archive |
| `--name <name>` | `<id>` | Human-readable display name stored in `catalog.d/addon.<id>.json` |
| `--type <plugin\|assetpack>` | `plugin` | Add-on classification controlling default target directories and filtering |
| `--mode <file\|zip>` | Inferred from URL | Installation mode (`zip` when the URL ends in `.zip`, otherwise `file`) |
| `--target-path <rel-path>` | `plugin/<file>` or `assetpack/<file>` | Relative destination file path inside `<OpenRCT2Dir>` for `file` mode |
| `--target-dir <rel-dir>` | `plugin` for plugins | Relative extraction directory inside `<OpenRCT2Dir>` for `zip` mode |
| `--target <rel-path>` | `<target-path>` in `file` mode | Repeatable relative file path checked by `rct addons list` and `rct addons show` |
| `--sha256 <hex>` | Optional | Expected 64-character hexadecimal SHA-256 digest verified before installation |
| `--version-tag <tag>` | Optional | Version label displayed in `rct addons list` and recorded in install receipts |
| `--description <text>` | Optional | Short summary displayed in `rct addons show` |

### Configuration management

| Command | Description |
| :--- | :--- |
| `rct config` | Displays resolved platform paths and active CLI settings with provenance |
| `rct config show` | Displays resolved platform paths and active CLI settings with provenance |
| `rct config get [key]` | Prints an effective CLI configuration value such as `channel`, `openrct2_dir`, or `bin_dir` |
| `rct config set <key> <value>` | Persists a CLI setting in `<ConfigDir>/config.json` |
| `rct config install [--force] [--only <component>]` | Deploys `config.ini`, W, A, S, and D (WASD) `shortcuts.json`, and Linux FreeDesktop launcher and icons |
| `rct config diff` | Compares live system OpenRCT2 configurations against rendered templates |
| `rct config sync [--repo <dir>]` | Pulls live in-game tweaks into repository `configs/`, sanitizing personal paths to tokens |
| `rct config uninstall [--all]` | Removes deployed configs and desktop entries while preserving saves, scenarios, and tracks |

## Keybindings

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
| System | `-`, `=` | Decrease and increase display resolution |
| System | `Return` | Open multiplayer chat |
| System | `ALT+Return`, `` ` `` | Toggle fullscreen window mode and open debug console |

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

## CLI settings

| Key | Default | Description |
| :--- | :--- | :--- |
| `channel` | `release` | Active OpenRCT2 release channel (`release` or `develop`) |
| `openrct2_dir` | Platform user data path | Overrides the OpenRCT2 user directory (`config.ini`, `save/`, `plugin/`, `assetpack/`, and `sequence/`) |
| `bin_dir` | Platform user bin path | Overrides the directory holding `openrct2` entrypoints on Linux and macOS |
| `engine_dir` | Platform engine path | Overrides the directory holding the managed OpenRCT2 AppImage, `.app` bundle, or Windows portable files |
| `apps_dir` | `~/Applications` | Overrides the macOS app bundle parent directory (`<apps_dir>/OpenRCT2.app`) |
| `rct2_path` | Auto-discovered | Explicit *RollerCoaster Tycoon 2* or *RollerCoaster Tycoon Classic* asset directory |
| `rct1_path` | Auto-discovered | Explicit *RollerCoaster Tycoon Deluxe* asset directory |

## Environment variables

| Variable | Description |
| :--- | :--- |
| `RCT_CONFIG_DIR` | Overrides the CLI configuration directory for `config.json` and `catalog.d/` and defaults `StateDir` to `<RCT_CONFIG_DIR>/state` |
| `RCT_STATE_DIR` | Overrides the CLI state directory for `engine-receipt.json` and `addon-receipts.json` |
| `XDG_CONFIG_HOME` | Controls default Linux locations for `~/.config/OpenRCT2` and `~/.config/openrct2-cli` |
| `XDG_DATA_HOME` | Controls default Linux locations for `~/.local/share/openrct2-cli/engine`, `applications`, and `icons` |
| `XDG_STATE_HOME` | Controls the default Linux location for `~/.local/state/openrct2-cli` |

## Directory layouts

| Component | Linux (XDG) | macOS | Windows |
| :--- | :--- | :--- | :--- |
| OpenRCT2 user data | `~/.config/OpenRCT2/` | `~/Library/Application Support/OpenRCT2/` | `%USERPROFILE%\Documents\OpenRCT2\` |
| Installed plugins | `<OpenRCT2Dir>/plugin/*.js` | `<OpenRCT2Dir>/plugin/*.js` | `<OpenRCT2Dir>\plugin\*.js` |
| Installed asset packs | `<OpenRCT2Dir>/assetpack/*.parkap` | `<OpenRCT2Dir>/assetpack/*.parkap` | `<OpenRCT2Dir>\assetpack\*.parkap` |
| CLI settings and `catalog.d` | `~/.config/openrct2-cli/` | `~/Library/Application Support/openrct2-cli/` | `%LOCALAPPDATA%\openrct2-cli\` |
| CLI install receipts | `~/.local/state/openrct2-cli/` | `~/Library/Application Support/openrct2-cli/state/` | `%LOCALAPPDATA%\openrct2-cli\state\` |
| CLI and PATH entrypoints | `~/.local/bin/{rct,openrct2}` | `~/.local/bin/{rct,openrct2}` | `%LOCALAPPDATA%\Programs\OpenRCT2\bin\` |
| Portable OpenRCT2 engine | `~/.local/share/openrct2-cli/engine/` | `~/Applications/OpenRCT2.app` | `%LOCALAPPDATA%\Programs\OpenRCT2\engine\` |
| FreeDesktop launcher and icon | `~/.local/share/{applications,icons/hicolor}` | Not applicable (`OpenRCT2.app`) | Not applicable |
