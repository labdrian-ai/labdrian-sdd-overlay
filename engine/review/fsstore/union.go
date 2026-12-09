package fsstore

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"

	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/review"
	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/review/app"
)

// Union is the Results port over both results folders of a working tree (edd-rename-2): the folder the engine writes,
// edd/review-results, and the legacy odd/review-results that repositories where trysm was installed before the
// rename still hold. Each folder is a Store, with every promise of one. What Union adds is the rules of a mixed
// repository:
//
//   - Names are the union of the names of the feature in both folders, sorted, each once, so the number of the next
//     record counts both and a new record never takes a number a legacy one holds.
//   - A name that one folder holds is read from it. A name that both hold is read only when the two files are the same
//     bytes (a copy); when they differ the read is ErrConflict and returns no bytes, so a file of one folder never
//     silently overrides a different one of the other. Neither is app.ErrNotFound. An error names the path of the
//     file that was read, the legacy path for a legacy file.
//   - Create writes to edd only, and a name that the legacy folder of the feature holds is taken: app.ErrExists, and
//     nothing is written. A name the legacy folder takes while Create links it is ErrConflict (see Create).
//   - Lock is taken on the edd directory of the feature, made first (as Create makes it) when only the legacy one
//     exists. A feature in neither folder is app.ErrNotFound and nothing is made.
//   - Features is Tracked when either folder is a directory, and lists the features of both, sorted, each once. A link
//     or a file where edd, edd/review-results, odd or odd/review-results should be a directory is ErrNotADirectory.
//
// The zero value serves no folder: use New.
type Union struct {
	edd, legacy Store
}

// New is the adapter of the Results port over edd/review-results and the legacy odd/review-results.
func New() Union {
	return Union{edd: Store{rel: review.ResultsDir}, legacy: Store{rel: review.LegacyResultsDir}}
}

// Names lists the names of the feature in both folders, sorted, each once.
func (u Union) Names(root, feature string) ([]string, error) {
	names, err := u.edd.Names(root, feature)
	if err != nil {
		return nil, err
	}
	legacy, err := u.legacy.Names(root, feature)
	if err != nil {
		return nil, err
	}
	names = append(names, legacy...)
	slices.Sort(names)
	return slices.Compact(names), nil
}

// Read returns the bytes of the file called name from the folder that holds it, or from both when they hold the same
// bytes (see Union).
func (u Union) Read(root, feature, name string) ([]byte, error) {
	fresh, freshErr := u.edd.Read(root, feature, name)
	legacy, legacyErr := u.legacy.Read(root, feature, name)
	switch {
	case freshErr != nil && !errors.Is(freshErr, app.ErrNotFound):
		return nil, freshErr
	case legacyErr != nil && !errors.Is(legacyErr, app.ErrNotFound):
		return nil, legacyErr
	case freshErr == nil && legacyErr == nil:
		if !bytes.Equal(fresh, legacy) {
			return nil, fmt.Errorf("%w: %s and %s", ErrConflict,
				filepath.Join(root, u.edd.folder(), feature, name), filepath.Join(root, u.legacy.folder(), feature, name))
		}
		return fresh, nil
	case freshErr == nil:
		return fresh, nil
	case legacyErr == nil:
		return legacy, nil
	}
	return nil, freshErr
}

// Path is the path of the file Read reads, relative to the root and written with '/': the one of the legacy folder
// when edd has no entry of the name and the legacy folder has one or cannot be looked at (Read then reports the
// legacy folder's error), the one of edd otherwise (a name in neither is where Create puts it). A folder has an entry
// of the name when its walk to the directory of the feature ends in one and Lstat finds the name there; a walk that
// fails, a link in the way included, is a folder Read reports on. The decision is a look of its own, not Read's: a
// file moved between the two can be named in the other folder.
func (u Union) Path(root, feature, name string) string {
	if !holds(u.edd, root, feature, name) && holds(u.legacy, root, feature, name) {
		return u.legacy.Path(root, feature, name)
	}
	return u.edd.Path(root, feature, name)
}

