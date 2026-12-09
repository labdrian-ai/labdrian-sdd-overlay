package fsstore_test

// The adapter over both results folders (edd-rename-2): it writes to edd/review-results and reads the union of it and
// the legacy odd/review-results, with the rules of a mixed repository.

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"

	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/review/app"
	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/review/fsstore"
)

var _ app.Results = fsstore.New()

// eddFeatureDir and oddFeatureDir are the two folders of a feature under root.
func eddFeatureDir(root, feature string) string {
	return filepath.Join(root, "edd", "review-results", feature)
}

func oddFeatureDir(root, feature string) string {
	return filepath.Join(root, "odd", "review-results", feature)
}

// The names of a feature are the names of both folders, sorted, each once, so the next number counts both.
func TestUnionNamesAreTheNamesOfBothFoldersSortedEachOnce(t *testing.T) {
	root := t.TempDir()
	mustWrite(t, filepath.Join(oddFeatureDir(root, "own-rdd"), "222222222222-1.json"), "legacy")
	mustWrite(t, filepath.Join(oddFeatureDir(root, "own-rdd"), "111111111111-1.json"), "same")
	mustWrite(t, filepath.Join(eddFeatureDir(root, "own-rdd"), "111111111111-1.json"), "same")
	mustWrite(t, filepath.Join(eddFeatureDir(root, "own-rdd"), "222222222222-2.json"), "new")

	got, err := fsstore.New().Names(root, "own-rdd")

	want := []string{"111111111111-1.json", "222222222222-1.json", "222222222222-2.json"}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("Names() = %q, %v; want %q and no error", got, err, want)
	}
}

// A name in one folder is read from it, and the error of a name in neither names the path that was looked for.
func TestUnionReadsANameFromTheFolderThatHoldsItAndOnlyThen(t *testing.T) {
	root := t.TempDir()
	mustWrite(t, filepath.Join(oddFeatureDir(root, "own-rdd"), "111111111111-1.json"), "legacy bytes")
	mustWrite(t, filepath.Join(eddFeatureDir(root, "own-rdd"), "111111111111-2.json"), "new bytes")
	store := fsstore.New()

	if got, err := store.Read(root, "own-rdd", "111111111111-1.json"); err != nil || string(got) != "legacy bytes" {
		t.Errorf("Read of a legacy name = %q, %v; want its bytes", got, err)
	}
	if got, err := store.Read(root, "own-rdd", "111111111111-2.json"); err != nil || string(got) != "new bytes" {
		t.Errorf("Read of a name of edd = %q, %v; want its bytes", got, err)
	}
	if got, err := store.Read(root, "own-rdd", "111111111111-3.json"); !errors.Is(err, app.ErrNotFound) || got != nil {
		t.Errorf("Read of a name in neither = %q, %v; want no bytes and app.ErrNotFound", got, err)
	}
}

// Path names the file Read reads: the legacy one when only the legacy folder holds the name, edd's otherwise, the
// name in neither folder included, since a new record goes there.
func TestUnionPathIsTheFolderThatHoldsTheName(t *testing.T) {
	root := t.TempDir()
	mustWrite(t, filepath.Join(oddFeatureDir(root, "own-rdd"), "111111111111-1.json"), "legacy")
	mustWrite(t, filepath.Join(eddFeatureDir(root, "own-rdd"), "111111111111-2.json"), "new")
	mustWrite(t, filepath.Join(oddFeatureDir(root, "own-rdd"), "111111111111-3.json"), "both")
	mustWrite(t, filepath.Join(eddFeatureDir(root, "own-rdd"), "111111111111-3.json"), "both")
	store := fsstore.New()

	for name, want := range map[string]string{
		"111111111111-1.json": "odd/review-results/own-rdd/111111111111-1.json",
		"111111111111-2.json": "edd/review-results/own-rdd/111111111111-2.json",
		"111111111111-3.json": "edd/review-results/own-rdd/111111111111-3.json",
		"111111111111-4.json": "edd/review-results/own-rdd/111111111111-4.json",
	} {
		if got := store.Path(root, "own-rdd", name); got != want {
			t.Errorf("Path(%s) = %q, want %q", name, got, want)
		}
	}

	// A legacy folder that cannot be looked at (the feature is a file there) is what Read reports on: Path names it.
	mustWrite(t, oddFeatureDir(root, "blocked"), "a file where the feature should be")
	if got, want := store.Path(root, "blocked", "111111111111-1.json"), "odd/review-results/blocked/111111111111-1.json"; got != want {
		t.Errorf("Path of a name under a legacy feature that is a file = %q, want %q", got, want)
	}
}

