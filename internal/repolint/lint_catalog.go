// Package repolint validates curated catalog entities, configuration templates,
// documentation typography and link hygiene, import boundaries, and curated
// catalog table parity.
package repolint

import (
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/lock14/openrct2-cli/internal/catalog"
	"github.com/lock14/openrct2-cli/internal/fsutil"
)

type issueReporter func(where, format string, a ...any)

// Issue represents a repository lint violation.
type Issue struct {
	Location string
	Message  string
}

// String formats Issue as "<location>: <message>".
func (i Issue) String() string {
	return fmt.Sprintf("%s: %s", i.Location, i.Message)
}

// LintRepo runs catalog, template, documentation, import-boundary, and curated
// catalog table parity checks on rootDir.
func LintRepo(rootDir string) []Issue {
	var issues []Issue
	addErr := func(where, format string, a ...any) {
		issues = append(issues, Issue{
			Location: where,
			Message:  fmt.Sprintf(format, a...),
		})
	}

	catDir := filepath.Join(rootDir, "catalog")
	cat, err := catalog.LoadFromFS(os.DirFS(rootDir), "catalog", catalog.LayerCurated)
	if err != nil {
		addErr(filepath.ToSlash(catDir), "%v", err)
	} else {
		lintCatalogEntities(cat, addErr)
	}

	lintTemplates(rootDir, addErr)
	lintDocumentation(rootDir, addErr)
	lintTestHygiene(rootDir, addErr)

	if cat != nil {
		addonsDocPath := ResolveAddonsDocPath(rootDir)
		if raw, readErr := os.ReadFile(addonsDocPath); readErr == nil {
			expectedBlock := GenerateAddonsSection(cat)
			if !strings.Contains(fsutil.NormalizeLF(string(raw)), strings.TrimSpace(expectedBlock)) {
				addErr(
					filepath.ToSlash(addonsDocPath),
					"Curated add-ons table is out of sync with catalog/*.json (run 'go run ./cmd/rct-dev build .')",
				)
			}
		}
	}

	return issues
}

func lintCatalogEntities(cat *catalog.Catalog, addErr issueReporter) {
	for _, chID := range slices.Sorted(maps.Keys(cat.Channels)) {
		ch := cat.Channels[chID]
		where := ch.SourcePath
		if strings.TrimSpace(ch.Repo) == "" {
			addErr(where, "channel %s missing repo", ch.ID)
		}
		if len(ch.Platforms) == 0 {
			addErr(where, "channel %s defines no platforms", ch.ID)
		}
		for _, plat := range slices.Sorted(maps.Keys(ch.Platforms)) {
			recipe := ch.Platforms[plat]
			if recipe.Unsupported {
				continue
			}
			for _, pat := range recipe.Assets {
				if _, err := regexp.Compile(pat); err != nil {
					addErr(where, "platform %s invalid regex %q: %v", plat, pat, err)
				}
			}
			if recipe.Pinned == nil {
				addErr(where, "platform %s missing pinned fallback", plat)
				continue
			}
			if !strings.HasPrefix(recipe.Pinned.URL, "https://") {
				addErr(where, "platform %s pinned URL must use https://", plat)
			}
			if !fsutil.IsValidSHA256(recipe.Pinned.SHA256) {
				addErr(where, "platform %s invalid 64-char sha256 %q", plat, recipe.Pinned.SHA256)
			}
		}
	}

	for _, ad := range cat.Addons {
		lintAddonEntity(ad, addErr)
	}
}

