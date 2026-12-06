package settingsfile

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/brand"
	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/settings"
)

// formerOutputStyleCopies are the SHA-256 digests of every version of the style file the product shipped
// under the former name (the commits 22e597e7, c17f1a23 and d53bce21 of output-styles/labdrian.md): a file
// in the output styles directory that equals one of them is a copy an earlier apply deployed, and nothing
// else is. A file that equals none was edited, or is not ours, and is never removed.
var formerOutputStyleCopies = map[string]bool{
	"13fe6a1953af700794e656304bfdcd6422f0068f4f220e3ba3fa9e57ab1bc1cb": true,
	"3c556c6f9c51b2eb3e1067bcd6b91855cc7ebf9e5794fbdcaec178d0050231e8": true,
	"f6a0f414d9ad4df6a3850720f314ebbe75600fccbc6f2bd4bba95bcd977e53df": true,
}

// outputStyleDeployed reports whether the style file of the current name is in place beside the
// settings file at settingsPath, in the output styles directory of the same Claude Code home.
func outputStyleDeployed(settingsPath string) bool {
	info, err := os.Stat(filepath.Join(filepath.Dir(settingsPath), "output-styles", brand.OutputStyleName+".md"))
	return err == nil && info.Mode().IsRegular()
}

// Retirement says what RetireFormerOutputStyle did and why.
type Retirement string

const (
	// RetiredAbsent: there is no style file under the former name.
	RetiredAbsent Retirement = "absent"
	// RetiredRemoved: the file was a copy the product shipped, and it was removed.
	RetiredRemoved Retirement = "removed"
	// RetiredInUse: the "outputStyle" key still names the former style, so the file stays until install-hooks
	// changes the key.
	RetiredInUse Retirement = "in-use"
	// RetiredKept: the file is not a copy the product shipped (it was edited, or it is not a regular
	// file), so it stays.
	RetiredKept Retirement = "kept"
	// RetiredUnread: the settings file beside the directory, or the style file, cannot be read, so
	// whether the file can go is not known, and it stays. RetireFormerOutputStyle returns the error with it.
	RetiredUnread Retirement = "unread"
)

// RetireFormerOutputStyle removes the style file an earlier apply deployed under the former name from dir,
// the output styles directory of a Claude Code home, and says what it did. It removes the file only when
// it is a regular file equal to a copy the product shipped and the settings.json of that home does not
// name the former style: a session whose key names a file that is gone loads no style.
func RetireFormerOutputStyle(dir string) (Retirement, error) {
	// The settings file is the one beside the directory, so the directory is made absolute and clean first:
	// with a trailing slash, filepath.Dir would name the directory itself and no settings file would be found.
	dir, err := filepath.Abs(dir)
	if err != nil {
		return RetiredUnread, fmt.Errorf("output style: %w", err)
	}
	path := filepath.Join(dir, brand.LegacyOutputStyleName+".md")
	info, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return RetiredAbsent, nil
	}
	if err != nil {
		return RetiredUnread, fmt.Errorf("output style: %w", err)
	}
	doc, _, err := (File{Path: filepath.Join(filepath.Dir(dir), "settings.json")}).Read()
	if err != nil {
		return RetiredUnread, err
	}
	if settings.OutputStyleHoldsFormerName(doc.Root()) {
		return RetiredInUse, nil
	}
	if !info.Mode().IsRegular() {
		return RetiredKept, nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return RetiredUnread, fmt.Errorf("output style: %w", err)
	}
	sum := sha256.Sum256(data)
	if !formerOutputStyleCopies[hex.EncodeToString(sum[:])] {
		return RetiredKept, nil
	}
	if err := os.Remove(path); err != nil {
		return "", fmt.Errorf("output style: %w", err)
	}
	return RetiredRemoved, nil
}
