package main

import (
	"fmt"
	"runtime"
	"strings"

	"github.com/spf13/cobra"

	"github.com/lock14/openrct2-cli/internal/config"
	"github.com/lock14/openrct2-cli/internal/engine"
)

func newEngineCmd() *cobra.Command {
	engineCmd := &cobra.Command{
		Use:     "engine",
		Aliases: []string{"engines"},
		Short:   "Manage portable OpenRCT2 engine builds and release channels",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return runEngineStatus(cmd, false)
		},
	}

	engineCmd.AddCommand(
		newEngineStatusCmd(),
		newEngineInstallCmd(),
		newEngineUpdateCmd(),
		newEngineChannelCmd(),
	)
	return engineCmd
}

func newEngineStatusCmd() *cobra.Command {
	var asJSON bool
	statusCmd := &cobra.Command{
		Use:     "status",
		Aliases: []string{"list"},
		Short:   "Display installed OpenRCT2 binary status, receipt version, and active channel",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return runEngineStatus(cmd, asJSON)
		},
	}
	statusCmd.Flags().BoolVar(&asJSON, "json", false, "Output engine status as JSON")
	return statusCmd
}

type engineStatusJSON struct {
	Ready            bool   `json:"ready"`
	ActiveChannel    string `json:"active-channel"`
	Repo             string `json:"repo,omitempty"`
	ManagedPath      string `json:"managed-path"`
	ActiveBinary     string `json:"active-binary,omitempty"`
	InstalledTag     string `json:"installed-tag,omitempty"`
	InstalledChannel string `json:"installed-channel,omitempty"`
	InstalledAt      string `json:"installed-at,omitempty"`
}

func runEngineStatus(cmd *cobra.Command, asJSON bool) error {
	out := cmdOut(cmd)
	errOut := cmdErr(cmd)
	paths, cfg, cat, err := loadAppState(errOut)
	if err != nil {
		return err
	}

	activeChannel := cfg.EffectiveChannel()
	chCfg := cat.FindChannel(activeChannel)
	managedBin := paths.ManagedEngineBinaryForOS(runtime.GOOS)
	resolvedBin, resolveErr := engine.ResolveBinary(paths, false, runtime.GOOS)
	rec, recErr := engine.LoadReceipt(paths.EngineReceiptFile)
	if recErr != nil {
		fmt.Fprintf(errOut, "Warning: could not parse engine receipt %s: %v\n", paths.EngineReceiptFile, recErr)
	}

	if asJSON {
		payload := engineStatusJSON{
			Ready:         resolveErr == nil,
			ActiveChannel: activeChannel,
			ManagedPath:   managedBin,
		}
		if chCfg != nil {
			payload.Repo = chCfg.Repo
		}
		if resolveErr == nil {
			payload.ActiveBinary = resolvedBin
		}
		if rec != nil && engine.IsBinaryReady(rec.BinaryPath) {
			payload.InstalledTag = rec.Tag
			payload.InstalledChannel = rec.Channel
			payload.InstalledAt = rec.InstalledAt
		}
		return writeJSON(out, payload)
	}

	status := "[✗ Missing]"
	if resolveErr == nil {
		status = "[✓ Ready]"
	}

	fmt.Fprintf(out, "Status:         %s\n", status)
	fmt.Fprintf(out, "Active Channel: %s", activeChannel)
	if chCfg != nil {
		fmt.Fprintf(out, " (%s)\n", chCfg.Repo)
	} else {
		fmt.Fprintln(out)
	}
	fmt.Fprintf(out, "Managed Path:   %s\n", managedBin)
	if resolveErr == nil && resolvedBin != managedBin {
		fmt.Fprintf(out, "Active Binary:  %s (system fallback)\n", resolvedBin)
	}
	if rec != nil && engine.IsBinaryReady(rec.BinaryPath) {
		fmt.Fprintf(out, "Installed Tag:  %s (channel: %s, installed: %s)\n", rec.Tag, rec.Channel, rec.InstalledAt)
	}
	return nil
}

