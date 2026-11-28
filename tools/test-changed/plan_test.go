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