// A link where the legacy directory of the feature should be is what Read refuses (ErrNotADirectory) whatever it
// points to, a missing target included, so Path names the legacy folder for it: the path of the file whose error the
// caller is about to show. Looking at the name through the link would say "not there" for a dangling one.
func TestUnionPathNamesTheLegacyFolderWhoseFeatureDirectoryIsALink(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("a link needs a privilege there")
	}
	for name, target := range map[string]string{"dangling": "nowhere", "to a directory": "elsewhere"} {
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			if err := os.MkdirAll(filepath.Join(root, "odd", "review-results", "elsewhere"), 0o755); err != nil {
				t.Fatalf("setup: %v", err)
			}
			if err := os.Symlink(target, oddFeatureDir(root, "linked")); err != nil {
				t.Fatalf("setup: %v", err)
			}
			store := fsstore.New()

			_, readErr := store.Read(root, "linked", "111111111111-1.json")
			got := store.Path(root, "linked", "111111111111-1.json")

			if !errors.Is(readErr, fsstore.ErrNotADirectory) || !strings.Contains(readErr.Error(), filepath.Join("odd", "review-results", "linked")) {
				t.Fatalf("Read = %v; want ErrNotADirectory naming the legacy folder", readErr)
			}
			if want := "odd/review-results/linked/111111111111-1.json"; got != want {
				t.Errorf("Path = %q, want %q: Read refused the link in the legacy folder", got, want)
			}
		})
	}
}

// A legacy file that is not a regular file is refused with its own path, the one of the legacy folder.
func TestUnionErrorsNameThePathOfTheFileThatWasRead(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(oddFeatureDir(root, "own-rdd"), "111111111111-1.json"), 0o755); err != nil {
		t.Fatalf("setup: %v", err)
	}

	_, err := fsstore.New().Read(root, "own-rdd", "111111111111-1.json")

	if !errors.Is(err, fsstore.ErrNotAFile) || !strings.Contains(err.Error(), filepath.Join("odd", "review-results", "own-rdd", "111111111111-1.json")) {
		t.Errorf("Read = %v; want ErrNotAFile naming the legacy path", err)
	}
}

// A name in both folders is read when the two files hold the same bytes, and refused when they differ: the error names
// both paths and no bytes are returned.
func TestUnionReadsACopyAndRefusesTwoFilesThatDiffer(t *testing.T) {
	root := t.TempDir()
	mustWrite(t, filepath.Join(oddFeatureDir(root, "own-rdd"), "111111111111-1.json"), "same")
	mustWrite(t, filepath.Join(eddFeatureDir(root, "own-rdd"), "111111111111-1.json"), "same")
	mustWrite(t, filepath.Join(oddFeatureDir(root, "own-rdd"), "111111111111-2.json"), "legacy")
	mustWrite(t, filepath.Join(eddFeatureDir(root, "own-rdd"), "111111111111-2.json"), "other")
	store := fsstore.New()

	if got, err := store.Read(root, "own-rdd", "111111111111-1.json"); err != nil || string(got) != "same" {
		t.Errorf("Read of a copy = %q, %v; want the bytes and no error", got, err)
	}
	got, err := store.Read(root, "own-rdd", "111111111111-2.json")
	if !errors.Is(err, fsstore.ErrConflict) || got != nil {
		t.Fatalf("Read of two files that differ = %q, %v; want no bytes and ErrConflict", got, err)
	}
	for _, path := range []string{
		filepath.Join(eddFeatureDir(root, "own-rdd"), "111111111111-2.json"),
		filepath.Join(oddFeatureDir(root, "own-rdd"), "111111111111-2.json"),
	} {
		if !strings.Contains(err.Error(), path) {
			t.Errorf("error %q does not name %s", err, path)
		}
	}
}

// A new result goes to edd, beside nothing of odd, and a name the legacy folder of the feature holds is taken: the
// refusal is the one the use cases retry on, and nothing is written.
func TestUnionCreatesInEddAndRefusesANameTheLegacyFolderHolds(t *testing.T) {
	root := t.TempDir()
	mustWrite(t, filepath.Join(oddFeatureDir(root, "own-rdd"), "111111111111-1.json"), "legacy")
	store := fsstore.New()

	if err := store.Create(root, "own-rdd", "111111111111-2.json", []byte("new")); err != nil {
		t.Fatalf("Create of a free name: %v", err)
	}
	if got, err := os.ReadFile(filepath.Join(eddFeatureDir(root, "own-rdd"), "111111111111-2.json")); err != nil || string(got) != "new" {
		t.Errorf("edd file = %q, %v; want the new bytes", got, err)
	}

	err := store.Create(root, "own-rdd", "111111111111-1.json", []byte("new"))

	if !errors.Is(err, app.ErrExists) {
		t.Errorf("Create of a name of the legacy folder = %v, want app.ErrExists", err)
	}
	if _, statErr := os.Stat(filepath.Join(eddFeatureDir(root, "own-rdd"), "111111111111-1.json")); !errors.Is(statErr, os.ErrNotExist) {
		t.Errorf("a file was written to edd for a name the legacy folder holds: %v", statErr)
	}
	if got, _ := os.ReadFile(filepath.Join(oddFeatureDir(root, "own-rdd"), "111111111111-1.json")); string(got) != "legacy" {
		t.Errorf("the legacy file = %q, want it untouched", got)
	}
}

