//go:build !windows

package fsstore

// The race of Union.Create (edd-rename-2) that only the race hook of a Store can stage: an installation older than the
// rename writes the legacy folder with no knowledge of edd, so it can take a name between the look at the legacy folder
// and the link in edd. No test can make another process do that on purpose.

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/review"
)

// A name the legacy folder takes while Create links it in edd leaves the same name in both folders: Create says so,
// naming both files, instead of reporting a store that every reader refuses later; with the same bytes the two are a copy
// and nothing is wrong.
func TestUnionCreateSaysWhenAnOlderInstallationTookTheNameMeanwhile(t *testing.T) {
	const name = "111111111111-2.json"
	for _, c := range []struct {
		desc     string
		legacy   string
		conflict bool
	}{
		{"a different record", "older trysm", true},
		{"the same bytes", "new", false},
	} {
		t.Run(c.desc, func(t *testing.T) {
			root := t.TempDir()
			put(t, filepath.Join(root, "odd", "review-results", "own-rdd", "111111111111-1.json"), "legacy")
			eddStore, fired := racing(pointLinked, "own-rdd", func(string) {
				put(t, filepath.Join(root, "odd", "review-results", "own-rdd", name), c.legacy)
			})
			u := Union{edd: eddStore, legacy: Store{rel: review.LegacyResultsDir}}

			err := u.Create(root, "own-rdd", name, []byte("new"))

			if *fired != 1 {
				t.Fatalf("the race hook fired %d times, want 1", *fired)
			}
			if !c.conflict {
				if err != nil {
					t.Errorf("Create = %v, want nil: both folders hold the same bytes", err)
				}
				return
			}
			if !errors.Is(err, ErrConflict) {
				t.Fatalf("Create = %v, want ErrConflict", err)
			}
			for _, want := range []string{
				filepath.Join(root, "edd", "review-results", "own-rdd", name),
				filepath.Join(root, "odd", "review-results", "own-rdd", name),
			} {
				if !strings.Contains(err.Error(), want) {
					t.Errorf("error %q does not name %s", err, want)
				}
			}
			if got, readErr := os.ReadFile(filepath.Join(root, "edd", "review-results", "own-rdd", name)); readErr != nil || string(got) != "new" {
				t.Errorf("the edd file = %q, %v, want it left as it was written", got, readErr)
			}
		})
	}
}

// With no one else writing, Create looks at the legacy folder again and finds nothing to say.
func TestUnionCreateSaysNothingWhenTheLegacyFolderDidNotChange(t *testing.T) {
	root := t.TempDir()
	put(t, filepath.Join(root, "odd", "review-results", "own-rdd", "111111111111-1.json"), "legacy")

	if err := (Union{edd: Store{}, legacy: Store{rel: review.LegacyResultsDir}}).Create(root, "own-rdd", "111111111111-2.json", []byte("new")); err != nil {
		t.Errorf("Create = %v, want nil", err)
	}
}
