package main

import (
	"errors"
	"fmt"
	"path"
	"strings"

	"github.com/spf13/cobra"

	"github.com/lock14/openrct2-cli/internal/catalog"
	"github.com/lock14/openrct2-cli/internal/content"
)

func newAddonsCmd() *cobra.Command {
	addonsCmd := &cobra.Command{
		Use:     "addons",
		Aliases: []string{"addon", "plugins", "plugin"},
		Short:   "Manage OpenRCT2 asset packs and JavaScript plugins",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return runAddonsList(cmd, "", false)
		},
	}

	addonsCmd.AddCommand(
		newAddonsListCmd(),
		newAddonsShowCmd(),
		newAddonsInstallCmd(),
		newAddonsRemoveCmd(),
		newAddonsAddCmd(),
		newAddonsLintCmd(),
	)
	return addonsCmd
}

func normalizeAddonTypeFilter(raw string) (string, error) {
	ft := strings.ToLower(strings.TrimSpace(raw))
	if ft != "" && ft != catalog.AddonTypePlugin && ft != catalog.AddonTypeAssetPack {
		return "", fmt.Errorf(
			"invalid --type %q (expected %q or %q)",
			raw, catalog.AddonTypePlugin, catalog.AddonTypeAssetPack,
		)
	}
	return ft, nil
}

func filterCatalogAddons(addons []catalog.Addon, filterType string) []catalog.Addon {
	if filterType == "" {
		return addons
	}
	filtered := make([]catalog.Addon, 0, len(addons))
	for _, ad := range addons {
		if ad.AddonType == filterType {
			filtered = append(filtered, ad)
		}
	}
	return filtered
}

type addonListItemJSON struct {
	ID          string   `json:"id"`
	DisplayName string   `json:"display-name"`
	AddonType   string   `json:"addon-type"`
	Category    string   `json:"category,omitempty"`
	Author      string   `json:"author,omitempty"`
	Version     string   `json:"version,omitempty"`
	Layer       string   `json:"layer"`
	Installed   bool     `json:"installed"`
	Targets     []string `json:"targets"`
}

func newAddonsListCmd() *cobra.Command {
	var (
		filterType string
		asJSON     bool
	)
	listCmd := &cobra.Command{
		Use:   "list",
		Short: "List curated and custom OpenRCT2 asset packs and JavaScript plugins with readiness status",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return runAddonsList(cmd, filterType, asJSON)
		},
	}
	listCmd.Flags().StringVar(&filterType, "type", "", "Filter by type (plugin or assetpack)")
	listCmd.Flags().BoolVar(&asJSON, "json", false, "Output add-on list as JSON")
	registerAddonTypeFlagCompletion(listCmd, "type")
	return listCmd
}

func runAddonsList(cmd *cobra.Command, filterType string, asJSON bool) error {
	ft, err := normalizeAddonTypeFilter(filterType)
	if err != nil {
		return err
	}
	out := cmdOut(cmd)
	errOut := cmdErr(cmd)
	paths, _, cat, err := loadAppState(errOut)
	if err != nil {
		return err
	}

	filtered := filterCatalogAddons(cat.Addons, ft)
	if asJSON {
		items := make([]addonListItemJSON, 0, len(filtered))
		for _, ad := range filtered {
			items = append(items, addonListItemJSON{
				ID:          ad.ID,
				DisplayName: ad.EffectiveDisplayName(),
				AddonType:   ad.AddonType,
				Category:    ad.Category,
				Author:      ad.Author,
				Version:     ad.Version,
				Layer:       string(ad.Layer),
				Installed:   content.IsInstalled(paths.OpenRCT2Dir, ad),
				Targets:     ad.Targets,
			})
		}
		return writeJSON(out, items)
	}

	for _, ad := range filtered {
		badge := "[✗ Missing]  "
		if content.IsInstalled(paths.OpenRCT2Dir, ad) {
			badge = "[✓ Installed]"
		}
		fmt.Fprintf(
			out,
			"%s  %-26s  %-10s  %-8s  %s\n",
			badge,
			ad.ID,
			ad.AddonType,
			ad.Version,
			ad.EffectiveDisplayName(),
		)
	}
	return nil
}

