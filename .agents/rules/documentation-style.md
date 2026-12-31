---
trigger: glob
description: "Repository documentation contracts, technical-writing skill integration, and parity verification."
globs: "**/*.md, llms.txt, .github/**/*, .tw-lint.yaml"
---

# Documentation contracts and technical writing standards

Follow these contracts across repository Markdown docs, agent instructions, `llms.txt`, and GitHub metadata files.

## Verification commands

- Run `make build-docs` (`go run ./cmd/rct-dev build .`) after editing `catalog/*.json` to regenerate the curated
  add-ons table in `docs/reference.md`.
- Run `make docs-lint` (`go run ./cmd/rct-dev lint .` plus optional `tw-lint docs .`) and `make check` before
  finishing any change.
- Validate commit messages with `tw-lint commit --stdin` and pull request descriptions with
  `tw-lint pr --title <title> --stdin` before pushing or opening a PR.

## Style and typography baseline

- **One format per span**: Never stack bold, italics, inline code, or links on the same span.
  - Reserve backticks for commands, flags, paths, keys, and shortcuts.
  - Never bold first-column table cells in user or contributor docs.
- **Scannable prose and atomic bullets**: Keep leaf bullets focused on one topic with concise sentences.
  - Leaf bullets: at most 55 words, 2 sentences, and 8 inline code spans.
  - Prose sentences: at most 6 inline code spans and short parentheticals (10 words max, 5 words mid-clause).
- **Progressive disclosure**: Layer details so readers and agents see the common path first and deeper rules on demand.
  - Keep `AGENTS.md` and `SKILL.md` thin with invariants and routing tables; put task rules in `.agents/rules/`.
  - Keep player workflow prose in `docs/guide.md` and `docs/customization.md`, and lookup tables in `docs/reference.md`.
- **Clean structure and wrapping**: Use sentence-case headings without trailing punctuation and omit horizontal rules.
  Wrap tracked Markdown at 120 columns, commit bodies at 72 columns, and leave web PR prose unwrapped.
- **Plain prose diction**: Omit decorative emojis, ASCII arrows outside code spans, optional plurals, Latin
  abbreviations, and prose slashes. Keep domain proper nouns centralized in `.tw-lint.yaml`.
- **Native Go doc comment boundary**: Inside `.go` files, follow Go doc comment conventions and 80-column wrapping
  rather than Markdown syntax rules. Start exported symbol comments with the symbol name in complete sentences.

## Surface boundaries and parity

- **Player-only user docs**: Never mention maintainer-only commands (`rct-dev`, `addons build`, or `config sync`) in
  player-facing surfaces.
  - Player-facing files: `README.md`, `docs/*.md`, and `skills/openrct2-cli/SKILL.md`.
- **Automated parity**: `cmd/rct/doc_parity_test.go` verifies that every public command, flag, and `config.json` key
  appears in user guide prose, `docs/reference.md` tables, and `llms.txt`.
- **Lean root instructions**: Keep `AGENTS.md` under 150 lines and each `.agents/rules/*.md` file under 24,000 bytes
  with valid YAML frontmatter.
