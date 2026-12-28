package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func execDev(t *testing.T, args ...string) (string, string, error) {
	t.Helper()
	var outBuf, errBuf bytes.Buffer
	cmd := newRootCmd()
	cmd.SetOut(&outBuf)
	cmd.SetErr(&errBuf)
	cmd.SetArgs(args)
	err := cmd.Execute()
	return outBuf.String(), errBuf.String(), err
}

func TestRCTDevBuildAndCfgSync(t *testing.T) {
	tmpRoot := t.TempDir()
	refDir := filepath.Join(tmpRoot, "docs")
	_ = os.MkdirAll(refDir, 0o755)
	seedRef := "# Reference\n\n## Curated asset packs and plugins\n\noutdated\n\n## CLI settings\n"
	_ = os.WriteFile(filepath.Join(refDir, "reference.md"), []byte(seedRef), 0o644)

	out, _, err := execDev(t, "build", tmpRoot)
	if err != nil || !strings.Contains(out, "Successfully synchronized") {
		t.Fatalf("rct-dev build = (%q, %v)", out, err)
	}
	gotRef, _ := os.ReadFile(filepath.Join(refDir, "reference.md"))
	if !strings.Contains(string(gotRef), "Ride Vehicle Editor") ||
		!strings.Contains(string(gotRef), "## CLI settings") {
		t.Fatalf("unexpected reference.md after build:\n%s", string(gotRef))
	}

	// Verify cfg sync runs against an isolated temp repo and empty config dir.
	t.Setenv("RCT_CONFIG_DIR", filepath.Join(tmpRoot, "cfg"))
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(tmpRoot, "xdg-cfg"))
	t.Setenv("XDG_DATA_HOME", filepath.Join(tmpRoot, "xdg-data"))
	_ = os.MkdirAll(filepath.Join(tmpRoot, "configs", "openrct2"), 0o755)
	if _, _, err := execDev(t, "cfg", "sync", tmpRoot); err != nil {
		t.Fatalf("rct-dev cfg sync failed: %v", err)
	}
}
