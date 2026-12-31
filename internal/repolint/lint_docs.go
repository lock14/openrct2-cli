package repolint

import (
	"encoding/json"
	"fmt"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode"

	"github.com/lock14/openrct2-cli/internal/catalog"
	"github.com/lock14/openrct2-cli/internal/fsutil"
)

// MaxRootAgentsLines caps the line count of root AGENTS.md so always-on
// instructions stay lean.
const MaxRootAgentsLines = 150

// MaxScopedRuleBytes caps .agents/rules/*.md files below the 24,000-byte
// per-file truncation limit.
const MaxScopedRuleBytes = 24000

const forbiddenRepolintPkg = "github.com/lock14/openrct2-cli/internal/repolint"

var (
	decorativeEmojiRegex = regexp.MustCompile(
		`([\x{1F300}-\x{1FAFF}\x{26A1}\x{2705}\x{2728}\x{274C}]|:(?:white_check_mark|x):)`,
	)
	italicAsideRegex   = regexp.MustCompile(`(?i)(\*|_)\((?:note|tip|alternatively)\b`)
	boldTableCellRegex = regexp.MustCompile(`^\|\s*\*\*[^*]+\*\*\s*\|`)
	htmlCommentRegex   = regexp.MustCompile(`(?s)<!--.*?-->`)
	asciiArrowRegex    = regexp.MustCompile(`(<->|->|<-|=>)`)
	headingLinkRegex   = regexp.MustCompile(`\[([^\]]+)\]\([^)]+\)`)
)

// GitHubHeadingSlug computes the GitHub-flavored Markdown anchor slug for a
// heading.
func GitHubHeadingSlug(heading string) string {
	stripped := headingLinkRegex.ReplaceAllString(heading, "$1")
	s := strings.ToLower(strings.TrimSpace(stripped))
	var b strings.Builder
	for _, r := range s {
		switch {
		case unicode.IsLetter(r) || unicode.IsNumber(r) || r == '-' || r == '_':
			b.WriteRune(r)
		case r == ' ':
			b.WriteByte('-')
		}
	}
	return b.String()
}

func discoverDocFiles(rootDir string) []string {
	docFiles := []string{
		"README.md",
		"CONTRIBUTING.md",
		"AGENTS.md",
		"SECURITY.md",
		"llms.txt",
		filepath.Join(".github", "PULL_REQUEST_TEMPLATE.md"),
	}
	var discovered []string
	for _, pattern := range []string{
		filepath.Join(rootDir, "docs", "*.md"),
		filepath.Join(rootDir, ".agents", "rules", "*.md"),
		filepath.Join(rootDir, ".agents", "skills", "*", "SKILL.md"),
		filepath.Join(rootDir, "skills", "*", "SKILL.md"),
	} {
		matches, err := filepath.Glob(pattern)
		if err != nil {
			continue
		}
		for _, m := range matches {
			if rel, relErr := filepath.Rel(rootDir, m); relErr == nil {
				discovered = append(discovered, rel)
			}
		}
	}
	sort.Strings(discovered)
	return append(docFiles, discovered...)
}

func discoverYAMLFiles(rootDir string) []string {
	yamlFiles := []string{
		filepath.Join(".github", "dependabot.yml"),
		".goreleaser.yaml",
	}
	for _, pat := range []string{
		filepath.Join(rootDir, ".github", "ISSUE_TEMPLATE", "*.yml"),
		filepath.Join(rootDir, ".github", "workflows", "*.yml"),
	} {
		if matches, err := filepath.Glob(pat); err == nil {
			for _, m := range matches {
				if rel, relErr := filepath.Rel(rootDir, m); relErr == nil {
					yamlFiles = append(yamlFiles, rel)
				}
			}
		}
	}
	sort.Strings(yamlFiles)
	return yamlFiles
}

func lintDocumentation(rootDir string, addErr issueReporter) {
	lintImportBoundaries(rootDir, addErr)
	for _, relYAML := range discoverYAMLFiles(rootDir) {
		lintYAMLFile(filepath.Join(rootDir, relYAML), addErr)
	}
	for _, relDoc := range discoverDocFiles(rootDir) {
		lintMarkdownDoc(rootDir, relDoc, addErr)
	}
}

