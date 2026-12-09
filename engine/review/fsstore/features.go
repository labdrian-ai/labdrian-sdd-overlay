package fsstore

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/review"
	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/review/app"
)

// Features says whether the working tree under root keeps features in the folder this store serves, which it does when
// that folder (edd/review-results, for the zero value) is a directory in it (docs/playbook/works is no mark: every
// project with the playbook has it), and lists the features that have a results directory, sorted (own-rdd T6a, S6).
// It makes nothing and follows no link: a link or a file where the folder or the directory above it (edd or odd)
// should be a directory is ErrNotADirectory, and a link, a file or a name that is not a feature
// (review.CheckFeature) inside the folder is not a feature. It works by path on every platform: it only reads names,
// and whatever is done with a name afterwards goes through Names, which walks to the directory as it always does.
func (s Store) Features(root string) (app.Features, error) {
	parent, _, _ := strings.Cut(s.folder(), "/")
	above, err := plainDirectory(filepath.Join(root, parent))
	if err != nil || !above {
		return app.Features{}, err
	}
	results := filepath.Join(root, s.folder())
	kept, err := plainDirectory(results)
	if err != nil {
		return app.Features{}, err
	}
	features := app.Features{Tracked: kept}
	if !kept {
		return features, nil
	}
	entries, err := os.ReadDir(results)
	if err != nil {
		return app.Features{}, fmt.Errorf("list %s: %w", results, err)
	}
	for _, entry := range entries {
		if entry.IsDir() && review.CheckFeature(entry.Name()) == nil {
			features.Names = append(features.Names, entry.Name())
		}
	}
	return features, nil
}

// plainDirectory says whether a directory is at path. Nothing there is false, and a link or a file there is
// ErrNotADirectory.
func plainDirectory(path string) (bool, error) {
	info, err := os.Lstat(path)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return false, nil
	case err != nil:
		return false, fmt.Errorf("inspect %s: %w", path, err)
	case !info.IsDir():
		return false, fmt.Errorf("%w: %s", ErrNotADirectory, path)
	}
	return true, nil
}
