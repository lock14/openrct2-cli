package catalog

import (
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path"
	"slices"
	"strings"
	"unicode"

	"github.com/lock14/openrct2-cli/internal/fsutil"
)

// NormalizeQuery strips punctuation and whitespace and lowercases s for
// tolerant lookup.
func NormalizeQuery(s string) string {
	if s == "" {
		return ""
	}
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		if unicode.IsLetter(r) || unicode.IsNumber(r) {
			b.WriteRune(unicode.ToLower(r))
		}
	}
	return b.String()
}

func acronymOf(displayName string) string {
	if displayName == "" {
		return ""
	}
	var b strings.Builder
	b.Grow(8)
	inWord := false
	for _, r := range displayName {
		if unicode.IsLetter(r) || unicode.IsNumber(r) {
			if !inWord {
				b.WriteRune(unicode.ToLower(r))
				inWord = true
			}
		} else {
			inWord = false
		}
	}
	return b.String()
}

func cloneChannel(ch ChannelConfig) *ChannelConfig {
	out := ch
	out.Aliases = slices.Clone(ch.Aliases)
	if ch.Platforms != nil {
		out.Platforms = make(map[string]PlatformRecipe, len(ch.Platforms))
		for k, recipe := range ch.Platforms {
			copied := PlatformRecipe{
				Assets:      slices.Clone(recipe.Assets),
				Unsupported: recipe.Unsupported,
			}
			if recipe.Pinned != nil {
				p := *recipe.Pinned
				copied.Pinned = &p
			}
			out.Platforms[k] = copied
		}
	}
	return &out
}

func cloneAddon(ad Addon) *Addon {
	out := ad
	out.Aliases = slices.Clone(ad.Aliases)
	out.Targets = slices.Clone(ad.Targets)
	return &out
}

// FindChannel resolves a channel by ID or alias, such as "release", "stable",
// "develop", or "dev", returning a defensive copy or nil when unmatched.
func (c *Catalog) FindChannel(query string) *ChannelConfig {
	if c == nil {
		return nil
	}
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		q = "release"
	}
	if ch, ok := c.Channels[q]; ok {
		return cloneChannel(ch)
	}
	for _, id := range slices.Sorted(maps.Keys(c.Channels)) {
		ch := c.Channels[id]
		for _, alias := range ch.Aliases {
			if strings.EqualFold(alias, q) {
				return cloneChannel(ch)
			}
		}
	}
	return nil
}

// FindAddon resolves an Addon using five-tier matching: exact ID, alias,
// normalized display name, target filename stem, and multi-word acronym.
func (c *Catalog) FindAddon(query string) *Addon {
	if c == nil {
		return nil
	}
	trimmed := strings.TrimSpace(query)
	if trimmed == "" {
		return nil
	}
	norm := NormalizeQuery(trimmed)

	// Tier 1: Exact ID.
	for i := range c.Addons {
		if strings.EqualFold(c.Addons[i].ID, trimmed) {
			return cloneAddon(c.Addons[i])
		}
	}

	// Tier 2: Declared aliases.
	for i := range c.Addons {
		for _, alias := range c.Addons[i].Aliases {
			if strings.EqualFold(alias, trimmed) || (norm != "" && NormalizeQuery(alias) == norm) {
				return cloneAddon(c.Addons[i])
			}
		}
	}

	// Tier 3: Normalized ID or DisplayName.
	for i := range c.Addons {
		if norm != "" && (NormalizeQuery(c.Addons[i].ID) == norm || NormalizeQuery(c.Addons[i].DisplayName) == norm) {
			return cloneAddon(c.Addons[i])
		}
	}

	// Tier 4: Target filename or stem.
	stemLower, _ := strings.CutSuffix(strings.ToLower(trimmed), ".js")
	stemQuery := NormalizeQuery(stemLower)
	for i := range c.Addons {
		for _, target := range c.Addons[i].Targets {
			base := path.Base(target)
			stem := strings.TrimSuffix(base, path.Ext(base))
			if strings.EqualFold(base, trimmed) || (stemQuery != "" && NormalizeQuery(stem) == stemQuery) {
				return cloneAddon(c.Addons[i])
			}
		}
	}

	// Tier 5: Acronym shorthand, such as "rve" for "Ride Vehicle Editor".
	if len(norm) >= 2 {
		for i := range c.Addons {
			if acronymOf(c.Addons[i].DisplayName) == norm {
				return cloneAddon(c.Addons[i])
			}
		}
	}

	return nil
}

