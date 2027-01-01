package repolint

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strconv"
	"strings"
)

type testIgnoreEntry struct {
	line   int
	rule   string
	reason string
}

// lintTestHygiene scans all *_test.go files under rootDir (skipping hidden
// directories such as .git and .jj, and testdata) and reports test-hygiene
// rule violations via addErr.
func lintTestHygiene(rootDir string, addErr issueReporter) {
	fset := token.NewFileSet()
	_ = filepath.WalkDir(rootDir, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return nil
		}
		if d.IsDir() {
			name := d.Name()
			if path != rootDir && (strings.HasPrefix(name, ".") || name == "testdata") {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(d.Name(), "_test.go") {
			return nil
		}
		file, parseErr := parser.ParseFile(fset, path, nil, parser.ParseComments)
		if parseErr != nil {
			return nil
		}
		where := filepath.ToSlash(path)
		lintTestFile(fset, where, file, addErr)
		return nil
	})
}

func lintTestFile(
	fset *token.FileSet,
	where string,
	file *ast.File,
	addErr issueReporter,
) {
	ignores := parseTestIgnores(fset, file.Comments, where, addErr)
	isIgnored := func(line int, rule string) bool {
		for _, ig := range ignores {
			if ig.rule == rule && (ig.line == line || ig.line == line-1) {
				return true
			}
		}
		return false
	}
	report := func(pos token.Pos, rule, msg string) {
		line := fset.Position(pos).Line
		if isIgnored(line, rule) {
			return
		}
		addErr(where, "line %d: [%s] %s", line, rule, msg)
	}

	helpers := make(map[string]*ast.BlockStmt)
	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Recv != nil || fn.Body == nil {
			continue
		}
		helpers[fn.Name.Name] = fn.Body
	}

	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Body == nil {
			continue
		}
		name := fn.Name.Name

		if strings.HasPrefix(name, "Example") {
			lines, hasOut := exampleOutputLines(fset, fn, file.Comments)
			if !hasOut {
				msg := fmt.Sprintf("%s is missing a // Output: or // Unordered output: comment", name)
				report(fn.Pos(), "example-missing-output", msg)
			} else {
				checkExampleOpaqueOutput(fn, lines, report)
			}
			continue
		}

		if strings.HasPrefix(name, "Test") && name != "TestMain" {
			if !bodyHasAssertion(fn.Body, helpers, make(map[string]bool)) {
				msg := fmt.Sprintf("%s has no assertion, subtest, or failure call", name)
				report(fn.Pos(), "no-assertions", msg)
			}
			checkEmptySubtests(fn.Body, helpers, report)
			checkUnusedTableFields(fn, report)
		}

		checkDiscardedRecover(fn.Body, report)
		checkCrashOnlyFuzz(fn.Body, helpers, report)
		checkFuzzEarlyReturnBeforeAssert(fn.Body, report)
		checkSliceLenAfterVariadic(fn.Body, report)
		checkUncheckedMapLookupInAssert(fn.Body, report)
	}
}

func parseTestIgnores(
	fset *token.FileSet,
	groups []*ast.CommentGroup,
	where string,
	addErr issueReporter,
) []testIgnoreEntry {
	var out []testIgnoreEntry
	const prefix = "testlint:ignore"
	for _, cg := range groups {
		for _, c := range cg.List {
			if !strings.HasPrefix(c.Text, "//") {
				continue
			}
			text := strings.TrimSpace(strings.TrimPrefix(c.Text, "//"))
			if !strings.HasPrefix(text, prefix) {
				continue
			}
			line := fset.Position(c.Pos()).Line
			rest := strings.TrimSpace(strings.TrimPrefix(text, prefix))
			rule, reason, ok := strings.Cut(rest, ":")
			rule = strings.TrimSpace(rule)
			reason = strings.TrimSpace(reason)
			if !ok || rule == "" || reason == "" {
				addErr(where, "line %d: [invalid-ignore] testlint:ignore must specify '<rule>: <reason>'", line)
				continue
			}
			out = append(out, testIgnoreEntry{line: line, rule: rule, reason: reason})
		}
	}
	return out
}

type exampleOutputLine struct {
	pos  token.Pos
	text string
}

