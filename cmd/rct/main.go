// Package main is the entrypoint for the unified OpenRCT2 CLI (rct).
package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"runtime"
	"strconv"
	"strings"
	"syscall"

	"github.com/spf13/cobra"

	"github.com/lock14/openrct2-cli/internal/catalog"
	"github.com/lock14/openrct2-cli/internal/config"
	"github.com/lock14/openrct2-cli/internal/engine"
)

var (
	// Build-time metadata injected via -ldflags.
	version = "dev"
	commit  = "none"
	date    = "unknown"
)

type exitError struct {
	code int
	err  error
}

func (e *exitError) Error() string {
	if e.err != nil {
		return e.err.Error()
	}
	return ""
}

func (e *exitError) Unwrap() error {
	return e.err
}

func exitCodeForError(ctx context.Context, err error) int {
	if err == nil {
		return 0
	}
	var coded *exitError
	if errors.As(err, &coded) {
		return coded.code
	}
	var execErr *exec.ExitError
	if errors.As(err, &execErr) {
		return execErr.ExitCode()
	}
	if ctx != nil && ctx.Err() != nil {
		return 130
	}
	msg := err.Error()
	if strings.HasPrefix(msg, "unknown flag") ||
		strings.HasPrefix(msg, "unknown shorthand flag") ||
		strings.HasPrefix(msg, "flag needs an argument") ||
		strings.HasPrefix(msg, "invalid argument") ||
		strings.HasPrefix(msg, "unknown command") ||
		strings.Contains(msg, "accepts ") {
		return 2
	}
	return 1
}

func exactArgsWithHint(n int, hint string) cobra.PositionalArgs {
	return func(cmd *cobra.Command, args []string) error {
		if len(args) != n {
			return fmt.Errorf(
				"%q accepts %d arg(s), received %d: %s",
				cmd.CommandPath(), n, len(args), hint,
			)
		}
		return nil
	}
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	if err := executeRoot(ctx, os.Args[1:], os.Stdout, os.Stderr); err != nil {
		code := exitCodeForError(ctx, err)
		stop()
		os.Exit(code)
	}
	stop()
}

func executeRoot(ctx context.Context, args []string, out, errOut io.Writer) error {
	rootCmd := newRootCmd()
	rootCmd.SetOut(out)
	rootCmd.SetErr(errOut)
	var err error
	if shouldBypassSubcommandDispatch(args) {
		err = runRootLaunch(ctx, args, rootCmd, out, errOut)
	} else {
		rootCmd.SetArgs(args)
		err = rootCmd.ExecuteContext(ctx)
	}
	if err != nil && err.Error() != "" {
		fmt.Fprintf(errOut, "Error: %v\n", err)
	}
	return err
}

// shouldBypassSubcommandDispatch reports whether args begin with launch flags
// (such as --headless, --dry-run, --, or OpenRCT2 engine flags) so Cobra does
// not misroute following tokens like "setup.park" to subcommands.
func shouldBypassSubcommandDispatch(args []string) bool {
	for _, arg := range args {
		if arg == "--" || arg == "--dry-run" || strings.HasPrefix(arg, "--dry-run=") ||
			arg == "--headless" || strings.HasPrefix(arg, "--headless=") {
			return true
		}
		if arg == "-h" || arg == "--help" || arg == "-v" || arg == "--version" ||
			strings.HasPrefix(arg, "--help=") || strings.HasPrefix(arg, "--version=") {
			continue
		}
		return strings.HasPrefix(arg, "-")
	}
	return false
}

func newRootCmd() *cobra.Command {
	var (
		dryRun   bool
		headless bool
	)

	rootCmd := &cobra.Command{
		Use:     "rct [file|uri] [flags]",
		Short:   "Unified OpenRCT2 launcher, setup tool, engine updater, and add-on manager",
		Version: fmt.Sprintf("%s (commit: %s, built: %s)", version, commit, date),
		Long: `Launch OpenRCT2 directly, run turnkey setup, switch between stable release
and develop builds, discover Steam and GOG RCT1 and RCT2 assets, manage
curated WASD configurations and portable overlays, and install official asset
packs and community JavaScript plugins.

Run 'rct' with no arguments to launch OpenRCT2 directly, pass a park, save, or
URI ('rct mypark.park', 'rct --headless server.park --port 11753'), or run
'rct setup' for turnkey installation.`,
		Args:               cobra.ArbitraryArgs,
		SilenceUsage:       true,
		SilenceErrors:      true,
		DisableFlagParsing: true,
		FParseErrWhitelist: cobra.FParseErrWhitelist{UnknownFlags: true},
		RunE: func(cmd *cobra.Command, args []string) error {
			return runRootLaunch(cmd.Context(), args, cmd, cmdOut(cmd), cmdErr(cmd))
		},
	}

	rootCmd.Flags().BoolVar(&dryRun, "dry-run", false, "Print synthesized OpenRCT2 launch command without executing")
	rootCmd.Flags().BoolVar(&headless, "headless", false, "Launch OpenRCT2 in headless server and CLI mode")
	rootCmd.InitDefaultHelpFlag()
	rootCmd.InitDefaultVersionFlag()

	rootCmd.AddCommand(
		newSetupCmd(),
		newEngineCmd(),
		newGamesCmd(),
		newAddonsCmd(),
		newConfigCmd(),
		newSkillCmd(),
	)

	return rootCmd
}