type addonShowJSON struct {
	ID          string   `json:"id"`
	DisplayName string   `json:"display-name"`
	AddonType   string   `json:"addon-type"`
	Category    string   `json:"category,omitempty"`
	Author      string   `json:"author,omitempty"`
	Version     string   `json:"version,omitempty"`
	Layer       string   `json:"layer"`
	Installed   bool     `json:"installed"`
	Description string   `json:"description,omitempty"`
	Homepage    string   `json:"homepage,omitempty"`
	SourceURL   string   `json:"source-url"`
	SHA256      string   `json:"sha256,omitempty"`
	InstallMode string   `json:"install-mode"`
	Targets     []string `json:"targets"`
}

func newAddonsShowCmd() *cobra.Command {
	var asJSON bool
	showCmd := &cobra.Command{
		Use:   "show <id>",
		Short: "Display metadata, source URL, SHA-256 checksum, and target files for an add-on",
		Args: exactArgsWithHint(
			1,
			"specify an add-on ID or alias (such as 'rct addons show rve'); run 'rct addons list' to browse",
		),
		ValidArgsFunction: completeAddonIDs(false),
		RunE: func(cmd *cobra.Command, args []string) error {
			out := cmdOut(cmd)
			errOut := cmdErr(cmd)
			paths, _, cat, err := loadAppState(errOut)
			if err != nil {
				return err
			}
			ad := cat.FindAddon(args[0])
			if ad == nil {
				return fmt.Errorf("add-on %q not found (run 'rct addons list' to view available add-ons)", args[0])
			}

			installed := content.IsInstalled(paths.OpenRCT2Dir, *ad)
			if asJSON {
				return writeJSON(out, addonShowJSON{
					ID:          ad.ID,
					DisplayName: ad.EffectiveDisplayName(),
					AddonType:   ad.AddonType,
					Category:    ad.Category,
					Author:      ad.Author,
					Version:     ad.Version,
					Layer:       string(ad.Layer),
					Installed:   installed,
					Description: ad.Description,
					Homepage:    ad.Homepage,
					SourceURL:   ad.Source.URL,
					SHA256:      ad.Source.SHA256,
					InstallMode: ad.Source.Mode,
					Targets:     ad.Targets,
				})
			}

			status := "Missing"
			if installed {
				status = "Installed"
			}
			fmt.Fprintf(out, "ID:           %s\n", ad.ID)
			fmt.Fprintf(out, "Name:         %s\n", ad.EffectiveDisplayName())
			fmt.Fprintf(out, "Type:         %s\n", ad.AddonType)
			if ad.Category != "" {
				fmt.Fprintf(out, "Category:     %s\n", ad.Category)
			}
			if ad.Author != "" {
				fmt.Fprintf(out, "Author:       %s\n", ad.Author)
			}
			if ad.Version != "" {
				fmt.Fprintf(out, "Version:      %s\n", ad.Version)
			}
			fmt.Fprintf(out, "Layer:        %s\n", ad.Layer)
			fmt.Fprintf(out, "Status:       %s\n", status)
			if ad.Description != "" {
				fmt.Fprintf(out, "Description:  %s\n", ad.Description)
			}
			if ad.Homepage != "" {
				fmt.Fprintf(out, "Homepage:     %s\n", ad.Homepage)
			}
			fmt.Fprintf(out, "Source URL:   %s\n", ad.Source.URL)
			if ad.Source.SHA256 != "" {
				fmt.Fprintf(out, "SHA-256:      %s\n", ad.Source.SHA256)
			}
			fmt.Fprintf(out, "Install Mode: %s\n", ad.Source.Mode)
			fmt.Fprintf(out, "Targets:      %s\n", strings.Join(ad.Targets, ", "))
			return nil
		},
	}
	showCmd.Flags().BoolVar(&asJSON, "json", false, "Output add-on metadata as JSON")
	return showCmd
}

