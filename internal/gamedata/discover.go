// Package gamedata discovers and validates RollerCoaster Tycoon 1 and 2
// installations across Steam libraries, GOG directories, Wine prefixes, and
// local paths.
package gamedata

import (
	"bufio"
	"context"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"time"
)

// Recognized RCT2 base asset editions.
const (
	EditionRCT2       = "RollerCoaster Tycoon 2"
	EditionRCTClassic = "RollerCoaster Tycoon Classic"
)

const (
	regProbeTimeout = 1500 * time.Millisecond
	maxVDFBytes     = 4 << 20
	maxVDFPaths     = 256
	maxSearchDepth  = 15
)

var (
	vdfPathRegex   = regexp.MustCompile(`^\s*"path"\s*"([^"]+)"`)
	regPathRegex   = regexp.MustCompile(`(?i)\bREG_(?:EXPAND_)?SZ\s+(.+)$`)
	windowsDrives  = []string{"C", "D", "E", "F", "G", "H", "I", "J"}
	macAppKeywords = []string{"roller", "rct", "tycoon", "gog"}
)

var skippedSubdirs = map[string]bool{
	"shadercache": true,
	"workshop":    true,
	"downloading": true,
	"temp":        true,
	"depotcache":  true,
	"appcache":    true,
	"dosdevices":  true,
}

