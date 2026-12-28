---
name: openrct2-cli
description: >-
  Install, configure, update, customize, and launch OpenRCT2 with the rct CLI (openrct2-cli) across Linux, macOS, and
  Windows. Use when the user asks to set up OpenRCT2, discover Steam or GOG RCT1 and RCT2 game files, switch release
  or develop channels, install official asset packs or JavaScript plugins, manage portable config overlays, or
  troubleshoot rct.
---

# OpenRCT2 CLI skill

Operate the `rct` CLI (`openrct2-cli`) across Linux, macOS, and Windows to install portable OpenRCT2 builds (`release`
and `develop` channels), discover *RollerCoaster Tycoon 2* and *RollerCoaster Tycoon Deluxe* assets, deploy WASD
configs, and manage SHA-256-verified asset packs and community JavaScript plugins.

## Non-interactive agent rules

- **Verify binary availability**: Check `command -v rct` first. If `rct` is missing from `PATH`, check
  `~/.local/bin/rct` on Linux and macOS, or `%LOCALAPPDATA%\Programs\OpenRCT2\bin\rct.exe` and Go `bin` on Windows.
- **Avoid blocking game windows**: Bare `rct` and `rct <park>` launch a graphical OpenRCT2 window that blocks until the
  player quits. Always pass `--dry-run` (`rct --dry-run mypark.park`) when verifying setups or previewing flags, and
  omit `--dry-run` only when the user explicitly asks to launch and play.
- **Prefer structured output**: Use `--json` where available for non-interactive inspection:
  `rct engine status --json`, `rct games status --json`, `rct addons list --json`, `rct addons show <id> --json`, and
  `rct config show --json`. Use `rct config diff --exit-code` to detect drift programmatically.
- **Mutate through CLI subcommands**: Never hand-edit `config.json` or `<config-dir>/catalog.d/*.json` unless repairing
  a quarantined file. Use `rct config set`, `rct games set`, `rct engine channel`, and the add-on subcommands so
  `kebab-case` schema validation and atomic `.bak.<timestamp>` backups apply automatically. Run `rct addons lint` after
  any manual edit to `catalog.d/`.

## Setup, discovery, and channels

```bash
# Run 4-step core setup (discovery, configs, pinned engine, and official asset packs)
rct setup

# Include all curated plugins or pick specific add-ons during setup
rct setup --addons all
rct setup --addons openmusic,benchwarmer,scenery-manager
rct setup --addons none

# Scan a backup drive or custom storefront directory during setup or scanning
rct setup --from /mnt/backups/games
rct games scan --from /mnt/backups/games --dry-run
rct games set --rct2 /path/to/RCT2 --rct1 /path/to/RCT1

# Switch engine channels or pull the latest verified upstream build
rct engine status --json
rct engine channel develop --install
rct engine update
```

- **Pinned installs versus live updates**: `rct setup` and `rct engine install` use curated pinned SHA-256 releases by
  default without hitting the GitHub API. Pass `--latest` to `rct setup` or `rct engine install`, or run
  `rct engine update`, to query GitHub Releases live. Live installs fail closed if an asset lacks a SHA-256 digest.
- **Storefront discovery** (`--from`): Discovery checks Steam (`steamapps/common`), GOG, Wine, Heroic, Lutris,
  Bottles, CrossOver, Whisky, and Windows registry keys. Pass `--from <dir[,dir...]>` to scan extra drives or archive
  folders.

## Asset packs, plugins, and custom catalog entries

```bash
# Browse the full add-on catalog or filter by type
rct addons list
rct addons list --type plugin --json
rct addons show rve --json

# Install one, several comma-separated, or all matching add-ons
rct addons install benchwarmer,scenery-manager
rct addons install all --type assetpack

# Register a custom plugin or asset pack in catalog.d/ and validate user schemas
rct addons add my-plugin --name "My Plugin" --url "https://example.com/my-plugin.js" --sha256 "<hex>"
rct addons lint

# Remove using an exact canonical ID, display name, or filename stem
rct addons remove my-plugin --purge-catalog
```

- **Exact-match lookup on mutations**: Read and install commands (`rct addons show`, `rct addons install`) accept
  shorthand aliases and acronyms such as `rve` or `music`. Destructive `rct addons remove` requires an exact ID,
  display name, or target filename stem from `rct addons list`.
- **Shadow protection**: User files in `<config-dir>/catalog.d/` cannot shadow curated add-on or channel IDs or
  aliases. Invalid or shadowing files are quarantined with a stderr warning so built-in commands stay usable.

## Settings, portable overlays, and troubleshooting

- **Strict kebab-case settings**: Manage settings with `rct config show [--json]`, `rct config get [key]`, and
  `rct config set <key> <value>`. Valid keys are `channel`, `openrct2-dir`, `bin-dir`, `engine-dir`, `apps-dir`,
  `rct2-path`, and `rct1-path`.
- **Single environment variable**: `RCT_CONFIG_DIR` is the sole app-specific environment variable and relocates
  `config.json`, `catalog.d/`, `rctcfg/`, and `state/`. On Linux, `rct` also honors `XDG_CONFIG_HOME`, `XDG_DATA_HOME`,
  and `XDG_STATE_HOME`.
- **Portable personal overlays**: Save personal `config.ini` and `shortcuts.json` tweaks into `<config-dir>/rctcfg/`
  with `rct config save [config|shortcuts|all]` so they survive monitor changes and `rct config install --force`. Clear
  saved overlays with `rct config reset [config|shortcuts|all]`.
- **Common fixes**: Resolve missing base game assets with `rct games status`, `rct games scan --from <dir>`, or
  `rct games set --rct2 <dir>`. Check template drift with `rct config diff --exit-code` and redeploy with
  `rct config install --force`.
