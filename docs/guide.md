# User guide

Use this guide for day-to-day OpenRCT2 workflows, channel switching, base-game discovery, custom add-ons, and
configuration tuning. For quick lookup tables of every command, flag, shortcut, and directory path, see the
[Reference](reference.md).

## Launch OpenRCT2

Run `rct` with no arguments to open OpenRCT2 directly. Pass a `.park` save, `.sv6` scenario, or `openrct2://` URI as the
first argument, and append any upstream OpenRCT2 flags after it:

```bash
rct
rct "Forest Frontiers.park"
rct --headless server.park --port 11753
```

Pass `--dry-run` to print the synthesized launch command without executing OpenRCT2. Pass `--headless` to start a
dedicated server, or `--version` (`-v`) to display `rct` build metadata.

## Manage engine channels

`rct` downloads portable user-space OpenRCT2 builds without requiring administrator privileges. Two channels are
available:

- **Stable releases** (`release`): Tracks tagged releases from `OpenRCT2/OpenRCT2`.
- **Development builds** (`develop`): Tracks continuous builds from `OpenRCT2/OpenRCT2-binaries`.

Inspect your current engine status and receipt tag with `rct engine status`. Update idempotently with
`rct engine update`, or force a fresh download with `--force`. Switch active channels with `rct engine channel`:

```bash
rct engine status
rct engine channel develop --install
rct engine update
```

Pass `--channel release` or `--channel develop` to `rct engine install` or `rct engine update` to target a specific
channel directly.

## Link base game assets

OpenRCT2 requires original *RollerCoaster Tycoon 2* (or *RollerCoaster Tycoon Classic*) data files and optionally uses
*RollerCoaster Tycoon Deluxe* assets for classic scenarios and rides. Check configured paths and validation status with
`rct games status`.

To discover installations automatically across Steam (`libraryfolders.vdf`), GOG, Wine prefixes, and local folders, run
`rct games scan`. Pass `--root <dir>` (repeatable) to include extra drives or libraries, or add `--dry-run` to preview
matches without modifying `config.ini`. To validate and save explicit folders manually, run `rct games set`:

```bash
rct games scan --root /mnt/games --dry-run
rct games set --rct2 /mnt/games/RCT2 --rct1 /mnt/games/RCT1
```

## Manage asset packs and plugins

`rct addons` (also accessible through the aliases `rct plugins`, `rct addon`, and `rct plugin`) installs SHA-256-verified
official asset packs and community JavaScript plugins.

- **Browse and inspect**: Run `rct addons list` (optionally with `--type plugin` or `--type assetpack`) to view
  installation status. Run `rct addons show <id>` with an ID or shorthand alias (such as `rve` for Ride Vehicle Editor)
  to inspect its homepage, source URL, checksum, and target files.
- **Install and update**: Run `rct addons install <id>` for a single item or `rct addons install all` for the full
  catalog. Add `--type` to limit bulk installs, or pass `--force` to re-download and overwrite existing files.
- **Remove cleanly**: Run `rct addons remove <id>` to delete tracked files using install receipts. Pass
  `--purge-catalog` to also remove any matching user catalog definition.
- **Validate custom schemas**: Run `rct addons lint` to validate your `catalog.d/*.json` definitions.

### Add custom plugins and asset packs

Register third-party JavaScript plugins or `.parkap`, `.parkobj`, `.parkseq`, and `.zip` archives with `rct addons add`,
or save a JSON definition directly in `<ConfigDir>/catalog.d/addon.<id>.json`:

```bash
rct addons add ride-painter \
  --name "Ride Painter" \
  --url "https://example.com/ride-painter.js" \
  --version-tag "v1.0.0"

rct addons install ride-painter
```

Use `--type assetpack`, `--mode zip`, `--target-path`, or `--target-dir` to customize the extraction layout. Pass
`--target`, `--sha256`, or `--description` to configure readiness checks, checksum verification, and catalog metadata.

## Customize controls, visuals, and CLI settings

### Keyboard shortcuts

The curated `shortcuts.json` layout maps viewport navigation to `W`, `A`, `S`, and `D` while keeping function and letter
keys free for builder tools. Camera rotation uses `Q` and `E`, and zoom uses `PageDown` and `PageUp`. Deploy only the
keybindings at any time with `rct config install --only shortcuts`. See [Keybindings](reference.md#keybindings) for the
complete mapping.

### Visual and audio defaults

The embedded `config.ini` template tunes rendering, HiDPI scaling, builder helpers, and audio defaults:

- **Smooth frame pacing**: `uncap_fps = true`, `use_vsync = true`, `multithreading = true`, and hardware-accelerated
  software drawing (`drawing_engine = SOFTWARE_HWD`) deliver tear-free isometric rendering.
- **Automatic HiDPI scaling**: Native monitor probing populates `fullscreen_width`, `fullscreen_height`, and
  `window_scale`. Displays up to 1920 by 1080 use `1.0`, wider or taller displays up to 1600 pixels tall and under 3400
  pixels wide use `1.5`, and displays taller than 1600 pixels or at least 3400 pixels wide use `2.0`.
- **Builder quality of life**: Defaults enable `always_show_gridlines`, `landscape_smoothing`, `zoom_to_cursor`,
  `invisible_supports` (toggled with `I`), `debugging_tools`, and `autosave = 1` retaining 10 autosaves.
- **Base audio with bonus ride music**: `OpenMusic` installs additive bonus ride music styles (*Galaxy*, *Acid*,
  *Blizzard*, *Progressive*, and *Ragtime 2*) plus OpenRCT2 title music that work immediately. Because
  `enabled_asset_packs` defaults to `""`, authentic RCT1 and RCT2 base audio plays until you enable replacement packs in
  **Options** under **Asset Packs**.

### Persistent CLI settings and overrides

Inspect resolved platform directories and setting provenance with `rct config show`. Read or persist individual values
in `<ConfigDir>/config.json` with `rct config get [key]` and `rct config set <key> <value>`. Unknown top-level JSON keys
remain untouched across saves:

```json
{
  "channel": "develop",
  "openrct2_dir": "/mnt/games/OpenRCT2User",
  "rct2_path": "/mnt/games/SteamLibrary/steamapps/common/Roller Coaster Tycoon 2",
  "rct1_path": "/mnt/games/SteamLibrary/steamapps/common/RollerCoaster Tycoon Deluxe"
}
```

Deploy all configuration templates or a single component (`all`, `configs`, `config`, `shortcuts`, `desktop`, or
`icons`) with `rct config install [--force] [--only <component>]`. Compare your live configuration against templates
with `rct config diff`, or pull live in-game edits back into a repository checkout with `rct config sync [--repo <dir>]`.

Remove deployed configurations and Linux desktop files with `rct config uninstall`. This command preserves your saves,
scenarios, tracks, and screenshots. Add `--all` to also remove the managed OpenRCT2 engine binary.

Override default CLI locations with `RCT_CONFIG_DIR` and `RCT_STATE_DIR`. Setting `RCT_CONFIG_DIR` also redirects state
files to `<RCT_CONFIG_DIR>/state` unless you explicitly set `RCT_STATE_DIR`. On Linux, `rct` respects `XDG_CONFIG_HOME`,
`XDG_DATA_HOME`, and `XDG_STATE_HOME`. See [CLI settings](reference.md#cli-settings),
[Environment variables](reference.md#environment-variables), and [Directory layouts](reference.md#directory-layouts) for
exact paths and defaults.

## Enable shell autocompletion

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
