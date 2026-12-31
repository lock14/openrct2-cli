package main

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"

	"github.com/lock14/openrct2-cli/internal/config"
)

func walkCobraCommands(root *cobra.Command, fn func(cmd *cobra.Command)) {
	fn(root)
	for _, sub := range root.Commands() {
		if sub.Name() == "help" {
			continue
		}
		walkCobraCommands(sub, fn)
	}
}

func splitMarkdownProseAndTables(text string) (prose, tables string) {
	var proseBuf, tableBuf strings.Builder
	inFence := false
	for _, line := range strings.Split(text, "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "```") {
			inFence = !inFence
			continue
		}
		if inFence {
			continue
		}
		if strings.HasPrefix(trimmed, "|") {
			tableBuf.WriteString(line)
			tableBuf.WriteByte('\n')
		} else {
			proseBuf.WriteString(line)
			proseBuf.WriteByte('\n')
		}
	}
	return proseBuf.String(), tableBuf.String()
}

func isFlagIdentChar(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z') || (b >= '0' && b <= '9') || b == '-'
}

func containsFlagToken(text, tok string) bool {
	start := 0
	for {
		idx := strings.Index(text[start:], tok)
		if idx < 0 {
			return false
		}
		abs := start + idx
		beforeOK := abs == 0 || !isFlagIdentChar(text[abs-1])
		afterPos := abs + len(tok)
		afterOK := afterPos == len(text) || !isFlagIdentChar(text[afterPos])
		if beforeOK && afterOK {
			return true
		}
		start = abs + 1
	}
}

func containsCommandRef(text, cmdPath string) bool {
	if strings.Contains(text, cmdPath) {
		return true
	}
	parts := strings.Fields(cmdPath)
	if len(parts) < 2 {
		return false
	}
	parent := strings.Join(parts[:len(parts)-1], " ")
	leaf := parts[len(parts)-1]
	for _, line := range strings.Split(text, "\n") {
		if !strings.Contains(line, parent) {
			continue
		}
		if strings.Contains(line, "["+leaf+"]") ||
			strings.Contains(line, "["+leaf+"|") ||
			strings.Contains(line, "|"+leaf+"|") ||
			strings.Contains(line, "|"+leaf+"]") {
			return true
		}
	}
	return false
}

func repoRootDir(t *testing.T) string {
	t.Helper()
	return filepath.Join("..", "..")
}

func readUserGuidesProse(t *testing.T, rootDir string) string {
	t.Helper()
	guideFiles := []string{
		"README.md",
		filepath.Join("docs", "guide.md"),
		filepath.Join("docs", "customization.md"),
	}
	var combined strings.Builder
	for _, rel := range guideFiles {
		raw, err := os.ReadFile(filepath.Join(rootDir, rel))
		if err != nil {
			t.Fatalf("reading %s: %v", rel, err)
		}
		prose, _ := splitMarkdownProseAndTables(string(raw))
		combined.WriteString(prose)
		combined.WriteByte('\n')
	}
	return combined.String()
}

func TestUserDocsAndLLMsCLIParity(t *testing.T) {
	t.Parallel()

	rootDir := repoRootDir(t)
	guidesProse := readUserGuidesProse(t, rootDir)

	refRaw, err := os.ReadFile(filepath.Join(rootDir, "docs", "reference.md"))
	if err != nil {
		t.Fatalf("reading docs/reference.md: %v", err)
	}
	llmsRaw, err := os.ReadFile(filepath.Join(rootDir, "llms.txt"))
	if err != nil {
		t.Fatalf("reading llms.txt: %v", err)
	}

	_, refTables := splitMarkdownProseAndTables(string(refRaw))
	llmsText := string(llmsRaw)

	rootCmd := newRootCmd()
	rootCmd.InitDefaultCompletionCmd()

	checkedCmds := 0
	checkedFlags := 0
	walkCobraCommands(rootCmd, func(cmd *cobra.Command) {
		if cmd.Hidden {
			return
		}
		if cmd.Parent() != nil && cmd.Parent().Name() == "completion" {
			return
		}

		cmdPath := cmd.CommandPath()
		checkedCmds++
		if !containsCommandRef(refTables, cmdPath) {
			t.Errorf("public command %q is missing from docs/reference.md tables", cmdPath)
		}
		if !containsCommandRef(llmsText, cmdPath) {
			t.Errorf("public command %q is missing from llms.txt", cmdPath)
		}

		cmd.Flags().VisitAll(func(f *pflag.Flag) {
			if f.Hidden || f.Name == "help" {
				return
			}
			checkedFlags++
			longFlag := "--" + f.Name
			if !containsFlagToken(guidesProse, longFlag) {
				t.Errorf("public flag %s (on %q) is missing from user guide prose", longFlag, cmdPath)
			}
			if !containsFlagToken(refTables, longFlag) {
				t.Errorf("public flag %s (on %q) is missing from docs/reference.md tables", longFlag, cmdPath)
			}
			if !containsFlagToken(llmsText, longFlag) {
				t.Errorf("public flag %s (on %q) is missing from llms.txt", longFlag, cmdPath)
			}
			if f.Shorthand != "" {
				shortFlag := "-" + f.Shorthand
				if !containsFlagToken(guidesProse, shortFlag) {
					t.Errorf("public shorthand flag %s (on %q) is missing from user guide prose", shortFlag, cmdPath)
				}
				if !containsFlagToken(refTables, shortFlag) {
					t.Errorf(
						"public shorthand flag %s (on %q) is missing from docs/reference.md tables",
						shortFlag, cmdPath,
					)
				}
				if !containsFlagToken(llmsText, shortFlag) {
					t.Errorf("public shorthand flag %s (on %q) is missing from llms.txt", shortFlag, cmdPath)
				}
			}
		})
	})

	if checkedCmds < 15 {
		t.Fatalf("expected at least 15 public commands, checked %d", checkedCmds)
	}
	if checkedFlags < 15 {
		t.Fatalf("expected at least 15 public flag bindings, checked %d", checkedFlags)
	}
}

func TestUserDocsExcludeHiddenMaintainerCommands(t *testing.T) {
	t.Parallel()

	rootDir := repoRootDir(t)
	userDocs := []string{"README.md", filepath.Join("skills", "openrct2-cli", "SKILL.md")}
	if matches, err := filepath.Glob(filepath.Join(rootDir, "docs", "*.md")); err == nil {
		for _, m := range matches {
			if rel, relErr := filepath.Rel(rootDir, m); relErr == nil {
				userDocs = append(userDocs, filepath.ToSlash(rel))
			}
		}
	}

	rootCmd := newRootCmd()
	hiddenCount := 0
	walkCobraCommands(rootCmd, func(cmd *cobra.Command) {
		if cmd.Hidden {
			hiddenCount++
		}
	})
	if hiddenCount != 0 {
		t.Fatalf("expected 0 hidden maintainer commands in cmd/rct, found %d", hiddenCount)
	}

	forbidden := []string{"rct-dev", "addons build", "config sync"}
	for _, relDoc := range userDocs {
		raw, err := os.ReadFile(filepath.Join(rootDir, filepath.FromSlash(relDoc)))
		if err != nil {
			t.Fatalf("reading %s: %v", relDoc, err)
		}
		text := string(raw)
		for _, tok := range forbidden {
			if strings.Contains(text, tok) {
				t.Errorf("maintainer command %q must not appear in player-only %s", tok, relDoc)
			}
		}
	}
}

func TestUserDocsConfigKeysParity(t *testing.T) {
	t.Parallel()

	rootDir := repoRootDir(t)
	guidesProse := readUserGuidesProse(t, rootDir)

	refRaw, err := os.ReadFile(filepath.Join(rootDir, "docs", "reference.md"))
	if err != nil {
		t.Fatalf("reading docs/reference.md: %v", err)
	}
	llmsRaw, err := os.ReadFile(filepath.Join(rootDir, "llms.txt"))
	if err != nil {
		t.Fatalf("reading llms.txt: %v", err)
	}

	_, refTables := splitMarkdownProseAndTables(string(refRaw))
	llmsText := string(llmsRaw)

	cfgType := reflect.TypeOf(config.AppConfig{})
	keyCount := 0
	for i := 0; i < cfgType.NumField(); i++ {
		tag := cfgType.Field(i).Tag.Get("json")
		if tag == "" || tag == "-" {
			continue
		}
		key, _, _ := strings.Cut(tag, ",")
		if key == "" {
			continue
		}
		keyCount++
		backticked := "`" + key + "`"
		if !strings.Contains(guidesProse, backticked) {
			t.Errorf("config.json key %s is missing from user guide prose", backticked)
		}
		if !strings.Contains(refTables, backticked) {
			t.Errorf("config.json key %s is missing from docs/reference.md tables", backticked)
		}
		if !strings.Contains(llmsText, backticked) {
			t.Errorf("config.json key %s is missing from llms.txt", backticked)
		}
	}
	if keyCount == 0 {
		t.Fatal("expected non-zero JSON keys on config.AppConfig")
	}
}

func TestDocParityHelpersCanary(t *testing.T) {
	t.Parallel()

	if containsFlagToken("use --json-pretty for output", "--json") {
		t.Fatal("containsFlagToken must reject partial prefix match --json inside --json-pretty")
	}
	if !containsFlagToken("use --json for output", "--json") {
		t.Fatal("containsFlagToken must match standalone --json")
	}
	if !containsFlagToken("pass -v to print version", "-v") {
		t.Fatal("containsFlagToken must match standalone -v")
	}
	if containsFlagToken("pass -verbose mode", "-v") {
		t.Fatal("containsFlagToken must reject partial prefix match -v inside -verbose")
	}

	if !containsCommandRef("rct config show", "rct config show") {
		t.Fatal("containsCommandRef must match direct command path")
	}
	if !containsCommandRef("rct config [show|get]", "rct config show") {
		t.Fatal("containsCommandRef must match bracketed alternative")
	}
	if containsCommandRef("rct config [show|get]", "rct config reset") {
		t.Fatal("containsCommandRef must reject missing command")
	}

	sample := strings.Join([]string{
		"Intro prose.",
		"```",
		"| fenced | row |",
		"```",
		"| col1 | col2 |",
	}, "\n")
	prose, tables := splitMarkdownProseAndTables(sample)
	if !strings.Contains(prose, "Intro prose.") || strings.Contains(prose, "col1") {
		t.Fatalf("unexpected prose split: %q", prose)
	}
	if !strings.Contains(tables, "col1") || strings.Contains(tables, "fenced") {
		t.Fatalf("unexpected tables split: %q", tables)
	}
}
