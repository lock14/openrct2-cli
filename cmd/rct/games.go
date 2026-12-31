package main

import (
	"cmp"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"github.com/spf13/cobra"

	"github.com/lock14/openrct2-cli/internal/config"
	"github.com/lock14/openrct2-cli/internal/gamedata"
	"github.com/lock14/openrct2-cli/internal/rctcfg"
)

func newGamesCmd() *cobra.Command {
	gamesCmd := &cobra.Command{
		Use:     "games",
		Aliases: []string{"game", "gamedata"},
		Short:   "Discover, validate, and link RCT2 and RCT1 base game asset directories",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return runGamesStatus(cmd, false)
		},
	}

	gamesCmd.AddCommand(
		newGamesStatusCmd(),
		newGamesScanCmd(),
		newGamesSetCmd(),
	)
	return gamesCmd
}

func newGamesStatusCmd() *cobra.Command {
	var asJSON bool
	statusCmd := &cobra.Command{
		Use:   "status",
		Short: "Show configured RCT2 and RCT1 directories and validate required asset files",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return runGamesStatus(cmd, asJSON)
		},
	}
	statusCmd.Flags().BoolVar(&asJSON, "json", false, "Output game status as JSON")
	return statusCmd
}

type gamesStatusJSON struct {
	RCT2Path    string `json:"rct2-path,omitempty"`
	RCT2Edition string `json:"rct2-edition,omitempty"`
	RCT2Valid   bool   `json:"rct2-valid"`
	RCT1Path    string `json:"rct1-path,omitempty"`
	RCT1Valid   bool   `json:"rct1-valid"`
}

func runGamesStatus(cmd *cobra.Command, asJSON bool) error {
	out := cmdOut(cmd)
	errOut := cmdErr(cmd)
	paths, cfg := loadPathsAndConfig(errOut)

	iniPath := filepath.Join(paths.OpenRCT2Dir, "config.ini")
	iniRCT2, iniRCT1 := rctcfg.ReadExistingGamePaths(iniPath)

	effRCT2 := cmp.Or(iniRCT2, cfg.RCT2Path)
	effRCT1 := cmp.Or(iniRCT1, cfg.RCT1Path)

	edition, rct2OK := gamedata.ValidateRCT2Dir(effRCT2)
	rct1OK := gamedata.ValidateRCT1Dir(effRCT1)

	if asJSON {
		return writeJSON(out, gamesStatusJSON{
			RCT2Path:    effRCT2,
			RCT2Edition: edition,
			RCT2Valid:   rct2OK,
			RCT1Path:    effRCT1,
			RCT1Valid:   rct1OK,
		})
	}

	switch {
	case rct2OK:
		fmt.Fprintf(out, "RCT2 (game_path): [✓ Valid]   %s (%s)\n", effRCT2, edition)
	case effRCT2 != "":
		fmt.Fprintf(out, "RCT2 (game_path): [✗ Invalid] %s (missing Data/g1.dat)\n", effRCT2)
	default:
		fmt.Fprintln(out, "RCT2 (game_path): [✗ Missing] (run 'rct games scan' or 'rct games set --rct2 <dir>')")
	}

	switch {
	case rct1OK:
		fmt.Fprintf(out, "RCT1 (rct1_path): [✓ Valid]   %s\n", effRCT1)
	case effRCT1 != "":
		fmt.Fprintf(out, "RCT1 (rct1_path): [✗ Invalid] %s (missing Data/csg1.dat)\n", effRCT1)
	default:
		fmt.Fprintln(out, "RCT1 (rct1_path): [Optional]  not configured")
	}

	return nil
}

