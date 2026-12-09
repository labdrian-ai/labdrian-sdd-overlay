package fsstore

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/gitprov"
	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/reviewreceipt"
)

var _ reviewreceipt.FeatureCatalog = Store{}

// A feature's receipts are in edd/review-receipts/<feature>/ under the root openspec/ is found
// under, beside the feature's work docs/playbook/works/<feature>/: Location says so, Write
// puts the exact bytes there privately, and Read gives them back or says none are persisted.
func TestAFeaturesReceiptsAreUnderEddReviewReceipts(t *testing.T) {
	root := t.TempDir()
	s := newStore(t, root, &locator{})
	dest := reviewreceipt.InFeature("consolidation-phase9")
	name := "review-939c22285467c2b0.review-state.json"

	want := filepath.Join(root, "edd", "review-receipts", "consolidation-phase9", name)
	if got := s.Location(dest, name); got != want {
		t.Fatalf("Location = %q, want %q", got, want)
	}
	if _, err := s.Read(dest, name); !errors.Is(err, reviewreceipt.ErrNotPersisted) {
		t.Errorf("Read before the write = %v, want ErrNotPersisted", err)
	}
	data := []byte("{\"exact\": \"bytes\"}\n")
	if err := s.Write(dest, name, data); err != nil {
		t.Fatalf("Write: %v", err)
	}
	if got, err := os.ReadFile(want); err != nil || string(got) != string(data) {
		t.Errorf("persisted %q, %v, want %q", got, err, data)
	}
	if info, err := os.Stat(want); err != nil || info.Mode().Perm() != 0o600 {
		t.Errorf("mode = %v, %v, want 0600", info, err)
	}
	if got, err := s.Read(dest, name); err != nil || string(got) != string(data) {
		t.Errorf("Read = %q, %v", got, err)
	}
	if _, err := os.Stat(filepath.Join(root, "openspec")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("a feature's write touched openspec/: %v", err)
	}
}

// The feature folder is found under the same root as openspec/: the toplevel the locator
// reports, from a subdirectory of a project whose toplevel has openspec/changes.
func TestAFeatureFolderIsUnderTheRootOpenspecIsFoundUnder(t *testing.T) {
	top := t.TempDir()
	sub := filepath.Join(top, "sub")
	write(t, filepath.Join(top, "openspec", "changes", "a", "tasks.md"), "x")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	s := newStore(t, sub, &locator{obs: gitprov.Observation{Toplevel: top}})
	if err := s.Write(reviewreceipt.InFeature("f"), "review-a.json", []byte("{}")); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(top, "edd", "review-receipts", "f", "review-a.json")); err != nil {
		t.Errorf("the receipt is not under the toplevel: %v", err)
	}
	if got, err := s.Features(); err != nil || !reflect.DeepEqual(got, []string{"f"}) {
		t.Errorf("Features = %v, %v, want [f]", got, err)
	}
}

