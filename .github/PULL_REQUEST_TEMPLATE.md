## Summary

Explain the limitation in the prior code and why you chose this design.

## Design and architecture checklist

- [ ] **Declarative catalog**: Define curated channels, asset packs, and plugins in `catalog/*.json`, validate them with
  `rct addons lint`, and synchronize `docs/reference.md` with `rct addons build`.
- [ ] **Portability and path invariants**: Commit zero hardcoded usernames or personal paths, and keep standard
  placeholder tokens in `configs/`.
- [ ] **Destructive safety and idempotence**: Write configuration and entity files with atomic rename and
  change-detected `.bak.<timestamp>` backups.
- [ ] **Strict line length**: Wrap Go source files and Markdown prose at 120 columns, and wrap Go comments at 80
  columns.

## Verification

- [ ] Ran `make format-check` with `gofmt -s`.
- [ ] Ran `make tidy-check` on `go.mod` and `go.sum`.
- [ ] Ran `make lint` for `go vet`, `revive`, and `desktop-file-validate`.
- [ ] Ran `make check` for race-enabled unit tests and the path invariant audit.
- [ ] Ran `./bin/rct addons lint` and synchronized `README.md`, `docs/`, `CONTRIBUTING.md`, `AGENTS.md`, and `llms.txt`.