// A feature that exists only in the legacy folder is locked on its edd directory, made then with mode 0755; a feature in
// neither folder is not found and nothing is made.
func TestUnionLocksTheEddDirectoryAndMakesItWhenOnlyTheLegacyOneExists(t *testing.T) {
	root := t.TempDir()
	mustWrite(t, filepath.Join(oddFeatureDir(root, "own-rdd"), "111111111111-1.json"), "legacy")
	store := fsstore.New()

	unlock, err := store.Lock(root, "own-rdd")
	if err != nil {
		t.Fatalf("Lock of a legacy-only feature: %v", err)
	}
	unlock()
	info, err := os.Stat(eddFeatureDir(root, "own-rdd"))
	if err != nil || !info.IsDir() {
		t.Fatalf("edd directory of the feature: %v, want a directory", err)
	}
	if runtime.GOOS != "windows" && info.Mode().Perm() != 0o755 {
		t.Errorf("edd directory mode = %v, want 0755", info.Mode().Perm())
	}

	if _, err := store.Lock(root, "nothing"); !errors.Is(err, app.ErrNotFound) {
		t.Errorf("Lock of a feature in neither folder = %v, want app.ErrNotFound", err)
	}
	if _, statErr := os.Stat(filepath.Join(root, "edd", "review-results", "nothing")); !errors.Is(statErr, os.ErrNotExist) {
		t.Errorf("Lock of a feature in neither folder made a directory: %v", statErr)
	}
}

// The tree keeps features when either folder is a directory, and the features are the union of both, each once.
func TestUnionFeaturesAreTheUnionOfBothFolders(t *testing.T) {
	for _, tc := range []struct {
		name string
		dirs []string
		want app.Features
	}{
		{"only edd", []string{"edd/review-results/b"}, app.Features{Tracked: true, Names: []string{"b"}}},
		{"only odd", []string{"odd/review-results/a"}, app.Features{Tracked: true, Names: []string{"a"}}},
		{"both, one feature in both", []string{"odd/review-results/a", "odd/review-results/b", "edd/review-results/b", "edd/review-results/c"},
			app.Features{Tracked: true, Names: []string{"a", "b", "c"}}},
		{"edd without results beside odd with them", []string{"edd/tasks", "odd/review-results/a"}, app.Features{Tracked: true, Names: []string{"a"}}},
		{"neither", []string{"edd", "odd"}, app.Features{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			for _, dir := range tc.dirs {
				if err := os.MkdirAll(filepath.Join(root, filepath.FromSlash(dir)), 0o755); err != nil {
					t.Fatalf("setup: %v", err)
				}
			}

			got, err := fsstore.New().Features(root)

			if err != nil || !reflect.DeepEqual(got, tc.want) {
				t.Errorf("Features() = %+v, %v; want %+v and no error", got, err, tc.want)
			}
		})
	}
}

// A link or a file where edd, edd/review-results, odd or odd/review-results should be a directory is refused, even when
// the other folder is fine.
func TestUnionFeaturesRefuseALinkOrAFileInEitherFolder(t *testing.T) {
	for _, tc := range []struct {
		name  string
		setup func(t *testing.T, root string)
	}{
		{"edd is a link", func(t *testing.T, root string) {
			mustWrite(t, filepath.Join(root, "elsewhere", "review-results", "x", "f"), "x")
			mustWrite(t, filepath.Join(oddFeatureDir(root, "a"), "f"), "x")
			if err := os.Symlink("elsewhere", filepath.Join(root, "edd")); err != nil {
				t.Fatalf("setup: %v", err)
			}
		}},
		{"edd/review-results is a file", func(t *testing.T, root string) {
			mustWrite(t, filepath.Join(root, "edd", "review-results"), "x")
			mustWrite(t, filepath.Join(oddFeatureDir(root, "a"), "f"), "x")
		}},
		{"odd is a link", func(t *testing.T, root string) {
			mustWrite(t, filepath.Join(eddFeatureDir(root, "a"), "f"), "x")
			if err := os.Symlink("elsewhere", filepath.Join(root, "odd")); err != nil {
				t.Fatalf("setup: %v", err)
			}
		}},
		{"odd/review-results is a link", func(t *testing.T, root string) {
			mustWrite(t, filepath.Join(eddFeatureDir(root, "a"), "f"), "x")
			mustWrite(t, filepath.Join(root, "odd", "tasks", "t"), "x")
			if err := os.Symlink("tasks", filepath.Join(root, "odd", "review-results")); err != nil {
				t.Fatalf("setup: %v", err)
			}
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			tc.setup(t, root)

			got, err := fsstore.New().Features(root)

			if !errors.Is(err, fsstore.ErrNotADirectory) || !reflect.DeepEqual(got, app.Features{}) {
				t.Errorf("Features() = %+v, %v; want nothing and an error that is ErrNotADirectory", got, err)
			}
		})
	}
}
