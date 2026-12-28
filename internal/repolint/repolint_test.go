package repolint

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lock14/openrct2-cli/internal/catalog"
)

func TestLintCuratedCatalogAndTemplates(t *testing.T) {
	t.Parallel()
	cat, err := catalog.LoadCurated()
	if err != nil {
		t.Fatalf("LoadCurated: %v", err)
	}
	var issues []Issue
	lintCatalogEntities(cat, func(where, _ string, _ ...any) {
		issues = append(issues, Issue{Location: where})
	})
	if len(issues) > 0 {
		t.Fatalf("unexpected curated catalog lint issues: %v", issues)
	}

	// Verify SyncReadme round-trip and ResolveAddonsDocPath preference.
	tmpRoot := t.TempDir()
	tmpReadme := filepath.Join(tmpRoot, "README.md")
	sample := "# Title\n\n## Curated asset packs and plugins\n\nold\n\n## Next section\n\nbody\n"
	if err := os.WriteFile(tmpReadme, []byte(sample), 0o644); err != nil {
		t.Fatal(err)
	}
	if gotPath := ResolveAddonsDocPath(tmpRoot); gotPath != tmpReadme {
		t.Fatalf("ResolveAddonsDocPath without docs/reference.md = %q, want %q", gotPath, tmpReadme)
	}
	tmpRef := filepath.Join(tmpRoot, "docs", "reference.md")
	if err := os.MkdirAll(filepath.Dir(tmpRef), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(tmpRef, []byte(sample), 0o644); err != nil {
		t.Fatal(err)
	}
	if gotPath := ResolveAddonsDocPath(tmpRoot); gotPath != tmpRef {
		t.Fatalf("ResolveAddonsDocPath with docs/reference.md = %q, want %q", gotPath, tmpRef)
	}
	if err := SyncReadme(tmpRef, cat); err != nil {
		t.Fatalf("SyncReadme: %v", err)
	}
	got, _ := os.ReadFile(tmpRef)
	if !strings.Contains(string(got), "Ride Vehicle Editor") || !strings.Contains(string(got), "## Next section") {
		t.Fatalf("unexpected SyncReadme output:\n%s", string(got))
	}
}

func TestLintMarkdownDocDetectsViolations(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	badReadme := "# Title\n\nSee [broken](#missing-anchor) and [bad](missing.md).\n\n" +
		"---\n\n**`stacked`**\n\n```json\n{\"unclosed\": 1\n"
	if err := os.WriteFile(filepath.Join(root, "README.md"), []byte(badReadme), 0o644); err != nil {
		t.Fatal(err)
	}

	var msgs []string
	lintMarkdownDoc(root, "README.md", func(_, format string, _ ...any) {
		msgs = append(msgs, format)
	})
	if len(msgs) < 5 {
		t.Fatalf("expected anchor, link, divider, stacked, and unclosed fence errors; got %d: %v", len(msgs), msgs)
	}
}

func TestLintImportBoundariesAndAgentFrontmatter(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	badPkg := filepath.Join(root, "cmd", "rct")
	_ = os.MkdirAll(badPkg, 0o755)
	_ = os.WriteFile(
		filepath.Join(badPkg, "bad.go"),
		[]byte("package main\nimport _ \"github.com/lock14/openrct2-cli/internal/repolint\"\n"),
		0o644,
	)

	var msgs []string
	lintImportBoundaries(root, func(_, format string, _ ...any) {
		msgs = append(msgs, format)
	})
	if len(msgs) != 1 {
		t.Fatalf("expected 1 import boundary error, got %d: %v", len(msgs), msgs)
	}

	// Verify agent frontmatter catches missing trigger and mismatched skill name.
	ruleDir := filepath.Join(root, ".agents", "rules")
	_ = os.MkdirAll(ruleDir, 0o755)
	_ = os.WriteFile(filepath.Join(ruleDir, "bad.md"), []byte("---\ndescription: x\n---\n"), 0o644)
	var fmMsgs []string
	lintMarkdownDoc(root, filepath.Join(".agents", "rules", "bad.md"), func(_, format string, _ ...any) {
		fmMsgs = append(fmMsgs, format)
	})
	if len(fmMsgs) == 0 {
		t.Fatal("expected frontmatter trigger error")
	}

	skillDir := filepath.Join(root, "skills", "my-skill")
	_ = os.MkdirAll(skillDir, 0o755)
	_ = os.WriteFile(
		filepath.Join(skillDir, "SKILL.md"),
		[]byte("---\nname: wrong-name\ndescription: x\n---\n"),
		0o644,
	)
	var skMsgs []string
	lintMarkdownDoc(root, filepath.Join("skills", "my-skill", "SKILL.md"), func(_, format string, _ ...any) {
		skMsgs = append(skMsgs, format)
	})
	if len(skMsgs) == 0 {
		t.Fatal("expected skill name mismatch error")
	}
}

func TestLintLiveRepository(t *testing.T) {
	t.Parallel()
	repoRoot := filepath.Clean(filepath.Join("..", ".."))
	issues := LintRepo(repoRoot)
	if len(issues) > 0 {
		var msgs []string
		for _, iss := range issues {
			msgs = append(msgs, iss.String())
		}
		t.Fatalf("live repository lint failed:\n%s", strings.Join(msgs, "\n"))
	}
}
