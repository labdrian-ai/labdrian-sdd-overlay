package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

var testModules = []Module{
	{Dir: "a"},
	{Dir: "b", Replaces: []string{"a"}},
	{Dir: "c"},
}

var testGraphs = map[string]Graph{
	"a": {".": {"lib"}, "lib": {"base"}, "base": nil, "other": nil},
	"b": {".": nil},
	"c": {".": nil},
}

func selection(p Plan, mod string) (Selection, bool) {
	for _, s := range p.Selections {
		if s.Module == mod {
			return s, true
		}
	}
	return Selection{}, false
}

func TestChangedPackageSelectsItsDependentsOnly(t *testing.T) {
	p := BuildPlan(testModules, testGraphs, []string{"a/base/base.go"})
	s, ok := selection(p, "a")
	if !ok || s.All {
		t.Fatalf("module a must be selected by packages, got %+v", s)
	}
	if want := []string{".", "base", "lib"}; !reflect.DeepEqual(s.Packages, want) {
		t.Fatalf("packages = %v, want %v", s.Packages, want)
	}
	if !reflect.DeepEqual(p.Skipped, []string{"c"}) {
		t.Fatalf("skipped = %v, want [c]", p.Skipped)
	}
}

func TestReplacingModuleIsSelectedWhole(t *testing.T) {
	p := BuildPlan(testModules, testGraphs, []string{"a/other/x.go"})
	if s, ok := selection(p, "b"); !ok || !s.All {
		t.Fatalf("module b replaces a and must run whole, got %+v", s)
	}
}

func TestTestdataBelongsToItsPackage(t *testing.T) {
	p := BuildPlan(testModules, testGraphs, []string{"a/other/testdata/golden/x.txt"})
	s, _ := selection(p, "a")
	if !reflect.DeepEqual(s.Packages, []string{"other"}) {
		t.Fatalf("packages = %v, want [other]", s.Packages)
	}
}

func TestFileThatIsNoPackageSelectsTheWholeModule(t *testing.T) {
	for _, f := range []string{"c/README.md", "c/go.mod", "c/go.sum", "c/gone/deleted.go"} {
		p := BuildPlan(testModules, testGraphs, []string{f})
		if s, ok := selection(p, "c"); !ok || !s.All {
			t.Errorf("%s must select module c whole, got %+v", f, s)
		}
	}
}

func TestFileOutsideEveryModuleRunsTheWholeSuite(t *testing.T) {
	p := BuildPlan(testModules, testGraphs, []string{".github/workflows/ci.yml"})
	if !p.Whole || p.WholeBy != ".github/workflows/ci.yml" {
		t.Fatalf("plan = %+v, want whole by ci.yml", p)
	}
}

func TestZoneSelectsItsModules(t *testing.T) {
	old := Zones
	Zones = map[string][]string{"docs/": {"c"}}
	defer func() { Zones = old }()
	p := BuildPlan(testModules, testGraphs, []string{"docs/x.md"})
	if p.Whole {
		t.Fatal("a zone file must not run the whole suite")
	}
	if s, ok := selection(p, "c"); !ok || !s.All {
		t.Fatalf("zone module c must run whole, got %+v", s)
	}
}

