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
//     nothing is written.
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
// legacy folder's error), the one of edd otherwise (a name in neither is where Create puts it). Whether a folder
// holds the name is what Lstat says of the path; the walk and the checks are Read's, and a file moved between the
// two can be named in the other folder.
func (u Union) Path(root, feature, name string) string {
	fresh := u.edd.Path(root, feature, name)
	if _, err := os.Lstat(filepath.Join(root, filepath.FromSlash(fresh))); !errors.Is(err, fs.ErrNotExist) {
		return fresh
	}
	legacy := u.legacy.Path(root, feature, name)
	if _, err := os.Lstat(filepath.Join(root, filepath.FromSlash(legacy))); !errors.Is(err, fs.ErrNotExist) {
		return legacy
	}
	return fresh
}

// Create stores data under name in the edd folder, unless the legacy folder of the feature holds the name.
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
	return u.edd.Create(root, feature, name, data)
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
