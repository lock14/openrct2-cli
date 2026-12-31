# Customization and extensibility guide

Customize persistent directories, portable personal `config.ini` and `shortcuts.json` overlays, custom plugins and
asset packs, and curated configuration defaults without editing tracked files. For lookup tables of every command,
flag, setting, and path, see the [Reference](reference.md).

## Persistent CLI settings

`rct` stores settings in `config.json` inside your platform configuration directory (`~/.config/openrct2-cli/` on
Linux, `~/Library/Application Support/openrct2-cli/` on macOS, or `%LOCALAPPDATA%\openrct2-cli\` on Windows). All
keys use strict `kebab-case`:

- **Engine channel**: Set `channel` to `release` or `develop`.
- **Directory overrides**: Set `openrct2-dir`, `bin-dir`, `engine-dir`, or `apps-dir` (macOS only) to relocate user
  data or managed binaries.
- **Base game paths**: Set `rct2-path` or `rct1-path` directly (or validate and save them with `rct games set`).

Manage settings with `rct config show`, `rct config get [key]`, and `rct config set <key> <value>`:

```bash
rct config set channel develop
rct config set openrct2-dir /mnt/games/OpenRCT2User
rct config show --json
```

```json
{
  "channel": "develop",
  "openrct2-dir": "/mnt/games/OpenRCT2User",
  "rct2-path": "/mnt/games/SteamLibrary/steamapps/common/Roller Coaster Tycoon 2",
  "rct1-path": "/mnt/games/SteamLibrary/steamapps/common/RollerCoaster Tycoon Deluxe"
}
```

Unknown top-level JSON keys stay untouched across `rct config set` saves. `RCT_CONFIG_DIR` is the sole app-specific
environment variable and relocates `config.json`, `catalog.d/`, `rctcfg/`, and `state/`. On Linux, `rct` also honors
`XDG_CONFIG_HOME`, `XDG_DATA_HOME`, and `XDG_STATE_HOME` when `RCT_CONFIG_DIR` is unset.

## Save portable personal overlays

Tweak gameplay options or keybindings inside OpenRCT2, then capture your personal differences into
`<ConfigDir>/rctcfg/` so they survive monitor changes and `rct config install --force`:

```bash
# Save personal config.ini and shortcuts.json tweaks into rctcfg/
rct config save
rct config save shortcuts

# Re-deploy curated defaults with your saved personal overlays merged on top
rct config install --force

# Check drift programmatically (exits 1 on drift), or clear saved overlays
rct config diff --exit-code
rct config reset
```

`rct config save` strips machine-specific keys so `rctcfg/config.ini` and `rctcfg/shortcuts.json` stay portable across
Linux, macOS, and Windows:

- Display and scaling: `fullscreen_width`, `fullscreen_height`, `window_width`, `window_height`, and `window_scale`.
- Paths and metadata: `game_path`, `rct1_path`, `last_*_directory`, `last_run_version`, and `last_version_check_time`.
- Identity and audio: `player_name` and `audio_device`.

## Custom plugins and asset packs (`catalog.d/`)

Register third-party JavaScript plugins or `.parkap`, `.parkobj`, `.parkseq`, and `.zip` asset packs with
`rct addons add`. It writes a strict `kebab-case` JSON file to `<ConfigDir>/catalog.d/addon.<id>.json`:

```bash
rct addons add ride-painter \
  --name "Ride Painter" \
  --url "https://example.com/ride-painter.js" \
  --sha256 "<64-char-hex-digest>" \
  --version-tag "v1.0.0"

rct addons install ride-painter
rct addons lint
```

User entries in `catalog.d/` cannot shadow curated channel or add-on IDs or aliases. If a file is malformed or
collides with a curated entity, `rct` quarantines it with a stderr warning so built-in commands stay usable.

```json
{
  "schema-version": 1,
  "kind": "addon",
  "id": "ride-painter",
  "display-name": "Ride Painter",
  "addon-type": "plugin",
  "version": "v1.0.0",
  "source": {
    "url": "https://example.com/ride-painter.js",
    "sha256": "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef",
    "mode": "file",
    "target-path": "plugin/ride-painter.js"
  },
  "targets": [
    "plugin/ride-painter.js"
  ]
}
```

## Curated defaults

### Keyboard shortcuts

The embedded `shortcuts.json` maps camera panning to WASD, rotation to `Q` and `E`, and zoom to `PageDown` and `PageUp`,
keeping function and letter keys free for builder tools. Deploy only keybindings anytime with
`rct config install --only shortcuts`, and see [Keybindings](reference.md#keybindings) for the full table.

### Visual and audio defaults

The embedded `config.ini` template configures smooth frame pacing, automatic HiDPI scaling, builder helpers, and
non-destructive audio:

- **Smooth frame pacing**: `uncap_fps = true`, `use_vsync = true`, `multithreading = true`, and
  `drawing_engine = SOFTWARE_HWD` provide crisp, tear-free isometric rendering.
- **Automatic HiDPI scaling**: Monitor probing sets `fullscreen_width`, `fullscreen_height`, and `window_scale`.
  - Uses `1.0` up to 1920 by 1080, `1.5` up to 1600 tall and under 3400 wide, and `2.0` above.
- **Builder quality of life**: Enables `always_show_gridlines`, `landscape_smoothing`, `zoom_to_cursor`,
  `invisible_supports`, `debugging_tools`, and `autosave = 1` retaining 10 autosaves.
- **Base audio with bonus ride music**: `OpenMusic` installs additive bonus ride music styles that work immediately,
  while `enabled_asset_packs = ""` keeps authentic RCT1 and RCT2 base audio active until toggled in-game.