func lintAddonEntity(ad catalog.Addon, addErr issueReporter) {
	where := ad.SourcePath
	if strings.TrimSpace(ad.DisplayName) == "" {
		addErr(where, "addon %s missing display-name", ad.ID)
	}
	if strings.TrimSpace(ad.Category) == "" {
		addErr(where, "addon %s missing category", ad.ID)
	}
	if strings.TrimSpace(ad.Author) == "" {
		addErr(where, "addon %s missing author", ad.ID)
	}
	if strings.TrimSpace(ad.Version) == "" {
		addErr(where, "addon %s missing version", ad.ID)
	}
	if strings.TrimSpace(ad.Description) == "" {
		addErr(where, "addon %s missing description", ad.ID)
	}
	if !strings.HasPrefix(ad.Homepage, "https://") {
		addErr(where, "addon %s homepage must use https://", ad.ID)
	}
	if !strings.HasPrefix(ad.Source.URL, "https://") {
		addErr(where, "addon %s source.url must use https://", ad.ID)
	}
	if !fsutil.IsValidSHA256(ad.Source.SHA256) {
		addErr(where, "addon %s invalid 64-char sha256 %q", ad.ID, ad.Source.SHA256)
	}
	if ad.Source.Mode == catalog.InstallModeFile {
		if _, err := fsutil.CleanRel(ad.Source.TargetPath); err != nil {
			addErr(where, "addon %s invalid source.target-path: %v", ad.ID, err)
		}
	} else if trimmedDir := strings.TrimSpace(ad.Source.TargetDir); trimmedDir != "" && trimmedDir != "." {
		if _, err := fsutil.CleanRel(trimmedDir); err != nil {
			addErr(where, "addon %s invalid source.target-dir: %v", ad.ID, err)
		}
	}
	for _, t := range ad.Targets {
		if _, err := fsutil.CleanRel(t); err != nil {
			addErr(where, "addon %s invalid target %q: %v", ad.ID, t, err)
		}
		if ad.AddonType == catalog.AddonTypePlugin && !strings.HasSuffix(strings.ToLower(t), ".js") {
			addErr(where, "plugin addon %s target %q must end with .js", ad.ID, t)
		}
	}
}

var requiredConfigINITokens = []string{
	"__FULLSCREEN_WIDTH__",
	"__FULLSCREEN_HEIGHT__",
	"__WINDOW_WIDTH__",
	"__WINDOW_HEIGHT__",
	"__WINDOW_SCALE__",
	`"__GAME_PATH__"`,
	`"__RCT1_PATH__"`,
	`"__SAVE_DIR__"`,
	`"__USER__"`,
}

func lintTemplates(rootDir string, addErr issueReporter) {
	iniPath := filepath.Join(rootDir, "configs", "openrct2", "config.ini")
	if raw, err := os.ReadFile(iniPath); err != nil {
		addErr(filepath.ToSlash(iniPath), "missing config.ini template: %v", err)
	} else {
		text := string(raw)
		where := filepath.ToSlash(iniPath)
		if m := catalog.ScanPersonalPath(text); m != "" {
			addErr(where, "contains personal path %q", m)
		}
		for _, tok := range requiredConfigINITokens {
			if !strings.Contains(text, tok) {
				addErr(where, "missing required placeholder token %s", tok)
			}
		}
	}

	shortcutsPath := filepath.Join(rootDir, "configs", "openrct2", "shortcuts.json")
	if raw, err := os.ReadFile(shortcutsPath); err != nil {
		addErr(filepath.ToSlash(shortcutsPath), "missing shortcuts.json template: %v", err)
	} else if !json.Valid(raw) {
		addErr(filepath.ToSlash(shortcutsPath), "invalid JSON syntax")
	}

	desktopPath := filepath.Join(rootDir, "configs", "desktop", "OpenRCT2.desktop")
	if raw, err := os.ReadFile(desktopPath); err != nil {
		addErr(filepath.ToSlash(desktopPath), "missing OpenRCT2.desktop template: %v", err)
	} else {
		text := string(raw)
		where := filepath.ToSlash(desktopPath)
		if m := catalog.ScanPersonalPath(text); m != "" {
			addErr(where, "contains personal path %q", m)
		}
		if !strings.Contains(text, "Exec=__OPENRCT2_EXEC__ %u") {
			addErr(where, "missing required placeholder 'Exec=__OPENRCT2_EXEC__ %%u'")
		}
	}
}
