package rctcfg

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"

	"github.com/lock14/openrct2-cli/internal/config"
	"github.com/lock14/openrct2-cli/internal/fsutil"
)

func isMachineINIKey(section, key string) bool {
	sec := strings.ToLower(strings.TrimSpace(section))
	k := strings.ToLower(strings.TrimSpace(key))
	switch sec {
	case "general":
		switch k {
		case "fullscreen_width", "fullscreen_height",
			"window_width", "window_height", "window_scale",
			"game_path", "rct1_path",
			"last_game_directory", "last_landscape_directory",
			"last_scenario_directory", "last_track_directory",
			"last_run_version", "last_version_check_time":
			return true
		}
	case "network":
		return k == "player_name"
	case "sound":
		return k == "audio_device"
	}
	return false
}

func resolveOverlayTarget(target string) (doConfig, doShortcuts bool, err error) {
	switch strings.ToLower(strings.TrimSpace(target)) {
	case "", "all":
		return true, true, nil
	case "config", "ini":
		return true, false, nil
	case "shortcuts", "keys":
		return false, true, nil
	default:
		return false, false, fmt.Errorf(
			"unknown overlay target %q (choose config, shortcuts, or all)",
			target,
		)
	}
}

// RenderConfigINIWithOverlay renders the embedded config.ini template and
// applies any portable personal overrides saved in <UserCfgDir>/config.ini
// (skipping machine-specific display, path, and player-name keys).
func RenderConfigINIWithOverlay(paths *config.Paths, opts RenderOptions) (string, error) {
	rendered, err := RenderConfigINI(opts)
	if err != nil {
		return "", err
	}
	if paths == nil || strings.TrimSpace(paths.UserCfgDir) == "" {
		return rendered, nil
	}
	ovPath := filepath.Join(paths.UserCfgDir, "config.ini")
	ovBytes, readErr := os.ReadFile(ovPath)
	if readErr != nil {
		if errors.Is(readErr, fs.ErrNotExist) {
			return rendered, nil
		}
		return "", readErr
	}

	secOrder, secEntries := ParseINISections(string(ovBytes))
	for _, sec := range secOrder {
		updates := make(map[string]string)
		for _, entry := range secEntries[sec] {
			if isMachineINIKey(sec, entry.Key) {
				continue
			}
			updates[entry.Key] = entry.Val
		}
		if len(updates) > 0 {
			rendered = SetINIValues(rendered, sec, updates)
		}
	}
	return rendered, nil
}

// RenderShortcutsJSONWithOverlay returns the embedded shortcuts.json merged
// with any personal keybind overrides stored in <UserCfgDir>/shortcuts.json.
func RenderShortcutsJSONWithOverlay(paths *config.Paths) ([]byte, error) {
	baseRaw, err := RenderShortcutsJSON()
	if err != nil {
		return nil, err
	}
	if paths == nil || strings.TrimSpace(paths.UserCfgDir) == "" {
		return baseRaw, nil
	}
	ovPath := filepath.Join(paths.UserCfgDir, "shortcuts.json")
	var ovMap map[string]any
	ok, readErr := fsutil.ReadJSONFile(ovPath, &ovMap)
	if readErr != nil {
		return nil, readErr
	}
	if !ok || len(ovMap) == 0 {
		return baseRaw, nil
	}

	var baseMap map[string]any
	if err := json.Unmarshal(baseRaw, &baseMap); err != nil {
		return nil, err
	}
	for k, v := range ovMap {
		baseMap[k] = v
	}
	return fsutil.EncodeJSONIndent(baseMap)
}

func extractConfigINIOverlay(baseText, liveText string) (string, int) {
	_, baseSecs := ParseINISections(baseText)
	baseLookup := make(map[string]map[string]string, len(baseSecs))
	for sec, entries := range baseSecs {
		secLow := strings.ToLower(sec)
		m := make(map[string]string, len(entries))
		for _, e := range entries {
			m[strings.ToLower(e.Key)] = e.Val
		}
		baseLookup[secLow] = m
	}

	liveOrder, liveSecs := ParseINISections(liveText)
	var b strings.Builder
	b.WriteString("; Personal OpenRCT2 config.ini overrides (managed by 'rct config save')\n")
	count := 0

	for _, sec := range liveOrder {
		secLow := strings.ToLower(sec)
		baseMap := baseLookup[secLow]
		var diffLines []string
		for _, entry := range liveSecs[sec] {
			if isMachineINIKey(sec, entry.Key) {
				continue
			}
			keyLow := strings.ToLower(entry.Key)
			if baseVal, exists := baseMap[keyLow]; exists && baseVal == entry.Val {
				continue
			}
			diffLines = append(diffLines, fmt.Sprintf("%s = %s", entry.Key, entry.Val))
		}
		if len(diffLines) > 0 {
			slices.Sort(diffLines)
			if count > 0 {
				b.WriteByte('\n')
			}
			fmt.Fprintf(&b, "\n[%s]\n", sec)
			for _, line := range diffLines {
				b.WriteString(line)
				b.WriteByte('\n')
				count++
			}
		}
	}
	if count == 0 {
		return "", 0
	}
	return b.String(), count
}

func extractShortcutsOverlay(baseRaw, liveRaw []byte) (map[string]any, error) {
	var baseMap, liveMap map[string]any
	if err := json.Unmarshal(fsutil.StripUTF8BOM(baseRaw), &baseMap); err != nil {
		return nil, err
	}
	if err := json.Unmarshal(fsutil.StripUTF8BOM(liveRaw), &liveMap); err != nil {
		return nil, err
	}
	diff := make(map[string]any)
	for k, liveVal := range liveMap {
		baseVal, exists := baseMap[k]
		if !exists || !reflect.DeepEqual(baseVal, liveVal) {
			diff[k] = liveVal
		}
	}
	return diff, nil
}

