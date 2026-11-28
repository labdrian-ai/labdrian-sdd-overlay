package main

import (
	"path"
	"sort"
	"strings"
)

// Module is one Go module of the repository. Dir is its path relative to the
// repository root; Replaces holds the root-relative dirs of the local modules
// its go.mod replaces (a change there reaches this module).
type Module struct {
	Dir      string
	Replaces []string
}

// Graph is the package graph of one module: package dir (relative to the
// module) to the package dirs it imports, test imports included.
type Graph map[string][]string

// Selection is what to test in one module: everything, or some packages.
type Selection struct {
	Module   string
	All      bool
	Packages []string // module-relative dirs, "." for the module root
	Reasons  []string
}

// Zones name the modules whose tests read a folder outside every module. A
// folder not listed here sends the whole suite. A zone is only as true as the
// test that pins it (TestZonesMatchTheTestsOfTheRepository).
var Zones = map[string][]string{
	WikiZone: {"engine"},
}

// WikiZone is the folder of the wiki and of the decisions of the works.
const WikiZone = "docs/playbook/"

// Plan is the result of mapping a diff to tests.
type Plan struct {
	Whole      bool // a changed file lies outside every module: run the whole suite
	WholeBy    string
	Selections []Selection
	Skipped    []string
}

// BuildPlan maps changed files (slash paths relative to the root) to the
// modules and packages to test. It never selects less than the files reach:
// when a file cannot be placed in a package, its whole module is selected.
func BuildPlan(modules []Module, graphs map[string]Graph, changed []string) Plan {
	byDir := map[string]Module{}
	for _, m := range modules {
		byDir[m.Dir] = m
	}
	all := map[string]string{}           // module -> reason
	pkgs := map[string]map[string]bool{} // module -> package set
	plan := Plan{}

	for _, f := range changed {
		mod, rel, ok := moduleOf(modules, f)
		if !ok {
			if zone, hit := zoneOf(f); hit {
				for _, z := range zone {
					addAll(all, z, f)
				}
				continue
			}
			if !plan.Whole {
				plan.Whole, plan.WholeBy = true, f
			}
			continue
		}
		base := path.Base(rel)
		if base == "go.mod" || base == "go.sum" || base == "go.work" {
			addAll(all, mod, f)
			continue
		}
		// Only a Go file or a fixture under testdata names its package; any
		// other file may be read by a sibling package, so it selects the module.
		dir := path.Dir(rel)
		if !strings.HasSuffix(base, ".go") {
			if cut := beforeTestdata(dir); cut == dir && !strings.Contains("/"+dir+"/", "/testdata/") {
				addAll(all, mod, f)
				continue
			}
		}
		dir = beforeTestdata(dir)
		if _, isPkg := graphs[mod][dir]; !isPkg {
			addAll(all, mod, f)
			continue
		}
		if pkgs[mod] == nil {
			pkgs[mod] = map[string]bool{}
		}
		pkgs[mod][dir] = true
	}

	// Dependents inside each module.
	for mod, set := range pkgs {
		for p := range reverseClosure(graphs[mod], set) {
			set[p] = true
		}
	}

	// A changed module reaches every module that replaces it with a local path.
	reached := map[string]string{}
	for mod := range all {
		reached[mod] = "changed"
	}
	for mod := range pkgs {
		reached[mod] = "changed"
	}
	for grew := true; grew; {
		grew = false
		for _, m := range modules {
			if _, done := all[m.Dir]; done {
				continue
			}
			for _, r := range m.Replaces {
				if _, hit := reached[r]; hit {
					addAll(all, m.Dir, "depends on "+r)
					reached[m.Dir] = "dependent"
					grew = true
					break
				}
			}
		}
	}

	names := make([]string, 0, len(byDir))
	for d := range byDir {
		names = append(names, d)
	}
	sort.Strings(names)
	for _, d := range names {
		switch {
		case all[d] != "":
			plan.Selections = append(plan.Selections, Selection{Module: d, All: true, Reasons: []string{all[d]}})
		case len(pkgs[d]) > 0:
			ps := make([]string, 0, len(pkgs[d]))
			for p := range pkgs[d] {
				ps = append(ps, p)
			}
			sort.Strings(ps)
			plan.Selections = append(plan.Selections, Selection{Module: d, Packages: ps})
		default:
			plan.Skipped = append(plan.Skipped, d)
		}
	}
	return plan
}

func addAll(all map[string]string, mod, why string) {
	if _, ok := all[mod]; !ok {
		all[mod] = why
	}
}

// moduleOf returns the module whose dir is the longest prefix of file.
func moduleOf(modules []Module, file string) (mod, rel string, ok bool) {
	best := -1
	for _, m := range modules {
		prefix := m.Dir + "/"
		if m.Dir == "." {
			prefix = ""
		}
		if strings.HasPrefix(file, prefix) && len(prefix) > best {
			best, mod, rel = len(prefix), m.Dir, strings.TrimPrefix(file, prefix)
		}
	}
	return mod, rel, best >= 0
}

// beforeTestdata cuts a dir at its first testdata segment: a fixture belongs
// to the package that owns the testdata folder.
func beforeTestdata(dir string) string {
	parts := strings.Split(dir, "/")
	for i, p := range parts {
		if p == "testdata" {
			if i == 0 {
				return "."
			}
			return strings.Join(parts[:i], "/")
		}
	}
	return dir
}

// reverseClosure returns every package that imports, directly or not, a
// package of the set.
func reverseClosure(g Graph, set map[string]bool) map[string]bool {
	rev := map[string][]string{}
	for p, imports := range g {
		for _, i := range imports {
			rev[i] = append(rev[i], p)
		}
	}
	out := map[string]bool{}
	queue := make([]string, 0, len(set))
	for p := range set {
		queue = append(queue, p)
	}
	for len(queue) > 0 {
		p := queue[0]
		queue = queue[1:]
		for _, d := range rev[p] {
			if !out[d] && !set[d] {
				out[d] = true
				queue = append(queue, d)
			}
		}
	}
	return out
}

func zoneOf(file string) ([]string, bool) {
	for prefix, mods := range Zones {
		if strings.HasPrefix(file, prefix) {
			return mods, true
		}
	}
	return nil, false
}
