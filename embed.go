// Package openrct2cli provides the root embedded filesystem for curated
// catalog entities, OpenRCT2 configuration templates, FreeDesktop assets, and
// the portable player CLI agent skill.
package openrct2cli

import "embed"

// FS holds embedded catalog JSON entities, OpenRCT2 configuration templates,
// FreeDesktop integration assets, and the embedded player agent skill.
//
//go:embed catalog/*.json
//go:embed configs/openrct2/config.ini configs/openrct2/shortcuts.json
//go:embed configs/desktop/OpenRCT2.desktop configs/desktop/openrct2.png
//go:embed skills/openrct2-cli/SKILL.md
var FS embed.FS