func runRootLaunch(ctx context.Context, args []string, cmd *cobra.Command, out, errOut io.Writer) error {
	if hasStandaloneBoolFlag(args, "-h", "--help") {
		return cmd.Help()
	}
	if hasStandaloneBoolFlag(args, "-v", "--version") {
		fmt.Fprintf(out, "%s version %s\n", cmd.DisplayName(), cmd.Version)
		return nil
	}

	target, extraArgs, parsedDryRun, parsedHeadless, err := parseRootArgs(args)
	if err != nil {
		return err
	}

	paths, cfg, _, err := loadAppState(errOut)
	if err != nil {
		return err
	}

	var customUserDir string
	if cfg != nil && strings.TrimSpace(cfg.OpenRCT2Dir) != "" {
		customUserDir = paths.OpenRCT2Dir
	}

	plan, err := engine.PrepareLaunch(paths, engine.LaunchOptions{
		TargetOS:          runtime.GOOS,
		Headless:          parsedHeadless,
		DryRun:            parsedDryRun,
		CustomUserDataDir: customUserDir,
		Target:            target,
		ExtraArgs:         extraArgs,
	})
	if err != nil {
		return err
	}
	return engine.Execute(ctx, plan, out, errOut)
}

func hasStandaloneBoolFlag(args []string, shortFlag, longFlag string) bool {
	for _, arg := range args {
		if arg == "--" {
			return false
		}
		if arg == shortFlag || arg == longFlag {
			return true
		}
		if name, val, hasEq := strings.Cut(arg, "="); hasEq && (name == shortFlag || name == longFlag) {
			b, err := strconv.ParseBool(val)
			return err == nil && b
		}
	}
	return false
}

func parseRootArgs(args []string) (string, []string, bool, bool, error) {
	var target string
	var extra []string
	var dryRun, headless bool

	for i, arg := range args {
		if arg == "--" {
			if i+1 < len(args) {
				extra = append(extra, args[i+1:]...)
			}
			break
		}
		if arg == "--dry-run" {
			dryRun = true
			continue
		}
		if arg == "--headless" {
			headless = true
			continue
		}
		if name, val, hasEq := strings.Cut(arg, "="); hasEq && (name == "--dry-run" || name == "--headless") {
			b, err := strconv.ParseBool(val)
			if err != nil {
				return "", nil, false, false, fmt.Errorf("invalid boolean value %q for %s: %w", val, name, err)
			}
			if name == "--dry-run" {
				dryRun = b
			} else {
				headless = b
			}
			continue
		}
		if target == "" && !strings.HasPrefix(arg, "-") {
			target = arg
			continue
		}
		extra = append(extra, arg)
	}
	return target, extra, dryRun, headless, nil
}

func writeJSON(out io.Writer, v any) error {
	enc := json.NewEncoder(out)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}

func cmdOut(cmd *cobra.Command) io.Writer {
	if cmd != nil {
		return cmd.OutOrStdout()
	}
	return os.Stdout
}

func cmdErr(cmd *cobra.Command) io.Writer {
	if cmd != nil {
		return cmd.ErrOrStderr()
	}
	return os.Stderr
}

func loadPathsAndConfig(errOut io.Writer) (*config.Paths, *config.AppConfig) {
	if errOut == nil {
		errOut = os.Stderr
	}
	p := config.GetPaths()
	cfg, err := config.LoadConfig(p)
	if err != nil {
		fmt.Fprintf(errOut, "Warning: could not parse %s (%v); using defaults\n", p.ConfigFile, err)
		cfg = &config.AppConfig{}
	}
	config.ApplyConfigPaths(p, cfg, runtime.GOOS)
	return p, cfg
}

func loadAppState(errOut io.Writer) (*config.Paths, *config.AppConfig, *catalog.Catalog, error) {
	p, cfg := loadPathsAndConfig(errOut)
	cat, err := catalog.LoadLayered(p.CatalogDir, false)
	if err != nil {
		return p, cfg, nil, err
	}
	for _, d := range cat.Diagnostics {
		fmt.Fprintf(errOut, "warning: %s\n", d.String())
	}
	return p, cfg, cat, nil
}

func resolveTargetChannel(
	cfg *config.AppConfig,
	cat *catalog.Catalog,
	channelFlag string,
) (string, *catalog.ChannelConfig, error) {
	effectiveChannel := cfg.EffectiveChannel()
	if strings.TrimSpace(channelFlag) != "" {
		norm, err := config.NormalizeChannel(channelFlag)
		if err != nil {
			return "", nil, err
		}
		effectiveChannel = norm
	}
	chCfg := cat.FindChannel(effectiveChannel)
	if chCfg == nil {
		return "", nil, fmt.Errorf("channel %q not found in catalog", effectiveChannel)
	}
	return effectiveChannel, chCfg, nil
}
