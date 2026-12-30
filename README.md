# `openrct2-cli`

[![Go Version](https://img.shields.io/github/go-mod/go-version/lock14/openrct2-cli)](https://go.dev/)
[![CI](https://img.shields.io/github/actions/workflow/status/lock14/openrct2-cli/ci.yml?branch=main&label=CI)](https://github.com/lock14/openrct2-cli/actions/workflows/ci.yml)
[![macOS CI](https://img.shields.io/github/actions/workflow/status/lock14/openrct2-cli/macos.yml?branch=main&label=macOS%20CI)](https://github.com/lock14/openrct2-cli/actions/workflows/macos.yml)
[![Benchmarks](https://img.shields.io/github/actions/workflow/status/lock14/openrct2-cli/benchmark.yml?branch=main&label=Benchmarks)](https://github.com/lock14/openrct2-cli/actions/workflows/benchmark.yml)
[![Security](https://img.shields.io/github/actions/workflow/status/lock14/openrct2-cli/security.yml?branch=main&label=Security)](https://github.com/lock14/openrct2-cli/actions/workflows/security.yml)
[![OpenSSF Scorecard](https://img.shields.io/ossf-scorecard/github.com/lock14/openrct2-cli?label=OpenSSF%20Scorecard)](https://scorecard.dev/viewer/?uri=github.com/lock14/openrct2-cli)
[![Coverage](https://img.shields.io/codecov/c/github/lock14/openrct2-cli)](https://codecov.io/gh/lock14/openrct2-cli)
[![License](https://img.shields.io/badge/License-Apache_2.0-blue.svg)](LICENSE)

`openrct2-cli` (`rct`) installs, configures, updates, and launches [OpenRCT2](https://openrct2.io/) across Linux,
macOS, and Windows. It discovers your *RollerCoaster Tycoon* files, tunes display settings and W, A, S, and D (WASD)
controls, and installs SHA-256-verified portable builds, official asset packs, and community JavaScript plugins.

## Quick start

Install `rct`, run turnkey setup, and launch OpenRCT2 in three commands:

```bash
# 1. Install the rct binary (or download a prebuilt archive from GitHub Releases)
go install github.com/lock14/openrct2-cli/cmd/rct@latest

# 2. Discover RCT1 and RCT2, deploy configs, and install OpenRCT2 and official asset packs
rct setup

# 3. Launch OpenRCT2 directly (or pass a .park or .sv6 file)
rct
```

Common everyday options:

- `rct setup --addons all`: Install curated community JavaScript plugins in addition to official asset packs.
- `rct setup --channel develop`: Track continuous OpenRCT2 development builds instead of stable releases.
- `rct setup --addons none`: Set up game paths, configs, and the OpenRCT2 engine without downloading add-ons.
- `rct engine update`: Check GitHub Releases and install a newer SHA-256-verified OpenRCT2 build.
- `rct --headless server.park --port 11753`: Launch OpenRCT2 in dedicated server mode.

## Installation

> [!NOTE]
> The CLI installs as `rct` so it never collides with upstream's `openrct2` GUI binary or `openrct2-cli` headless
> server executable on `$PATH`.

Prebuilt archives for Linux, macOS, and Windows are published on
[GitHub Releases](https://github.com/lock14/openrct2-cli/releases).

### Linux and macOS

Install directly with Go:

```bash
go install github.com/lock14/openrct2-cli/cmd/rct@latest
```

Or build from a local clone:

```bash
git clone https://github.com/lock14/openrct2-cli.git
cd openrct2-cli
make install
```

> [!TIP]
> Ensure `~/.local/bin` (or `$(go env GOPATH)/bin`) is on your `$PATH` in `~/.bashrc` or `~/.zshrc`:
>
> ```bash
> export PATH="$HOME/.local/bin:$PATH"
> ```

### Windows

In PowerShell or Windows Terminal:

```powershell
git clone https://github.com/lock14/openrct2-cli.git
cd openrct2-cli
go install ./cmd/rct
```

Or build directly to your per-user OpenRCT2 binary folder:

```powershell
go build -o "$env:LOCALAPPDATA\Programs\OpenRCT2\bin\rct.exe" ./cmd/rct
```

## First 5 minutes

Running `rct setup` handles four core steps automatically so you can open a park right away:

1. **Find base game files**: Scans Steam, GOG, Wine, Heroic, Lutris, Bottles, CrossOver, Whisky, and local folders
   (or explicit `--from` roots) for *RollerCoaster Tycoon 2*, *RollerCoaster Tycoon Classic*, and *RollerCoaster
   Tycoon Deluxe*.
2. **Deploy display-tuned configs and controls**: Detects your monitor resolution and HiDPI scale, configures smooth
   frame pacing, and adds a Linux desktop launcher and icon. Installs WASD camera shortcuts while preserving existing
   `config.ini` edits unless you pass `--force`.
3. **Install portable OpenRCT2**: Downloads the curated pinned SHA-256 build for your platform without needing `sudo`
   or administrator permissions. Pass `--latest` to query GitHub Releases live instead.
4. **Install official asset packs**: Downloads verified `OpenMusic` bonus ride tracks, `OpenSoundEffects`, and official
   title sequences while keeping authentic RCT1 and RCT2 base audio active by default. Pass `--addons all` or
   `--addons <id[,id...]>` to include community JavaScript plugins.

After setup finishes, run `rct` to play, `rct addons list` to inspect installed packs and plugins, or `rct games status`
to verify your linked base game folders.

## Documentation

| Document | Purpose |
| :--- | :--- |
| [User guide](docs/guide.md) | Workflows for launching, engine channels, game discovery, add-ons, shell completion, and agent skill |
| [Customization](docs/customization.md) | `config.json` settings, portable `rctcfg/` overlays, custom `catalog.d/` add-ons, and curated profiles |
| [Reference](docs/reference.md) | Lookup tables for CLI commands, flags, keybindings, curated add-ons, settings, and platform paths |
| [Contributing](CONTRIBUTING.md) | Local build targets, repository architecture, catalog schema, and pull request checklist |
| [Security policy](SECURITY.md) | Supported versions and private vulnerability reporting steps |

## Troubleshooting

- **Command not found** (`rct`): Add `~/.local/bin` on Linux and macOS, or `%LOCALAPPDATA%\Programs\OpenRCT2\bin` on
  Windows, to your shell `PATH`, then open a new terminal session.
- **RCT2 assets not detected automatically**: Run `rct games status` to inspect current paths. Scan an extra drive or
  library with `rct games scan --from /path/to/library`, or set the folder directly with
  `rct games set --rct2 /path/to/RCT2`.
- **Malformed custom catalog warning** (`catalog.d`): `rct` quarantines invalid or shadowing custom JSON files and
  prints a warning to stderr so built-in commands stay usable. Run `rct addons lint` to see the exact error.
- **Restoring curated defaults after manual edits**: Run `rct config diff --exit-code` to inspect drift from rendered
  templates, then run `rct config install --force` to reset `config.ini` and `shortcuts.json` while keeping any saved
  personal overlays in `rctcfg/`.

## License

Licensed under the Apache License, Version 2.0. See [LICENSE](LICENSE) for full text.
