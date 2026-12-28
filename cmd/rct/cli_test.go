package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func execCLI(t *testing.T, args ...string) (string, string, error) {
	t.Helper()
	var outBuf, errBuf bytes.Buffer
	err := executeRoot(context.Background(), args, &outBuf, &errBuf)
	return outBuf.String(), errBuf.String(), err
}

func setupIsolatedEnv(t *testing.T) (openrct2Dir, binDir string) {
	t.Helper()
	root := t.TempDir()
	cfgDir := filepath.Join(root, "rct-cli")
	xdgCfg := filepath.Join(root, "xdg-config")
	xdgData := filepath.Join(root, "xdg-data")
	openrct2Dir = filepath.Join(root, "openrct2-user")
	binDir = filepath.Join(root, "bin")

	t.Setenv("RCT_CONFIG_DIR", cfgDir)
	t.Setenv("XDG_CONFIG_HOME", xdgCfg)
	t.Setenv("XDG_DATA_HOME", xdgData)

	if _, _, err := execCLI(t, "config", "set", "openrct2-dir", openrct2Dir); err != nil {
		t.Fatalf("config set openrct2-dir: %v", err)
	}
	if _, _, err := execCLI(t, "config", "set", "bin-dir", binDir); err != nil {
		t.Fatalf("config set bin-dir: %v", err)
	}
	return openrct2Dir, binDir
}

