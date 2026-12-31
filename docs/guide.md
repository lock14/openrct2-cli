# User guide

Use this guide for day-to-day OpenRCT2 workflows, channel switching, base-game discovery, add-ons, shell completion,
and the embedded AI agent skill. For customization and portable overlays, see [Customization](customization.md). For
complete lookup tables, see the [Reference](reference.md).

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

`rct engine` (alias `rct engines`) downloads portable user-space OpenRCT2 builds without requiring administrator
privileges. Two channels are available:

- **Stable releases** (`release`): Tracks tagged releases from `OpenRCT2/OpenRCT2`.
- **Development builds** (`develop`): Tracks continuous builds from `OpenRCT2/OpenRCT2-binaries`.

By default, `rct setup` and `rct engine install` install the curated pinned SHA-256 build without contacting the GitHub
API. Pass `--latest` to query GitHub Releases live instead, or run `rct engine update` to check for a newer verified
release and update idempotently. Both live modes fail closed if the matched upstream asset lacks a SHA-256 digest. Pass
`--install` to `rct engine channel` to download immediately after switching channels.

```bash
rct engine status --json
rct engine channel develop --install
rct engine update
rct engine install --channel release --force
```

## Link base game assets

OpenRCT2 requires original *RollerCoaster Tycoon 2* or *RollerCoaster Tycoon Classic* data files and optionally uses
*RollerCoaster Tycoon Deluxe* assets for classic scenarios and rides. Check configured paths and validation status with
`rct games status` (aliases `rct game` and `rct gamedata`), adding `--json` for scripts.

Run `rct games scan` to discover installations across storefront libraries, Wine prefixes, Windows registry keys, and
local folders. Supported storefronts include Steam, GOG, Heroic, and Lutris as well as Bottles, CrossOver, and Whisky.
Pass `--from <dir>` (repeatable or comma-separated) to scan explicit backup drives or library roots, or add `--dry-run`
to preview matches without modifying `config.ini`. Use `rct games set` with `--rct2 <dir>` and optional `--rct1 <dir>`
to link folders manually.

```bash
rct games scan --from /mnt/games --dry-run
rct games set --rct2 /mnt/games/RCT2 --rct1 /mnt/games/RCT1
```

## Manage asset packs and plugins

`rct addons` (aliases `rct plugins`, `rct addon`, and `rct plugin`) installs SHA-256-verified official asset packs and
community JavaScript plugins:

- **Browse and inspect**: Run `rct addons list` with optional `--type plugin` or `--type assetpack` and `--json` flags.
  Run `rct addons show <id>` with optional `--json` to inspect URL, checksum, and targets; aliases like `rve` work.
- **Install and update**: Run `rct addons install <id>` (alias `fetch`), pass comma-separated IDs such as
  `rct addons install benchwarmer,scenery-manager`, or pass `all`. Combine with `--type` to limit bulk installs, or pass
  `--force` to re-download existing files.
- **Remove safely**: Run `rct addons remove <id>` (aliases `uninstall` and `rm`) using an exact ID, display name, or
  filename stem from `rct addons list`. Pass `--purge-catalog` to also delete a custom `catalog.d/` entry; curated
  entries stay protected.
- **Register and validate custom entries**: Register third-party add-ons with `rct addons add <id> --url <url>`, then
  run `rct addons lint` to validate `catalog.d/` schemas.
  - Identity and metadata flags: `--name`, `--description`, `--version-tag`, and `--type`.
  - Placement and integrity flags: `--mode`, `--target-path`, `--target-dir`, `--target`, and `--sha256`.

## Manage configurations and uninstall

Deploy embedded templates merged with your saved personal overlays in `rctcfg/` using
`rct config install [--force] [--only <component>]`. Supported components are `all`, `configs`, `config`, `shortcuts`,
`desktop`, and `icons`. Compare live files against rendered templates and overlays with `rct config diff --exit-code`
(exiting with status `1` when drift exists). Save or clear personal overlays with `rct config save` and
`rct config reset`.

Remove deployed configurations and Linux desktop files with `rct config uninstall`. This preserves your saves,
scenarios, tracks, and screenshots. Pass `--all` to also remove the managed OpenRCT2 engine binary.

## Enable shell autocompletion

Generate shell completion scripts for dynamic channel, add-on ID, setting key, component, and setup option completion:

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

## AI agent skill

`openrct2-cli` embeds a player-facing `SKILL.md` that teaches AI coding assistants how to run non-interactive setup,
discovery, channel management, and add-on workflows safely. Print it to stdout with `rct skill`, or install and remove
it with `rct skill install` and `rct skill uninstall` (accepting an agent name or custom `--dir <path>`):

```bash
# Print embedded SKILL.md to stdout
rct skill

# Install into a standard agent directory (agents, antigravity, claude, codex, cursor, gemini)
rct skill install claude
rct skill install --dir /path/to/skills --force

# Remove an installed skill and its backups
rct skill uninstall claude
```