// The features are the directories under edd/review-receipts and the legacy odd/review-receipts
// (edd-rename-2), by name, sorted, each once; a project without either folder has none, and a
// folder that is there and cannot be read is an error that names it.
func TestFeaturesAreTheDirectoriesUnderBothReviewReceiptsFolders(t *testing.T) {
	for _, folder := range []string{"edd", "odd"} {
		t.Run(folder, func(t *testing.T) {
			root := t.TempDir()
			s := newStore(t, root, &locator{})
			if got, err := s.Features(); err != nil || got != nil {
				t.Errorf("Features without the folder = %v, %v, want none", got, err)
			}

			base := filepath.Join(root, folder, "review-receipts")
			for _, d := range []string{"zeta", "alpha"} {
				if err := os.MkdirAll(filepath.Join(base, d), 0o755); err != nil {
					t.Fatal(err)
				}
			}
			write(t, filepath.Join(base, "a-file.json"), "not a feature")
			if err := os.Symlink(filepath.Join(base, "alpha"), filepath.Join(base, "a-link")); err != nil {
				t.Logf("symlinks unavailable: %v", err)
			}
			if got, err := s.Features(); err != nil || !reflect.DeepEqual(got, []string{"alpha", "zeta"}) {
				t.Errorf("Features = %v, %v, want [alpha zeta]", got, err)
			}

			blocked := t.TempDir()
			write(t, filepath.Join(blocked, folder, "review-receipts"), "a file where the folder should be")
			_, err := newStore(t, blocked, &locator{}).Features()
			if want := "read " + filepath.Join(blocked, folder, "review-receipts") + ": "; err == nil || !strings.HasPrefix(err.Error(), want) {
				t.Errorf("Features = %v, want an error that starts with %q", err, want)
			}
		})
	}

	root := t.TempDir()
	for _, dir := range []string{"odd/review-receipts/beta", "odd/review-receipts/alpha", "edd/review-receipts/alpha", "edd/review-receipts/gamma"} {
		if err := os.MkdirAll(filepath.Join(root, filepath.FromSlash(dir)), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if got, err := newStore(t, root, &locator{}).Features(); err != nil || !reflect.DeepEqual(got, []string{"alpha", "beta", "gamma"}) {
		t.Errorf("Features of both folders = %v, %v, want [alpha beta gamma]", got, err)
	}
}

// A receipt persisted before the rename, in odd/review-receipts/<feature>/, is still persisted:
// Read gives its bytes back when edd holds none of that name, so capture leaves it where it is and
// writes no copy, and the hook counts it. A receipt in edd is read from edd.
func TestAReceiptInTheLegacyFolderOfAFeatureIsStillPersisted(t *testing.T) {
	root := t.TempDir()
	s := newStore(t, root, &locator{})
	dest := reviewreceipt.InFeature("f")
	write(t, filepath.Join(root, "odd", "review-receipts", "f", "review-old.json"), "legacy")
	write(t, filepath.Join(root, "edd", "review-receipts", "f", "review-new.json"), "new")

	if got, err := s.Read(dest, "review-old.json"); err != nil || string(got) != "legacy" {
		t.Errorf("Read of a legacy receipt = %q, %v, want its bytes", got, err)
	}
	if got, err := s.Read(dest, "review-new.json"); err != nil || string(got) != "new" {
		t.Errorf("Read of a receipt of edd = %q, %v, want its bytes", got, err)
	}
	_, err := s.Read(dest, "review-none.json")
	if !errors.Is(err, reviewreceipt.ErrNotPersisted) || !strings.Contains(err.Error(), filepath.Join(root, "edd", "review-receipts", "f", "review-none.json")) {
		t.Errorf("Read of a receipt in neither folder = %v, want ErrNotPersisted naming the edd path", err)
	}

	// A name in both folders is read when the two files hold the same bytes, and refused when they differ, naming
	// both, so a receipt of one folder never silently stands for a different one of the other (edd-rename-2).
	write(t, filepath.Join(root, "odd", "review-receipts", "f", "review-copy.json"), "same")
	write(t, filepath.Join(root, "edd", "review-receipts", "f", "review-copy.json"), "same")
	if got, err := s.Read(dest, "review-copy.json"); err != nil || string(got) != "same" {
		t.Errorf("Read of a copy in both folders = %q, %v, want its bytes", got, err)
	}
	write(t, filepath.Join(root, "odd", "review-receipts", "f", "review-two.json"), "legacy")
	write(t, filepath.Join(root, "edd", "review-receipts", "f", "review-two.json"), "other")
	two, twoErr := s.Read(dest, "review-two.json")
	if twoErr == nil || errors.Is(twoErr, reviewreceipt.ErrNotPersisted) || two != nil ||
		!strings.Contains(twoErr.Error(), filepath.Join(root, "odd", "review-receipts", "f", "review-two.json")) ||
		!strings.Contains(twoErr.Error(), filepath.Join(root, "edd", "review-receipts", "f", "review-two.json")) {
		t.Errorf("Read of two receipts that differ = %q, %v, want no bytes and a refusal naming both files", two, twoErr)
	}

	// Location names the file Read reads: the legacy one when only it is there, edd otherwise. A link is followed,
	// as Read follows it, so a dangling link in edd is no receipt of edd.
	if err := os.Symlink("nowhere", filepath.Join(root, "edd", "review-receipts", "f", "review-old.json")); err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]string{
		"review-old.json":  filepath.Join(root, "odd", "review-receipts", "f", "review-old.json"),
		"review-new.json":  filepath.Join(root, "edd", "review-receipts", "f", "review-new.json"),
		"review-none.json": filepath.Join(root, "edd", "review-receipts", "f", "review-none.json"),
	} {
		if got := s.Location(dest, name); got != want {
			t.Errorf("Location(%s) = %q, want %q", name, got, want)
		}
	}
	if got, err := s.Read(dest, "review-old.json"); err != nil || string(got) != "legacy" {
		t.Errorf("Read of a legacy receipt behind a dangling link in edd = %q, %v, want the legacy bytes", got, err)
	}
}

// A legacy path that cannot be read is an error, even when edd holds a receipt of that name: the store
// cannot tell whether the legacy folder holds a different receipt, and it fails closed as the results
// store does (edd-rename-2). Location then names the legacy path when edd has none, the file Read
// reports.
func TestALegacyPathThatCannotBeReadIsRefused(t *testing.T) {
	root := t.TempDir()
	s := newStore(t, root, &locator{})
	dest := reviewreceipt.InFeature("f")
	write(t, filepath.Join(root, "edd", "review-receipts", "f", "review-a.json"), "edd")
	legacyDir := filepath.Join(root, "odd", "review-receipts", "f", "review-a.json")
	if err := os.MkdirAll(legacyDir, 0o755); err != nil {
		t.Fatal(err)
	}
	got, err := s.Read(dest, "review-a.json")
	if err == nil || errors.Is(err, reviewreceipt.ErrNotPersisted) || got != nil || !strings.Contains(err.Error(), legacyDir) {
		t.Errorf("Read with a legacy path that is a directory = %q, %v, want no bytes and an error naming %s", got, err, legacyDir)
	}

	// The legacy folder of feature g is a file, so nothing under it can be looked at.
	write(t, filepath.Join(root, "odd", "review-receipts", "g"), "not a folder")
	want := filepath.Join(root, "odd", "review-receipts", "g", "review-b.json")
	if got := s.Location(reviewreceipt.InFeature("g"), "review-b.json"); got != want {
		t.Errorf("Location with a legacy folder that cannot be looked at = %q, want %q", got, want)
	}
	if _, err := s.Read(reviewreceipt.InFeature("g"), "review-b.json"); err == nil || errors.Is(err, reviewreceipt.ErrNotPersisted) || !strings.Contains(err.Error(), want) {
		t.Errorf("Read with a legacy folder that cannot be looked at = %v, want an error naming %s", err, want)
	}
}

// A destination of no kind the domain names is refused, never written somewhere guessed.
func TestADestinationOfNoKindIsRefused(t *testing.T) {
	root := t.TempDir()
	s := newStore(t, root, &locator{})
	if err := s.Write(reviewreceipt.Destination{Name: "x"}, "review-a.json", []byte("{}")); err == nil {
		t.Error("Write accepted a destination of no kind")
	}
	if _, err := s.Read(reviewreceipt.Destination{Name: "x"}, "review-a.json"); err == nil || errors.Is(err, reviewreceipt.ErrNotPersisted) {
		t.Errorf("Read of a destination of no kind = %v, want a refusal", err)
	}
	if entries, _ := os.ReadDir(root); len(entries) != 0 {
		t.Errorf("a refused destination left %v behind", entries)
	}
}
