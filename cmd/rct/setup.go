package main

import (
	"fmt"
	"path/filepath"
	"runtime"
	"slices"
	"strings"

	"github.com/spf13/cobra"

	"github.com/lock14/openrct2-cli/internal/catalog"
	"github.com/lock14/openrct2-cli/internal/config"
	"github.com/lock14/openrct2-cli/internal/content"
	"github.com/lock14/openrct2-cli/internal/display"
	"github.com/lock14/openrct2-cli/internal/engine"
	"github.com/lock14/openrct2-cli/internal/gamedata"
	"github.com/lock14/openrct2-cli/internal/rctcfg"
)

func resolveSetupAddons(cat *catalog.Catalog, spec string) ([]catalog.Addon, error) {
	trimmed := strings.TrimSpace(spec)
	lower := strings.ToLower(trimmed)
	switch lower {
	case "none":
		return nil, nil
	case "", "packs":
		var packs []catalog.Addon
		for _, ad := range cat.Addons {
			if ad.AddonType == catalog.AddonTypeAssetPack {
				packs = append(packs, ad)
			}
		}
		return packs, nil
	case "all":
		return slices.Clone(cat.Addons), nil
	}

	var selected []catalog.Addon
	seen := make(map[string]bool)
	for rawTok := range strings.SplitSeq(trimmed, ",") {
		tok := strings.TrimSpace(rawTok)
		if tok == "" {
			continue
		}
		ad := cat.FindAddon(tok)
		if ad == nil {
			return nil, fmt.Errorf(
				"unknown add-on %q in --addons (use packs, all, none, or IDs from 'rct addons list')",
				tok,
			)
		}
		if !seen[ad.ID] {
			seen[ad.ID] = true
			selected = append(selected, *ad)
		}
	}
	return selected, nil
}

