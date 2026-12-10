package runtime_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"testing"
)

// The names of the runtimes are the capability vocabulary's, and the constants that carry them
// live in runtime/core, where target_vocabulary_test.go reads every one of them. This package
// holds the adapters, so it declares no Target constant: one declared here would be a runtime named
// outside the vocabulary and outside the scan; this test is the guard on that side. That the scan
// sees a constant when there is one is TestTheTargetConstantScanOfTheAdaptersSeesWhatItShould.

// targetConstantsDeclared names every constant of type core.Target that file declares.
func targetConstantsDeclared(file *ast.File) []string {
	var names []string
	for _, decl := range file.Decls {
		gen, ok := decl.(*ast.GenDecl)
		if !ok || gen.Tok != token.CONST {
			continue
		}
		for _, spec := range gen.Specs {
			vs := spec.(*ast.ValueSpec)
			sel, ok := vs.Type.(*ast.SelectorExpr)
			if !ok || sel.Sel.Name != "Target" {
				continue
			}
			if pkg, ok := sel.X.(*ast.Ident); !ok || pkg.Name != "core" {
				continue
			}
			for _, name := range vs.Names {
				names = append(names, name.Name)
			}
		}
	}
	return names
}

func TestTheAdaptersDeclareNoTargetConstant(t *testing.T) {
	fset := token.NewFileSet()
	files := nonTestGoFiles(t, ".")
	if len(files) == 0 {
		t.Fatal("the scan found no file of the adapters: it is broken")
	}
	for _, path := range files {
		file, err := parser.ParseFile(fset, path, nil, parser.SkipObjectResolution)
		if err != nil {
			t.Fatalf("parse %s: %v", path, err)
		}
		for _, name := range targetConstantsDeclared(file) {
			t.Errorf("%s: %s is a Target constant of the adapters: a runtime is named from the capability vocabulary in runtime/core, where the scan of every Target constant reads it", filepath.Base(path), name)
		}
	}
}

// The scan reads what it should: a constant of type core.Target under any name, alone or in a
// group, and nothing else.
func TestTheTargetConstantScanOfTheAdaptersSeesWhatItShould(t *testing.T) {
	const src = `package runtime
const TargetSolo core.Target = "x"
const (
	TargetGrouped, TargetPair core.Target = "y", "z"
	NotATarget string = "s"
	OtherPackage other.Target = "o"
	OtherType core.CapabilityStatus = "c"
	Untyped = "u"
)
`
	file, err := parser.ParseFile(token.NewFileSet(), "scan.go", src, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	got := targetConstantsDeclared(file)
	want := []string{"TargetSolo", "TargetGrouped", "TargetPair"}
	if len(got) != len(want) {
		t.Fatalf("scan found %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("scan found %v, want %v", got, want)
		}
	}
}
