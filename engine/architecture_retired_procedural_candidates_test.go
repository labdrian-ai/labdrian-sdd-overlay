package guard

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The September skill of procedural candidates and its shared detector contract are retired
// (procedural-memory-4, U3): procedural memory rides playbook's audit-learning instead. This guard
// reads every text file of the repository and fails on a line that names the skill or the contract
// again, so nothing can still deploy, ship, inject or pin them. History keeps the words: odd/,
// openspec/, docs/architecture/, the works and pages of docs/playbook/, and the CHANGELOG describe
// what was decided and shipped then.
var retiredProceduralCandidates = "procedural-" + "candidate"

func TestNoFileNamesTheRetiredProceduralCandidates(t *testing.T) {
	root := filepath.Join("..")
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, relErr := filepath.Rel(root, path)
		if relErr != nil {
			return relErr
		}
		slash := filepath.ToSlash(rel)
		if d.IsDir() {
			if slash != "." && strings.HasPrefix(d.Name(), ".") {
				return filepath.SkipDir // hidden directories: git's own and the tools' local state
			}
			switch slash {
			case "odd", "openspec", "docs/architecture", "docs/playbook":
				return filepath.SkipDir
			}
			return nil
		}
		if slash == "CHANGELOG.md" || !d.Type().IsRegular() {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if strings.IndexByte(string(data), 0) >= 0 {
			return nil
		}
		for i, line := range strings.Split(string(data), "\n") {
			if strings.Contains(strings.ToLower(line), retiredProceduralCandidates) {
				t.Errorf("%s:%d names the retired skill of procedural candidates or its contract: %s", slash, i+1, strings.TrimSpace(line))
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
