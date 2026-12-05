package skillsfs_test

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/skills"
	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/skills/skillsfs"
)

func TestProjectLocksReadTheLockWhereTheProjectKeepsIt(t *testing.T) {
	for name, dir := range map[string]string{"born as trysm": ".trysm", "born under the former name": ".labdrian"} {
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			put(t, filepath.Join(root, dir, "procedural-skills.lock.json"), `{"version": 1}`)

			rel, got, err := skillsfs.ProjectLocks{}.ReadLock(root)

			if want := dir + "/procedural-skills.lock.json"; rel != want || err != nil || string(got) != `{"version": 1}` {
				t.Errorf("ReadLock = %q, %q, %v, want the bytes of %s", rel, got, err, want)
			}
		})
	}
}

func TestProjectLocksRefuseAProjectThatHasALockAtBothPlaces(t *testing.T) {
	root := t.TempDir()
	put(t, filepath.Join(root, ".trysm", "procedural-skills.lock.json"), `{"version": 1}`)
	put(t, filepath.Join(root, ".labdrian", "procedural-skills.lock.json"), `{"version": 1}`)

	_, data, err := skillsfs.ProjectLocks{}.ReadLock(root)

	if err == nil || errors.Is(err, fs.ErrNotExist) || data != nil || !strings.Contains(err.Error(), ".labdrian/") || !strings.Contains(err.Error(), ".trysm/") {
		t.Errorf("ReadLock = %q, %v, want a refusal that names both", data, err)
	}
}

func TestProjectLocksSayAProjectWithNoLockWithTheErrorThatMeansAbsent(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, ".labdrian"), 0o755); err != nil {
		t.Fatal(err)
	}

	rel, _, err := skillsfs.ProjectLocks{}.ReadLock(root)

	if !errors.Is(err, fs.ErrNotExist) || rel != skills.ProjectLockRelPath {
		t.Errorf("ReadLock of a project with no lock: %q, %v, want %q and fs.ErrNotExist", rel, err, skills.ProjectLockRelPath)
	}
}

// A lock that is a directory is not "no lock": the failure is the system's and is not
// fs.ErrNotExist, so a verb refuses instead of replacing it with an empty one. So is a product
// directory that is a file, under either name.
func TestProjectLocksDoNotTakeALockThatCannotBeReadForAbsent(t *testing.T) {
	for name, arrange := range map[string]func(root string) error{
		"a lock that is a directory": func(root string) error { return os.MkdirAll(skills.ProjectLockPath(root), 0o755) },
		"a former directory that is a file": func(root string) error {
			return os.WriteFile(filepath.Join(root, ".labdrian"), nil, 0o644)
		},
	} {
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			if err := arrange(root); err != nil {
				t.Fatal(err)
			}

			if _, _, err := (skillsfs.ProjectLocks{}).ReadLock(root); err == nil || errors.Is(err, fs.ErrNotExist) {
				t.Errorf("ReadLock: %v, want a failure that is not fs.ErrNotExist", err)
			}
		})
	}
}
