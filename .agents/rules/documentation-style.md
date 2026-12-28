---
trigger: glob
description: "Repository documentation contracts, technical-writing skill integration, and parity verification."
globs: "**/*.md, llms.txt, .github/**/*, .tw-lint.yaml"
---

# Documentation contracts and technical writing standards

Follow these contracts when editing player and contributor Markdown (`README.md`, `docs/*.md`, `CONTRIBUTING.md`,
`SECURITY.md`), agent files (`AGENTS.md`, `.agents/**/*.md`, `skills/**/*.md`), `llms.txt`, and `.github/**/*`.

## Verification commands

- Run `make build-docs` (`go run ./cmd/rct-dev build .`) after editing `catalog/*.json` to regenerate the curated
  add-ons table in `docs/reference.md`.
- Run `make docs-lint` (`go run ./cmd/rct-dev lint .` plus optional `tw-lint docs .`) and `make check` before
  finishing any change.

## Style and typography baseline

- **One format per span**: Never stack bold, italics, inline code, or links on the same span. Reserve backticks for
  commands, flags, paths, keys, and shortcuts. Never bold first-column table cells in user or contributor docs.
- **Clean structure and 120-column wrapping**: Use sentence-case headings without trailing punctuation, omit horizontal
  rules (`---`), keep leaf bullets atomic, and wrap Markdown prose and fenced code within 120 columns.
- **Plain prose diction**: Omit decorative emojis, ASCII arrows outside code spans, optional plurals, Latin
  abbreviations, and prose slashes. Keep domain proper nouns centralized in `.tw-lint.yaml`.
- **Go comments**: Start exported Go doc comments with the symbol name in complete sentences and wrap Go comments at
  80 columns.

## Surface boundaries and parity

- **Player-only user docs** (`README.md`, `docs/guide.md`, `docs/customization.md`, `docs/reference.md`, and
  `skills/openrct2-cli/SKILL.md`): Never mention maintainer-only commands (`rct-dev`, `addons build`, or
  `config sync`).
- **Automated parity**: `cmd/rct/doc_parity_test.go` verifies that every public command, flag, and `config.json` key
  appears in user guide prose, `docs/reference.md` tables, and `llms.txt`.
- **Lean root instructions**: Keep `AGENTS.md` under 150 lines and each `.agents/rules/*.md` file under 24,000 bytes
  with valid YAML frontmatter.
