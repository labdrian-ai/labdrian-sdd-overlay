package shelltest

// The command is `trysm`, and the names it had keep running it for one version (trysm-launch-3):
// the path bin/labdrian-overlay, which is a link to bin/trysm, and the `labdrian` link an older
// install-alias made to that path.

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/brand"
	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/overlaytest"
)

func TestTheOldPathOfTheScriptIsALinkToTheNewOne(t *testing.T) {
	former := filepath.Join(overlaytest.RepoRoot(t), "bin", brand.LegacyScriptName)

	target, err := os.Readlink(former)

	if err != nil || target != brand.Name {
		t.Fatalf("%s links to %q (%v), want %q beside it", former, target, err, brand.Name)
	}
}

func TestLabdrianAndTrysmGiveTheSameOutput(t *testing.T) {
	overlaytest.RequireBash(t)
	former := filepath.Join(overlaytest.RepoRoot(t), "bin", brand.LegacyScriptName)
	bin := t.TempDir()
	trysm := symlinkTo(t, bin, brand.Name, overlaytest.Script(t))
	labdrian := symlinkTo(t, bin, brand.LegacyName, former)

	for _, args := range [][]string{{"--help"}, {}, {"targets"}, {"no-such-verb"}, {"skills", "list"}, {"status-hooks"}} {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			// One home for both: the messages name paths under it.
			env := locationEnv(t.TempDir())
			run := func(command string) overlaytest.Result {
				cmd := exec.Command(command, args...)
				cmd.Dir, cmd.Env = t.TempDir(), env
				return overlaytest.Capture(t, cmd)
			}

			want, got := run(trysm), run(labdrian)

			if got != want {
				t.Errorf("labdrian = %+v\ntrysm = %+v, want the same", got, want)
			}
			if said := want.Stdout + want.Stderr; said == "" {
				t.Error("trysm said nothing, so the two runs were not compared")
			}
		})
	}
}