func newEngineInstallCmd() *cobra.Command {
	var (
		channelFlag string
		force       bool
		latestFlag  bool
	)
	installCmd := &cobra.Command{
		Use:   "install",
		Short: "Download and install pinned portable OpenRCT2 into user-space",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return executeEngineInstall(cmd, channelFlag, engine.InstallOptions{
				Force:       force,
				Latest:      latestFlag,
				CheckUpdate: false,
			})
		},
	}
	installCmd.Flags().StringVar(&channelFlag, "channel", "", "Channel to install (release or develop)")
	installCmd.Flags().BoolVar(&force, "force", false, "Force re-download even if already installed")
	installCmd.Flags().BoolVar(
		&latestFlag, "latest", false,
		"Download latest GitHub Release instead of pinned build (fails closed if digest missing)",
	)
	registerChannelFlagCompletion(installCmd, "channel")
	return installCmd
}

func newEngineUpdateCmd() *cobra.Command {
	var (
		channelFlag string
		force       bool
	)
	updateCmd := &cobra.Command{
		Use:   "update",
		Short: "Check upstream GitHub Releases and update OpenRCT2 if a newer verified build is available",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return executeEngineInstall(cmd, channelFlag, engine.InstallOptions{
				Force:       force,
				Latest:      true,
				CheckUpdate: true,
			})
		},
	}
	updateCmd.Flags().StringVar(&channelFlag, "channel", "", "Channel to update (release or develop)")
	updateCmd.Flags().BoolVar(&force, "force", false, "Force re-download even if receipt matches upstream")
	registerChannelFlagCompletion(updateCmd, "channel")
	return updateCmd
}

func executeEngineInstall(cmd *cobra.Command, channelFlag string, opts engine.InstallOptions) error {
	out := cmdOut(cmd)
	errOut := cmdErr(cmd)
	paths, cfg, cat, err := loadAppState(errOut)
	if err != nil {
		return err
	}

	effectiveChannel, chCfg, err := resolveTargetChannel(cfg, cat, channelFlag)
	if err != nil {
		return err
	}

	ins := engine.NewInstaller(paths, out)
	if _, err := ins.Install(cmd.Context(), *chCfg, opts); err != nil {
		return err
	}

	if strings.TrimSpace(channelFlag) != "" && cfg.Channel != effectiveChannel {
		cfg.Channel = effectiveChannel
		if err := config.SaveConfig(paths, cfg); err != nil {
			return err
		}
	}
	return nil
}

func newEngineChannelCmd() *cobra.Command {
	var installNow bool
	chCmd := &cobra.Command{
		Use:       "channel [release|develop]",
		Short:     "Show or switch the active OpenRCT2 release channel",
		ValidArgs: []string{config.ChannelRelease, config.ChannelDevelop},
		Args:      cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			out := cmdOut(cmd)
			errOut := cmdErr(cmd)
			paths, cfg, cat, err := loadAppState(errOut)
			if err != nil {
				return err
			}

			if len(args) == 0 {
				fmt.Fprintln(out, cfg.EffectiveChannel())
				return nil
			}

			norm, chCfg, err := resolveTargetChannel(cfg, cat, args[0])
			if err != nil {
				return err
			}

			cfg.Channel = norm
			if err := config.SaveConfig(paths, cfg); err != nil {
				return err
			}
			fmt.Fprintf(out, "✓ Active channel set to %s (%s)\n", norm, chCfg.Repo)

			if installNow {
				ins := engine.NewInstaller(paths, out)
				_, err := ins.Install(cmd.Context(), *chCfg, engine.InstallOptions{})
				return err
			}
			fmt.Fprintln(out, "  Run 'rct engine update' to install the latest verified build from this channel.")
			return nil
		},
	}
	chCmd.Flags().BoolVar(&installNow, "install", false, "Immediately download and install the selected channel")
	return chCmd
}
