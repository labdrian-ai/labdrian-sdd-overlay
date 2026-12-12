package guard

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Plans live in docs/playbook/works/<work>/ and odd/tasks/ was deleted (playbook-v5-convergence-5, -29, trysm-cleanup-3). No Go file of
// the engine that is not a test names odd/tasks, so no code reads a task document, derives a feature from one or tells
// a user to look there. A test may cite a ledger of odd/tasks as the history of what it pins.
func TestNoCodeOfTheEngineNamesOddTasks(t *testing.T) {
	err := filepath.WalkDir(".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		slash := filepath.ToSlash(path)
		if d.IsDir() || !strings.HasSuffix(slash, ".go") || strings.HasSuffix(slash, "_test.go") {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		for i, line := range strings.Split(string(data), "\n") {
			if strings.Contains(line, "odd/tasks") || strings.Contains(strings.ReplaceAll(line, " ", ""), `"odd","tasks"`) {
				t.Errorf("%s:%d names odd/tasks, which is history: %s", slash, i+1, strings.TrimSpace(line))
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
