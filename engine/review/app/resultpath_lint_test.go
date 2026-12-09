package app_test

// A known error class of edd-rename (the review of U2): a use case named a record it read from the store with
// review.ResultPath, which is always edd/review-results, so a record of the legacy odd/review-results was reported under
// a path where no file is. A record the store reads is named with Results.Path; review.ResultPath is left only where a
// use case names a file it writes, which Create puts in edd.
//
// Two checks hold it. The first counts the calls, file by file, so a new call of review.ResultPath fails there. The
// second reads the syntax: a refusal of Create because the name is taken (a branch on ErrExists) may be one of the
// legacy folder, so it must not name its file with review.ResultPath, neither by a call nor by a variable assigned from
// one, as verify.go once did with verdictPath.

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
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

// TestTheRefusalCheckSeesAReusedVariable proves the second check on the shape verify.go once had.
func TestTheRefusalCheckSeesAReusedVariable(t *testing.T) {
	const src = `package app
func f() error {
	p := review.ResultPath(feature, name)
	switch err := create(); {
	case errors.Is(err, ErrExists):
		return fmt.Errorf("%w: %s", ErrAlreadyVerified, p)
	}
	if errors.Is(err, ErrExists) {
		return fmt.Errorf("taken %s", review.ResultPath(feature, name))
	}
	return nil
}`
	f, err := parser.ParseFile(token.NewFileSet(), "src.go", src, 0)
	if err != nil {
		t.Fatal(err)
	}
	body := f.Decls[0].(*ast.FuncDecl).Body
	if got := len(resultPathInExistsBranches(body)); got != 2 {
		t.Fatalf("found %d uses of review.ResultPath in ErrExists branches, want 2", got)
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
// assigned from one, inside a case clause or an if whose condition is errors.Is(..., ErrExists).
func resultPathInExistsBranches(body *ast.BlockStmt) []token.Pos {
	tainted := map[string]bool{}
	ast.Inspect(body, func(n ast.Node) bool {
		assign, ok := n.(*ast.AssignStmt)
		if !ok {
			return true
		}
		for i, rhs := range assign.Rhs {
			if isResultPathCall(rhs) && i < len(assign.Lhs) {
				if id, ok := assign.Lhs[i].(*ast.Ident); ok {
					tainted[id.Name] = true
				}
			}
		}
		return true
	})
	var found []token.Pos
	inspectBranch := func(stmts []ast.Stmt) {
		for _, stmt := range stmts {
			ast.Inspect(stmt, func(n ast.Node) bool {
				switch x := n.(type) {
				case *ast.CallExpr:
					if isResultPathCall(x) {
						found = append(found, x.Pos())
					}
				case *ast.Ident:
					if tainted[x.Name] {
						found = append(found, x.Pos())
					}
				}
				return true
			})
		}
	}
	ast.Inspect(body, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.CaseClause:
			for _, cond := range x.List {
				if isExistsTest(cond) {
					inspectBranch(x.Body)
					break
				}
			}
		case *ast.IfStmt:
			if isExistsTest(x.Cond) {
				inspectBranch(x.Body.List)
			}
		}
		return true
	})
	return found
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

// isExistsTest is errors.Is(x, ErrExists).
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
	target, ok := call.Args[1].(*ast.Ident)
	return ok && target.Name == "ErrExists"
}
