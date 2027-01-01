package main

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

func renderCLISurface(root *cobra.Command) string {
	var cmds []*cobra.Command
	walkCobraCommands(root, func(cmd *cobra.Command) {
		if cmd.Hidden {
			return
		}
		if cmd.Parent() != nil && cmd.Parent().Name() == "completion" {
			return
		}
		cmds = append(cmds, cmd)
	})
	sort.Slice(cmds, func(i, j int) bool {
		return cmds[i].CommandPath() < cmds[j].CommandPath()
	})

	var b strings.Builder
	for _, cmd := range cmds {
		fmt.Fprintf(&b, "cmd %s | use=%s | short=%s\n", cmd.CommandPath(), cmd.Use, cmd.Short)
		var flags []*pflag.Flag
		cmd.LocalFlags().VisitAll(func(f *pflag.Flag) {
			if f.Hidden || f.Name == "help" {
				return
			}
			flags = append(flags, f)
		})
		sort.Slice(flags, func(i, j int) bool {
			return flags[i].Name < flags[j].Name
		})
		for _, f := range flags {
			short := ""
			if f.Shorthand != "" {
				short = " -" + f.Shorthand
			}
			fmt.Fprintf(&b, "  flag --%s%s (%s, default=%s)\n", f.Name, short, f.Value.Type(), f.DefValue)
		}
	}
	return b.String()
}

func TestCLISurfaceGolden(t *testing.T) {
	t.Parallel()

	got := renderCLISurface(newRootCmd())
	goldenPath := filepath.Join(repoRootDir(t), "api", "cli.txt")

	if os.Getenv("UPDATE_CLI_GOLDEN") == "1" {
		if err := os.MkdirAll(filepath.Dir(goldenPath), 0o755); err != nil {
			t.Fatalf("mkdir %s: %v", filepath.Dir(goldenPath), err)
		}
		if err := os.WriteFile(goldenPath, []byte(got), 0o644); err != nil {
			t.Fatalf("write %s: %v", goldenPath, err)
		}
		return
	}

	raw, err := os.ReadFile(goldenPath)
	if err != nil {
		t.Fatalf("read %s: %v (run UPDATE_CLI_GOLDEN=1 go test ./cmd/rct -run TestCLISurfaceGolden)", goldenPath, err)
	}
	want := string(raw)
	if got != want {
		t.Fatalf(
			"CLI surface mismatch vs api/cli.txt.\n"+
				"If intentional, run UPDATE_CLI_GOLDEN=1 go test ./cmd/rct -run TestCLISurfaceGolden.\n"+
				"--- want ---\n%s\n--- got ---\n%s",
			want, got,
		)
	}
}
