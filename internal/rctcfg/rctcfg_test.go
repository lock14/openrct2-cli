package rctcfg

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lock14/openrct2-cli/internal/config"
	"github.com/lock14/openrct2-cli/internal/display"
)

func makeTestPaths(t *testing.T, targetOS string) *config.Paths {
	t.Helper()
	root := t.TempDir()
	p := config.ResolveFor(targetOS)
	p.SetOpenRCT2Dir(filepath.Join(root, "openrct2"))
	p.SetConfigDir(filepath.Join(root, "cli-config"))
	p.SetStateDir(filepath.Join(root, "cli-state"))
	p.BinDir = filepath.Join(root, "bin")
	p.EngineDir = filepath.Join(root, "engine")
	if targetOS == "linux" {
		p.DesktopDir = filepath.Join(root, "applications")
		p.IconDir = filepath.Join(root, "icons")
		p.HicolorIconDir = filepath.Join(p.IconDir, "hicolor", "256x256", "apps")
	}
	return p
}

func TestDeployIdempotenceSyncDiffAndUninstall(t *testing.T) {
	t.Parallel()
	paths := makeTestPaths(t, "linux")

	// Create a mock RCT2 folder and a save file preserved on uninstall.
	rct2Dir := filepath.Join(t.TempDir(), "RCT2")
	if err := os.MkdirAll(filepath.Join(rct2Dir, "Data"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(rct2Dir, "ObjData"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(rct2Dir, "Data", "g1.dat"), []byte("ok"), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := os.MkdirAll(paths.SaveDir, 0o755); err != nil {
		t.Fatal(err)
	}
	saveFile := filepath.Join(paths.SaveDir, "park.park")
	if err := os.WriteFile(saveFile, []byte("precious-save"), 0o644); err != nil {
		t.Fatal(err)
	}

	opts := DeployOptions{
		TargetOS:        "linux",
		Component:       ComponentAll,
		Force:           true,
		SkipCacheUpdate: true,
		Render: RenderOptions{
			Display:    display.BuildInfo(2560, 1440),
			RCT2Path:   rct2Dir,
			SaveDir:    paths.SaveDir,
			PlayerName: "TestBuilder",
			ExecPath:   filepath.Join(paths.BinDir, "openrct2"),
		},
	}

	var out bytes.Buffer
	if err := Deploy(paths, opts, &out); err != nil {
		t.Fatalf("first Deploy: %v", err)
	}

	// Verify no unresolved placeholders remain in deployed files
	cfgBytes, err := os.ReadFile(filepath.Join(paths.OpenRCT2Dir, "config.ini"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(cfgBytes), "__") {
		t.Fatalf("unresolved placeholder in config.ini:\n%s", string(cfgBytes))
	}

	// Second identical deploy must NOT create any .bak.* files
	if err := Deploy(paths, opts, &out); err != nil {
		t.Fatalf("second Deploy: %v", err)
	}
	entries, _ := os.ReadDir(paths.OpenRCT2Dir)
	for _, e := range entries {
		if strings.Contains(e.Name(), ".bak.") {
			t.Fatalf("idempotence violated: unexpected backup %s", e.Name())
		}
	}

	// Diff should report in sync.
	var diffOut bytes.Buffer
	hasDiff, err := DiffConfigs(paths, opts.Render, "linux", &diffOut)
	if err != nil {
		t.Fatalf("DiffConfigs: %v", err)
	}
	if hasDiff {
		t.Fatalf("expected hasDiff=false when in sync, got:\n%s", diffOut.String())
	}
	if !strings.Contains(diffOut.String(), "in sync with system") {
		t.Fatalf("expected in sync diff output, got:\n%s", diffOut.String())
	}

	// Fail fast when SyncConfigs lacks configs/openrct2 in repoDir.
	if err := SyncConfigs(paths, t.TempDir(), "linux", &out); err == nil {
		t.Fatal("expected SyncConfigs error when repo template directory is absent")
	}

	// Sync into a mock repository and verify personal path sanitization.
	repoDir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(repoDir, "configs", "openrct2"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(repoDir, "configs", "desktop"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := SyncConfigs(paths, repoDir, "linux", &out); err != nil {
		t.Fatalf("SyncConfigs: %v", err)
	}
	syncedINI, err := os.ReadFile(filepath.Join(repoDir, "configs", "openrct2", "config.ini"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(syncedINI), "TestBuilder") || strings.Contains(string(syncedINI), rct2Dir) {
		t.Fatalf("SyncConfigs leaked personal state:\n%s", string(syncedINI))
	}
	if !strings.Contains(string(syncedINI), "__FULLSCREEN_WIDTH__") ||
		!strings.Contains(string(syncedINI), `"__USER__"`) {
		t.Fatalf("SyncConfigs missing placeholders:\n%s", string(syncedINI))
	}

	// Uninstall deployed configs and desktop files while keeping saves.
	if err := Uninstall(paths, "linux", &out); err != nil {
		t.Fatalf("Uninstall: %v", err)
	}
	if _, err := os.Stat(filepath.Join(paths.OpenRCT2Dir, "config.ini")); !errors.Is(err, fs.ErrNotExist) {
		t.Fatal("expected config.ini removed")
	}
	if _, err := os.Stat(saveFile); err != nil {
		t.Fatalf("expected save file preserved, got: %v", err)
	}
}

func TestDeterministicSetINIValuesAndLCSLineDiff(t *testing.T) {
	t.Parallel()
	base := "[general]\nuncap_fps = true\n\n; Interface settings\n[interface]\ncurrent_theme = \"*RCT2\"\n"
	updates := map[string]string{
		"rct1_path":    `"/games/rct1"`,
		"game_path":    `"/games/rct2"`,
		"window_scale": "1.500000",
	}

	first := SetINIValues(base, "general", updates)
	for range 20 {
		if got := SetINIValues(base, "general", updates); got != first {
			t.Fatalf("SetINIValues is non-deterministic:\ngot:\n%s\nfirst:\n%s", got, first)
		}
	}
	// Appended keys in [general] must appear BEFORE "; Interface settings"
	commentIdx := strings.Index(first, "; Interface settings")
	gamePathIdx := strings.Index(first, "game_path =")
	if gamePathIdx < 0 || commentIdx < 0 || gamePathIdx > commentIdx {
		t.Fatalf("expected appended [general] keys before trailing section comment:\n%s", first)
	}

	// Verify LCS line diff produces a minimal 1-line insertion.
	edits := computeLineDiff(
		[]string{"[general]", "a = 1", "b = 2", "c = 3"},
		[]string{"[general]", "inserted = true", "a = 1", "b = 2", "c = 3"},
	)
	if len(edits) != 1 || edits[0].op != '+' || edits[0].line != "inserted = true" {
		t.Fatalf("unexpected LCS edits: %+v", edits)
	}
}

func TestNonForceDeployBackfillsMissingGamePathWithoutClobbering(t *testing.T) {
	t.Parallel()
	paths := makeTestPaths(t, "darwin")
	if err := os.MkdirAll(paths.OpenRCT2Dir, 0o755); err != nil {
		t.Fatal(err)
	}
	cfgFile := filepath.Join(paths.OpenRCT2Dir, "config.ini")
	userCustom := "[general]\nuncap_fps = false\ngame_path = \"\"\n[interface]\ncurrent_theme = \"*CUSTOM\"\n"
	if err := os.WriteFile(cfgFile, []byte(userCustom), 0o644); err != nil {
		t.Fatal(err)
	}

	rct2Dir := filepath.Join(t.TempDir(), "RCT2")
	_ = os.MkdirAll(filepath.Join(rct2Dir, "Data"), 0o755)
	_ = os.MkdirAll(filepath.Join(rct2Dir, "ObjData"), 0o755)
	_ = os.WriteFile(filepath.Join(rct2Dir, "Data", "g1.dat"), []byte("ok"), 0o644)

	var out bytes.Buffer
	err := Deploy(paths, DeployOptions{
		TargetOS:  "darwin",
		Component: ComponentConfig,
		Force:     false,
		Render:    RenderOptions{RCT2Path: rct2Dir},
	}, &out)
	if err != nil {
		t.Fatalf("Deploy non-force: %v", err)
	}

	gotBytes, _ := os.ReadFile(cfgFile)
	got := string(gotBytes)
	if !strings.Contains(got, `current_theme = "*CUSTOM"`) || !strings.Contains(got, "uncap_fps = false") {
		t.Fatalf("expected user settings preserved, got:\n%s", got)
	}
	gotGamePath, _ := ReadExistingGamePaths(cfgFile)
	if gotGamePath != rct2Dir {
		t.Fatalf("game_path = %q, want %q", gotGamePath, rct2Dir)
	}

	freshPaths := makeTestPaths(t, "windows")
	if err := UpdateConfigGamePaths(freshPaths, rct2Dir, "", &out); err != nil {
		t.Fatalf("UpdateConfigGamePaths fresh: %v", err)
	}
	if err := UpdateConfigGamePaths(freshPaths, rct2Dir, "", &out); err != nil {
		t.Fatalf("UpdateConfigGamePaths existing: %v", err)
	}
	if got := FormatDesktopExec("/opt/My Games/openrct2"); got != `"/opt/My Games/openrct2"` {
		t.Fatalf("FormatDesktopExec with spaces = %q", got)
	}
	if _, err := ParseDeployComponent("bogus"); err == nil {
		t.Fatal("expected ParseDeployComponent error on unknown selector")
	}
}

func TestUserOverlaysSaveApplyAndReset(t *testing.T) {
	t.Parallel()
	paths := makeTestPaths(t, "linux")
	opts := DeployOptions{
		TargetOS:        "linux",
		Component:       ComponentConfigs,
		Force:           true,
		SkipCacheUpdate: true,
		Render: RenderOptions{
			Display:    display.BuildInfo(1920, 1080),
			PlayerName: "Alice",
			SaveDir:    paths.SaveDir,
		},
	}

	var out bytes.Buffer
	if err := Deploy(paths, opts, &out); err != nil {
		t.Fatalf("initial Deploy: %v", err)
	}

	// Modify both live config.ini (including a machine key) and shortcuts.json.
	iniPath := filepath.Join(paths.OpenRCT2Dir, "config.ini")
	rawINI, _ := os.ReadFile(iniPath)
	editedINI := SetINIValues(string(rawINI), "general", map[string]string{
		"autosave_amount":  "25",
		"fullscreen_width": "3840",
	})
	_ = os.WriteFile(iniPath, []byte(editedINI), 0o644)

	scPath := filepath.Join(paths.OpenRCT2Dir, "shortcuts.json")
	rawSC, _ := os.ReadFile(scPath)
	editedSC := strings.Replace(string(rawSC), `"view.scroll.up": "W"`, `"view.scroll.up": "I"`, 1)
	_ = os.WriteFile(scPath, []byte(editedSC), 0o644)

	// Diff reports drift before saving overlays.
	hasDiff, err := DiffConfigs(paths, opts.Render, "linux", &out)
	if err != nil || !hasDiff {
		t.Fatalf("expected drift before save, got hasDiff=%v err=%v", hasDiff, err)
	}

	if err := SaveUserConfigs(paths, "all", &out); err != nil {
		t.Fatalf("SaveUserConfigs: %v", err)
	}

	// Saved config.ini overlay must exclude machine key fullscreen_width.
	ovINI, err := os.ReadFile(filepath.Join(paths.UserCfgDir, "config.ini"))
	if err != nil {
		t.Fatalf("expected config.ini overlay: %v", err)
	}
	if strings.Contains(string(ovINI), "fullscreen_width") {
		t.Fatalf("machine key leaked into overlay:\n%s", string(ovINI))
	}
	if !strings.Contains(string(ovINI), "autosave_amount = 25") {
		t.Fatalf("expected autosave_amount in overlay:\n%s", string(ovINI))
	}

	// Force re-deploy must preserve personal overlays.
	if err := Deploy(paths, opts, &out); err != nil {
		t.Fatalf("force re-deploy with overlay: %v", err)
	}
	afterINI, _ := os.ReadFile(iniPath)
	if !strings.Contains(string(afterINI), "autosave_amount = 25") {
		t.Fatalf("expected autosave_amount preserved after --force deploy")
	}
	if !strings.Contains(string(afterINI), "fullscreen_width = 1920") {
		t.Fatalf("expected machine key re-rendered after --force deploy")
	}
	afterSC, _ := os.ReadFile(scPath)
	if !strings.Contains(string(afterSC), `"view.scroll.up": "I"`) {
		t.Fatalf("expected shortcut override preserved after --force deploy")
	}

	// Reset overlays and verify files are removed.
	removed, err := ResetUserConfigs(paths, "all", &out)
	if err != nil || !removed {
		t.Fatalf("ResetUserConfigs = (%v, %v), want (true, nil)", removed, err)
	}
	if _, err := os.Stat(filepath.Join(paths.UserCfgDir, "config.ini")); !errors.Is(err, fs.ErrNotExist) {
		t.Fatal("expected config.ini overlay removed")
	}
	if _, err := os.Stat(filepath.Join(paths.UserCfgDir, "shortcuts.json")); !errors.Is(err, fs.ErrNotExist) {
		t.Fatal("expected shortcuts.json overlay removed")
	}
}

func TestUserOverlayTargetsClearAndUninstallPreservation(t *testing.T) {
	t.Parallel()
	paths := makeTestPaths(t, "linux")
	var out bytes.Buffer

	if err := SaveUserConfigs(paths, "invalid", &out); err == nil {
		t.Fatal("expected error for unknown SaveUserConfigs target")
	}
	if _, err := ResetUserConfigs(paths, "invalid", &out); err == nil {
		t.Fatal("expected error for unknown ResetUserConfigs target")
	}

	// Reset on empty overlay directory reports nothing removed.
	removed, err := ResetUserConfigs(paths, "all", &out)
	if err != nil || removed {
		t.Fatalf("ResetUserConfigs(empty) = (%v, %v), want (false, nil)", removed, err)
	}

	opts := DeployOptions{
		TargetOS:        "linux",
		Component:       ComponentConfigs,
		Force:           true,
		SkipCacheUpdate: true,
		Render: RenderOptions{
			Display:    display.BuildInfo(1920, 1080),
			PlayerName: "Alice",
			SaveDir:    paths.SaveDir,
		},
	}
	if err := Deploy(paths, opts, &out); err != nil {
		t.Fatalf("Deploy: %v", err)
	}

	// Single target save for "config" with 1 changed key checks singular output.
	iniPath := filepath.Join(paths.OpenRCT2Dir, "config.ini")
	baseINI, _ := os.ReadFile(iniPath)
	oneKeyINI := SetINIValues(string(baseINI), "general", map[string]string{"autosave_amount": "12"})
	_ = os.WriteFile(iniPath, []byte(oneKeyINI), 0o644)

	out.Reset()
	if err := SaveUserConfigs(paths, "config", &out); err != nil {
		t.Fatalf("SaveUserConfigs(config): %v", err)
	}
	if !strings.Contains(out.String(), "1 config.ini override key") {
		t.Fatalf("expected singular key output, got %q", out.String())
	}

	// Restore defaults and re-save config to clear the overlay file.
	_ = os.WriteFile(iniPath, baseINI, 0o644)
	out.Reset()
	if err := SaveUserConfigs(paths, "config", &out); err != nil {
		t.Fatalf("SaveUserConfigs(config clear): %v", err)
	}
	if !strings.Contains(out.String(), "Cleared") {
		t.Fatalf("expected cleared overlay message, got %q", out.String())
	}

	// Single target save for "shortcuts" with 2 changed bindings checks plural output.
	scPath := filepath.Join(paths.OpenRCT2Dir, "shortcuts.json")
	baseSC, _ := os.ReadFile(scPath)
	twoKeySC := strings.Replace(string(baseSC), `"view.scroll.up": "W"`, `"view.scroll.up": "I"`, 1)
	twoKeySC = strings.Replace(twoKeySC, `"view.scroll.down": "S"`, `"view.scroll.down": "K"`, 1)
	_ = os.WriteFile(scPath, []byte(twoKeySC), 0o644)

	out.Reset()
	if err := SaveUserConfigs(paths, "shortcuts", &out); err != nil {
		t.Fatalf("SaveUserConfigs(shortcuts): %v", err)
	}
	if !strings.Contains(out.String(), "2 shortcuts.json override bindings") {
		t.Fatalf("expected plural bindings output, got %q", out.String())
	}

	// Verify Uninstall removes configs/shortcuts + .bak.* while preserving user dirs.
	for _, sub := range []string{"save", "scenario", "track", "screenshot"} {
		d := filepath.Join(paths.OpenRCT2Dir, sub)
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(d, "keep.dat"), []byte("keep"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	bakFile := iniPath + ".bak.20260101000001"
	_ = os.WriteFile(bakFile, []byte("bak"), 0o644)

	if err := Uninstall(paths, "linux", &out); err != nil {
		t.Fatalf("Uninstall: %v", err)
	}
	for _, rm := range []string{iniPath, scPath, bakFile} {
		if _, err := os.Stat(rm); !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("expected %s removed by Uninstall", rm)
		}
	}
	for _, sub := range []string{"save", "scenario", "track", "screenshot"} {
		if _, err := os.Stat(filepath.Join(paths.OpenRCT2Dir, sub, "keep.dat")); err != nil {
			t.Errorf("expected %s/keep.dat preserved by Uninstall: %v", sub, err)
		}
	}
}
