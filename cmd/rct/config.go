package main

import (
	"cmp"
	"fmt"
	"path/filepath"
	"runtime"

	"github.com/spf13/cobra"

	"github.com/lock14/openrct2-cli/internal/config"
	"github.com/lock14/openrct2-cli/internal/display"
	"github.com/lock14/openrct2-cli/internal/engine"
	"github.com/lock14/openrct2-cli/internal/gamedata"
	"github.com/lock14/openrct2-cli/internal/rctcfg"
)

func newConfigCmd() *cobra.Command {
	cfgCmd := &cobra.Command{
		Use:   "config",
		Short: "Manage CLI settings and deploy, diff, save, reset, or uninstall OpenRCT2 configurations",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return runConfigShow(cmd, false)
		},
	}

	cfgCmd.AddCommand(
		newConfigShowCmd(),
		newConfigGetCmd(),
		newConfigSetCmd(),
		newConfigInstallCmd(),
		newConfigDiffCmd(),
		newConfigSaveCmd(),
		newConfigResetCmd(),
		newConfigUninstallCmd(),
	)
	return cfgCmd
}

func newConfigShowCmd() *cobra.Command {
	var asJSON bool
	showCmd := &cobra.Command{
		Use:   "show",
		Short: "Display resolved platform paths and active CLI settings with provenance",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return runConfigShow(cmd, asJSON)
		},
	}
	showCmd.Flags().BoolVar(&asJSON, "json", false, "Output configuration as JSON")
	return showCmd
}

type configShowJSON struct {
	ConfigFile        string `json:"config-file"`
	CatalogDir        string `json:"catalog-dir"`
	UserCfgDir        string `json:"user-cfg-dir"`
	StateDir          string `json:"state-dir"`
	Channel           string `json:"channel"`
	ChannelSource     string `json:"channel-source"`
	OpenRCT2Dir       string `json:"openrct2-dir"`
	OpenRCT2DirSource string `json:"openrct2-dir-source"`
	BinDir            string `json:"bin-dir"`
	BinDirSource      string `json:"bin-dir-source"`
	EngineDir         string `json:"engine-dir"`
	EngineDirSource   string `json:"engine-dir-source"`
	AppsDir           string `json:"apps-dir,omitempty"`
	AppsDirSource     string `json:"apps-dir-source,omitempty"`
	DesktopDir        string `json:"desktop-dir,omitempty"`
	RCT2Path          string `json:"rct2-path,omitempty"`
	RCT1Path          string `json:"rct1-path,omitempty"`
}

