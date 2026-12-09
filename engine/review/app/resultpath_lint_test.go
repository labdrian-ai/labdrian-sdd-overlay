package app_test

// A known error class of edd-rename (the review of U2): a use case named a record it read from the store with
// review.ResultPath, which is always edd/review-results, so a record of the legacy odd/review-results was reported under
// a path where no file is. A record the store reads is named with Results.Path; review.ResultPath is left only where a
// use case names a file it writes, which Create puts in edd. This test counts the calls, file by file, so a new read
// that names its record with review.ResultPath fails here.

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestOnlyTheWritesNameTheirRecordWithResultPath(t *testing.T) {
	// The writes: the file each of them names is the one it creates in edd.
	allowed := map[string]int{
		"exempt.go":     1, // the exemption Exempt stores
		"recordrole.go": 1, // the role record storeRole stores
		"service.go":    2, // the result Record stores, and the refusal of its Create
		"sweep.go":      1, // the sweep record Sweep stores
		"verify.go":     1, // the verdict Verify stores
	}
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	for _, file := range files {
		if strings.HasSuffix(file, "_test.go") {
			continue
		}
		data, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		if got := strings.Count(string(data), "review.ResultPath("); got != allowed[file] {
			t.Errorf("%s calls review.ResultPath %d times, want %d: a record the store reads is named with Results.Path, which names the folder that holds it", file, got, allowed[file])
		}
	}
}