// ParseVDFPaths extracts folder paths from a Steam libraryfolders.vdf stream.
func ParseVDFPaths(r io.Reader) []string {
	var paths []string
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		matches := vdfPathRegex.FindStringSubmatch(scanner.Text())
		if len(matches) > 1 {
			p := strings.TrimSpace(matches[1])
			p = strings.ReplaceAll(p, `\\`, `\`)
			if p != "" {
				paths = append(paths, p)
			}
		}
	}
	return paths
}

// ParseLibraryFolders reads a Steam libraryfolders.vdf file and returns
// existing library root directories, bounded by maxVDFBytes and maxVDFPaths.
func ParseLibraryFolders(vdfPath string) []string {
	fi, err := os.Stat(vdfPath)
	if err != nil || !fi.Mode().IsRegular() {
		return nil
	}
	f, err := os.Open(vdfPath)
	if err != nil {
		return nil
	}
	defer func() { _ = f.Close() }()

	var paths []string
	for _, p := range ParseVDFPaths(io.LimitReader(f, maxVDFBytes)) {
		if len(paths) >= maxVDFPaths {
			break
		}
		if fi, err := os.Stat(p); err == nil && fi.IsDir() {
			paths = append(paths, p)
		}
	}
	return paths
}

func parseWindowsRegPaths(out string) []string {
	var paths []string
	scanner := bufio.NewScanner(strings.NewReader(out))
	for scanner.Scan() {
		matches := regPathRegex.FindStringSubmatch(scanner.Text())
		if len(matches) < 2 {
			continue
		}
		val := strings.Trim(strings.TrimSpace(matches[1]), `"`)
		if val == "" {
			continue
		}
		paths = append(paths, filepath.FromSlash(val))
	}
	return paths
}

func queryWindowsRegPaths(args ...string) []string {
	ctx, cancel := context.WithTimeout(context.Background(), regProbeTimeout)
	defer cancel()
	regBin := "reg"
	if sysRoot := strings.TrimSpace(os.Getenv("SystemRoot")); sysRoot != "" {
		cand := filepath.Join(sysRoot, "System32", "reg.exe")
		if fi, err := os.Stat(cand); err == nil && !fi.IsDir() {
			regBin = cand
		}
	}
	//nolint:gosec // Fixed reg.exe path resolved from SystemRoot.
	out, err := exec.CommandContext(ctx, regBin, args...).Output()
	if err != nil {
		return nil
	}
	return parseWindowsRegPaths(string(out))
}

func findMacAppBundles(appDirs ...string) []string {
	var matches []string
	for _, appDir := range appDirs {
		if strings.TrimSpace(appDir) == "" {
			continue
		}
		entries, err := os.ReadDir(appDir)
		if err != nil {
			continue
		}
		for _, entry := range entries {
			lower := strings.ToLower(entry.Name())
			matched := false
			for _, kw := range macAppKeywords {
				if strings.Contains(lower, kw) {
					matched = true
					break
				}
			}
			if !matched {
				continue
			}
			full := filepath.Join(appDir, entry.Name())
			if entry.IsDir() {
				matches = append(matches, full)
			} else if entry.Type()&os.ModeSymlink != 0 {
				if fi, statErr := os.Stat(full); statErr == nil && fi.IsDir() {
					matches = append(matches, full)
				}
			}
		}
	}
	return matches
}

func collectPlatformRoots(
	goos, home, xdgDataHome, prog, prog86 string,
	regQuery func(args ...string) []string,
) (steamRoots, directRoots []string) {
	switch goos {
	case "darwin":
		appDirs := []string{"/Applications"}
		if home != "" {
			appSupport := filepath.Join(home, "Library", "Application Support")
			steamRoots = append(steamRoots,
				filepath.Join(appSupport, "Steam"),
			)
			directRoots = append(directRoots,
				filepath.Join(appSupport, "GOG.com"),
				filepath.Join(appSupport, "CrossOver", "Bottles"),
				filepath.Join(home, "Library", "Containers", "com.isaacmarovitz.Whisky", "Bottles"),
				filepath.Join(appSupport, "games"),
				filepath.Join(home, "GOG Games"),
				filepath.Join(home, "Games", "Heroic"),
				filepath.Join(home, "Games"),
			)
			appDirs = append(appDirs, filepath.Join(home, "Applications"))
		}
		directRoots = append(directRoots, findMacAppBundles(appDirs...)...)

	case "windows":
		if prog86 == "" {
			prog86 = `C:\Program Files (x86)`
		}
		if prog == "" {
			prog = `C:\Program Files`
		}
		steamRoots = append(steamRoots,
			filepath.Join(prog86, "Steam"),
			filepath.Join(prog, "Steam"),
		)
		if regQuery != nil {
			steamRoots = append(steamRoots,
				regQuery("query", `HKLM\SOFTWARE\WOW6432Node\Valve\Steam`, "/v", "InstallPath")...,
			)
			steamRoots = append(steamRoots,
				regQuery("query", `HKLM\SOFTWARE\Valve\Steam`, "/v", "InstallPath")...,
			)
			steamRoots = append(steamRoots,
				regQuery("query", `HKCU\Software\Valve\Steam`, "/v", "SteamPath")...,
			)
			steamRoots = append(steamRoots,
				regQuery("query", `HKCU\Software\Valve\Steam`, "/v", "InstallPath")...,
			)
		}
		for _, drive := range windowsDrives {
			steamRoots = append(steamRoots,
				drive+`:\Steam`,
				drive+`:\SteamLibrary`,
			)
		}

		directRoots = append(directRoots,
			filepath.Join(prog86, "GOG Galaxy", "Games"),
			filepath.Join(prog, "GOG Galaxy", "Games"),
			filepath.Join(prog, "Epic Games"),
			filepath.Join(prog86, "Epic Games"),
		)
		if regQuery != nil {
			directRoots = append(directRoots,
				regQuery("query", `HKLM\SOFTWARE\WOW6432Node\GOG.com\Games`, "/s", "/v", "path")...,
			)
			directRoots = append(directRoots,
				regQuery("query", `HKLM\SOFTWARE\GOG.com\Games`, "/s", "/v", "path")...,
			)
		}
		for _, drive := range windowsDrives {
			directRoots = append(directRoots,
				drive+`:\GOG Games`,
				drive+`:\GOG Galaxy\Games`,
				drive+`:\XboxGames`,
				drive+`:\Epic Games`,
				drive+`:\Games`,
			)
		}

	default: // linux and BSD
		if xdgDataHome != "" {
			steamRoots = append(steamRoots, filepath.Join(xdgDataHome, "Steam"))
			directRoots = append(directRoots, filepath.Join(xdgDataHome, "games"))
		}
		if home != "" {
			flatpakApp := filepath.Join(home, ".var", "app")
			steamRoots = append(steamRoots,
				filepath.Join(home, ".local", "share", "Steam"),
				filepath.Join(home, ".steam", "steam"),
				filepath.Join(home, ".steam", "root"),
				filepath.Join(flatpakApp, "com.valvesoftware.Steam", "data", "Steam"),
				filepath.Join(home, "snap", "steam", "common", ".local", "share", "Steam"),
			)
			directRoots = append(directRoots,
				filepath.Join(home, ".local", "share", "games"),
				filepath.Join(home, "GOG Games"),
				filepath.Join(home, "Games", "Heroic"),
				filepath.Join(home, "Games"),
				filepath.Join(home, ".local", "share", "lutris"),
				filepath.Join(home, ".local", "share", "bottles"),
				filepath.Join(flatpakApp, "com.heroicgameslauncher.hgl", "Games"),
				filepath.Join(flatpakApp, "net.lutris.Lutris", "Games"),
				filepath.Join(flatpakApp, "net.lutris.Lutris", "data", "lutris"),
				filepath.Join(flatpakApp, "net.lutris.Lutris", ".local", "share", "lutris"),
				filepath.Join(flatpakApp, "com.usebottles.bottles", "data", "bottles"),
				filepath.Join(home, ".wine"),
			)
		}
	}

	return steamRoots, directRoots
}

func steamVDFCandidates(root string) []string {
	var libs []string
	for _, steamappsName := range []string{"steamapps", "SteamApps"} {
		vdf := filepath.Join(root, steamappsName, "libraryfolders.vdf")
		libs = append(libs, ParseLibraryFolders(vdf)...)
	}
	return libs
}

func steamCommonDirs(root string) ([]string, bool) {
	var commons []string
	hasSteamApps := false
	for _, steamappsName := range []string{"steamapps", "SteamApps"} {
		saDir := filepath.Join(root, steamappsName)
		if fi, err := os.Stat(saDir); err == nil && fi.IsDir() {
			hasSteamApps = true
			commonDir := filepath.Join(saDir, "common")
			if cfi, cErr := os.Stat(commonDir); cErr == nil && cfi.IsDir() {
				commons = append(commons, commonDir)
			}
		}
	}
	return commons, hasSteamApps
}

func resolveSteamCommonDirs(steamRoots []string) []string {
	var allLibs []string
	vdfLibs := make(map[string]bool)
	for _, r := range deduplicateExistingDirs(steamRoots) {
		allLibs = append(allLibs, r)
		for _, v := range steamVDFCandidates(r) {
			vdfLibs[dedupDirKey(filepath.Clean(v))] = true
			allLibs = append(allLibs, v)
		}
	}

	var resolved []string
	for _, lib := range deduplicateExistingDirs(allLibs) {
		commons, hasSteamApps := steamCommonDirs(lib)
		if len(commons) > 0 {
			resolved = append(resolved, commons...)
		} else if !hasSteamApps && !vdfLibs[dedupDirKey(filepath.Clean(lib))] {
			resolved = append(resolved, lib)
		}
	}
	return deduplicateExistingDirs(resolved)
}

// ExpandSearchRoots normalizes explicit search roots, expands any Steam
// libraryfolders.vdf references (narrowing VDF-referenced libraries strictly to
// steamapps/common so untrusted VDF entries cannot escape to /), and prunes
// nested child directories already covered by a parent root.
func ExpandSearchRoots(roots []string) []string {
	var candidates []string
	for _, r := range deduplicateExistingDirs(roots) {
		if commons, _ := steamCommonDirs(r); len(commons) > 0 {
			candidates = append(candidates, commons...)
		} else {
			candidates = append(candidates, r)
		}
		for _, lib := range deduplicateExistingDirs(steamVDFCandidates(r)) {
			if commons, _ := steamCommonDirs(lib); len(commons) > 0 {
				candidates = append(candidates, commons...)
			}
		}
	}
	return pruneNestedDirs(deduplicateExistingDirs(candidates))
}

// DefaultSearchRoots returns candidate Steam, GOG, Wine, and local game
// installation roots for the current operating system.
func DefaultSearchRoots(extraHints ...string) []string {
	home, _ := os.UserHomeDir()
	return SearchRootsForOS(runtime.GOOS, home, extraHints...)
}

// SearchRootsForOS builds deduplicated existing search roots for goos and home.
func SearchRootsForOS(goos, home string, extraHints ...string) []string {
	var regFn func(args ...string) []string
	if goos == "windows" {
		regFn = queryWindowsRegPaths
	}
	steamRoots, directRoots := collectPlatformRoots(
		goos,
		home,
		os.Getenv("XDG_DATA_HOME"),
		os.Getenv("ProgramFiles"),
		os.Getenv("ProgramFiles(x86)"),
		regFn,
	)

	var candidates []string
	candidates = append(candidates, ExpandSearchRoots(extraHints)...)
	candidates = append(candidates, resolveSteamCommonDirs(steamRoots)...)
	candidates = append(candidates, directRoots...)
	return pruneNestedDirs(deduplicateExistingDirs(candidates))
}

func dedupDirKey(clean string) string {
	if runtime.GOOS == "windows" || runtime.GOOS == "darwin" {
		return strings.ToLower(clean)
	}
	return clean
}

func isStrictSubdir(child, parent string) bool {
	cClean := filepath.Clean(child)
	pClean := filepath.Clean(parent)
	if dedupDirKey(cClean) == dedupDirKey(pClean) {
		return false
	}
	rel, err := filepath.Rel(pClean, cClean)
	if err == nil && rel != "." && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return true
	}
	relLower, err := filepath.Rel(strings.ToLower(pClean), strings.ToLower(cClean))
	if err != nil || relLower == "." || relLower == ".." ||
		strings.HasPrefix(relLower, ".."+string(filepath.Separator)) {
		return false
	}
	if fiChild, err1 := os.Stat(cClean); err1 == nil {
		if fiParent, err2 := os.Stat(pClean); err2 == nil && os.SameFile(fiChild, fiParent) {
			return false
		}
	}
	return true
}

