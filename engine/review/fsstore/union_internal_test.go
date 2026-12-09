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
	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/review/app"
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

// A second look that cannot be made says the record was stored: the file is already linked in edd, and a caller that
// took the bare error for a failed write would store the record again under the next number.
func TestUnionCreateSaysTheRecordWasStoredWhenTheSecondLookFails(t *testing.T) {
	const name = "111111111111-2.json"
	root := t.TempDir()
	put(t, filepath.Join(root, "odd", "review-results", "own-rdd", "111111111111-1.json"), "legacy")
	eddStore, _ := racing(pointLinked, "own-rdd", func(string) {
		// The legacy directory of the feature becomes a link, so the second look is refused.
		legacyDir := filepath.Join(root, "odd", "review-results", "own-rdd")
		if err := os.Rename(legacyDir, legacyDir+".moved"); err != nil {
			t.Fatalf("setup: %v", err)
		}
		if err := os.Symlink(legacyDir+".moved", legacyDir); err != nil {
			t.Fatalf("setup: %v", err)
		}
	})
	u := Union{edd: eddStore, legacy: Store{rel: review.LegacyResultsDir}}

	err := u.Create(root, "own-rdd", name, []byte("new"))

	eddFile := filepath.Join(root, "edd", "review-results", "own-rdd", name)
	if !errors.Is(err, ErrNotADirectory) || !strings.Contains(err.Error(), eddFile+" was stored") {
		t.Errorf("Create = %v, want ErrNotADirectory saying %s was stored", err, eddFile)
	}
	if got, readErr := os.ReadFile(eddFile); readErr != nil || string(got) != "new" {
		t.Errorf("the edd file = %q, %v, want it stored", got, readErr)
	}
}

// A file that is linked but whose directory could not be flushed (app.ErrNotFlushed) is stored, so the second look is
// made for it as for any other: a name the legacy folder took is ErrConflict, and with none taken the answer is still
// app.ErrNotFlushed.
func TestUnionCreateLooksAgainAlsoWhenTheDirectoryWasNotFlushed(t *testing.T) {
	const name = "111111111111-2.json"
	failFlush := func(*os.File) error { return errors.New("input/output error") }
	for _, c := range []struct {
		desc     string
		taken    bool
		conflict bool
	}{
		{"a name taken meanwhile", true, true},
		{"nothing taken", false, false},
	} {
		t.Run(c.desc, func(t *testing.T) {
			root := t.TempDir()
			put(t, filepath.Join(root, "odd", "review-results", "own-rdd", "111111111111-1.json"), "legacy")
			eddStore, _ := racing(pointLinked, "own-rdd", func(string) {
				if c.taken {
					put(t, filepath.Join(root, "odd", "review-results", "own-rdd", name), "older trysm")
				}
			})
			eddStore.syncDir = failFlush
			u := Union{edd: eddStore, legacy: Store{rel: review.LegacyResultsDir}}

			err := u.Create(root, "own-rdd", name, []byte("new"))

			switch {
			case c.conflict && !errors.Is(err, ErrConflict):
				t.Errorf("Create = %v, want ErrConflict", err)
			case !c.conflict && !errors.Is(err, app.ErrNotFlushed):
				t.Errorf("Create = %v, want app.ErrNotFlushed", err)
			}
		})
	}
}
