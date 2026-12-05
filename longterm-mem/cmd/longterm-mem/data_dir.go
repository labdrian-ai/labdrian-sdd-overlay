package main

import (
	"os"
	"path/filepath"
)

// The overlay's data directory under the home, which this module keeps its state, its binary and its
// vault registry in. The names are engine/brand's (DataDirName, LegacyDataDirName), written again
// here because the engine is another module; a test there holds the two alike.
const (
	dataDirName       = ".trysm"
	legacyDataDirName = ".labdrian-overlay"
)

// dataDir is the data directory under home. The overlay moves an installation to dataDirName on its
// next command and leaves the former path linked to it, so legacyDataDirName is answered only while
// it is a directory and nothing is under the new name: writing there instead would make the new
// directory beside the old one, which the move then leaves apart.
func dataDir(home string) string {
	current := filepath.Join(home, dataDirName)
	if _, err := os.Lstat(current); err == nil {
		return current
	}
	former := filepath.Join(home, legacyDataDirName)
	if info, err := os.Stat(former); err == nil && info.IsDir() {
		return former
	}
	return current
}