func lintYAMLFile(path string, addErr issueReporter) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return
	}
	text := string(raw)
	where := filepath.ToSlash(path)
	if m := catalog.ScanPersonalPath(text); m != "" {
		addErr(where, "contains personal path %q", m)
	}
	if m := decorativeEmojiRegex.FindString(text); m != "" {
		addErr(where, "contains decorative emoji %q", m)
	}
}

type lineLinkRef struct {
	lineNum int
	target  string
}

func lintMarkdownDoc(rootDir, relDoc string, addErr issueReporter) {
	docPath := filepath.Join(rootDir, relDoc)
	raw, err := os.ReadFile(docPath)
	if err != nil {
		return
	}
	where := filepath.ToSlash(docPath)
	text := fsutil.NormalizeLF(string(raw))

	if m := catalog.ScanPersonalPath(text); m != "" {
		addErr(where, "contains personal path %q", m)
	}
	if m := decorativeEmojiRegex.FindString(text); m != "" {
		addErr(where, "contains decorative emoji %q", m)
	}

	slashRel := filepath.ToSlash(relDoc)
	isAgentDoc := strings.HasPrefix(slashRel, ".agents/") || strings.HasPrefix(slashRel, "skills/")
	isDocsPage := strings.HasPrefix(slashRel, "docs/")
	isUserFacingDoc := relDoc == "README.md" ||
		relDoc == "CONTRIBUTING.md" ||
		isDocsPage
	isStructuredDoc := isUserFacingDoc || relDoc == "AGENTS.md" || isAgentDoc

	lines := strings.Split(text, "\n")
	if relDoc == "AGENTS.md" {
		trimmedText := strings.TrimRight(text, "\n")
		lineCount := 0
		if trimmedText != "" {
			lineCount = strings.Count(trimmedText, "\n") + 1
		}
		if lineCount > MaxRootAgentsLines {
			addErr(
				where,
				"exceeds %d-line root AGENTS.md budget (%d lines); move domain detail to .agents/rules/",
				MaxRootAgentsLines, lineCount,
			)
		}
	}
	if strings.HasPrefix(slashRel, ".agents/rules/") && len(raw) > MaxScopedRuleBytes {
		addErr(
			where,
			"exceeds %d-byte scoped rule limit (%d bytes); split or tighten to prevent truncation",
			MaxScopedRuleBytes, len(raw),
		)
	}
	if isAgentDoc {
		lintAgentFrontmatter(where, slashRel, lines, addErr)
	}

	inFrontmatter := false
	inFence := false
	inHTMLComment := false
	fenceLang := ""
	fenceStart := 0
	var fenceBuf strings.Builder
	headingSlugs := make(map[string]bool)
	slugCounts := make(map[string]int)
	var links []lineLinkRef

	for idx, line := range lines {
		lineNum := idx + 1
		trimmed := strings.TrimSpace(line)
		if isAgentDoc && idx == 0 && trimmed == "---" {
			inFrontmatter = true
			continue
		}
		if inFrontmatter {
			if trimmed == "---" {
				inFrontmatter = false
			}
			continue
		}
		if after, isFence := strings.CutPrefix(trimmed, "```"); isFence {
			if !inFence {
				inFence = true
				fenceLang = strings.ToLower(strings.TrimSpace(after))
				fenceStart = lineNum
				fenceBuf.Reset()
			} else {
				if fenceLang == "json" && isStructuredDoc && !json.Valid([]byte(fenceBuf.String())) {
					addErr(where, "invalid JSON code block starting at line %d", fenceStart)
				}
				inFence = false
				fenceLang = ""
			}
			continue
		}
		if inFence {
			fenceBuf.WriteString(line)
			fenceBuf.WriteByte('\n')
			continue
		}

		if inHTMLComment {
			if endIdx := strings.Index(line, "-->"); endIdx >= 0 {
				inHTMLComment = false
				line = line[endIdx+3:]
				trimmed = strings.TrimSpace(line)
				if trimmed == "" {
					continue
				}
			} else {
				continue
			}
		}

		cleaned := htmlCommentRegex.ReplaceAllString(stripInlineCode(line), "")
		if startIdx := strings.Index(cleaned, "<!--"); startIdx >= 0 {
			inHTMLComment = true
			cleaned = cleaned[:startIdx]
			line = cleaned
			trimmed = strings.TrimSpace(line)
			if trimmed == "" {
				continue
			}
		}

		lintProseLine(where, line, cleaned, trimmed, lineNum, isUserFacingDoc, addErr)
		recordHeadingSlug(trimmed, headingSlugs, slugCounts)

		if isStructuredDoc {
			for _, target := range extractMarkdownLinkTargets(line) {
				links = append(links, lineLinkRef{lineNum: lineNum, target: target})
			}
		}
	}

	if inFence {
		addErr(where, "unclosed code fence starting at line %d", fenceStart)
	}

	if isStructuredDoc {
		docDir := filepath.Dir(docPath)
		for _, ref := range links {
			validateDocLink(where, docDir, ref, headingSlugs, addErr)
		}
	}
}

