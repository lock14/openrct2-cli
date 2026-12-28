package gamedata

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func sameDir(a, b string) bool {
	fiA, errA := os.Stat(a)
	fiB, errB := os.Stat(b)
	return errA == nil && errB == nil && os.SameFile(fiA, fiB)
}

func TestParseVDFPaths(t *testing.T) {
	t.Parallel()
	sample := `"libraryfolders"
{
	"0"
	{
		"path"		"/mnt/nvme/SteamLibrary"
	}
	"1"
	{
		"path"		"D:\\SteamLibrary"
	}
}`
	got := ParseVDFPaths(strings.NewReader(sample))
	if len(got) != 2 || got[0] != "/mnt/nvme/SteamLibrary" || got[1] != `D:\SteamLibrary` {
		t.Fatalf("ParseVDFPaths = %v", got)
	}
}

func TestValidateAndDiscoverSteamAndGOG(t *testing.T) {
	t.Parallel()
	tmp := t.TempDir()

	// Create mock Steam library with lowercase data/g1.dat and RCT1 Deluxe.
	steamRoot := filepath.Join(tmp, "Steam")
	rct2Dir := filepath.Join(steamRoot, "steamapps", "common", "Roller Coaster Tycoon 2")
	rct1Dir := filepath.Join(steamRoot, "steamapps", "common", "RollerCoaster Tycoon Deluxe")

	if err := os.MkdirAll(filepath.Join(rct2Dir, "data"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(rct2Dir, "ObjData"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(rct2Dir, "data", "G1.DAT"), []byte("rct2-assets"), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := os.MkdirAll(filepath.Join(rct1Dir, "Data"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(rct1Dir, "Scenarios"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(rct1Dir, "Data", "CSG1.DAT"), []byte("rct1-assets"), 0o644); err != nil {
		t.Fatal(err)
	}

	// Create Classic to verify standard RCT2 takes precedence.
	classicDir := filepath.Join(steamRoot, "steamapps", "common", "RollerCoaster Tycoon Classic")
	if err := os.MkdirAll(filepath.Join(classicDir, "Assets"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(classicDir, "Assets", "g1.dat"), []byte("classic-assets"), 0o644); err != nil {
		t.Fatal(err)
	}

	res := Discover([]string{steamRoot})
	if !sameDir(res.RCT2Path, rct2Dir) {
		t.Fatalf("RCT2Path = %q, want %q", res.RCT2Path, rct2Dir)
	}
	if res.RCT2Edition != "RollerCoaster Tycoon 2" {
		t.Fatalf("RCT2Edition = %q", res.RCT2Edition)
	}
	if !sameDir(res.RCT1Path, rct1Dir) {
		t.Fatalf("RCT1Path = %q, want %q", res.RCT1Path, rct1Dir)
	}

	// Verify Classic fallback when standard RCT2 is absent.
	resClassic := Discover([]string{classicDir})
	if !sameDir(resClassic.RCT2Path, classicDir) || resClassic.RCT2Edition != "RollerCoaster Tycoon Classic" {
		t.Fatalf("Classic fallback = %+v", resClassic)
	}

	// Verify ParseLibraryFolders and VDF confinement to steamapps/common.
	secondaryLib := filepath.Join(tmp, "SecondarySteamLib")
	secCommon := filepath.Join(secondaryLib, "steamapps", "common")
	untrustedLib := filepath.Join(tmp, "UntrustedNoSteamapps")
	if err := os.MkdirAll(secCommon, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(untrustedLib, 0o755); err != nil {
		t.Fatal(err)
	}
	vdfFile := filepath.Join(steamRoot, "steamapps", "libraryfolders.vdf")
	vdfBody := "\"libraryfolders\"\n{\n" +
		"  \"0\"\n  {\n    \"path\" \"" + strings.ReplaceAll(secondaryLib, `\`, `\\`) + "\"\n  }\n" +
		"  \"1\"\n  {\n    \"path\" \"" + strings.ReplaceAll(untrustedLib, `\`, `\\`) + "\"\n  }\n" +
		"}\n"
	if err := os.WriteFile(vdfFile, []byte(vdfBody), 0o644); err != nil {
		t.Fatal(err)
	}
	libs := ParseLibraryFolders(vdfFile)
	if len(libs) != 2 {
		t.Fatalf("ParseLibraryFolders = %v, want 2 dirs", libs)
	}

	expanded := ExpandSearchRoots([]string{steamRoot})
	foundSecCommon := false
	for _, r := range expanded {
		if sameDir(r, untrustedLib) {
			t.Fatalf("untrusted VDF root without steamapps/common must be ignored: %v", expanded)
		}
		if sameDir(r, secCommon) {
			foundSecCommon = true
		}
	}
	if !foundSecCommon {
		t.Fatalf("expected secondary steamapps/common in ExpandSearchRoots: %v", expanded)
	}

	for _, goos := range []string{"linux", "darwin", "windows"} {
		roots := SearchRootsForOS(goos, tmp, steamRoot)
		if len(roots) < 2 {
			t.Fatalf("SearchRootsForOS(%s) = %v, expected steam common dirs", goos, roots)
		}
	}
}

func TestNestedWineDiscoverySymlinkCyclesAndRegParsing(t *testing.T) {
	t.Parallel()
	tmp := t.TempDir()

	// Nested Bottles prefix.
	prefixRCT2 := filepath.Join(tmp, "bottles", "rct", "drive_c", "GOG Games", "RCT2")
	_ = os.MkdirAll(filepath.Join(prefixRCT2, "Data"), 0o755)
	_ = os.MkdirAll(filepath.Join(prefixRCT2, "ObjData"), 0o755)
	_ = os.WriteFile(filepath.Join(prefixRCT2, "Data", "g1.dat"), []byte("g1"), 0o644)

	if runtime.GOOS != "windows" {
		loopLink := filepath.Join(tmp, "bottles", "loop")
		_ = os.Symlink(tmp, loopLink)
	}

	res := Discover([]string{tmp})
	if !sameDir(res.RCT2Path, prefixRCT2) {
		t.Fatalf("nested Discover RCT2Path = %q, want %q", res.RCT2Path, prefixRCT2)
	}

	// Windows registry output parsing.
	regOut := "HKEY_LOCAL_MACHINE\\SOFTWARE\\WOW6432Node\\Valve\\Steam\r\n" +
		"    InstallPath    REG_SZ    D:\\Steam\r\n" +
		"    OtherVal       REG_EXPAND_SZ    \"C:\\GOG Games\"\r\n"
	got := parseWindowsRegPaths(regOut)
	if len(got) != 2 {
		t.Fatalf("parseWindowsRegPaths = %v, want 2 entries", got)
	}

	// pruneNestedDirs drops child subdirectories when parent is present.
	parent := filepath.Join(tmp, "parent")
	child := filepath.Join(parent, "child")
	_ = os.MkdirAll(child, 0o755)
	pruned := pruneNestedDirs([]string{parent, child})
	if len(pruned) != 1 || !sameDir(pruned[0], parent) {
		t.Fatalf("pruneNestedDirs = %v, want [%s]", pruned, parent)
	}
}

func TestUserGamesDirsDiscovery(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name      string
		goos      string
		gamesBase func(home string) string
	}{
		{
			name: "linux local share games",
			goos: "linux",
			gamesBase: func(home string) string {
				return filepath.Join(home, ".local", "share", "games")
			},
		},
		{
			name: "darwin app support games",
			goos: "darwin",
			gamesBase: func(home string) string {
				return filepath.Join(home, "Library", "Application Support", "games")
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			home := t.TempDir()
			base := tc.gamesBase(home)
			rct2 := filepath.Join(base, "rct2")
			rct1 := filepath.Join(base, "rct1")
			_ = os.MkdirAll(filepath.Join(rct2, "Data"), 0o755)
			_ = os.MkdirAll(filepath.Join(rct2, "ObjData"), 0o755)
			_ = os.WriteFile(filepath.Join(rct2, "Data", "g1.dat"), []byte("g1"), 0o644)
			_ = os.MkdirAll(filepath.Join(rct1, "Data"), 0o755)
			_ = os.MkdirAll(filepath.Join(rct1, "Scenarios"), 0o755)
			_ = os.WriteFile(filepath.Join(rct1, "Data", "csg1.dat"), []byte("csg1"), 0o644)

			roots := SearchRootsForOS(tc.goos, home)
			res := Discover(roots)
			if !sameDir(res.RCT2Path, rct2) {
				t.Fatalf("Discover(%s) RCT2Path = %q, want %q (roots: %v)", tc.goos, res.RCT2Path, rct2, roots)
			}
			if !sameDir(res.RCT1Path, rct1) {
				t.Fatalf("Discover(%s) RCT1Path = %q, want %q (roots: %v)", tc.goos, res.RCT1Path, rct1, roots)
			}
		})
	}
}

func TestSymlinkedRootParity(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symlink simulation test runs on unix")
	}
	t.Parallel()

	// Simulate macOS /var -> /private/var symlinked temp roots locally.
	parent := t.TempDir()
	realRoot := filepath.Join(parent, "real")
	linkRoot := filepath.Join(parent, "alias")
	if err := os.MkdirAll(realRoot, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(realRoot, linkRoot); err != nil {
		t.Fatal(err)
	}

	steamReal := filepath.Join(realRoot, "Steam")
	steamLink := filepath.Join(linkRoot, "Steam")
	secLibReal := filepath.Join(realRoot, "SecondaryLib")
	secCommonReal := filepath.Join(secLibReal, "steamapps", "common")
	_ = os.MkdirAll(filepath.Join(steamReal, "steamapps", "common"), 0o755)
	_ = os.MkdirAll(secCommonReal, 0o755)

	vdfPath := filepath.Join(steamReal, "steamapps", "libraryfolders.vdf")
	vdfBody := "\"libraryfolders\"\n{\n  \"0\"\n  {\n    \"path\" \"" +
		filepath.Join(linkRoot, "SecondaryLib") + "\"\n  }\n}\n"
	if err := os.WriteFile(vdfPath, []byte(vdfBody), 0o644); err != nil {
		t.Fatal(err)
	}

	expanded := ExpandSearchRoots([]string{steamLink})
	foundSec := false
	for _, r := range expanded {
		if sameDir(r, secCommonReal) {
			foundSec = true
		}
	}
	if !foundSec {
		t.Fatalf("ExpandSearchRoots via symlinked root missing %s: %v", secCommonReal, expanded)
	}

	// Verify user games/ discovery through a symlinked home directory.
	homeLink := filepath.Join(linkRoot, "home")
	rct2Real := filepath.Join(realRoot, "home", ".local", "share", "games", "rct2")
	rct1Real := filepath.Join(realRoot, "home", ".local", "share", "games", "rct1")
	_ = os.MkdirAll(filepath.Join(rct2Real, "Data"), 0o755)
	_ = os.MkdirAll(filepath.Join(rct2Real, "ObjData"), 0o755)
	_ = os.WriteFile(filepath.Join(rct2Real, "Data", "g1.dat"), []byte("g1"), 0o644)
	_ = os.MkdirAll(filepath.Join(rct1Real, "Data"), 0o755)
	_ = os.MkdirAll(filepath.Join(rct1Real, "Scenarios"), 0o755)
	_ = os.WriteFile(filepath.Join(rct1Real, "Data", "csg1.dat"), []byte("csg1"), 0o644)

	roots := SearchRootsForOS("linux", homeLink)
	res := Discover(roots)
	if !sameDir(res.RCT2Path, rct2Real) {
		t.Fatalf("symlinked Discover RCT2Path = %q, want same dir as %q", res.RCT2Path, rct2Real)
	}
	if !sameDir(res.RCT1Path, rct1Real) {
		t.Fatalf("symlinked Discover RCT1Path = %q, want same dir as %q", res.RCT1Path, rct1Real)
	}

	// Verify deduplicateExistingDirs + pruneNestedDirs collapses mixed
	// symlinked/real parent-child pairs (matching ExpandSearchRoots).
	pruned := pruneNestedDirs(deduplicateExistingDirs([]string{realRoot, filepath.Join(linkRoot, "home")}))
	if len(pruned) != 1 || !sameDir(pruned[0], realRoot) {
		t.Fatalf("pruneNestedDirs(real, symlink child) = %v, want [%s]", pruned, realRoot)
	}
}
