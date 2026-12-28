package repolint

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/lock14/openrct2-cli/internal/catalog"
	"github.com/lock14/openrct2-cli/internal/fsutil"
)

const addonsHeading = "## Curated asset packs and plugins"

// ResolveAddonsDocPath returns docs/reference.md when present under rootDir,
// falling back to README.md.
func ResolveAddonsDocPath(rootDir string) string {
	refPath := filepath.Join(rootDir, "docs", "reference.md")
	if _, err := os.Stat(refPath); err == nil {
		return refPath
	}
	return filepath.Join(rootDir, "README.md")
}

// GenerateAddonsSection renders the Markdown section for all curated asset
// packs and plugins.
func GenerateAddonsSection(cat *catalog.Catalog) string {
	var b strings.Builder
	b.WriteString(addonsHeading + "\n\n")
	b.WriteString("`rct setup` installs the three official OpenRCT2 Team asset packs by default after SHA-256\n")
	b.WriteString("verification. Pass `--addons all` to include community plugins during setup, or install\n")
	b.WriteString("individual items with `rct addons install <id>`:\n\n")
	b.WriteString("| Add-on | ID | Type | Category | Author | Version | Description |\n")
	b.WriteString("| :--- | :--- | :--- | :--- | :--- | :--- | :--- |\n")

	if cat != nil {
		for _, ad := range cat.Addons {
			typeLabel := "Plugin"
			if ad.AddonType == catalog.AddonTypeAssetPack {
				typeLabel = "Asset pack"
			}
			title := ad.EffectiveDisplayName()
			if ad.Homepage != "" {
				title = fmt.Sprintf("[%s](%s)", title, ad.Homepage)
			}
			fmt.Fprintf(
				&b,
				"| %s | `%s` | %s | %s | %s | `%s` | %s |\n",
				title,
				ad.ID,
				typeLabel,
				ad.Category,
				ad.Author,
				ad.Version,
				ad.Description,
			)
		}
	}
	return b.String()
}

// SyncReferenceDoc loads the curated catalog and synchronizes the add-ons
// table in docs/reference.md (or README.md) under rootDir.
func SyncReferenceDoc(rootDir string) error {
	cat, err := catalog.LoadCurated()
	if err != nil {
		return err
	}
	return SyncReadme(ResolveAddonsDocPath(rootDir), cat)
}

// SyncReadme replaces the "## Curated asset packs and plugins" section in
// docPath.
func SyncReadme(docPath string, cat *catalog.Catalog) error {
	raw, err := os.ReadFile(docPath)
	if err != nil {
		return err
	}
	text := fsutil.NormalizeLF(string(raw))
	start := strings.Index(text, addonsHeading+"\n")
	if start < 0 {
		return fmt.Errorf("could not find %q heading in %s", addonsHeading, filepath.Base(docPath))
	}

	rest := text[start+len(addonsHeading)+1:]
	nextH2 := strings.Index(rest, "\n## ")
	var updated string
	section := GenerateAddonsSection(cat)
	if nextH2 >= 0 {
		updated = text[:start] + section + "\n" + rest[nextH2+1:]
	} else {
		updated = text[:start] + section
	}

	if _, _, err := fsutil.WriteTextAtomicIfChanged(docPath, updated, 0o644); err != nil {
		return err
	}
	fsutil.RemoveBackups(docPath)
	return nil
}