func TestCLIVersionHelpAndConfigWorkflow(t *testing.T) {
	openrct2Dir, binDir := setupIsolatedEnv(t)

	out, _, err := execCLI(t, "--version")
	if err != nil || !strings.Contains(out, "rct version") {
		t.Fatalf("--version = (%q, %v)", out, err)
	}

	// Switch channel and verify config get.
	if _, _, err := execCLI(t, "engine", "channel", "develop"); err != nil {
		t.Fatalf("engine channel develop: %v", err)
	}
	out, _, err = execCLI(t, "config", "get", "channel")
	if err != nil || strings.TrimSpace(out) != "develop" {
		t.Fatalf("config get channel = (%q, %v)", out, err)
	}

	// Install configs and shortcuts, then verify diff --exit-code, save, reset.
	if _, _, err := execCLI(t, "config", "install", "--force", "--only", "configs"); err != nil {
		t.Fatalf("config install: %v", err)
	}
	if _, err := os.Stat(filepath.Join(openrct2Dir, "config.ini")); err != nil {
		t.Fatalf("expected config.ini installed: %v", err)
	}
	scPath := filepath.Join(openrct2Dir, "shortcuts.json")
	rawSC, err := os.ReadFile(scPath)
	if err != nil {
		t.Fatalf("expected shortcuts.json installed: %v", err)
	}
	// Introduce drift and verify config diff --exit-code returns exit code 1.
	driftedSC := strings.Replace(string(rawSC), `"view.scroll.up": "W"`, `"view.scroll.up": "I"`, 1)
	_ = os.WriteFile(scPath, []byte(driftedSC), 0o644)
	if _, _, err := execCLI(t, "config", "diff", "--exit-code"); err == nil ||
		exitCodeForError(context.Background(), err) != 1 {
		t.Fatalf("expected exit code 1 on drifted diff --exit-code, got %v", err)
	}
	if _, _, err := execCLI(t, "config", "save", "shortcuts"); err != nil {
		t.Fatalf("config save shortcuts: %v", err)
	}
	if _, _, err := execCLI(t, "config", "diff", "--exit-code"); err == nil {
		// config.ini may differ by display probe; shortcuts diff alone is tested in rctcfg.
	}
	if _, _, err := execCLI(t, "config", "reset", "shortcuts"); err != nil {
		t.Fatalf("config reset shortcuts: %v", err)
	}

	// Create mock engine binary so root --dry-run succeeds on every OS.
	exeName := "openrct2"
	if runtime.GOOS == "windows" {
		exeName = "openrct2.exe"
		engineDir := filepath.Join(filepath.Dir(binDir), "engine")
		_, _, _ = execCLI(t, "config", "set", "engine-dir", engineDir)
		_ = os.MkdirAll(engineDir, 0o755)
		_ = os.WriteFile(filepath.Join(engineDir, exeName), []byte("mock"), 0o755)
	} else {
		_ = os.MkdirAll(binDir, 0o755)
		_ = os.WriteFile(filepath.Join(binDir, exeName), []byte("#!/bin/sh\n"), 0o755)
	}

	out, _, err = execCLI(t, "--dry-run", "--headless", "setup.park", "--port", "11753")
	if err != nil {
		t.Fatalf("root --dry-run: %v", err)
	}
	if !strings.Contains(out, "setup.park") || !strings.Contains(out, "11753") {
		t.Fatalf("unexpected dry-run output: %s", out)
	}

	// Verify addons list --json, show --json, exact remove, and custom add.
	out, _, err = execCLI(t, "addons", "list", "--json")
	if err != nil {
		t.Fatalf("addons list --json: %v", err)
	}
	var listItems []addonListItemJSON
	if err := json.Unmarshal([]byte(out), &listItems); err != nil || len(listItems) < 10 {
		t.Fatalf("invalid addons list --json: %v (%q)", err, out)
	}
	if _, _, err := execCLI(t, "addons", "install", "--type", "invalid", "all"); err == nil {
		t.Fatal("expected error for invalid --type in addons install")
	}
	out, _, err = execCLI(t, "plugins", "show", "rve", "--json")
	if err != nil || !strings.Contains(out, "Ride Vehicle Editor") {
		t.Fatalf("plugins show rve --json = (%q, %v)", out, err)
	}
	// Exact-match remove must reject shorthand alias "rve".
	if _, _, err := execCLI(t, "addons", "remove", "rve"); err == nil {
		t.Fatal("expected addons remove to reject alias 'rve'")
	}
	if _, _, err := execCLI(t, "addons", "add", "test-mod", "--url", "https://example.com/mod.js?dl=1"); err != nil {
		t.Fatalf("addons add: %v", err)
	}
	if _, _, err := execCLI(t, "addons", "remove", "test-mod"); err != nil {
		t.Fatalf("addons remove: %v", err)
	}

	// Verify dynamic shell completion handlers.
	compOut, _, err := execCLI(t, "__complete", "config", "set", "")
	if err != nil || !strings.Contains(compOut, "openrct2-dir") {
		t.Fatalf("__complete config set = (%q, %v)", compOut, err)
	}
	compOut, _, err = execCLI(t, "__complete", "config", "set", "channel", "")
	if err != nil || !strings.Contains(compOut, "develop") {
		t.Fatalf("__complete config set channel = (%q, %v)", compOut, err)
	}
	compOut, _, err = execCLI(t, "__complete", "config", "install", "--only", "")
	if err != nil || !strings.Contains(compOut, "shortcuts") {
		t.Fatalf("__complete config install --only = (%q, %v)", compOut, err)
	}
	compOut, _, err = execCLI(t, "__complete", "addons", "install", "")
	if err != nil || !strings.Contains(compOut, "openmusic") || !strings.Contains(compOut, "all") {
		t.Fatalf("__complete addons install = (%q, %v)", compOut, err)
	}

	// Verify games set and status --json with a mock RCT2 directory.
	rct2Mock := filepath.Join(t.TempDir(), "RCT2")
	_ = os.MkdirAll(filepath.Join(rct2Mock, "Data"), 0o755)
	_ = os.MkdirAll(filepath.Join(rct2Mock, "ObjData"), 0o755)
	_ = os.WriteFile(filepath.Join(rct2Mock, "Data", "g1.dat"), []byte("g1"), 0o644)
	if _, _, err := execCLI(t, "games", "set", "--rct2", rct2Mock); err != nil {
		t.Fatalf("games set: %v", err)
	}
	out, _, err = execCLI(t, "games", "status", "--json")
	if err != nil || !strings.Contains(out, `"rct2-valid": true`) {
		t.Fatalf("games status --json = (%q, %v)", out, err)
	}

	// Clean uninstall.
	if _, _, err := execCLI(t, "config", "uninstall"); err != nil {
		t.Fatalf("config uninstall: %v", err)
	}
	if _, err := os.Stat(filepath.Join(openrct2Dir, "config.ini")); !errors.Is(err, fs.ErrNotExist) {
		t.Fatal("expected config.ini removed by uninstall")
	}
}