func runConfigShow(cmd *cobra.Command, asJSON bool) error {
	out := cmdOut(cmd)
	errOut := cmdErr(cmd)
	paths, cfg := loadPathsAndConfig(errOut)

	if asJSON {
		payload := configShowJSON{
			ConfigFile:        paths.ConfigFile,
			CatalogDir:        paths.CatalogDir,
			UserCfgDir:        paths.UserCfgDir,
			StateDir:          paths.StateDir,
			Channel:           cfg.EffectiveChannel(),
			ChannelSource:     config.ValueSource(cfg.Channel),
			OpenRCT2Dir:       paths.OpenRCT2Dir,
			OpenRCT2DirSource: config.ValueSource(cfg.OpenRCT2Dir),
			BinDir:            paths.BinDir,
			BinDirSource:      config.ValueSource(cfg.BinDir),
			EngineDir:         paths.EngineDir,
			EngineDirSource:   config.ValueSource(cfg.EngineDir),
			DesktopDir:        paths.DesktopDir,
			RCT2Path:          cfg.RCT2Path,
			RCT1Path:          cfg.RCT1Path,
		}
		if runtime.GOOS == "darwin" {
			payload.AppsDir = paths.AppsDir
			payload.AppsDirSource = config.ValueSource(cfg.AppsDir)
		}
		return writeJSON(out, payload)
	}

	fmt.Fprintf(out, "CLI Config File:  %s\n", paths.ConfigFile)
	fmt.Fprintf(out, "User Catalog Dir: %s\n", paths.CatalogDir)
	fmt.Fprintf(out, "User Config Dir:  %s\n", paths.UserCfgDir)
	fmt.Fprintf(out, "CLI State Dir:    %s\n", paths.StateDir)
	fmt.Fprintln(out)
	fmt.Fprintf(out, "channel:          %s (%s)\n", cfg.EffectiveChannel(), config.ValueSource(cfg.Channel))
	fmt.Fprintf(out, "openrct2-dir:     %s (%s)\n", paths.OpenRCT2Dir, config.ValueSource(cfg.OpenRCT2Dir))
	fmt.Fprintf(out, "bin-dir:          %s (%s)\n", paths.BinDir, config.ValueSource(cfg.BinDir))
	fmt.Fprintf(out, "engine-dir:       %s (%s)\n", paths.EngineDir, config.ValueSource(cfg.EngineDir))
	if runtime.GOOS == "darwin" {
		fmt.Fprintf(out, "apps-dir:         %s (%s)\n", paths.AppsDir, config.ValueSource(cfg.AppsDir))
	}
	if runtime.GOOS == "linux" {
		fmt.Fprintf(out, "desktop-dir:      %s (xdg)\n", paths.DesktopDir)
	}
	if cfg.RCT2Path != "" {
		fmt.Fprintf(out, "rct2-path:        %s (config)\n", cfg.RCT2Path)
	}
	if cfg.RCT1Path != "" {
		fmt.Fprintf(out, "rct1-path:        %s (config)\n", cfg.RCT1Path)
	}
	return nil
}

func newConfigGetCmd() *cobra.Command {
	return &cobra.Command{
		Use:               "get [key]",
		Short:             "Retrieve an effective CLI configuration value",
		Args:              cobra.MaximumNArgs(1),
		ValidArgsFunction: completeConfigKeys,
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) == 0 {
				return runConfigShow(cmd, false)
			}
			out := cmdOut(cmd)
			errOut := cmdErr(cmd)
			paths, cfg := loadPathsAndConfig(errOut)

			val, err := config.GetEffective(paths, cfg, args[0])
			if err != nil {
				return err
			}
			fmt.Fprintln(out, val)
			return nil
		},
	}
}

func newConfigSetCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "set <key> <value>",
		Short: "Persist a CLI configuration setting in <ConfigDir>/config.json",
		Args: exactArgsWithHint(
			2,
			"specify a setting key and value (such as 'rct config set channel develop')",
		),
		ValidArgsFunction: completeConfigKeys,
		RunE: func(cmd *cobra.Command, args []string) error {
			out := cmdOut(cmd)
			errOut := cmdErr(cmd)
			paths, cfg := loadPathsAndConfig(errOut)

			key, val, err := cfg.Set(args[0], args[1])
			if err != nil {
				return err
			}
			if err := config.SaveConfig(paths, cfg); err != nil {
				return err
			}
			fmt.Fprintf(out, "✓ Set %s = %s\n", key, val)
			return nil
		},
	}
}