// FindAddonExact resolves an Addon strictly by exact case-insensitive ID,
// DisplayName, or target filename/stem without alias, punctuation-stripped, or
// acronym matching. Use this for mutating and destructive commands.
func (c *Catalog) FindAddonExact(query string) *Addon {
	if c == nil {
		return nil
	}
	trimmed := strings.TrimSpace(query)
	if trimmed == "" {
		return nil
	}

	for i := range c.Addons {
		if strings.EqualFold(c.Addons[i].ID, trimmed) {
			return cloneAddon(c.Addons[i])
		}
	}
	for i := range c.Addons {
		if strings.EqualFold(c.Addons[i].DisplayName, trimmed) {
			return cloneAddon(c.Addons[i])
		}
	}
	for i := range c.Addons {
		for _, target := range c.Addons[i].Targets {
			base := path.Base(target)
			stem := strings.TrimSuffix(base, path.Ext(base))
			if strings.EqualFold(base, trimmed) || strings.EqualFold(stem, trimmed) {
				return cloneAddon(c.Addons[i])
			}
		}
	}
	return nil
}

// SaveUserAddon validates and persists a custom user Addon to
// <catalogDir>/addon.<id>.json, refusing to shadow any curated addon ID or
// alias.
func SaveUserAddon(catalogDir string, addon Addon) (string, error) {
	if strings.TrimSpace(catalogDir) == "" {
		return "", errors.New("empty user catalog directory")
	}
	addon.SchemaVersion = SchemaVersion
	addon.Kind = KindAddon
	addon.ID = strings.ToLower(strings.TrimSpace(addon.ID))
	if err := ValidateAddon(&addon); err != nil {
		return "", err
	}

	curated, err := LoadCurated()
	if err != nil {
		return "", err
	}
	curatedKeys := make(map[string]string, len(curated.Addons))
	for _, ad := range curated.Addons {
		curatedKeys[strings.ToLower(ad.ID)] = ad.ID
		for _, alias := range ad.Aliases {
			curatedKeys[strings.ToLower(strings.TrimSpace(alias))] = ad.ID
		}
	}
	if owner, collides := curatedKeys[addon.ID]; collides {
		return "", fmt.Errorf("custom addon %q cannot shadow curated addon %q", addon.ID, owner)
	}
	if owner, aliasCollides := findAliasCollision(addon.Aliases, curatedKeys); aliasCollides != "" {
		return "", fmt.Errorf(
			"custom addon %q alias %q cannot shadow curated addon %q",
			addon.ID, aliasCollides, owner,
		)
	}

	destPath, err := fsutil.SafeJoin(catalogDir, fmt.Sprintf("addon.%s.json", addon.ID))
	if err != nil {
		return "", err
	}
	if _, _, err := fsutil.WriteJSONAtomicIfChanged(destPath, addon, 0o644); err != nil {
		return "", err
	}
	return destPath, nil
}

// RemoveUserAddon deletes <catalogDir>/addon.<id>.json and any associated
// timestamped backups.
func RemoveUserAddon(catalogDir, id string) (bool, error) {
	cleanID := strings.ToLower(strings.TrimSpace(id))
	if !IsValidID(cleanID) {
		return false, fmt.Errorf("invalid addon id %q", id)
	}
	target, err := fsutil.SafeJoin(catalogDir, fmt.Sprintf("addon.%s.json", cleanID))
	if err != nil {
		return false, err
	}
	if err := os.Remove(target); err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return false, nil
		}
		return false, err
	}
	fsutil.RemoveBackups(target)
	return true, nil
}