func newAddonsInstallCmd() *cobra.Command {
	var (
		force      bool
		filterType string
	)
	installCmd := &cobra.Command{
		Use:     "install <id[,id...]|all>",
		Aliases: []string{"fetch"},
		Short:   "Download, verify, and install one, several comma-separated, or all add-ons",
		Args: exactArgsWithHint(
			1,
			"specify an add-on ID, comma-separated IDs, or 'all' "+
				"(such as 'rct addons install benchwarmer' or 'rct addons install all')",
		),
		ValidArgsFunction: completeAddonIDs(true),
		RunE: func(cmd *cobra.Command, args []string) error {
			ft, err := normalizeAddonTypeFilter(filterType)
			if err != nil {
				return err
			}
			out := cmdOut(cmd)
			errOut := cmdErr(cmd)
			paths, _, cat, err := loadAppState(errOut)
			if err != nil {
				return err
			}

			ins := content.NewInstaller(paths, force, out)
			if strings.EqualFold(strings.TrimSpace(args[0]), "all") {
				return ins.InstallAll(cmd.Context(), filterCatalogAddons(cat.Addons, ft))
			}

			var targets []catalog.Addon
			seen := make(map[string]bool)
			for rawTok := range strings.SplitSeq(args[0], ",") {
				tok := strings.TrimSpace(rawTok)
				if tok == "" {
					continue
				}
				ad := cat.FindAddon(tok)
				if ad == nil {
					return fmt.Errorf("add-on %q not found (run 'rct addons list' to view available add-ons)", tok)
				}
				if ft != "" && ad.AddonType != ft {
					continue
				}
				if !seen[ad.ID] {
					seen[ad.ID] = true
					targets = append(targets, *ad)
				}
			}
			return ins.InstallAll(cmd.Context(), targets)
		},
	}
	installCmd.Flags().BoolVar(&force, "force", false, "Re-download and overwrite existing add-on files")
	installCmd.Flags().StringVar(&filterType, "type", "", "Filter when installing all (plugin or assetpack)")
	registerAddonTypeFlagCompletion(installCmd, "type")
	return installCmd
}

func newAddonsRemoveCmd() *cobra.Command {
	var purgeCatalog bool
	rmCmd := &cobra.Command{
		Use:     "remove <id>",
		Aliases: []string{"uninstall", "rm"},
		Short:   "Remove an installed add-on from OpenRCT2 (exact ID, name, or filename stem)",
		Args: exactArgsWithHint(
			1,
			"specify an exact add-on ID, display name, or filename stem "+
				"(run 'rct addons list' to view IDs)",
		),
		ValidArgsFunction: completeAddonIDs(false),
		RunE: func(cmd *cobra.Command, args []string) error {
			out := cmdOut(cmd)
			errOut := cmdErr(cmd)
			paths, _, cat, err := loadAppState(errOut)
			if err != nil {
				return err
			}
			ad := cat.FindAddonExact(args[0])
			if ad == nil {
				return fmt.Errorf(
					"add-on %q not found (remove requires an exact ID, name, or filename stem; run 'rct addons list')",
					args[0],
				)
			}

			removedFiles, err := content.UninstallAddon(paths, *ad, out)
			if err != nil {
				return err
			}

			removedCatalog := false
			if ad.Layer == catalog.LayerUser || purgeCatalog {
				if ad.Layer == catalog.LayerCurated {
					fmt.Fprintf(out, "Curated catalog entry for %s is protected and was not deleted\n", ad.ID)
				} else {
					removedCatalog, err = catalog.RemoveUserAddon(paths.CatalogDir, ad.ID)
					if err != nil {
						return err
					}
					if removedCatalog {
						fmt.Fprintf(out, "✓ Removed custom catalog entry for %s\n", ad.ID)
					}
				}
			}

			if removedFiles == 0 && !removedCatalog {
				fmt.Fprintf(out, "%s is not currently installed\n", ad.EffectiveDisplayName())
			}
			return nil
		},
	}
	rmCmd.Flags().BoolVar(&purgeCatalog, "purge-catalog", false, "Also delete user catalog.d JSON entry if present")
	return rmCmd
}