func newConfigInstallCmd() *cobra.Command {
	var (
		force    bool
		onlyFlag string
	)
	installCmd := &cobra.Command{
		Use:   "install",
		Short: "Deploy embedded config.ini, WASD shortcuts.json, personal overlays, and Linux FreeDesktop files",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			out := cmdOut(cmd)
			errOut := cmdErr(cmd)
			paths, cfg := loadPathsAndConfig(errOut)

			comp, err := rctcfg.ParseDeployComponent(onlyFlag)
			if err != nil {
				return err
			}

			iniRCT2, iniRCT1 := rctcfg.ReadExistingGamePaths(filepath.Join(paths.OpenRCT2Dir, "config.ini"))
			disc := gamedata.Discover(gamedata.DefaultSearchRoots(cfg.RCT2Path, cfg.RCT1Path, iniRCT2, iniRCT1))

			return rctcfg.Deploy(paths, rctcfg.DeployOptions{
				TargetOS:  runtime.GOOS,
				Component: comp,
				Force:     force,
				Render: rctcfg.RenderOptions{
					Display:    display.Detect(),
					RCT2Path:   cmp.Or(disc.RCT2Path, cfg.RCT2Path),
					RCT1Path:   cmp.Or(disc.RCT1Path, cfg.RCT1Path),
					SaveDir:    paths.SaveDir,
					PlayerName: rctcfg.ResolvePlayerName(),
					ExecPath:   paths.ManagedEngineBinaryForOS(runtime.GOOS),
				},
			}, out)
		},
	}
	installCmd.Flags().BoolVar(&force, "force", false, "Overwrite existing config.ini with rendered template + overlay")
	installCmd.Flags().StringVar(
		&onlyFlag, "only", "all", "Deploy subset (all, configs, config, shortcuts, desktop, icons)",
	)
	registerDeployComponentFlagCompletion(installCmd, "only")
	return installCmd
}

func newConfigDiffCmd() *cobra.Command {
	var exitCode bool
	diffCmd := &cobra.Command{
		Use:   "diff",
		Short: "Compare live system OpenRCT2 configurations against rendered templates and overlays",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			out := cmdOut(cmd)
			errOut := cmdErr(cmd)
			paths, cfg := loadPathsAndConfig(errOut)
			hasDiff, err := rctcfg.DiffConfigs(paths, rctcfg.RenderOptions{
				Display:    display.Detect(),
				RCT2Path:   cfg.RCT2Path,
				RCT1Path:   cfg.RCT1Path,
				SaveDir:    paths.SaveDir,
				PlayerName: rctcfg.ResolvePlayerName(),
				ExecPath:   paths.ManagedEngineBinaryForOS(runtime.GOOS),
			}, runtime.GOOS, out)
			if err != nil {
				return err
			}
			if exitCode && hasDiff {
				return &exitError{code: 1}
			}
			return nil
		},
	}
	diffCmd.Flags().BoolVar(
		&exitCode, "exit-code", false, "Exit with status 1 when live configurations differ from rendered templates",
	)
	return diffCmd
}

func newConfigSaveCmd() *cobra.Command {
	return &cobra.Command{
		Use:       "save [config|shortcuts|all]",
		Short:     "Save portable personal tweaks from live config.ini and shortcuts.json into rctcfg/",
		ValidArgs: []string{"all", "config", "shortcuts"},
		Args:      cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			target := "all"
			if len(args) > 0 {
				target = args[0]
			}
			paths, _ := loadPathsAndConfig(cmdErr(cmd))
			return rctcfg.SaveUserConfigs(paths, target, cmdOut(cmd))
		},
	}
}

func newConfigResetCmd() *cobra.Command {
	return &cobra.Command{
		Use:       "reset [config|shortcuts|all]",
		Short:     "Clear saved personal configuration overrides from rctcfg/",
		ValidArgs: []string{"all", "config", "shortcuts"},
		Args:      cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			target := "all"
			if len(args) > 0 {
				target = args[0]
			}
			paths, _ := loadPathsAndConfig(cmdErr(cmd))
			_, err := rctcfg.ResetUserConfigs(paths, target, cmdOut(cmd))
			return err
		},
	}
}

func newConfigUninstallCmd() *cobra.Command {
	var removeAll bool
	unCmd := &cobra.Command{
		Use:   "uninstall",
		Short: "Remove deployed OpenRCT2 configurations and desktop entries (preserving saves and parks)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			out := cmdOut(cmd)
			errOut := cmdErr(cmd)
			paths, _ := loadPathsAndConfig(errOut)
			if err := rctcfg.Uninstall(paths, runtime.GOOS, out); err != nil {
				return err
			}
			if removeAll {
				return engine.Uninstall(paths, runtime.GOOS, out)
			}
			return nil
		},
	}
	unCmd.Flags().BoolVar(&removeAll, "all", false, "Also remove managed user-space OpenRCT2 engine binaries")
	return unCmd
}