func lintProseLine(where, line, cleaned, trimmed string, lineNum int, checkTableBold bool, addErr issueReporter) {
	if trimmed == "---" {
		addErr(where, "contains horizontal rule divider '---' at line %d", lineNum)
	}
	if checkTableBold {
		if m := boldTableCellRegex.FindString(trimmed); m != "" {
			addErr(where, "contains bolded first-column table cell %q at line %d", strings.TrimSpace(m), lineNum)
		}
	}
	if m := findStackedFormatting(line); m != "" {
		addErr(where, "contains stacked formatting span %q at line %d", m, lineNum)
	}
	if m := italicAsideRegex.FindString(cleaned); m != "" {
		addErr(where, "contains italic parenthetical aside %q", m)
	}
	if m := asciiArrowRegex.FindString(cleaned); m != "" {
		addErr(where, "contains ASCII arrow %q at line %d", m, lineNum)
	}
}

func recordHeadingSlug(trimmed string, headingSlugs map[string]bool, slugCounts map[string]int) {
	if !strings.HasPrefix(trimmed, "#") {
		return
	}
	title := strings.TrimSpace(strings.TrimLeft(trimmed, "#"))
	baseSlug := GitHubHeadingSlug(title)
	if baseSlug == "" {
		return
	}
	cnt := slugCounts[baseSlug]
	slugCounts[baseSlug] = cnt + 1
	slug := baseSlug
	if cnt > 0 {
		slug = fmt.Sprintf("%s-%d", baseSlug, cnt)
	}
	headingSlugs[slug] = true
}

func validateDocLink(
	where, docDir string,
	ref lineLinkRef,
	headingSlugs map[string]bool,
	addErr issueReporter,
) {
	target := ref.target
	if anchor, ok := strings.CutPrefix(target, "#"); ok {
		if !headingSlugs[anchor] {
			addErr(where, "broken anchor link %q at line %d", target, ref.lineNum)
		}
		return
	}
	if strings.HasPrefix(target, "http://") ||
		strings.HasPrefix(target, "https://") ||
		strings.HasPrefix(target, "mailto:") {
		return
	}
	relTarget, _, _ := strings.Cut(target, "#")
	if relTarget == "" {
		return
	}
	if _, err := os.Stat(filepath.Join(docDir, filepath.FromSlash(relTarget))); err != nil {
		addErr(where, "broken relative file link %q at line %d", target, ref.lineNum)
	}
}

func findClosingBackticks(s string, tickCount int) int {
	for i := 0; i <= len(s)-tickCount; {
		if s[i] != '`' {
			i++
			continue
		}
		run := 0
		for i+run < len(s) && s[i+run] == '`' {
			run++
		}
		if run == tickCount {
			return i
		}
		i += run
	}
	return -1
}

func stripInlineCode(line string) string {
	var b strings.Builder
	b.Grow(len(line))
	for i := 0; i < len(line); {
		if line[i] == '`' {
			ticks := 0
			for i+ticks < len(line) && line[i+ticks] == '`' {
				ticks++
			}
			if closeIdx := findClosingBackticks(line[i+ticks:], ticks); closeIdx >= 0 {
				i += ticks + closeIdx + ticks
				continue
			}
			b.WriteString(line[i : i+ticks])
			i += ticks
			continue
		}
		b.WriteByte(line[i])
		i++
	}
	return b.String()
}

