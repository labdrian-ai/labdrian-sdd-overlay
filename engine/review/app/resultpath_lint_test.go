package app_test

// A known error class of edd-rename (the review of U2): a use case named a record it read from the store with
// review.ResultPath, which is always edd/review-results, so a record of the legacy odd/review-results was reported under
// a path where no file is. A record the store reads is named with Results.Path; review.ResultPath is left only where a
// use case names a file it wrote, which Create puts in edd.
//
// Two checks hold it. The first counts the calls, file by file, so a new call of review.ResultPath fails there. The
// second is the rule for refusals of a taken name, which may be of the legacy folder: a function that mentions ErrExists
// (bare or qualified, anywhere in its body, closures included) calls review.ResultPath nowhere, so every file it names,
// in any branch and through any variable, is named by the store. The rule is by function, not by branch, so no shape of
// condition or of assignment escapes it. What it does not see is a path that another function computed and passed in;
// the first check keeps the calls to the writes it lists.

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
	// The writes: the file each of them names is the one it created in edd.
	allowed := map[string]int{
		"exempt.go":     1, // the exemption Exempt stores
		"recordrole.go": 1, // the role record storeRole stores
		"service.go":    1, // the result Record stores
		"sweep.go":      1, // the sweep record Sweep stores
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

func TestAFunctionThatMeetsATakenNameNamesNoFileWithResultPath(t *testing.T) {
	fset := token.NewFileSet()
	for _, file := range sources(t) {
		f, err := parser.ParseFile(fset, file, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, pos := range resultPathBesideErrExists(f) {
			t.Errorf("%s: a function that meets ErrExists calls review.ResultPath, which is always edd; the name taken may be of the legacy folder: use Results.Path", fset.Position(pos))
		}
	}
}

// TestTheTakenNameRuleSeesEachFunction proves the second check line by line: each line marked "want" must be found and
// no other.
func TestTheTakenNameRuleSeesEachFunction(t *testing.T) {
	const src = `package app
func refuses() error {
	p := review.ResultPath(feature, name) // want
	if err := create(); err == nil {
	} else if errors.Is(err, ErrExists) {
		return fmt.Errorf("taken %s", p)
	}
	return nil
}
func qualified() error {
	go func() { _ = review.ResultPath(feature, name) }() // want
	return app.ErrExists
}
func negated() error {
	switch err := create(); {
	case !errors.Is(err, ErrExists):
		return err
	}
	return fmt.Errorf("taken %s", review.ResultPath(feature, name)) // want
}
func writes() string {
	return review.ResultPath(feature, name)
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
	for _, pos := range resultPathBesideErrExists(f) {
		got = append(got, fset.Position(pos).Line)
	}
	if !slices.Equal(got, want) {
		t.Fatalf("found calls of review.ResultPath beside ErrExists on lines %v, want %v", got, want)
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

// resultPathBesideErrExists is the position of each call of review.ResultPath in a function declaration of f whose body
// mentions ErrExists, in source order.
func resultPathBesideErrExists(f *ast.File) []token.Pos {
	var found []token.Pos
	for _, decl := range f.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Body == nil || !mentionsErrExists(fn.Body) {
			continue
		}
		ast.Inspect(fn.Body, func(n ast.Node) bool {
			if call, ok := n.(*ast.CallExpr); ok && isResultPathCall(call) {
				found = append(found, call.Pos())
			}
			return true
		})
	}
	return found
}

// mentionsErrExists says whether body names ErrExists, bare or as the selected name of a qualified identifier.
func mentionsErrExists(body *ast.BlockStmt) bool {
	found := false
	ast.Inspect(body, func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok && id.Name == "ErrExists" {
			found = true
		}
		return !found
	})
	return found
}

func isResultPathCall(call *ast.CallExpr) bool {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	pkg, ok := sel.X.(*ast.Ident)
	return ok && pkg.Name == "review" && sel.Sel.Name == "ResultPath"
}
