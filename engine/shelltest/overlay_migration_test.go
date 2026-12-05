package shelltest

// The first command of an installation made under the old name moves it (trysm-launch-3,
// trysm-launch-22). Counted: over one home that holds both old directories, what is on the disk after
// the first run of the script and what the second run says.

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/enginetest"
	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/overlaytest"
)

// oldInstallation makes a home with one file in each directory an installation had, and puts the
// engine where the script looks for it.
func oldInstallation(t *testing.T) (home string) {
	t.Helper()
	home = t.TempDir()
	for path, body := range map[string]string{
		".labdrian-overlay/state.json":              "data",
		".local/state/labdrian/workflows/p/w.jsonl": "log",
	} {
		full := filepath.Join(home, filepath.FromSlash(path))
		if err := os.MkdirAll(filepath.Dir(full), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	enginetest.Provision(t, home)
	return home
}

func runInHome(t *testing.T, home string, args ...string) overlaytest.Result {
	t.Helper()
	cmd := exec.Command(overlaytest.Script(t), args...)
	cmd.Dir, cmd.Env = t.TempDir(), locationEnv(home)
	return overlaytest.Capture(t, cmd)
}

func TestTheFirstCommandMovesAnOldInstallationOnceAndKeepsItsFiles(t *testing.T) {
	overlaytest.RequireBash(t)
	home := oldInstallation(t)

	first := runInHome(t, home, "targets")
	second := runInHome(t, home, "targets")

	for path, body := range map[string]string{".trysm/state.json": "data", ".local/state/trysm/workflows/p/w.jsonl": "log"} {
		if got, err := os.ReadFile(filepath.Join(home, filepath.FromSlash(path))); err != nil || string(got) != body {
			t.Errorf("%s = %q, %v, want %q", path, got, err, body)
		}
	}
	for path, target := range map[string]string{".labdrian-overlay": ".trysm", ".local/state/labdrian": "trysm"} {
		if got, err := os.Readlink(filepath.Join(home, filepath.FromSlash(path))); err != nil || got != target {
			t.Errorf("%s links to %q (%v), want %q", path, got, err, target)
		}
	}
	if moves := strings.Count(first.Stderr, "trysm: moved "); moves != 2 {
		t.Errorf("the first run = %+v, want the two moves said on stderr", first)
	}
	if strings.Contains(second.Stderr, "moved") || second.Stdout != first.Stdout {
		t.Errorf("the second run = %+v, want the output of the first (%q) and no move", second, first.Stdout)
	}
}

func TestAskingForTheUsageMovesNothing(t *testing.T) {
	overlaytest.RequireBash(t)
	for _, args := range [][]string{{}, {"--help"}, {"-h"}} {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			home := oldInstallation(t)

			runInHome(t, home, args...)

			if info, err := os.Lstat(filepath.Join(home, ".labdrian-overlay")); err != nil || !info.IsDir() {
				t.Errorf("the old directory is not the directory it was (%v)", err)
			}
			if _, err := os.Lstat(filepath.Join(home, ".trysm")); !os.IsNotExist(err) {
				t.Errorf("asking for the usage made the new directory (%v)", err)
			}
		})
	}
}

func TestACommandStopsWhenTheInstallationCannotBeMoved(t *testing.T) {
	overlaytest.RequireBash(t)
	if os.Getuid() == 0 {
		t.Skip("a read-only directory stops nothing for root")
	}
	home := oldInstallation(t)
	state := filepath.Join(home, ".local", "state")
	if err := os.Chmod(state, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(state, 0o700) })

	got := runInHome(t, home, "targets")

	if got.Exit == 0 || got.Stdout != "" || !strings.Contains(got.Stderr, "could not be moved") {
		t.Errorf("targets = %+v, want it stopped, naming the move that failed", got)
	}
}