func pruneNestedDirs(dirs []string) []string {
	if len(dirs) <= 1 {
		return dirs
	}
	out := make([]string, 0, len(dirs))
	for i, cand := range dirs {
		nested := false
		for j, other := range dirs {
			if i != j && isStrictSubdir(cand, other) {
				nested = true
				break
			}
		}
		if !nested {
			out = append(out, cand)
		}
	}
	return out
}

func deduplicateExistingDirs(candidates []string) []string {
	var existing []string
	var existingInfos []os.FileInfo
	seen := make(map[string]bool)
	for _, r := range candidates {
		if strings.TrimSpace(r) == "" {
			continue
		}
		clean := filepath.Clean(r)
		if resolved, err := filepath.EvalSymlinks(clean); err == nil {
			clean = filepath.Clean(resolved)
		}
		key := dedupDirKey(clean)
		if seen[key] {
			continue
		}
		seen[key] = true
		fi, err := os.Stat(clean)
		if err != nil || !fi.IsDir() {
			continue
		}
		same := false
		for _, prev := range existingInfos {
			if os.SameFile(prev, fi) {
				same = true
				break
			}
		}
		if same {
			continue
		}
		existing = append(existing, clean)
		existingInfos = append(existingInfos, fi)
	}
	return existing
}

// DiscoveryResult holds discovered RCT2 and RCT1 base game asset paths.
type DiscoveryResult struct {
	RCT2Path    string
	RCT2Edition string
	RCT1Path    string
}

