package shelltest

// The former name of the command was an alias for one version (trysm-launch-3), and that version is
// over: an install leaves no `labdrian` command, and a directory under the former name is left where
// it is (trysm-launch-22).

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/overlaytest"
)

func TestAnInstallLeavesNoCommandOfTheFormerName(t *testing.T) {
	overlaytest.RequireBash(t)
	home := t.TempDir()
	bin := filepath.Join(home, ".local", "bin")

	installed := overlaytest.Capture(t, func() *exec.Cmd {
		cmd := exec.Command(overlaytest.Script(t), "install-alias")
		cmd.Dir, cmd.Env = t.TempDir(), locationEnv(home)
		return cmd
	}())

	if installed.Exit != 0 {
		t.Fatalf("install-alias = %+v", installed)
	}
	entries, err := os.ReadDir(bin)
	if err != nil || len(entries) != 1 || entries[0].Name() != "trysm" {
		t.Errorf("%s holds %v (%v), want the command trysm alone", bin, entries, err)
	}
	for _, name := range []string{"labdrian", "labdrian-overlay"} {
		path := filepath.Join(overlaytest.RepoRoot(t), "bin", name)
		if _, err := os.Lstat(path); !os.IsNotExist(err) {
			t.Errorf("the checkout still carries %s (%v)", path, err)
		}
	}
}

func TestADirectoryUnderTheFormerNameIsLeftWhereItIs(t *testing.T) {
	overlaytest.RequireBash(t)
	home := t.TempDir()
	former := []string{".labdrian-overlay", filepath.Join(".local", "state", "labdrian")}
	for _, dir := range former {
		if err := os.MkdirAll(filepath.Join(home, dir), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	cmd := exec.Command(overlaytest.Script(t), "targets")
	cmd.Dir, cmd.Env = t.TempDir(), locationEnv(home)

	got := overlaytest.Capture(t, cmd)

	if got.Exit != 0 || got.Stdout != theCatalog || got.Stderr != "" {
		t.Errorf("targets = %+v, want the catalog and nothing said about the former directories", got)
	}
	for _, dir := range former {
		if info, err := os.Lstat(filepath.Join(home, dir)); err != nil || !info.IsDir() {
			t.Errorf("%s is not the directory it was (%v)", dir, err)
		}
	}
	if _, err := os.Lstat(filepath.Join(home, ".trysm")); !os.IsNotExist(err) {
		t.Errorf("targets made the data directory (%v)", err)
	}
}
