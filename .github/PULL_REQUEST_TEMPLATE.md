## Summary

Explain the limitation in the prior code and why you chose this design.

## Design and architecture checklist

- [ ] **Declarative catalog**: Define curated channels, asset packs, and plugins in `catalog/*.json`, validate them with
  `rct addons lint`, and synchronize `docs/reference.md` with `rct addons build`.
- [ ] **Portability and path invariants**: Commit zero hardcoded usernames or personal paths, and keep standard
  placeholder tokens in `configs/`.
- [ ] **Destructive safety and idempotence**: Write configuration and entity files with atomic rename and
  change-detected `.bak.<timestamp>` backups.
- [ ] **Strict line length**: Keep Go source files and Markdown prose within the 120-character line length limit.

## Verification

- [ ] Ran `make format-check` (`gofmt -s`).
- [ ] Ran `make tidy-check` (`go.mod` and `go.sum`).
- [ ] Ran `make lint` (`go vet`, `revive`, and `desktop-file-validate`).
- [ ] Ran `make check` (race-enabled unit tests with `-shuffle=on` and path invariant audit).
- [ ] Ran `./bin/rct addons lint` and synchronized `README.md`, `docs/`, `CONTRIBUTING.md`, `AGENTS.md`, and `llms.txt`.