// Every test that reads the wiki must live in a module the zone names, or
// a change of the wiki would skip it.
func TestZonesMatchTheTestsOfTheRepository(t *testing.T) {
	out, err := exec.Command("git", "rev-parse", "--show-toplevel").Output()
	if err != nil {
		t.Skip("not inside a git repository")
	}
	root := strings.TrimSpace(string(out))
	allowed := map[string]bool{}
	for _, m := range Zones[WikiZone] {
		allowed[m] = true
	}
	err = filepath.Walk(root, func(p string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() && (info.Name() == ".git" || info.Name() == "testdata") {
			return filepath.SkipDir
		}
		if info.IsDir() || !strings.HasSuffix(p, "_test.go") {
			return nil
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		if !strings.Contains(string(data), "docs/play"+"book") {
			return nil
		}
		rel, _ := filepath.Rel(root, p)
		if mod := strings.SplitN(filepath.ToSlash(rel), "/", 2)[0]; !allowed[mod] {
			t.Errorf("%s reads the wiki but module %q is not in the wiki Zone", rel, mod)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func withBuilds(t *testing.T, b []Build) {
	t.Helper()
	old := Builds
	Builds = b
	t.Cleanup(func() { Builds = old })
}

// A test that builds a package it does not import runs when that package is
// reached, also through the importers of the package that changed.
func TestBuildEdgeSelectsTheTestThatBuildsAPackage(t *testing.T) {
	withBuilds(t, []Build{{Test: "a", TestPkg: "other", Built: "a", BuiltPkg: "."}})
	p := BuildPlan(testModules, testGraphs, []string{"a/base/x.go"})
	s, ok := selection(p, "a")
	if !ok || !reflect.DeepEqual(s.Packages, []string{".", "base", "lib", "other"}) {
		t.Fatalf("want . base lib other, got %+v", s)
	}
}

func TestBuildEdgeIgnoresAChangeThatDoesNotReachTheBuiltPackage(t *testing.T) {
	withBuilds(t, []Build{{Test: "a", TestPkg: "other", Built: "a", BuiltPkg: "."}})
	p := BuildPlan(testModules, testGraphs, []string{"a/other/x.go"})
	if s, _ := selection(p, "a"); !reflect.DeepEqual(s.Packages, []string{"other"}) {
		t.Fatalf("want only other, got %+v", s)
	}
}

// An empty BuiltPkg means any change of the built module, across modules.
func TestBuildEdgeOfAWholeModuleReachesAnotherModule(t *testing.T) {
	withBuilds(t, []Build{{Test: "c", TestPkg: ".", Built: "a", BuiltPkg: ""}})
	p := BuildPlan(testModules, testGraphs, []string{"a/other/x.go"})
	if s, ok := selection(p, "c"); !ok || !reflect.DeepEqual(s.Packages, []string{"."}) {
		t.Fatalf("want c package ., got %+v", s)
	}
}

// An edge stands for a test that runs `go build`: one whose test package has none selects a test for
// nothing, which is what the edge of a deleted test or module does.
func TestEveryBuildEdgeHasATestThatRunsGoBuild(t *testing.T) {
	out, err := exec.Command("git", "rev-parse", "--show-toplevel").Output()
	if err != nil {
		t.Skip("not inside a git repository")
	}
	root := strings.TrimSpace(string(out))
	needle := `"go", ` + `"build"`
	for _, b := range Builds {
		files, err := filepath.Glob(filepath.Join(root, b.Test, b.TestPkg, "*_test.go"))
		if err != nil {
			t.Fatal(err)
		}
		found := false
		for _, file := range files {
			data, err := os.ReadFile(file)
			if err != nil {
				t.Fatal(err)
			}
			found = found || strings.Contains(string(data), needle)
		}
		if !found {
			t.Errorf("Builds has %+v and no test of %s/%s runs go build: drop the edge", b, b.Test, b.TestPkg)
		}
	}
}

// Every test file that runs `go build` is either known to build its own
// package or has its edge in Builds; a new one fails here until it is placed.
func TestBuildsMatchTheTestsOfTheRepository(t *testing.T) {
	out, err := exec.Command("git", "rev-parse", "--show-toplevel").Output()
	if err != nil {
		t.Skip("not inside a git repository")
	}
	root := strings.TrimSpace(string(out))
	own := map[string]bool{ // build their own package, or sit behind the backend tag
		"engine/cmd/phase6_acceptance_test.go":                        true,
		"engine/cmd/review_receipt_golden_test.go":                    true,
		"tools/actuals-record-validator/main_test.go":                 true,
		"tui/internal/adapters/overlaycli/selfupdate_backend_test.go": true,
	}
	edged := map[string]bool{ // the test package of the file has an edge in Builds
		"engine/skills/project_retire_rollback_e2e_test.go": true,
	}
	needle := `"go", ` + `"build"`
	err = filepath.Walk(root, func(p string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() && (info.Name() == ".git" || info.Name() == "testdata") {
			return filepath.SkipDir
		}
		if info.IsDir() || !strings.HasSuffix(p, "_test.go") {
			return nil
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		if !strings.Contains(string(data), needle) {
			return nil
		}
		rel, _ := filepath.Rel(root, p)
		rel = filepath.ToSlash(rel)
		if own[rel] {
			return nil
		}
		if !edged[rel] {
			t.Errorf("%s runs go build but is not placed in this test: add its edge to Builds, or list it as building its own package", rel)
			return nil
		}
		dir := filepath.ToSlash(filepath.Dir(rel))
		found := false
		for _, b := range Builds {
			if dir == b.Test+"/"+b.TestPkg {
				found = true
			}
		}
		if !found {
			t.Errorf("%s runs go build of another package but Builds has no edge for %s", rel, dir)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