// SaveUserConfigs captures portable personal tweaks from live config.ini and
// shortcuts.json into paths.UserCfgDir, stripping machine-specific display,
// path, player-name, and audio-device keys.
func SaveUserConfigs(paths *config.Paths, target string, out io.Writer) error {
	if paths == nil || strings.TrimSpace(paths.UserCfgDir) == "" {
		return errors.New("user config overlay directory is not configured")
	}
	if out == nil {
		out = io.Discard
	}
	doConfig, doShortcuts, err := resolveOverlayTarget(target)
	if err != nil {
		return err
	}

	processedAny := false
	if doConfig {
		livePath := filepath.Join(paths.OpenRCT2Dir, "config.ini")
		liveBytes, readErr := os.ReadFile(livePath)
		if readErr != nil {
			if !errors.Is(readErr, fs.ErrNotExist) {
				return readErr
			}
			if !doShortcuts {
				return fmt.Errorf("config.ini not found at %s (run 'rct config install' first)", livePath)
			}
		} else {
			processedAny = true
			ovPath := filepath.Join(paths.UserCfgDir, "config.ini")
			baseText, rErr := RenderConfigINI(RenderOptions{})
			if rErr != nil {
				return rErr
			}
			payload, count := extractConfigINIOverlay(baseText, string(liveBytes))
			if count > 0 {
				if _, _, wErr := fsutil.WriteTextAtomicIfChanged(ovPath, payload, 0o644); wErr != nil {
					return wErr
				}
				fmt.Fprintf(out, "✓ Saved %d config.ini override %s to %s\n",
					count, pluralWord(count, "key", "keys"), ovPath)
			} else if rmErr := os.Remove(ovPath); rmErr == nil {
				fsutil.RemoveBackups(ovPath)
				fmt.Fprintf(out, "✓ Cleared %s (live config.ini matches curated defaults)\n", ovPath)
			} else if !errors.Is(rmErr, fs.ErrNotExist) {
				return rmErr
			} else {
				fmt.Fprintln(out, "config.ini matches curated defaults (0 overrides to save)")
			}
		}
	}

	if doShortcuts {
		livePath := filepath.Join(paths.OpenRCT2Dir, "shortcuts.json")
		liveBytes, readErr := os.ReadFile(livePath)
		if readErr != nil {
			if !errors.Is(readErr, fs.ErrNotExist) {
				return readErr
			}
			if !doConfig {
				return fmt.Errorf("shortcuts.json not found at %s (run 'rct config install' first)", livePath)
			}
		} else {
			processedAny = true
			ovPath := filepath.Join(paths.UserCfgDir, "shortcuts.json")
			baseRaw, rErr := RenderShortcutsJSON()
			if rErr != nil {
				return rErr
			}
			diff, dErr := extractShortcutsOverlay(baseRaw, liveBytes)
			if dErr != nil {
				return fmt.Errorf("comparing shortcuts.json: %w", dErr)
			}
			if len(diff) > 0 {
				if _, _, wErr := fsutil.WriteJSONAtomicIfChanged(ovPath, diff, 0o644); wErr != nil {
					return wErr
				}
				fmt.Fprintf(out, "✓ Saved %d shortcuts.json override %s to %s\n",
					len(diff), pluralWord(len(diff), "binding", "bindings"), ovPath)
			} else if rmErr := os.Remove(ovPath); rmErr == nil {
				fsutil.RemoveBackups(ovPath)
				fmt.Fprintf(out, "✓ Cleared %s (live shortcuts.json matches curated defaults)\n", ovPath)
			} else if !errors.Is(rmErr, fs.ErrNotExist) {
				return rmErr
			} else {
				fmt.Fprintln(out, "shortcuts.json matches curated defaults (0 overrides to save)")
			}
		}
	}

	if !processedAny {
		return errors.New("no installed OpenRCT2 configuration files found (run 'rct config install' first)")
	}
	return nil
}

// ResetUserConfigs deletes saved personal overlays in paths.UserCfgDir along
// with any timestamped backup siblings.
func ResetUserConfigs(paths *config.Paths, target string, out io.Writer) (bool, error) {
	if paths == nil || strings.TrimSpace(paths.UserCfgDir) == "" {
		return false, errors.New("user config overlay directory is not configured")
	}
	if out == nil {
		out = io.Discard
	}
	doConfig, doShortcuts, err := resolveOverlayTarget(target)
	if err != nil {
		return false, err
	}

	removedAny := false
	removeTarget := func(filename, label string) error {
		ovPath := filepath.Join(paths.UserCfgDir, filename)
		if rmErr := os.Remove(ovPath); rmErr != nil {
			if errors.Is(rmErr, fs.ErrNotExist) {
				return nil
			}
			return rmErr
		}
		fsutil.RemoveBackups(ovPath)
		fmt.Fprintf(out, "✓ Removed personal %s overrides (%s)\n", label, ovPath)
		removedAny = true
		return nil
	}

	if doConfig {
		if err := removeTarget("config.ini", "config.ini"); err != nil {
			return removedAny, err
		}
	}
	if doShortcuts {
		if err := removeTarget("shortcuts.json", "shortcuts.json"); err != nil {
			return removedAny, err
		}
	}
	if !removedAny {
		fmt.Fprintf(out, "No personal configuration overrides found in %s\n", paths.UserCfgDir)
	}
	return removedAny, nil
}

func pluralWord(count int, singular, plural string) string {
	if count == 1 {
		return singular
	}
	return plural
}