// holds says whether Read of the store would answer with something other than app.ErrNotFound for name: it walks to
// the directory of the feature as Read does, so a link or a file on the way is a folder that answers, and looks at the
// name without following it.
func holds(s Store, root, feature, name string) bool {
	loc, found, err := s.walk(root, feature, false)
	switch {
	case err != nil:
		return true
	case !found:
		return false
	}
	_, err = os.Lstat(filepath.Join(loc.dir, name))
	return !errors.Is(err, fs.ErrNotExist)
}

// Create stores data under name in the edd folder, unless the legacy folder of the feature holds the name.
//
// An installation older than the rename writes the legacy folder with no knowledge of edd, and takes no lock this
// one waits on, so it can take the name between the look at the legacy folder and the link in edd. Nothing makes the
// two steps one, so Create looks at the legacy folder again once the file is linked: a name that the legacy folder
// then holds with other bytes is ErrConflict, naming both files, and the file of edd stays as it was written (a
// store never deletes a result). Every reader refuses the head until a person removes one of the two; this says so
// at the write instead of at the next read. A second look that cannot be made says the file was stored.
func (u Union) Create(root, feature, name string, data []byte) error {
	if err := checkName(name); err != nil {
		return err
	}
	taken, err := u.legacy.Names(root, feature)
	if err != nil {
		return err
	}
	if slices.Contains(taken, name) {
		return fmt.Errorf("%w: %s", app.ErrExists, filepath.Join(root, u.legacy.folder(), feature, name))
	}
	// A file that is linked but whose directory was not flushed (app.ErrNotFlushed) is stored: it gets the second look
	// too, and what the caller is told with no conflict is still that the flush failed.
	created := u.edd.Create(root, feature, name, data)
	if created != nil && !errors.Is(created, app.ErrNotFlushed) {
		return created
	}
	if err := u.checkLegacyDidNotTake(root, feature, name, data); err != nil {
		return err
	}
	return created
}

// checkLegacyDidNotTake is the second look of Create, made once the file is stored: nil when the legacy folder still
// does not hold name, or holds it with the bytes that were just stored (a copy). Every error it returns says the file
// is stored, so a caller does not take it for a failed write and store the record again under the next number.
func (u Union) checkLegacyDidNotTake(root, feature, name string, data []byte) error {
	stored := filepath.Join(root, u.edd.folder(), feature, name)
	taken, err := u.legacy.Names(root, feature)
	if err != nil {
		return fmt.Errorf("%s was stored, but the second look at the legacy folder failed: %w", stored, err)
	}
	if !slices.Contains(taken, name) {
		return nil
	}
	legacyPath := filepath.Join(root, u.legacy.folder(), feature, name)
	legacy, err := u.legacy.Read(root, feature, name)
	if err != nil {
		return fmt.Errorf("%s was stored, but the second look at %s failed: %w", stored, legacyPath, err)
	}
	if bytes.Equal(legacy, data) {
		return nil
	}
	return fmt.Errorf("%w: %s was stored, and %s took the same name meanwhile; remove one of them", ErrConflict, stored, legacyPath)
}

// Lock takes the lock of the edd directory of the feature, making it when only the legacy directory exists.
func (u Union) Lock(root, feature string) (func(), error) {
	unlock, err := u.edd.Lock(root, feature)
	if !errors.Is(err, app.ErrNotFound) {
		return unlock, err
	}
	_, legacyFound, walkErr := u.legacy.walk(root, feature, false)
	switch {
	case walkErr != nil:
		return nil, walkErr
	case !legacyFound:
		return nil, err
	}
	if err := u.edd.ensure(root, feature); err != nil {
		return nil, err
	}
	return u.edd.Lock(root, feature)
}

// Features is what the tree says of the features it keeps, in either folder.
func (u Union) Features(root string) (app.Features, error) {
	fresh, err := u.edd.Features(root)
	if err != nil {
		return app.Features{}, err
	}
	legacy, err := u.legacy.Features(root)
	if err != nil {
		return app.Features{}, err
	}
	names := append(fresh.Names, legacy.Names...)
	slices.Sort(names)
	return app.Features{Tracked: fresh.Tracked || legacy.Tracked, Names: slices.Compact(names)}, nil
}