func exampleOutputLines(fset *token.FileSet, fn *ast.FuncDecl, groups []*ast.CommentGroup) ([]exampleOutputLine, bool) {
	start := fset.Position(fn.Body.Lbrace).Offset
	end := fset.Position(fn.Body.Rbrace).Offset
	for _, cg := range groups {
		for i, c := range cg.List {
			off := fset.Position(c.Pos()).Offset
			if off < start || off > end {
				continue
			}
			txt := strings.TrimSpace(strings.TrimPrefix(c.Text, "//"))
			lower := strings.ToLower(txt)
			var inline string
			switch {
			case strings.HasPrefix(lower, "output:"):
				inline = strings.TrimSpace(txt[len("output:"):])
			case strings.HasPrefix(lower, "unordered output:"):
				inline = strings.TrimSpace(txt[len("unordered output:"):])
			default:
				continue
			}
			var lines []exampleOutputLine
			if inline != "" {
				lines = append(lines, exampleOutputLine{pos: c.Pos(), text: inline})
			}
			for _, next := range cg.List[i+1:] {
				nOff := fset.Position(next.Pos()).Offset
				if nOff > end {
					break
				}
				lineText := strings.TrimSpace(strings.TrimPrefix(next.Text, "//"))
				if lineText != "" {
					lines = append(lines, exampleOutputLine{pos: next.Pos(), text: lineText})
				}
			}
			return lines, true
		}
	}
	return nil, false
}

func checkExampleOpaqueOutput(fn *ast.FuncDecl, lines []exampleOutputLine, report func(token.Pos, string, string)) {
	for _, ln := range lines {
		toks := strings.Fields(ln.text)
		if len(toks) == 0 {
			continue
		}
		opaqueCount := 0
		for _, tok := range toks {
			if tok == "true" || tok == "false" || tok == "<nil>" {
				opaqueCount++
			}
		}
		labeled := strings.ContainsAny(ln.text, ":=") || strings.Contains(ln.text, "->")
		if opaqueCount == len(toks) || (opaqueCount >= 2 && !labeled) {
			msg := fmt.Sprintf(
				"%s has opaque output %q; print labeled values or resulting state verifiable by inspection",
				fn.Name.Name, ln.text,
			)
			report(ln.pos, "example-opaque-output", msg)
		}
	}

	ast.Inspect(fn.Body, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		sel, ok := call.Fun.(*ast.SelectorExpr)
		if !ok {
			return true
		}
		pkg, ok := sel.X.(*ast.Ident)
		if !ok || pkg.Name != "fmt" {
			return true
		}
		switch sel.Sel.Name {
		case "Print", "Println", "Printf":
		default:
			return true
		}
		hasBoolExpr := false
		hasLabel := false
		for _, arg := range call.Args {
			if isBoolBinaryExpr(arg) {
				hasBoolExpr = true
			}
			if lit, ok := arg.(*ast.BasicLit); ok && lit.Kind == token.STRING {
				if unq, err := strconv.Unquote(lit.Value); err == nil && hasASCIILetter(unq) {
					hasLabel = true
				}
			}
		}
		if hasBoolExpr && !hasLabel {
			msg := fmt.Sprintf("%s prints a raw boolean expression without a descriptive label", fn.Name.Name)
			report(call.Pos(), "example-opaque-output", msg)
		}
		return true
	})
}

func isBoolBinaryExpr(expr ast.Expr) bool {
	bin, ok := expr.(*ast.BinaryExpr)
	if !ok {
		return false
	}
	switch bin.Op {
	case token.EQL, token.NEQ, token.LSS, token.LEQ, token.GTR, token.GEQ, token.LAND, token.LOR:
		return true
	}
	return false
}

func hasASCIILetter(s string) bool {
	for i := range len(s) {
		c := s[i]
		if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') {
			return true
		}
	}
	return false
}

func isAssertionMethod(name string) bool {
	switch name {
	case "Error", "Errorf", "Fatal", "Fatalf", "Fail", "FailNow":
		return true
	}
	return false
}

