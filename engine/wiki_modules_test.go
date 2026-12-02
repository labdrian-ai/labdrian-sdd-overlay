package guard

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"testing"
)

// docs/playbook/technology.md states how many Go modules the repository has and how many of them are under tools/.
// Two works added a module and left the page behind, and an audit corrected it (audit-2026-12-01-1); this test fails
// on that mistake instead (audit-2026-12-01-11).
func TestTechnologyPageCountsTheGoModulesOfTheRepository(t *testing.T) {
	root := filepath.Join("..")
	page, err := os.ReadFile(filepath.Join(root, "docs", "playbook", "technology.md"))
	if err != nil {
		t.Fatalf("the technology page must exist: %v", err)
	}
	m := regexp.MustCompile(`Go, (\d+) separate modules \([^)]*?(\d+) under ` + "`tools/`").FindSubmatch(page)
	if m == nil {
		t.Fatal("technology.md must say \"Go, <n> separate modules (..., <m> under `tools/`\"")
	}
	saysAll, _ := strconv.Atoi(string(m[1]))
	saysTools, _ := strconv.Atoi(string(m[2]))

	all, tools := 0, 0
	err = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(root, path)
		if d.IsDir() {
			switch d.Name() {
			case ".git", "node_modules", "testdata", "vendor":
				return filepath.SkipDir
			}
			if rel != "." && d.Name()[0] == '.' {
				return filepath.SkipDir
			}
			return nil
		}
		if d.Name() != "go.mod" {
			return nil
		}
		all++
		if first := filepath.ToSlash(rel); len(first) > 6 && first[:6] == "tools/" {
			tools++
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walking the repository: %v", err)
	}
	if all != saysAll || tools != saysTools {
		t.Errorf("technology.md says %d Go modules, %d under tools/; the repository has %d, %d under tools/: update the page in the same commit", saysAll, saysTools, all, tools)
	}
}
