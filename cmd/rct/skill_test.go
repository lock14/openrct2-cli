package main

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSkillPrintInstallAndUninstall(t *testing.T) {
	t.Parallel()
	out, _, err := execCLI(t, "skill")
	if err != nil || !strings.Contains(out, "name: openrct2-cli") {
		t.Fatalf("rct skill = (%q, %v)", out, err)
	}

	skillsRoot := t.TempDir()
	destFile := filepath.Join(skillsRoot, "openrct2-cli", "SKILL.md")

	if out, _, err := execCLI(t, "skill", "install", "--dir", skillsRoot); err != nil ||
		!strings.Contains(out, "Installed openrct2-cli skill") {
		t.Fatalf("skill install = (%q, %v)", out, err)
	}
	if _, err := os.Stat(destFile); err != nil {
		t.Fatalf("expected SKILL.md installed: %v", err)
	}

	// Re-install without --force preserves existing file.
	if out, _, err := execCLI(t, "skill", "install", "--dir", skillsRoot); err != nil ||
		!strings.Contains(out, "already installed") {
		t.Fatalf("second skill install = (%q, %v)", out, err)
	}

	// Re-install with --force overwrites and backs up.
	if out, _, err := execCLI(t, "skill", "install", "--dir", skillsRoot, "--force"); err != nil ||
		!strings.Contains(out, "Installed openrct2-cli skill") {
		t.Fatalf("force skill install = (%q, %v)", out, err)
	}

	if _, _, err := execCLI(t, "skill", "install", "claude", "--dir", skillsRoot); err == nil {
		t.Fatal("expected error when combining agent target with --dir")
	}
	if _, _, err := execCLI(t, "skill", "install", "unknown-agent"); err == nil {
		t.Fatal("expected error for unknown agent target")
	}

	if out, _, err := execCLI(t, "skill", "uninstall", "--dir", skillsRoot); err != nil ||
		!strings.Contains(out, "Uninstalled openrct2-cli skill") {
		t.Fatalf("skill uninstall = (%q, %v)", out, err)
	}
	if _, err := os.Stat(destFile); !errors.Is(err, fs.ErrNotExist) {
		t.Fatal("expected SKILL.md removed by uninstall")
	}
}