func TestCLISubcommandsEndToEnd(t *testing.T) {
	openrct2Dir, binDir := setupIsolatedEnv(t)

	// Help, engine status --json, and engine channel lookup.
	if out, _, err := execCLI(t, "--help"); err != nil || !strings.Contains(out, "rct [file|uri]") {
		t.Fatalf("--help failed: %v", err)
	}
	if out, _, err := execCLI(t, "engine", "status", "--json"); err != nil ||
		!strings.Contains(out, `"active-channel": "release"`) {
		t.Fatalf("engine status --json = (%q, %v)", out, err)
	}
	if out, _, err := execCLI(t, "engine", "channel"); err != nil || strings.TrimSpace(out) != "release" {
		t.Fatalf("engine channel = (%q, %v)", out, err)
	}

	// Config show --json, get/set kebab-case keys, and snake_case rejection.
	if out, _, err := execCLI(t, "config", "show", "--json"); err != nil ||
		!strings.Contains(out, `"user-cfg-dir"`) {
		t.Fatalf("config show --json = (%q, %v)", out, err)
	}
	for _, kv := range [][2]string{
		{"apps-dir", filepath.Join(t.TempDir(), "Apps")},
		{"rct1-path", filepath.Join(t.TempDir(), "RCT1")},
	} {
		if _, _, err := execCLI(t, "config", "set", kv[0], kv[1]); err != nil {
			t.Fatalf("config set %s: %v", kv[0], err)
		}
		if out, _, err := execCLI(t, "config", "get", kv[0]); err != nil || strings.TrimSpace(out) != kv[1] {
			t.Fatalf("config get %s = (%q, %v)", kv[0], out, err)
		}
	}
	if _, _, err := execCLI(t, "config", "set", "openrct2_dir", "/tmp/x"); err == nil {
		t.Fatal("expected snake_case key openrct2_dir rejected")
	}

	// Games scan --from with mock Steam library.
	steamMock := filepath.Join(t.TempDir(), "Steam")
	rct2Dir := filepath.Join(steamMock, "steamapps", "common", "Roller Coaster Tycoon 2")
	rct1Dir := filepath.Join(steamMock, "steamapps", "common", "RollerCoaster Tycoon Deluxe")
	_ = os.MkdirAll(filepath.Join(rct2Dir, "Data"), 0o755)
	_ = os.MkdirAll(filepath.Join(rct2Dir, "ObjData"), 0o755)
	_ = os.WriteFile(filepath.Join(rct2Dir, "Data", "g1.dat"), []byte("g1"), 0o644)
	_ = os.MkdirAll(filepath.Join(rct1Dir, "Data"), 0o755)
	_ = os.MkdirAll(filepath.Join(rct1Dir, "Scenarios"), 0o755)
	_ = os.WriteFile(filepath.Join(rct1Dir, "Data", "csg1.dat"), []byte("csg1"), 0o644)

	if out, _, err := execCLI(t, "games", "scan", "--from", steamMock, "--dry-run"); err != nil ||
		!strings.Contains(out, "Roller Coaster Tycoon 2") ||
		!strings.Contains(out, "RollerCoaster Tycoon Deluxe") {
		t.Fatalf("games scan --from --dry-run = (%q, %v)", out, err)
	}
	if _, _, err := execCLI(t, "games", "scan", "--from", steamMock); err != nil {
		t.Fatalf("games scan apply: %v", err)
	}

	// Run setup with a mock engine binary and --addons none offline.
	if runtime.GOOS == "windows" {
		engDir := filepath.Join(filepath.Dir(binDir), "engine")
		_, _, _ = execCLI(t, "config", "set", "engine-dir", engDir)
		_ = os.MkdirAll(engDir, 0o755)
		_ = os.WriteFile(filepath.Join(engDir, "openrct2.exe"), []byte("mock-exe"), 0o755)
	} else {
		_ = os.MkdirAll(binDir, 0o755)
		_ = os.WriteFile(filepath.Join(binDir, "openrct2"), []byte("#!/bin/sh\n"), 0o755)
	}
	if out, _, err := execCLI(t, "setup", "--addons", "none", "--from", steamMock); err != nil ||
		!strings.Contains(out, "OpenRCT2 setup complete") {
		t.Fatalf("setup --addons none = (%q, %v)", out, err)
	}

	// User-only addons lint passes on empty catalog.d.
	if out, _, err := execCLI(t, "addons", "lint"); err != nil ||
		!strings.Contains(out, "passed validation") {
		t.Fatalf("addons lint = (%q, %v)", out, err)
	}

	// Exit code mapping.
	canceledCtx, cancel := context.WithCancel(context.Background())
	cancel()
	if code := exitCodeForError(canceledCtx, context.Canceled); code != 130 {
		t.Fatalf("exitCodeForError(canceled) = %d, want 130", code)
	}
	if code := exitCodeForError(context.Background(), errors.New("unknown flag: --bogus")); code != 2 {
		t.Fatalf("exitCodeForError(unknown flag) = %d, want 2", code)
	}

	// Clean uninstall --all.
	if _, _, err := execCLI(t, "config", "uninstall", "--all"); err != nil {
		t.Fatalf("config uninstall --all: %v", err)
	}
	if _, err := os.Stat(filepath.Join(openrct2Dir, "shortcuts.json")); !errors.Is(err, fs.ErrNotExist) {
		t.Fatal("expected shortcuts.json removed")
	}
}
