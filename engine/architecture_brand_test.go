package guard

// The brand is written in two files (trysm-launch-19, trysm-launch-20): engine/brand/brand.go and
// bin/lib/brand.sh. Counted, on the tree as it is checked out:
//
//   - every string literal of a Go file of this module that is not a test, outside testdata and
//     engine/brand, import paths aside;
//   - every line of bin/trysm and bin/lib/*.sh, outside bin/lib/brand.sh, comment lines
//     aside. bin/overlay is a vendored copy of gentle-ai and is not counted.
//
// Neither may spell the brand, old or new, in any case.

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/brand"
	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/overlaytest"
)

var brandSpelling = regexp.MustCompile(`(?i)` + brand.LegacyEnvPrefix + `|` + brand.EnvPrefix)

// notTheBrand are the lines of the script that spell the same letters and name something else.
var notTheBrand = map[string]string{
	// The home directory inside the gentle-ai snapshot tarball: the account it was taken from.
	"manifest_routes.sh": `printf 'files/home/labdrian/.claude/%s' "$repo_rel"`,
}

// brandLiterals names every string literal of file, import paths aside, that spells the brand.
func brandLiterals(fset *token.FileSet, file *ast.File) []string {
	var hits []string
	ast.Inspect(file, func(n ast.Node) bool {
		if _, ok := n.(*ast.ImportSpec); ok {
			return false
		}
		if lit, ok := n.(*ast.BasicLit); ok && lit.Kind == token.STRING && brandSpelling.MatchString(lit.Value) {
			hits = append(hits, fset.Position(lit.Pos()).String()+": "+lit.Value)
		}
		return true
	})
	return hits
}

// brandLines names every line of a bash text, comment lines aside, that spells the brand and is not
// the line allowed.
func brandLines(text, allowed string) []string {
	var hits []string
	for _, line := range strings.Split(text, "\n") {
		code := strings.TrimSpace(line)
		if strings.HasPrefix(code, "#") || (allowed != "" && code == allowed) {
			continue
		}
		if brandSpelling.MatchString(line) {
			hits = append(hits, code)
		}
	}
	return hits
}

func TestNoBrandLiteralOutsideTheBrandFiles(t *testing.T) {
	fset := token.NewFileSet()
	err := filepath.WalkDir(".", func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			if entry.Name() == "testdata" || path == "brand" {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		file, err := parser.ParseFile(fset, path, nil, parser.SkipObjectResolution)
		if err != nil {
			return err
		}
		for _, hit := range brandLiterals(fset, file) {
			t.Errorf("%s: write it from engine/brand", hit)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}

	script := overlaytest.Script(t)
	for _, path := range overlaytest.ScriptFiles(t) {
		name := filepath.Base(path)
		if path == overlaytest.ModulePath(script, "brand") || (path != script && filepath.Dir(path) != overlaytest.LibDir(script)) {
			continue
		}
		text, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		for _, hit := range brandLines(string(text), notTheBrand[name]) {
			t.Errorf("%s: %s: write it from bin/lib/brand.sh", name, hit)
		}
	}
}

func TestTheBrandScanSeesALiteralAndALine(t *testing.T) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "x.go", `package x

import _ "github.com/labdrian-ai/x"

// trysm in a comment is not counted.
var a, b = "run 'Labdrian doctor'", `+"`TRYSM_X`"+`
`, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	if hits := brandLiterals(fset, file); len(hits) != 2 {
		t.Errorf("brandLiterals = %q, want the two literals", hits)
	}
	text := "# labdrian\n  echo labdrian\nallowed labdrian\nX=$TRYSM_Y\necho ok\n"
	if hits := brandLines(text, "allowed labdrian"); len(hits) != 2 {
		t.Errorf("brandLines = %q, want the two lines", hits)
	}
}

// longterm-mem is another module, so it writes the names of the data directory again: alike.
func TestLongtermMemAndTheEngineAgreeOnTheDataDirectory(t *testing.T) {
	text, err := os.ReadFile(filepath.Join(overlaytest.RepoRoot(t), "longterm-mem", "cmd", "longterm-mem", "data_dir.go"))
	if err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]string{"dataDirName": brand.DataDirName, "legacyDataDirName": brand.LegacyDataDirName} {
		declared := regexp.MustCompile(`(?m)^\s+` + name + `\s+= "([^"]*)"$`).FindStringSubmatch(string(text))
		if len(declared) != 2 || declared[1] != want {
			t.Errorf("longterm-mem's %s is %q, engine/brand has %q", name, declared, want)
		}
	}
}

// longterm-mem reads the lock of a project too, so it writes the two places of it again: alike.
func TestLongtermMemAndTheEngineAgreeOnTheProjectLock(t *testing.T) {
	text, err := os.ReadFile(filepath.Join(overlaytest.RepoRoot(t), "longterm-mem", "internal", "skillstale", "lock.go"))
	if err != nil {
		t.Fatal(err)
	}
	for name, dir := range map[string]string{"ProjectLockRelPath": brand.ProjectDirName, "LegacyProjectLockRelPath": brand.LegacyProjectDirName} {
		declared := regexp.MustCompile(`(?m)^\s+` + name + `\s+= "([^"]*)"$`).FindStringSubmatch(string(text))
		if want := dir + "/procedural-skills.lock.json"; len(declared) != 2 || declared[1] != want {
			t.Errorf("longterm-mem's %s is %q, the engine's is %q", name, declared, want)
		}
	}
}

// The script and the engine spell the brand alike.
func TestTheScriptAndTheEngineAgreeOnTheBrand(t *testing.T) {
	overlaytest.RequireBash(t)
	script := overlaytest.Script(t)
	text, err := os.ReadFile(overlaytest.ModulePath(script, "brand"))
	if err != nil {
		t.Fatal(err)
	}
	assigned := map[string]string{}
	for _, m := range regexp.MustCompile(`(?m)^(BRAND_[A-Z_]+)="([^"]*)"$`).FindAllStringSubmatch(string(text), -1) {
		assigned[m[1]] = m[2]
	}
	for name, want := range map[string]string{
		"BRAND_NAME":                   brand.Name,
		"BRAND_DATA_DIR_NAME":          brand.DataDirName,
		"BRAND_LEGACY_DATA_DIR_NAME":   brand.LegacyDataDirName,
		"BRAND_LEGACY_STATE_NAMESPACE": brand.LegacyStateNamespace,
		"BRAND_ENV_PREFIX":             brand.EnvPrefix,
		"BRAND_LEGACY_ENV_PREFIX":      brand.LegacyEnvPrefix,
		"BRAND_STATE_NAMESPACE":        brand.StateNamespace,

		"BRAND_REPOSITORY":                brand.Repository,
		"BRAND_ENGINE_BINARY_NAME":        brand.EngineBinaryName,
		"BRAND_LEGACY_ENGINE_BINARY_NAME": brand.LegacyEngineBinaryName,
	} {
		if assigned[name] != want {
			t.Errorf("bin/lib/brand.sh has %s=%q, engine/brand has %q", name, assigned[name], want)
		}
	}
}
