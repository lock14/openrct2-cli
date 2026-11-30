# `openrct2-cli`

[![Go Version](https://img.shields.io/github/go-mod/go-version/lock14/openrct2-cli)](https://go.dev/)
[![CI](https://img.shields.io/github/actions/workflow/status/lock14/openrct2-cli/ci.yml?branch=main&label=CI)](https://github.com/lock14/openrct2-cli/actions/workflows/ci.yml)
[![Benchmarks](https://img.shields.io/github/actions/workflow/status/lock14/openrct2-cli/benchmark.yml?branch=main&label=Benchmarks)](https://github.com/lock14/openrct2-cli/actions/workflows/benchmark.yml)
[![Security](https://img.shields.io/github/actions/workflow/status/lock14/openrct2-cli/security.yml?branch=main&label=Security)](https://github.com/lock14/openrct2-cli/actions/workflows/security.yml)
[![Coverage](https://img.shields.io/codecov/c/github/lock14/openrct2-cli)](https://codecov.io/gh/lock14/openrct2-cli)
[![License](https://img.shields.io/badge/License-Apache_2.0-blue.svg)](LICENSE)

`openrct2-cli` (`rct`) installs, configures, and launches [OpenRCT2](https://openrct2.io/) across Linux, macOS, and
Windows. It discovers your *RollerCoaster Tycoon* files, tunes display settings and keyboard controls, and installs
portable OpenRCT2 builds alongside official asset packs and community JavaScript plugins.

## Quick start

Go from a fresh clone to launching OpenRCT2 in three commands:

```bash
# 1. Install the rct binary to ~/.local/bin/rct
make install

# 2. Discover RCT1 and RCT2, deploy configs, and install OpenRCT2, asset packs, and plugins
rct setup

# 3. Launch OpenRCT2 directly (or pass a .park or .sv6 file)
rct
```

Common everyday options:

- `rct setup --channel develop`: Track continuous OpenRCT2 development builds instead of stable releases.
- `rct setup --skip-addons`: Set up game paths, configs, and the OpenRCT2 engine without downloading add-ons.
- `rct engine update`: Check GitHub Releases and install a newer OpenRCT2 build when available.
- `rct --headless server.park --port 11753`: Launch OpenRCT2 in dedicated server mode.

## Installation

> [!NOTE]
> The CLI installs as `rct` so it never collides with upstream's `openrct2` GUI binary or `openrct2-cli` headless
> server executable on `$PATH`.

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
> Ensure `~/.local/bin` is on your `$PATH` in `~/.bashrc` or `~/.zshrc`:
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

Running `rct setup` handles five steps automatically so you can open a park right away:

1. **Find base game files**: Scans Steam, GOG, Wine prefixes, and local folders for *RollerCoaster Tycoon 2*,
   *RollerCoaster Tycoon Classic*, and *RollerCoaster Tycoon Deluxe*.
2. **Deploy display-tuned configs and controls**: Detects your monitor resolution and HiDPI scale, configures smooth
   frame pacing, and adds a Linux desktop launcher and icon. Installs W, A, S, and D (WASD) camera shortcuts while
   keeping existing `config.ini` tweaks intact unless you pass `--force`.
3. **Install portable OpenRCT2**: Downloads and SHA-256-verifies the current portable build for your platform without
   needing `sudo` or system-wide permissions.
4. **Install official asset packs**: Downloads verified `OpenMusic` bonus ride tracks, `OpenSoundEffects`, and official
   title sequences while keeping authentic RCT1 and RCT2 base audio active by default.
5. **Install curated plugins**: Downloads and verifies popular community JavaScript plugins into your `plugin/` folder.

After setup finishes, run `rct` to play, `rct addons list` to inspect installed packs and plugins, or `rct games status`
to verify your linked base game folders.

## Documentation

| Document | Purpose |
| :--- | :--- |
| [User guide](docs/guide.md) | Everyday workflows for engine channels, game discovery, custom plugins, shortcuts, and settings |
| [Reference](docs/reference.md) | Lookup tables for all CLI commands, keybindings, curated add-ons, settings, variables, and paths |
| [Contributing](CONTRIBUTING.md) | Local build targets, repository architecture, catalog schema, and pull request checklist |
| [Security policy](SECURITY.md) | Supported versions and private vulnerability reporting steps |

## Troubleshooting

- **Command not found** (`rct`): Add `~/.local/bin` on Linux and macOS, or `%LOCALAPPDATA%\Programs\OpenRCT2\bin` on
  Windows, to your shell `PATH`, then open a new terminal session.
- **RCT2 assets not detected automatically**: Run `rct games status` to inspect current paths. Scan an extra drive or
  library with `rct games scan --root /path/to/library`, or set the folder directly with
  `rct games set --rct2 /path/to/RCT2`.
- **Malformed custom catalog warning** (`catalog.d`): `rct` quarantines invalid custom JSON files and prints a warning
  to stderr so built-in commands stay usable. Run `rct addons lint` to see the exact schema error.
- **Restoring curated defaults after manual edits**: Run `rct config diff` to inspect drift from embedded templates,
  then run `rct config install --force` to reset `config.ini` and `shortcuts.json`. The CLI preserves previous files as
  timestamped `.bak.<timestamp>` backups alongside each updated file.

## License

Licensed under the Apache License, Version 2.0. See [LICENSE](LICENSE) for full text.
