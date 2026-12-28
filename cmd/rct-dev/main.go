// Command rct-dev runs repository maintainer linting, docs/reference.md
// synchronization, and OpenRCT2 configuration template reverse-syncing.
package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"

	"github.com/spf13/cobra"

	"github.com/lock14/openrct2-cli/internal/config"
	"github.com/lock14/openrct2-cli/internal/rctcfg"
	"github.com/lock14/openrct2-cli/internal/repolint"
)

func main() {
	if err := newRootCmd().Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func newRootCmd() *cobra.Command {
	rootCmd := &cobra.Command{
		Use:          "rct-dev",
		Short:        "Maintainer tooling for openrct2-cli catalog, docs, and config templates",
		SilenceUsage: true,
	}

	lintCmd := &cobra.Command{
		Use:   "lint [root]",
		Short: "Validate curated catalog entities, templates, docs, and import boundaries",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			root := "."
			if len(args) > 0 {
				root = args[0]
			}
			absRoot, err := filepath.Abs(root)
			if err != nil {
				return fmt.Errorf("resolving repository root %q: %w", root, err)
			}
			issues := repolint.LintRepo(absRoot)
			if len(issues) > 0 {
				for _, iss := range issues {
					fmt.Fprintf(cmd.ErrOrStderr(), "lint error: %s\n", iss.String())
				}
				if len(issues) == 1 {
					return errors.New("found 1 repository lint issue")
				}
				return fmt.Errorf("found %d repository lint issues", len(issues))
			}
			fmt.Fprintln(cmd.OutOrStdout(), "✓ Repo lint passed")
			return nil
		},
	}

	buildCmd := &cobra.Command{
		Use:   "build [root]",
		Short: "Synchronize catalog/*.json into docs/reference.md",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			root := "."
			if len(args) > 0 {
				root = args[0]
			}
			if err := repolint.SyncReferenceDoc(root); err != nil {
				return err
			}
			fmt.Fprintln(cmd.OutOrStdout(), "✓ Successfully synchronized docs/reference.md with catalog/*.json")
			return nil
		},
	}

	cfgCmd := &cobra.Command{
		Use:   "cfg",
		Short: "Maintainer OpenRCT2 config template commands",
	}

	syncCmd := &cobra.Command{
		Use:   "sync [repo-root]",
		Short: "Sync live system OpenRCT2 tweaks back into repository templates",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			rootDir := "."
			if len(args) > 0 {
				rootDir = args[0]
			}
			paths := config.GetPaths()
			if cfg, err := config.LoadConfig(paths); err == nil {
				config.ApplyConfigPaths(paths, cfg, runtime.GOOS)
			} else {
				fmt.Fprintf(
					cmd.ErrOrStderr(),
					"Warning: could not parse %s (%v); using defaults\n",
					paths.ConfigFile,
					err,
				)
			}
			return rctcfg.SyncConfigs(paths, rootDir, runtime.GOOS, cmd.OutOrStdout())
		},
	}

	cfgCmd.AddCommand(syncCmd)
	rootCmd.AddCommand(lintCmd, buildCmd, cfgCmd)
	return rootCmd
}
