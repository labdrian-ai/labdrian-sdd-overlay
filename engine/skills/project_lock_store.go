package skills

import (
	"fmt"
	"path/filepath"
)

// LocateProjectLock is where a project keeps its lock, given at which of the two places it holds
// something: ProjectLockRelPath, or LegacyProjectLockRelPath while it holds something only there
// (trysm-launch-21). A project that holds something at both is refused: which of the two records
// count is not for the program to guess.
func LocateProjectLock(current, former bool) (string, error) {
	switch {
	case current && former:
		return ProjectLockRelPath, fmt.Errorf("the project has a lock at both %s and %s: keep the one whose records are right and remove the other", ProjectLockRelPath, LegacyProjectLockRelPath)
	case former:
		return LegacyProjectLockRelPath, nil
	}
	return ProjectLockRelPath, nil
}

// lockPlace is the place of the lock a planner was told, ProjectLockRelPath when it was told none.
func lockPlace(told string) string {
	if told == "" {
		return ProjectLockRelPath
	}
	return told
}

// ProjectLockStore is where the project lock is read from: the file that records which skills a
// project has, the procedural ones that `project-register` wrote and the install records of
// `skills install` and `adopt`. The domain decides where it lives (ProjectLockPath) and what a
// missing or unreadable one means; the store only reads. Every verb that reads a project's lock
// reads it through here, so a test or another medium can stand where the files of a project stand.
//
// What a verb writes back goes through ProjectFS with the plan that carries it, because the lock
// is the commit marker of the plan and is staged and renamed with the files it covers.
type ProjectLockStore interface {
	// ReadLock reads the lock of the project whose root directory is root and says where the
	// project keeps it (LocateProjectLock), relative to that root: the place a verb writes it back
	// to. An error that is fs.ErrNotExist means the project has no lock yet, which is an answer for
	// the verbs that create it; any other means the lock could not be read, and a verb refuses
	// rather than replace what it cannot read with an empty lock, which would disown everything
	// recorded in it.
	ReadLock(root string) (rel string, data []byte, err error)
}

// ProjectLockPath returns where a new project, whose root directory is root, keeps its lock.
func ProjectLockPath(root string) string {
	return filepath.Join(root, filepath.FromSlash(ProjectLockRelPath))
}