func checkEmptySubtests(
	block *ast.BlockStmt,
	helpers map[string]*ast.BlockStmt,
	report func(token.Pos, string, string),
) {
	ast.Inspect(block, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		sel, ok := call.Fun.(*ast.SelectorExpr)
		if !ok || sel.Sel.Name != "Run" || len(call.Args) < 2 {
			return true
		}
		var body *ast.BlockStmt
		switch cb := call.Args[1].(type) {
		case *ast.FuncLit:
			body = cb.Body
		case *ast.Ident:
			body = helpers[cb.Name]
		}
		if body == nil {
			return true
		}
		if !bodyHasAssertion(body, helpers, make(map[string]bool)) {
			report(call.Pos(), "no-assertions", "t.Run subtest has no assertion or failure call")
		}
		return true
	})
}

func bodyHasAssertion(block *ast.BlockStmt, helpers map[string]*ast.BlockStmt, visited map[string]bool) bool {
	found := false
	ast.Inspect(block, func(n ast.Node) bool {
		if found {
			return false
		}
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		switch fun := call.Fun.(type) {
		case *ast.SelectorExpr:
			if fun.Sel.Name == "Run" {
				if len(call.Args) >= 2 {
					switch cb := call.Args[1].(type) {
					case *ast.FuncLit:
						if cb.Body != nil && bodyHasAssertion(cb.Body, helpers, visited) {
							found = true
						}
					case *ast.Ident:
						if body, ok := helpers[cb.Name]; ok && !visited[cb.Name] {
							visited[cb.Name] = true
							if bodyHasAssertion(body, helpers, visited) {
								found = true
							}
						}
					}
				}
				return false
			}
			if isAssertionMethod(fun.Sel.Name) {
				found = true
				return false
			}
		case *ast.Ident:
			name := fun.Name
			lower := strings.ToLower(name)
			if name == "panic" ||
				strings.HasPrefix(lower, "assert") ||
				strings.HasPrefix(lower, "check") ||
				strings.HasPrefix(lower, "verify") ||
				strings.HasPrefix(lower, "must") {
				found = true
				return false
			}
			if body, ok := helpers[name]; ok && !visited[name] {
				visited[name] = true
				if bodyHasAssertion(body, helpers, visited) {
					found = true
					return false
				}
			}
		}
		return true
	})
	return found
}

func stmtHasAssert(stmt ast.Stmt) bool {
	found := false
	ast.Inspect(stmt, func(n ast.Node) bool {
		if found {
			return false
		}
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		switch fun := call.Fun.(type) {
		case *ast.SelectorExpr:
			if isAssertionMethod(fun.Sel.Name) {
				found = true
				return false
			}
		case *ast.Ident:
			lower := strings.ToLower(fun.Name)
			if fun.Name == "panic" ||
				strings.HasPrefix(lower, "assert") ||
				strings.HasPrefix(lower, "check") ||
				strings.HasPrefix(lower, "verify") ||
				strings.HasPrefix(lower, "must") {
				found = true
				return false
			}
		}
		return true
	})
	return found
}

func checkDiscardedRecover(block *ast.BlockStmt, report func(token.Pos, string, string)) {
	ast.Inspect(block, func(n ast.Node) bool {
		switch stmt := n.(type) {
		case *ast.ExprStmt:
			if isRecoverCall(stmt.X) {
				report(stmt.Pos(), "discarded-recover", "bare recover() discards the panic value")
			}
		case *ast.AssignStmt:
			for i, rhs := range stmt.Rhs {
				if !isRecoverCall(rhs) {
					continue
				}
				if i < len(stmt.Lhs) {
					if id, ok := stmt.Lhs[i].(*ast.Ident); ok && id.Name == "_" {
						msg := "_ = recover() swallows panics without verifying a panic occurred"
						report(stmt.Pos(), "discarded-recover", msg)
					}
				}
			}
		}
		return true
	})
}

func isRecoverCall(expr ast.Expr) bool {
	call, ok := expr.(*ast.CallExpr)
	if !ok {
		return false
	}
	id, ok := call.Fun.(*ast.Ident)
	return ok && id.Name == "recover" && len(call.Args) == 0
}

