package app_test

// A known error class of edd-rename (the review of U2): a use case named a record it read from the store with
// review.ResultPath, which is always edd/review-results, so a record of the legacy odd/review-results was reported under
// a path where no file is. A record the store reads is named with Results.Path; review.ResultPath is left only where a
// use case names a file it writes, which Create puts in edd.
//
// Two checks hold it. The first counts the calls, file by file, so a new call of review.ResultPath fails there. The
// second reads the syntax: a refusal of Create because the name is taken may be one of the legacy folder, so it must not
// name its file with review.ResultPath, neither by a call nor by a variable that holds one (assigned or declared from a
// call, or from such a variable, at any number of hops), as verify.go once did with verdictPath. A refusal is the body
// of a case or an if whose condition holds errors.Is(x, ErrExists) (ErrExists bare or qualified, alone or inside a
// larger condition), and, for an if on !errors.Is(x, ErrExists), its else and the statements after it in its block.
// Names are matched by identifier, not by scope: a variable that shadows a tainted name is tainted too.

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestOnlyTheWritesNameTheirRecordWithResultPath(t *testing.T) {
	// The writes: the file each of them names is the one it creates in edd.
	allowed := map[string]int{
		"exempt.go":     1, // the exemption Exempt stores
		"recordrole.go": 1, // the role record storeRole stores
		"service.go":    2, // the result Record stores, and the refusal of its Create
		"sweep.go":      1, // the sweep record Sweep stores
		"verify.go":     1, // the verdict Verify stores
	}
	for _, file := range sources(t) {
		data, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		if got := strings.Count(string(data), "review.ResultPath("); got != allowed[file] {
			t.Errorf("%s calls review.ResultPath %d times, want %d: a record the store reads is named with Results.Path, which names the folder that holds it", file, got, allowed[file])
		}
	}
}

func TestARefusalOfATakenNameDoesNotNameItsFileWithResultPath(t *testing.T) {
	fset := token.NewFileSet()
	for _, file := range sources(t) {
		f, err := parser.ParseFile(fset, file, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, decl := range f.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Body == nil {
				continue
			}
			for _, pos := range resultPathInExistsBranches(fn.Body) {
				t.Errorf("%s: a branch on ErrExists names its file with review.ResultPath, which is always edd; the name taken may be of the legacy folder: use Results.Path", fset.Position(pos))
			}
		}
	}
}

// TestTheRefusalCheckSeesEachShape proves the second check line by line: each line marked "want" must be found and no
// other.
func TestTheRefusalCheckSeesEachShape(t *testing.T) {
	const src = `package app
func f() error {
	p := review.ResultPath(feature, name)
	var q = review.ResultPath(feature, name)
	r := q
	switch err := create(); {
	case errors.Is(err, ErrExists):
		return fmt.Errorf("%w: %s", ErrAlreadyVerified, p) // want
	case err != nil:
		return fmt.Errorf("store %s: %w", p, err)
	}
	if errors.Is(err, ErrExists) {
		return fmt.Errorf("taken %s", review.ResultPath(feature, name)) // want
	}
	if err != nil && errors.Is(err, app.ErrExists) {
		return fmt.Errorf("taken %s", q) // want
	}
	if !errors.Is(err, ErrExists) {
		return fmt.Errorf("store %s: %w", p, err)
	}
	return fmt.Errorf("taken %s", r) // want
}`
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "src.go", src, 0)
	if err != nil {
		t.Fatal(err)
	}
	var want []int
	for i, line := range strings.Split(src, "\n") {
		if strings.HasSuffix(line, "// want") {
			want = append(want, i+1)
		}
	}
	var got []int
	for _, pos := range resultPathInExistsBranches(f.Decls[0].(*ast.FuncDecl).Body) {
		got = append(got, fset.Position(pos).Line)
	}
	if !slices.Equal(got, want) {
		t.Fatalf("found uses of review.ResultPath in ErrExists branches on lines %v, want %v", got, want)
	}
}

// sources is the Go files of the package, its tests left out.
func sources(t *testing.T) []string {
	t.Helper()
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, file := range files {
		if !strings.HasSuffix(file, "_test.go") {
			out = append(out, file)
		}
	}
	return out
}