func newAddonsAddCmd() *cobra.Command {
	var (
		displayName string
		addonType   string
		url         string
		sha256Hex   string
		mode        string
		targetPath  string
		targetDir   string
		targets     []string
		versionStr  string
		description string
	)
	addCmd := &cobra.Command{
		Use:   "add <id> [flags]",
		Short: "Register a custom plugin or asset pack in <ConfigDir>/catalog.d/addon.<id>.json",
		Args: exactArgsWithHint(
			1,
			"specify a kebab-case ID for the custom add-on (such as 'rct addons add my-mod --url <url>')",
		),
		RunE: func(cmd *cobra.Command, args []string) error {
			out := cmdOut(cmd)
			errOut := cmdErr(cmd)
			paths, _ := loadPathsAndConfig(errOut)

			id := strings.ToLower(strings.TrimSpace(args[0]))
			if strings.TrimSpace(url) == "" {
				return errors.New("--url is required")
			}
			effType := strings.ToLower(strings.TrimSpace(addonType))
			if effType == "" {
				effType = catalog.AddonTypePlugin
			}
			effMode := strings.ToLower(strings.TrimSpace(mode))
			if effMode == "" {
				cleanURL := strings.ToLower(url)
				if qIdx := strings.IndexAny(cleanURL, "?#"); qIdx >= 0 {
					cleanURL = cleanURL[:qIdx]
				}
				if strings.HasSuffix(cleanURL, ".zip") {
					effMode = catalog.InstallModeZip
				} else {
					effMode = catalog.InstallModeFile
				}
			}
			if effMode == catalog.InstallModeFile && strings.TrimSpace(targetPath) == "" {
				cleanURL := url
				if qIdx := strings.IndexAny(cleanURL, "?#"); qIdx >= 0 {
					cleanURL = cleanURL[:qIdx]
				}
				base := path.Base(cleanURL)
				if base == "" || base == "." || base == "/" {
					base = id + ".js"
				}
				if effType == catalog.AddonTypePlugin {
					targetPath = "plugin/" + base
				} else {
					targetPath = "assetpack/" + base
				}
			}
			if effMode == catalog.InstallModeZip &&
				strings.TrimSpace(targetDir) == "" &&
				effType == catalog.AddonTypePlugin {
				targetDir = "plugin"
			}
			if strings.TrimSpace(displayName) == "" {
				displayName = id
			}

			ad := catalog.Addon{
				ID:          id,
				DisplayName: displayName,
				AddonType:   effType,
				Version:     versionStr,
				Description: description,
				Source: catalog.AddonSource{
					URL:        url,
					SHA256:     sha256Hex,
					Mode:       effMode,
					TargetPath: targetPath,
					TargetDir:  targetDir,
				},
				Targets: targets,
			}

			savedPath, err := catalog.SaveUserAddon(paths.CatalogDir, ad)
			if err != nil {
				return err
			}
			fmt.Fprintf(out, "✓ Saved custom add-on %q to %s\n", id, savedPath)
			return nil
		},
	}

	addCmd.Flags().StringVar(&url, "url", "", "Download URL for the plugin (.js) or archive (.zip)")
	addCmd.Flags().StringVar(&displayName, "name", "", "Human-readable display name")
	addCmd.Flags().StringVar(&addonType, "type", "plugin", "Add-on type (plugin or assetpack)")
	addCmd.Flags().StringVar(&mode, "mode", "", "Install mode (file or zip; inferred from URL if omitted)")
	addCmd.Flags().StringVar(&targetPath, "target-path", "", "Relative destination file path for file mode")
	addCmd.Flags().StringVar(&targetDir, "target-dir", "", "Relative destination directory for zip mode")
	addCmd.Flags().StringSliceVar(&targets, "target", nil, "Expected relative file paths for readiness checks")
	addCmd.Flags().StringVar(&sha256Hex, "sha256", "", "Optional 64-character SHA-256 hex digest")
	addCmd.Flags().StringVar(&versionStr, "version-tag", "", "Version label (for example, v1.0.0)")
	addCmd.Flags().StringVar(&description, "description", "", "Short description of the add-on")
	registerAddonTypeFlagCompletion(addCmd, "type")

	return addCmd
}

func newAddonsLintCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "lint",
		Short: "Validate custom catalog entities in <ConfigDir>/catalog.d/",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			out := cmdOut(cmd)
			errOut := cmdErr(cmd)
			paths, _ := loadPathsAndConfig(errOut)

			if _, err := catalog.LoadLayered(paths.CatalogDir, true); err != nil {
				return fmt.Errorf("user catalog validation failed: %w", err)
			}

			fmt.Fprintf(out, "✓ User catalog (%s) passed validation!\n", paths.CatalogDir)
			return nil
		},
	}
}