func findCaseInsensitiveChild(parent, childName string) (string, os.FileInfo, bool) {
	entries, err := os.ReadDir(parent)
	if err != nil {
		return "", nil, false
	}
	for _, e := range entries {
		if strings.EqualFold(e.Name(), childName) {
			full := filepath.Join(parent, e.Name())
			info, statErr := os.Stat(full)
			if statErr == nil {
				return full, info, true
			}
		}
	}
	return "", nil, false
}

func hasCaseInsensitiveFile(root string, segments ...string) bool {
	cur := root
	for i, seg := range segments {
		next, info, ok := findCaseInsensitiveChild(cur, seg)
		if !ok {
			return false
		}
		if i == len(segments)-1 {
			return !info.IsDir() && info.Size() > 0
		}
		if !info.IsDir() {
			return false
		}
		cur = next
	}
	return false
}

func hasCaseInsensitiveDir(root string, segments ...string) bool {
	cur := root
	for _, seg := range segments {
		next, info, ok := findCaseInsensitiveChild(cur, seg)
		if !ok || !info.IsDir() {
			return false
		}
		cur = next
	}
	return true
}

func looksLikeRCTFolder(name string) bool {
	lower := strings.ToLower(name)
	return strings.Contains(lower, "roller") ||
		strings.Contains(lower, "rct") ||
		strings.Contains(lower, "tycoon")
}

// ValidateRCT2Dir checks whether dir is a valid RollerCoaster Tycoon 2 or
// RollerCoaster Tycoon Classic root. It returns (EditionRCT2, true) for
// retail, Steam, or GOG RCT2 installs, (EditionRCTClassic, true) for Classic
// installs, or ("", false) otherwise.
func ValidateRCT2Dir(dir string) (string, bool) {
	if strings.TrimSpace(dir) == "" {
		return "", false
	}
	if hasCaseInsensitiveFile(dir, "Data", "g1.dat") && hasCaseInsensitiveDir(dir, "ObjData") {
		return EditionRCT2, true
	}
	if hasCaseInsensitiveFile(dir, "Assets", "g1.dat") {
		return EditionRCTClassic, true
	}
	return "", false
}

// ValidateRCT1Dir checks whether dir is a valid RollerCoaster Tycoon 1
// installation.
func ValidateRCT1Dir(dir string) bool {
	if strings.TrimSpace(dir) == "" {
		return false
	}
	if !hasCaseInsensitiveFile(dir, "Data", "csg1.dat") {
		return false
	}
	return hasCaseInsensitiveFile(dir, "Data", "csg1i.dat") || hasCaseInsensitiveDir(dir, "Scenarios")
}

