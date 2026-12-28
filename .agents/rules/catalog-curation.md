---
trigger: glob
description: "Declarative catalog curation, kebab-case schema, SHA-256 pinning, and fail-closed verification rules."
globs: "catalog/**/*.json, internal/catalog/**/*.go, internal/content/**/*.go, internal/engine/**/*.go"
---

# Catalog curation and verification rules

Follow these invariants when adding or updating `catalog/*.json` entities, user `catalog.d/` handling, or download
installers.

## Schema and naming invariants

- **Strict kebab-case**: Use hyphenated `kebab-case` across all `openrct2-cli`-owned JSON files (`config.json`,
  `catalog/*.json`, `catalog.d/*.json`, `engine-receipt.json`, and `addon-receipts.json`). Preserve upstream casing only
  for external formats (OpenRCT2 `config.ini` keys and GitHub Releases REST API payloads).
- **Filename parity**: Match entity filenames strictly to their `kind` and `id` (`channel.<id>.json` and
  `addon.<id>.json`). Keep IDs lowercase `kebab-case`.
- **Two-layer shadow protection**: Reject or quarantine any user `catalog.d/*.json` entity whose ID or alias collides
  with a curated channel or add-on. Never silently overwrite curated entities.

## Asset classification and SHA-256 verification

- **Asset packs versus plugins**:
  - Mark first-party `OpenRCT2 Team` packs (`openmusic`, `opensound`, `title-sequences`) as `"addon-type": "assetpack"`.
    These install by default during `rct setup` (`--addons packs`).
  - Mark community JavaScript extensions as `"addon-type": "plugin"`. Their `targets` entries must end with `.js`.
    Plugins are opt-in during setup (`--addons all` or `--addons <id[,id...]>`) and installable via `rct addons install`.
- **Mandatory curated SHA-256 digests**: Every curated channel platform's `pinned` asset and every curated add-on
  `source` must use `https://` and include a verified 64-character lowercase hexadecimal `sha256` digest.
- **Pinned-by-default engine installs**: `rct setup` and `rct engine install` default to curated `pinned` SHA-256
  assets without contacting the GitHub API. Live queries (`--latest` or `rct engine update`) must fail closed if the
  matched upstream release asset omits a valid SHA-256 digest.
- **No unverified or unjailed extraction**: Route downloads through `fsutil.DownloadVerifiedContext` and ZIP
  extractions through `fsutil.ExtractZip` or `fsutil.ExtractZipFiles` inside `os.OpenRoot`.