func findStackedFormatting(line string) string {
	for i := 0; i < len(line); {
		if line[i] == '`' {
			ticks := 0
			for i+ticks < len(line) && line[i+ticks] == '`' {
				ticks++
			}
			if closeRel := findClosingBackticks(line[i+ticks:], ticks); closeRel >= 0 {
				i += ticks + closeRel + ticks
				continue
			}
			i += ticks
			continue
		}
		if strings.HasPrefix(line[i:], "***") {
			if end := strings.Index(line[i+3:], "***"); end >= 0 {
				return line[i : i+3+end+3]
			}
		}
		if strings.HasPrefix(line[i:], "_**") {
			if end := strings.Index(line[i+3:], "**_"); end >= 0 {
				return line[i : i+3+end+3]
			}
		}
		if strings.HasPrefix(line[i:], "**") {
			if end := strings.Index(line[i+2:], "**"); end >= 0 {
				inner := line[i+2 : i+2+end]
				full := line[i : i+2+end+2]
				if strings.Contains(inner, "`") {
					return full
				}
				if strings.Contains(inner, "[") && strings.Contains(inner, "](") {
					return full
				}
				if (strings.HasPrefix(inner, "_") && strings.HasSuffix(inner, "_") && len(inner) > 2) ||
					(strings.HasPrefix(inner, "*") && strings.HasSuffix(inner, "*") && len(inner) > 2) {
					return full
				}
				i += 2 + end + 2
				continue
			}
		}
		if line[i] == '[' {
			if closeBracket := strings.IndexByte(line[i+1:], ']'); closeBracket >= 0 {
				afterBracket := i + 1 + closeBracket + 1
				if afterBracket < len(line) && line[afterBracket] == '(' {
					linkText := line[i+1 : i+1+closeBracket]
					if strings.Contains(linkText, "**") {
						if closeParen := strings.IndexByte(line[afterBracket+1:], ')'); closeParen >= 0 {
							return line[i : afterBracket+1+closeParen+1]
						}
					}
				}
			}
		}
		i++
	}
	return ""
}

func extractMarkdownLinkTargets(line string) []string {
	cleaned := stripInlineCode(line)
	var targets []string
	for pos := 0; pos < len(cleaned); {
		idx := strings.Index(cleaned[pos:], "](")
		if idx < 0 {
			break
		}
		start := pos + idx + 2
		depth := 1
		var raw strings.Builder
		j := start
		for j < len(cleaned) && depth > 0 {
			if cleaned[j] == '\\' && j+1 < len(cleaned) {
				raw.WriteByte(cleaned[j+1])
				j += 2
				continue
			}
			if cleaned[j] == '(' {
				depth++
				raw.WriteByte('(')
				j++
				continue
			}
			if cleaned[j] == ')' {
				depth--
				if depth == 0 {
					break
				}
				raw.WriteByte(')')
				j++
				continue
			}
			raw.WriteByte(cleaned[j])
			j++
		}
		if depth != 0 {
			break
		}
		target := strings.TrimSpace(raw.String())
		if fields := strings.Fields(target); len(fields) > 0 {
			target = fields[0]
		}
		target = strings.TrimPrefix(strings.TrimSuffix(target, ">"), "<")
		if target != "" {
			targets = append(targets, target)
		}
		pos = j + 1
	}
	return targets
}

func isQuotedYAMLString(s string) bool {
	if len(s) < 2 {
		return false
	}
	return (s[0] == '"' && s[len(s)-1] == '"') || (s[0] == '\'' && s[len(s)-1] == '\'')
}