func checkUnusedTableFields(fn *ast.FuncDecl, report func(token.Pos, string, string)) {
	selected := make(map[string]bool)
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		if sel, ok := n.(*ast.SelectorExpr); ok {
			selected[sel.Sel.Name] = true
		}
		return true
	})

	ast.Inspect(fn.Body, func(n ast.Node) bool {
		comp, ok := n.(*ast.CompositeLit)
		if !ok {
			return true
		}
		arr, ok := comp.Type.(*ast.ArrayType)
		if !ok || arr.Len != nil {
			return true
		}
		st, ok := arr.Elt.(*ast.StructType)
		if !ok || st.Fields == nil {
			return true
		}
		for _, field := range st.Fields.List {
			for _, name := range field.Names {
				if name.Name == "_" {
					continue
				}
				if !selected[name.Name] {
					msg := fmt.Sprintf("table struct field %q in %s is never read", name.Name, fn.Name.Name)
					report(name.Pos(), "unused-table-field", msg)
				}
			}
		}
		return true
	})
}

func checkCrashOnlyFuzz(
	block *ast.BlockStmt,
	helpers map[string]*ast.BlockStmt,
	report func(token.Pos, string, string),
) {
	ast.Inspect(block, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		sel, ok := call.Fun.(*ast.SelectorExpr)
		if !ok || sel.Sel.Name != "Fuzz" || len(call.Args) < 1 {
			return true
		}
		cb, ok := call.Args[0].(*ast.FuncLit)
		if !ok || cb.Body == nil {
			return true
		}
		blankT := false
		if cb.Type.Params != nil && len(cb.Type.Params.List) > 0 {
			first := cb.Type.Params.List[0]
			if len(first.Names) > 0 && first.Names[0].Name == "_" {
				blankT = true
			}
		}
		if blankT || !bodyHasAssertion(cb.Body, helpers, make(map[string]bool)) {
			report(call.Pos(), "crash-only-fuzz", "f.Fuzz callback has no assertions; assert output invariants")
		}
		return true
	})
}

func checkFuzzEarlyReturnBeforeAssert(block *ast.BlockStmt, report func(token.Pos, string, string)) {
	ast.Inspect(block, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		sel, ok := call.Fun.(*ast.SelectorExpr)
		if !ok || sel.Sel.Name != "Fuzz" || len(call.Args) < 1 {
			return true
		}
		cb, ok := call.Args[0].(*ast.FuncLit)
		if !ok || cb.Body == nil {
			return true
		}
		stmts := cb.Body.List
		for idx, st := range stmts {
			var loopBody *ast.BlockStmt
			switch s := st.(type) {
			case *ast.ForStmt:
				loopBody = s.Body
			case *ast.RangeStmt:
				loopBody = s.Body
			}
			if loopBody == nil || idx+1 >= len(stmts) {
				continue
			}
			hasPostAssert := false
			for _, after := range stmts[idx+1:] {
				if stmtHasAssert(after) {
					hasPostAssert = true
					break
				}
			}
			if !hasPostAssert {
				continue
			}
			ast.Inspect(loopBody, func(inner ast.Node) bool {
				if _, isLit := inner.(*ast.FuncLit); isLit {
					return false
				}
				if ret, isRet := inner.(*ast.ReturnStmt); isRet {
					msg := "return inside f.Fuzz loop skips post-loop assertions; use break or continue"
					report(ret.Pos(), "fuzz-early-return-before-assert", msg)
				}
				return true
			})
		}
		return true
	})
}

func checkSliceLenAfterVariadic(block *ast.BlockStmt, report func(token.Pos, string, string)) {
	ast.Inspect(block, func(n ast.Node) bool {
		b, ok := n.(*ast.BlockStmt)
		if !ok {
			return true
		}
		passedVariadic := make(map[string]bool)
		for _, st := range b.List {
			if assign, ok := st.(*ast.AssignStmt); ok {
				for _, lhs := range assign.Lhs {
					if id, ok := lhs.(*ast.Ident); ok {
						delete(passedVariadic, id.Name)
					}
				}
			}
			if stmtHasAssert(st) {
				ast.Inspect(st, func(inner ast.Node) bool {
					c, ok := inner.(*ast.CallExpr)
					if !ok {
						return true
					}
					if id, ok := c.Fun.(*ast.Ident); ok && id.Name == "len" && len(c.Args) == 1 {
						if arg, ok := c.Args[0].(*ast.Ident); ok && passedVariadic[arg.Name] {
							msg := fmt.Sprintf(
								"asserting len(%s) after passing %s... is tautological",
								arg.Name, arg.Name,
							)
							report(c.Pos(), "slice-len-after-variadic", msg)
						}
					}
					return true
				})
			}
			ast.Inspect(st, func(inner ast.Node) bool {
				c, ok := inner.(*ast.CallExpr)
				if !ok || !c.Ellipsis.IsValid() || len(c.Args) == 0 {
					return true
				}
				if id, ok := c.Fun.(*ast.Ident); ok && id.Name == "append" {
					return true
				}
				if id, ok := c.Args[len(c.Args)-1].(*ast.Ident); ok {
					passedVariadic[id.Name] = true
				}
				return true
			})
		}
		return true
	})
}

