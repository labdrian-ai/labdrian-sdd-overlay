package guard

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// The classification loop of the review chain is retired (playbook-v5-convergence, U5): the evidence store under
// skills/_shared/evidence/, the verb `review findings`, the Classify step and the stop-hook question that asked for it.
// This guard reads every text file of the repository and fails on a line that names one of them again, so nothing can
// still deploy the store, document the verb or ask the step. History keeps the words: odd/, docs/, the archived
// changes of openspec/ and the CHANGELOG describe what shipped then.
var retiredClassification = regexp.MustCompile(`_shared/evidence|evidence\.sh|evidence-rules|evidence store|reviewed-each|docs/wiki/evidence\.md|(?:labdrian|engine) review findings|findings --feature|the Classify step`)

func TestNoFileNamesTheRetiredClassificationLoop(t *testing.T) {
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
			case "odd", "edd", "docs", "openspec/changes/archive":
				return filepath.SkipDir
			}
			return nil
		}
		if slash == "CHANGELOG.md" || slash == "engine/architecture_retired_classification_test.go" || !d.Type().IsRegular() {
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
			if retiredClassification.MatchString(line) {
				t.Errorf("%s:%d names the retired classification loop: %s", slash, i+1, strings.TrimSpace(line))
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestTheRetiredClassificationGuardReadsTheNamesOfTheLoop(t *testing.T) {
	for line, want := range map[string]bool{
		"_shared/evidence/evidence.sh custom claude-skill": true,
		"trysm review findings --feature x":                true,
		"the Classify step waits":                          true,
		"the memory-read evidence of a workflow":           false,
		"evidence review-diff and review-result":           false,
		"its findings are listed":                          false,
	} {
		if got := retiredClassification.MatchString(line); got != want {
			t.Errorf("%q: names the loop = %v, want %v", line, got, want)
		}
	}
}