func lintAgentFrontmatter(where, slashRel string, lines []string, addErr issueReporter) {
	if len(lines) == 0 || strings.TrimSpace(lines[0]) != "---" {
		addErr(where, "missing YAML frontmatter block")
		return
	}
	closeIdx := -1
	for i := 1; i < len(lines); i++ {
		if strings.TrimSpace(lines[i]) == "---" {
			closeIdx = i
			break
		}
	}
	if closeIdx < 0 {
		addErr(where, "unclosed YAML frontmatter block")
		return
	}

	rawFields := make(map[string]string)
	cleanFields := make(map[string]string)
	lastKey := ""
	for _, fmLine := range lines[1:closeIdx] {
		trimmed := strings.TrimSpace(fmLine)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		if (strings.HasPrefix(fmLine, " ") || strings.HasPrefix(fmLine, "\t")) && lastKey != "" {
			prev := cleanFields[lastKey]
			switch {
			case prev == ">-" || prev == ">" || prev == "|":
				cleanFields[lastKey] = trimmed
			case prev != "":
				cleanFields[lastKey] = prev + " " + trimmed
			default:
				cleanFields[lastKey] = trimmed
			}
			continue
		}
		colon := strings.IndexByte(fmLine, ':')
		if colon <= 0 {
			continue
		}
		key := strings.TrimSpace(fmLine[:colon])
		rawVal := strings.TrimSpace(fmLine[colon+1:])
		rawFields[key] = rawVal
		cleanFields[key] = strings.TrimSpace(strings.Trim(rawVal, `"'`))
		lastKey = key
	}

	isScalarPlaceholder := func(v string) bool {
		return v == "" || v == ">-" || v == ">" || v == "|"
	}

	if strings.HasPrefix(slashRel, ".agents/rules/") {
		trig := cleanFields["trigger"]
		switch trig {
		case "always_on", "model_decision", "glob", "manual":
		default:
			addErr(
				where,
				"invalid or missing frontmatter trigger %q (want always_on, model_decision, glob, or manual)",
				trig,
			)
		}
		if isScalarPlaceholder(cleanFields["description"]) {
			addErr(where, "missing frontmatter description")
		}
		if trig == "glob" {
			rawGlobs := rawFields["globs"]
			if rawGlobs == "" {
				rawGlobs = rawFields["glob"]
			}
			if strings.TrimSpace(strings.Trim(rawGlobs, `"'`)) == "" {
				addErr(where, "glob rule missing globs pattern")
			} else if strings.Contains(rawGlobs, "*") && !isQuotedYAMLString(rawGlobs) {
				addErr(where, "frontmatter globs containing '*' must be quoted")
			}
		}
	}

	if strings.HasPrefix(slashRel, ".agents/skills/") || strings.HasPrefix(slashRel, "skills/") {
		skillName := cleanFields["name"]
		if isScalarPlaceholder(skillName) {
			addErr(where, "missing frontmatter name")
		} else {
			if !catalog.IsValidID(skillName) {
				addErr(where, "invalid frontmatter skill name %q", skillName)
			}
			wantDir := filepath.Base(filepath.Dir(filepath.FromSlash(slashRel)))
			if skillName != wantDir {
				addErr(
					where,
					"frontmatter skill name %q must match parent directory %q",
					skillName, wantDir,
				)
			}
		}
		if isScalarPlaceholder(cleanFields["description"]) {
			addErr(where, "missing frontmatter description")
		}
	}
}

func lintImportBoundaries(rootDir string, addErr issueReporter) {
	fset := token.NewFileSet()
	scanDir := func(dir, label string) {
		goFiles, globErr := filepath.Glob(filepath.Join(dir, "*.go"))
		if globErr != nil {
			return
		}
		sort.Strings(goFiles)
		for _, goFile := range goFiles {
			f, parseErr := parser.ParseFile(fset, goFile, nil, parser.ImportsOnly)
			if parseErr != nil {
				continue
			}
			for _, imp := range f.Imports {
				impPath, unqErr := strconv.Unquote(imp.Path.Value)
				if unqErr != nil {
					impPath = strings.Trim(imp.Path.Value, `"`)
				}
				if impPath == forbiddenRepolintPkg || strings.HasPrefix(impPath, forbiddenRepolintPkg+"/") {
					addErr(
						filepath.ToSlash(goFile),
						"runtime package %s must not import internal/repolint",
						label,
					)
				}
			}
		}
	}

	internalDir := filepath.Join(rootDir, "internal")
	if entries, err := os.ReadDir(internalDir); err == nil {
		for _, entry := range entries {
			if !entry.IsDir() || entry.Name() == "repolint" {
				continue
			}
			scanDir(filepath.Join(internalDir, entry.Name()), "internal/"+entry.Name())
		}
	}
	scanDir(filepath.Join(rootDir, "cmd", "rct"), "cmd/rct")
}