func newSetupCmd() *cobra.Command {
	var (
		force       bool
		channelFlag string
		addonsFlag  string
		fromDirs    []string
		latestFlag  bool
	)

	setupCmd := &cobra.Command{
		Use:          "setup",
		Short:        "Complete 4-step setup (game discovery, configs, portable engine, and official asset packs)",
		Args:         cobra.NoArgs,
		SilenceUsage: true,
		RunE: func(cmd *cobra.Command, _ []string) error {
			out := cmdOut(cmd)
			errOut := cmdErr(cmd)
			ctx := cmd.Context()

			paths, cfg, cat, err := loadAppState(errOut)
			if err != nil {
				return err
			}

			effectiveChannel, chCfg, err := resolveTargetChannel(cfg, cat, channelFlag)
			if err != nil {
				return err
			}

			selectedAddons, err := resolveSetupAddons(cat, addonsFlag)
			if err != nil {
				return err
			}

			fmt.Fprintln(out, "============================================================")
			fmt.Fprintln(out, "  Initiating OpenRCT2 Setup")
			fmt.Fprintln(out, "============================================================")
			fmt.Fprintln(out)

			fmt.Fprintln(out, ">>> Step 1/4: Auto-discovering RCT2 and RCT1 game installations...")
			var roots []string
			if len(fromDirs) > 0 {
				roots = gamedata.ExpandSearchRoots(fromDirs)
			} else {
				existingRCT2, existingRCT1 := rctcfg.ReadExistingGamePaths(
					filepath.Join(paths.OpenRCT2Dir, "config.ini"),
				)
				roots = gamedata.DefaultSearchRoots(cfg.RCT2Path, cfg.RCT1Path, existingRCT2, existingRCT1)
			}
			disc := gamedata.Discover(roots)
			if disc.RCT2Path != "" {
				fmt.Fprintf(out, "✓ Found %s at %s\n", disc.RCT2Edition, disc.RCT2Path)
			} else {
				fmt.Fprintln(
					out,
					"  ! RCT2 assets not found automatically (set later with 'rct games set --rct2 <dir>')",
				)
			}
			if disc.RCT1Path != "" {
				fmt.Fprintf(out, "✓ Found RollerCoaster Tycoon 1 at %s\n", disc.RCT1Path)
			}
			fmt.Fprintln(out)
			if err := ctx.Err(); err != nil {
				return err
			}

			fmt.Fprintln(out, ">>> Step 2/4: Deploying OpenRCT2 configurations and desktop integration...")
			disp := display.Detect()
			if err := rctcfg.Deploy(paths, rctcfg.DeployOptions{
				TargetOS:  runtime.GOOS,
				Component: rctcfg.ComponentAll,
				Force:     force,
				Render: rctcfg.RenderOptions{
					Display:    disp,
					RCT2Path:   disc.RCT2Path,
					RCT1Path:   disc.RCT1Path,
					SaveDir:    paths.SaveDir,
					PlayerName: rctcfg.ResolvePlayerName(),
					ExecPath:   paths.ManagedEngineBinaryForOS(runtime.GOOS),
				},
			}, out); err != nil {
				return fmt.Errorf("deploying configurations: %w", err)
			}
			fmt.Fprintln(out)
			if err := ctx.Err(); err != nil {
				return err
			}

			var failedSteps []string

			fmt.Fprintf(out, ">>> Step 3/4: Installing OpenRCT2 engine (%s channel)...\n", chCfg.ID)
			engIns := engine.NewInstaller(paths, out)
			if _, err := engIns.Install(ctx, *chCfg, engine.InstallOptions{
				Force:  force,
				Latest: latestFlag,
			}); err != nil {
				if ctx.Err() != nil {
					return ctx.Err()
				}
				fmt.Fprintf(errOut, "Warning: engine installation encountered: %v\n", err)
				failedSteps = append(failedSteps, "engine")
			}
			fmt.Fprintln(out)
			if err := ctx.Err(); err != nil {
				return err
			}

			if len(selectedAddons) == 0 {
				fmt.Fprintln(out, ">>> Step 4/4: Skipping add-ons (--addons none)")
				fmt.Fprintln(out)
			} else {
				fmt.Fprintf(out, ">>> Step 4/4: Installing selected add-ons (%d)...\n", len(selectedAddons))
				contentIns := content.NewInstaller(paths, force, out)
				if err := contentIns.InstallAll(ctx, selectedAddons); err != nil {
					if ctx.Err() != nil {
						return ctx.Err()
					}
					fmt.Fprintf(errOut, "Warning: add-on installation encountered: %v\n", err)
					failedSteps = append(failedSteps, "add-ons")
				}
				fmt.Fprintln(out)
			}

			if strings.TrimSpace(channelFlag) != "" &&
				!slices.Contains(failedSteps, "engine") &&
				cfg.Channel != effectiveChannel {
				cfg.Channel = effectiveChannel
				if err := config.SaveConfig(paths, cfg); err != nil {
					fmt.Fprintf(errOut, "Warning: could not save channel preference: %v\n", err)
					failedSteps = append(failedSteps, "config")
				}
			}

			if len(failedSteps) > 0 {
				summary := strings.Join(failedSteps, ", ")
				fmt.Fprintln(out, "============================================================")
				fmt.Fprintf(out, "  ! OpenRCT2 setup finished with errors in: %s\n", summary)
				fmt.Fprintln(out, "============================================================")
				return fmt.Errorf("setup completed with errors in: %s", summary)
			}

			fmt.Fprintln(out, "============================================================")
			fmt.Fprintln(out, "  ✓ OpenRCT2 setup complete!")
			fmt.Fprintln(out, "  Run 'rct' to start building your park!")
			fmt.Fprintln(out, "============================================================")
			return nil
		},
	}

	setupCmd.Flags().BoolVar(&force, "force", false, "Force re-download and overwrite existing files from templates")
	setupCmd.Flags().StringVar(
		&channelFlag, "channel", "", "Engine release channel to install (release or develop)",
	)
	setupCmd.Flags().StringVar(
		&addonsFlag, "addons", "packs",
		"Add-ons to install (packs, all, none, or comma-separated IDs)",
	)
	setupCmd.Flags().StringSliceVar(
		&fromDirs, "from", nil, "Scan explicit directory roots for RCT2 and RCT1 instead of default storefront paths",
	)
	setupCmd.Flags().BoolVar(
		&latestFlag, "latest", false,
		"Install latest GitHub Release instead of pinned build (fails closed if digest missing)",
	)
	registerChannelFlagCompletion(setupCmd, "channel")
	registerSetupAddonsFlagCompletion(setupCmd, "addons")

	return setupCmd
}
