package skillsfs

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/skills"
)

// ProjectLocks is the skills.ProjectLockStore of the real file system: the lock of a project is
// read from the place the domain answers (skills.LocateProjectLock) for what the project holds. It
// holds nothing: the zero value is ready, and it returns the failure of the system as it is, so a
// project with no lock is an error that is fs.ErrNotExist and the words of every other refusal of a
// read are the system's.
type ProjectLocks struct{}

var _ skills.ProjectLockStore = ProjectLocks{}

// ReadLock reads the lock of the project whose root directory is root, and says where the project
// keeps it.
func (ProjectLocks) ReadLock(root string) (string, []byte, error) {
	rel, err := skills.LocateProjectLock(holds(root, skills.ProjectLockRelPath), holds(root, skills.LegacyProjectLockRelPath))
	if err != nil {
		return rel, nil, err
	}
	data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
	return rel, data, err
}

// holds says whether there is something at rel in the project, or something that keeps that from
// being told, which the read of it then says.
func holds(root, rel string) bool {
	_, err := os.Lstat(filepath.Join(root, filepath.FromSlash(rel)))
	return !errors.Is(err, fs.ErrNotExist)
}