func checkUncheckedMapLookupInAssert(block *ast.BlockStmt, report func(token.Pos, string, string)) {
	localMaps := make(map[string]bool)
	ast.Inspect(block, func(n ast.Node) bool {
		assign, ok := n.(*ast.AssignStmt)
		if !ok {
			return true
		}
		for i, rhs := range assign.Rhs {
			if i >= len(assign.Lhs) {
				continue
			}
			lhs, ok := assign.Lhs[i].(*ast.Ident)
			if !ok {
				continue
			}
			if isMapExpr(rhs) {
				localMaps[lhs.Name] = true
			}
		}
		return true
	})
	if len(localMaps) == 0 {
		return
	}

	var walk func(n ast.Node, rangeVals map[string]bool)
	walk = func(n ast.Node, rangeVals map[string]bool) {
		if n == nil {
			return
		}
		switch node := n.(type) {
		case *ast.RangeStmt:
			next := make(map[string]bool, len(rangeVals)+1)
			for k, v := range rangeVals {
				next[k] = v
			}
			if valID, ok := node.Value.(*ast.Ident); ok {
				if xID, ok := node.X.(*ast.Ident); ok && localMaps[xID.Name] {
					next[valID.Name] = true
				}
			}
			walk(node.Body, next)
		case *ast.IfStmt:
			if node.Body != nil && blockHasAssert(node.Body) {
				checkUncheckedMapCmp(node.Cond, localMaps, rangeVals, report)
			}
			walk(node.Body, rangeVals)
			if node.Else != nil {
				walk(node.Else, rangeVals)
			}
		default:
			ast.Inspect(n, func(child ast.Node) bool {
				if child == n {
					return true
				}
				switch child.(type) {
				case *ast.RangeStmt, *ast.IfStmt:
					walk(child, rangeVals)
					return false
				}
				return true
			})
		}
	}
	walk(block, map[string]bool{})
}

func checkUncheckedMapCmp(
	cond ast.Expr,
	localMaps map[string]bool,
	rangeVals map[string]bool,
	report func(token.Pos, string, string),
) {
	ast.Inspect(cond, func(n ast.Node) bool {
		bin, ok := n.(*ast.BinaryExpr)
		if !ok || (bin.Op != token.EQL && bin.Op != token.NEQ) {
			return true
		}
		checkPair := func(lhs, rhs ast.Expr) {
			idx, ok := lhs.(*ast.IndexExpr)
			if !ok {
				return
			}
			mapID, ok := idx.X.(*ast.Ident)
			if !ok || !localMaps[mapID.Name] {
				return
			}
			valID, ok := rhs.(*ast.Ident)
			if !ok || !rangeVals[valID.Name] {
				return
			}
			msg := fmt.Sprintf(
				"direct map lookup %s[...] compared to range value %q can match missing keys; use comma-ok",
				mapID.Name, valID.Name,
			)
			report(idx.Pos(), "unchecked-map-lookup-in-assert", msg)
		}
		checkPair(bin.X, bin.Y)
		checkPair(bin.Y, bin.X)
		return true
	})
}

func blockHasAssert(block *ast.BlockStmt) bool {
	for _, st := range block.List {
		if stmtHasAssert(st) {
			return true
		}
	}
	return false
}

func isMapExpr(expr ast.Expr) bool {
	switch e := expr.(type) {
	case *ast.CompositeLit:
		_, ok := e.Type.(*ast.MapType)
		return ok
	case *ast.CallExpr:
		if id, ok := e.Fun.(*ast.Ident); ok && id.Name == "make" && len(e.Args) >= 1 {
			_, ok := e.Args[0].(*ast.MapType)
			return ok
		}
	}
	return false
}