// resultPathInExistsBranches is the position of each call of review.ResultPath, and of each use of a variable of body
// that holds one, inside a refusal of a taken name (see the comment at the top of the file), in source order.
func resultPathInExistsBranches(body *ast.BlockStmt) []token.Pos {
	tainted := taintedNames(body)
	seen := map[token.Pos]bool{}
	var found []token.Pos
	mark := func(nodes ...ast.Node) {
		for _, node := range nodes {
			if node == nil {
				continue
			}
			ast.Inspect(node, func(n ast.Node) bool {
				switch x := n.(type) {
				case *ast.SelectorExpr:
					ast.Inspect(x.X, func(m ast.Node) bool { return markUse(m, tainted, seen, &found) })
					return false // the selected name, as in v.field, is not the variable
				default:
					return markUse(n, tainted, seen, &found)
				}
			})
		}
	}
	var walkList func(stmts []ast.Stmt)
	walkList = func(stmts []ast.Stmt) {
		for i, stmt := range stmts {
			if ifs, ok := stmt.(*ast.IfStmt); ok {
				positive, negated := existsTests(ifs.Cond)
				if positive {
					mark(ifs.Body)
				}
				if negated {
					if ifs.Else != nil {
						mark(ifs.Else)
					}
					for _, rest := range stmts[i+1:] {
						mark(rest)
					}
				}
			}
			if cc, ok := stmt.(*ast.CaseClause); ok {
				for _, cond := range cc.List {
					if positive, _ := existsTests(cond); positive {
						for _, s := range cc.Body {
							mark(s)
						}
						break
					}
				}
			}
		}
	}
	ast.Inspect(body, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.BlockStmt:
			walkList(x.List)
		case *ast.CaseClause:
			walkList([]ast.Stmt{x})
			walkList(x.Body)
		case *ast.CommClause:
			walkList(x.Body)
		}
		return true
	})
	slices.Sort(found)
	return found
}

// markUse records n when it is a call of review.ResultPath or a tainted name, once per position.
func markUse(n ast.Node, tainted map[string]bool, seen map[token.Pos]bool, found *[]token.Pos) bool {
	var pos token.Pos
	switch x := n.(type) {
	case *ast.CallExpr:
		if isResultPathCall(x) {
			pos = x.Pos()
		}
	case *ast.Ident:
		if tainted[x.Name] {
			pos = x.Pos()
		}
	}
	if pos.IsValid() && !seen[pos] {
		seen[pos] = true
		*found = append(*found, pos)
	}
	return true
}

// taintedNames is the names of body that hold a review.ResultPath, assigned or declared from a call or from another
// such name, to a fixed point.
func taintedNames(body *ast.BlockStmt) map[string]bool {
	tainted := map[string]bool{}
	holds := func(e ast.Expr) bool {
		if isResultPathCall(e) {
			return true
		}
		id, ok := e.(*ast.Ident)
		return ok && tainted[id.Name]
	}
	for changed := true; changed; {
		changed = false
		taint := func(lhs ast.Expr, rhs ast.Expr) {
			if id, ok := lhs.(*ast.Ident); ok && id.Name != "_" && !tainted[id.Name] && holds(rhs) {
				tainted[id.Name] = true
				changed = true
			}
		}
		ast.Inspect(body, func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.AssignStmt:
				for i, rhs := range x.Rhs {
					if i < len(x.Lhs) && len(x.Lhs) == len(x.Rhs) {
						taint(x.Lhs[i], rhs)
					}
				}
			case *ast.ValueSpec:
				for i, value := range x.Values {
					if i < len(x.Names) && len(x.Names) == len(x.Values) {
						taint(x.Names[i], value)
					}
				}
			}
			return true
		})
	}
	return tainted
}

func isResultPathCall(e ast.Expr) bool {
	call, ok := e.(*ast.CallExpr)
	if !ok {
		return false
	}
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	pkg, ok := sel.X.(*ast.Ident)
	return ok && pkg.Name == "review" && sel.Sel.Name == "ResultPath"
}

// existsTests says whether cond holds errors.Is(x, ErrExists) as it is (positive) and under a ! (negated).
func existsTests(cond ast.Expr) (positive, negated bool) {
	ast.Inspect(cond, func(n ast.Node) bool {
		if u, ok := n.(*ast.UnaryExpr); ok && u.Op == token.NOT && isExistsTest(ast.Unparen(u.X)) {
			negated = true
			return false
		}
		if e, ok := n.(ast.Expr); ok && isExistsTest(e) {
			positive = true
			return false
		}
		return true
	})
	return positive, negated
}

// isExistsTest is errors.Is(x, ErrExists), the target bare or qualified (pkg.ErrExists).
func isExistsTest(e ast.Expr) bool {
	call, ok := e.(*ast.CallExpr)
	if !ok || len(call.Args) != 2 {
		return false
	}
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	pkg, ok := sel.X.(*ast.Ident)
	if !ok || pkg.Name != "errors" || sel.Sel.Name != "Is" {
		return false
	}
	switch target := call.Args[1].(type) {
	case *ast.Ident:
		return target.Name == "ErrExists"
	case *ast.SelectorExpr:
		return target.Sel.Name == "ErrExists"
	}
	return false
}
