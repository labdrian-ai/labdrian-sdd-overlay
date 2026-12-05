// Package homemigration moves what an installation made under the product's old name keeps under the
// home of its owner to the new name, and leaves at the old path a link to the new one for one version
// (trysm-launch-3, trysm-launch-22): what has the old path written in it, such as a registered MCP
// server, keeps working, and nothing is split between two directories.
package homemigration

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/brand"
)

// ErrBothExist: there is a directory under the old name and another thing under the new one. Which
// of the two holds what the owner means to keep is not for the program to guess, so neither is touched.
var ErrBothExist = errors.New("both the old and the new directory exist")

// Move is a directory that changed its name. From and To are in the same directory.
type Move struct{ From, To string }

// Moves are the directories of an installation: the data directory under home, and the product's
// directory under the state home. An empty or relative root gives no move.
func Moves(home, stateHome string) []Move {
	var moves []Move
	add := func(root, from, to string) {
		if filepath.IsAbs(root) {
			moves = append(moves, Move{From: filepath.Join(root, from), To: filepath.Join(root, to)})
		}
	}
	add(home, brand.LegacyDataDirName, brand.DataDirName)
	add(stateHome, brand.LegacyStateNamespace, brand.StateNamespace)
	return moves
}

// Apply renames From to To and links From to To, and reports whether it did. There is nothing to do,
// and no error, when From is not a directory (or a link to one) or already leads to To. From that is
// itself a link is renamed as the link it is. When the link cannot be made the rename is undone, so
// a move is done whole or not at all; should something make From again between the two steps and
// write into it, the rename cannot be undone and the error says where the moved directory is. Any
// number of processes may apply the same move at once: one of them does it.
func Apply(m Move) (moved bool, err error) {
	from, err := os.Stat(m.From)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return false, nil
	case err != nil:
		return false, err
	case !from.IsDir():
		return false, nil
	}
	// Lstat, so that a link under the new name that leads nowhere is not renamed over.
	switch _, err := os.Lstat(m.To); {
	case err == nil:
		to, err := os.Stat(m.To)
		if (err == nil && os.SameFile(from, to)) || movedByAnother(m) {
			return false, nil
		}
		return false, bothExist(m)
	case !errors.Is(err, fs.ErrNotExist):
		return false, err
	}
	if err := os.Rename(m.From, m.To); err != nil {
		if movedByAnother(m) {
			return false, nil
		}
		return false, err
	}
	// The link is relative: a home that is copied or moved keeps leading to itself.
	if err := os.Symlink(filepath.Base(m.To), m.From); err != nil {
		if back := os.Rename(m.To, m.From); back != nil {
			return false, errors.Join(err, fmt.Errorf("what was at %s is now at %s: %w", m.From, m.To, back))
		}
		return false, err
	}
	return true, nil
}

func bothExist(m Move) error {
	return fmt.Errorf("%w: %s and %s", ErrBothExist, m.From, m.To)
}

// movedByAnother says whether another process did this move, or is doing it: From leads to To, or it
// is gone and To is a directory.
func movedByAnother(m Move) bool {
	to, err := os.Stat(m.To)
	if err != nil || !to.IsDir() {
		return false
	}
	from, err := os.Stat(m.From)
	if errors.Is(err, fs.ErrNotExist) {
		return true
	}
	return err == nil && os.SameFile(from, to)
}
