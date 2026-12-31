## Summary

Explain the limitation in the prior code and why you chose this design.

## Design and architecture checklist

- [ ] **Declarative catalog**: `catalog/*.json` entities pass `go run ./cmd/rct-dev lint .` and sync via
  `go run ./cmd/rct-dev build .`.
- [ ] **Portability and path invariants**: Zero personal paths committed, keeping placeholder tokens in `configs/`.
- [ ] **Destructive safety and idempotence**: Config and entity writes use atomic rename and change-detected
  `.bak.<timestamp>` backups.
- [ ] **Strict line length**: Go source and Markdown prose stay within 120 columns, and Go comments wrap at 80 columns.
- [ ] **Pure headless CLI**: Zero TUI dependencies and `cmd/rct` stays free of hidden commands and `internal/repolint`
  imports.

## Verification

- [ ] Ran `make format-check` with `gofmt -s`.
- [ ] Ran `make tidy-check` on `go.mod` and `go.sum`.
- [ ] Ran `make lint` for `go vet`, `golangci-lint` (or `revive`), and `desktop-file-validate`.
- [ ] Ran `make docs-lint` (`go run ./cmd/rct-dev lint .` and optional `tw-lint`).
- [ ] Ran `make check` for race-enabled unit tests, doc parity, and the path invariant audit.
- [ ] Synchronized player docs (`README.md`, `docs/`, `skills/`) and contributor files (`CONTRIBUTING.md`, `AGENTS.md`,
  `.agents/`). Updated `llms.txt` when CLI surfaces changed.