var knownSubfolders = []string{
	"Roller Coaster Tycoon 2",
	"RollerCoaster Tycoon 2",
	"RollerCoaster Tycoon 2 Triple Thrill Pack",
	"RollerCoaster Tycoon Classic",
	"RollerCoaster Tycoon Deluxe",
	"Roller Coaster Tycoon Deluxe",
	"RollerCoaster Tycoon",
	"RCT2",
	"RCT1",
	"RCT",
}

// Discover scans candidate roots, Steam/GOG child folders, and nested Wine,
// Lutris, Bottles, CrossOver, and Whisky prefixes (bounded to maxSearchDepth
// with symlink cycle guards) for RCT2 and RCT1. Standard RCT2 takes precedence
// over RollerCoaster Tycoon Classic when both exist.
func Discover(roots []string) DiscoveryResult {
	var res DiscoveryResult
	var classicFallback string
	visited := make(map[string]bool)

	checkDir := func(cand string) bool {
		matched := false
		if res.RCT2Path == "" {
			if edition, ok := ValidateRCT2Dir(cand); ok {
				matched = true
				if edition == EditionRCT2 {
					res.RCT2Path = cand
					res.RCT2Edition = edition
				} else if classicFallback == "" {
					classicFallback = cand
				}
			}
		}
		if res.RCT1Path == "" && ValidateRCT1Dir(cand) {
			matched = true
			res.RCT1Path = cand
		}
		return matched
	}

	var candidates []string
	seen := make(map[string]bool)
	addCandidate := func(dir string) {
		clean := filepath.Clean(dir)
		key := dedupDirKey(clean)
		if seen[key] {
			return
		}
		if fi, err := os.Stat(clean); err == nil && fi.IsDir() {
			seen[key] = true
			candidates = append(candidates, clean)
		}
	}

	addMatchingSubdirs := func(parent string) {
		entries, err := os.ReadDir(parent)
		if err != nil {
			return
		}
		for _, e := range entries {
			if e.IsDir() && looksLikeRCTFolder(e.Name()) {
				addCandidate(filepath.Join(parent, e.Name()))
			}
		}
	}

	// Fast shallow pass over direct roots and known Steam/GOG folder names.
	for _, root := range roots {
		addCandidate(root)
		for _, steamappsName := range []string{"steamapps", "SteamApps"} {
			commonDir := filepath.Join(root, steamappsName, "common")
			for _, sub := range knownSubfolders {
				addCandidate(filepath.Join(commonDir, sub))
			}
			addMatchingSubdirs(commonDir)
		}
		for _, sub := range knownSubfolders {
			addCandidate(filepath.Join(root, sub))
		}
		addMatchingSubdirs(root)
	}
	for _, cand := range candidates {
		checkDir(cand)
		if res.RCT2Path != "" && res.RCT1Path != "" {
			return res
		}
	}

	// Bounded recursive walk for nested Wine, Bottles, Lutris, CrossOver,
	// and Whisky prefixes when either game is still unfound.
	var walk func(dir string, depth int)
	walk = func(dir string, depth int) {
		if depth > maxSearchDepth || (res.RCT2Path != "" && res.RCT1Path != "") {
			return
		}
		realDir := filepath.Clean(dir)
		if resolved, err := filepath.EvalSymlinks(realDir); err == nil {
			realDir = filepath.Clean(resolved)
		}
		key := dedupDirKey(realDir)
		if visited[key] {
			return
		}
		visited[key] = true

		if checkDir(dir) && depth > 0 {
			return
		}

		entries, err := os.ReadDir(dir)
		if err != nil {
			return
		}
		for _, d := range entries {
			if res.RCT2Path != "" && res.RCT1Path != "" {
				return
			}
			name := d.Name()
			if skippedSubdirs[strings.ToLower(name)] {
				continue
			}
			entryPath := filepath.Join(dir, name)
			isDir := d.IsDir()
			if !isDir && d.Type()&os.ModeSymlink != 0 {
				if fi, statErr := os.Stat(entryPath); statErr == nil {
					isDir = fi.IsDir()
				}
			}
			if isDir {
				walk(entryPath, depth+1)
			}
		}
	}

	for _, root := range roots {
		if res.RCT2Path != "" && res.RCT1Path != "" {
			break
		}
		walk(root, 0)
	}

	if res.RCT2Path == "" && classicFallback != "" {
		res.RCT2Path = classicFallback
		res.RCT2Edition = EditionRCTClassic
	}
	return res
}