func newGamesScanCmd() *cobra.Command {
	var (
		fromDirs []string
		dryRun   bool
	)
	scanCmd := &cobra.Command{
		Use:   "scan",
		Short: "Scan Steam, GOG, Wine, Heroic, Lutris, Bottles, and local libraries for RCT2 and RCT1",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			out := cmdOut(cmd)
			errOut := cmdErr(cmd)
			paths, cfg := loadPathsAndConfig(errOut)

			var roots []string
			if len(fromDirs) > 0 {
				roots = gamedata.ExpandSearchRoots(fromDirs)
			} else {
				iniRCT2, iniRCT1 := rctcfg.ReadExistingGamePaths(filepath.Join(paths.OpenRCT2Dir, "config.ini"))
				hints := slices.Clone([]string{cfg.RCT2Path, cfg.RCT1Path, iniRCT2, iniRCT1})
				roots = gamedata.DefaultSearchRoots(hints...)
			}
			res := gamedata.Discover(roots)

			if res.RCT2Path == "" && res.RCT1Path == "" {
				fmt.Fprintln(out, "No RCT2 or RCT1 installations found in standard Steam or GOG paths.")
				fmt.Fprintln(out, "Use 'rct games set --rct2 <dir>' to link a custom installation folder.")
				return nil
			}

			if res.RCT2Path != "" {
				fmt.Fprintf(out, "✓ Found %s: %s\n", res.RCT2Edition, res.RCT2Path)
			}
			if res.RCT1Path != "" {
				fmt.Fprintf(out, "✓ Found RollerCoaster Tycoon 1: %s\n", res.RCT1Path)
			}

			if dryRun {
				return nil
			}
			return rctcfg.UpdateConfigGamePaths(paths, res.RCT2Path, res.RCT1Path, out)
		},
	}
	scanCmd.Flags().StringSliceVar(
		&fromDirs, "from", nil, "Scan explicit directory roots instead of default storefront paths",
	)
	scanCmd.Flags().BoolVar(&dryRun, "dry-run", false, "Report discovered paths without modifying config.ini")
	return scanCmd
}

func newGamesSetCmd() *cobra.Command {
	var (
		rct2Dir string
		rct1Dir string
	)
	setCmd := &cobra.Command{
		Use:   "set",
		Short: "Validate and set RCT2 or RCT1 asset paths in config.ini and CLI settings",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			out := cmdOut(cmd)
			errOut := cmdErr(cmd)
			paths, cfg := loadPathsAndConfig(errOut)

			rct2Clean := strings.TrimSpace(rct2Dir)
			rct1Clean := strings.TrimSpace(rct1Dir)
			if rct2Clean == "" && rct1Clean == "" {
				return errors.New("specify at least one of --rct2 or --rct1")
			}

			if rct2Clean != "" {
				abs2, err := filepath.Abs(rct2Clean)
				if err != nil {
					return fmt.Errorf("resolving RCT2 path %q: %w", rct2Clean, err)
				}
				rct2Clean = abs2
				if _, ok := gamedata.ValidateRCT2Dir(rct2Clean); !ok {
					return fmt.Errorf(
						"invalid RCT2 directory %q (expected Data/g1.dat and ObjData/ or Assets/g1.dat)",
						rct2Clean,
					)
				}
				cfg.RCT2Path = rct2Clean
			}
			if rct1Clean != "" {
				abs1, err := filepath.Abs(rct1Clean)
				if err != nil {
					return fmt.Errorf("resolving RCT1 path %q: %w", rct1Clean, err)
				}
				rct1Clean = abs1
				if !gamedata.ValidateRCT1Dir(rct1Clean) {
					return fmt.Errorf("invalid RCT1 directory %q (expected Data/csg1.dat)", rct1Clean)
				}
				cfg.RCT1Path = rct1Clean
			}

			if err := config.SaveConfig(paths, cfg); err != nil {
				return err
			}
			return rctcfg.UpdateConfigGamePaths(paths, rct2Clean, rct1Clean, out)
		},
	}
	setCmd.Flags().StringVar(&rct2Dir, "rct2", "", "Path to RollerCoaster Tycoon 2 or RCT Classic directory")
	setCmd.Flags().StringVar(&rct1Dir, "rct1", "", "Path to RollerCoaster Tycoon 1 (Deluxe) directory")
	return setCmd
}
