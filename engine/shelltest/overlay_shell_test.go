// Package shelltest carries no production code. It exists so the shell-level
// tests for bin/trysm run in CI without a workflow change: the
// existing "Engine Tests" job already runs `go test ./...` from engine/, and
// these tests drive the script, and a bash harness, next to it.
//
// The shell cases are a plain bash script, runnable on its own
// (`engine/shelltest/overlay_shell_cases_test.sh`), so a failure can be
// reproduced and iterated on without Go in the loop. The dispatch of the
// engine's commands (overlay_dispatch_test.go) is a table in Go, one row for
// each command. The world the tests run the script in (where it is, an
// environment, a repository, a fake engine, a run that keeps the streams
// apart) is engine/overlaytest's.
package shelltest

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/overlaytest"
)

// overlayScript is bin/trysm for a test that runs it; the test is skipped on a machine with
// no bash.
func overlayScript(t *testing.T) string {
	t.Helper()
	overlaytest.RequireBash(t)
	return overlaytest.Script(t)
}

// TestOverlayShellCasesHarness runs the bash harness of the shell functions that no Go test reaches: the engine
// binary that rebuilds itself when its source moved, doctor and status-hooks saying so, the guard against a message
// that names a command called overlay, and self-update. The harness gives itself a home of its own; this test never
// runs it against the home of whoever runs the tests.
func TestOverlayShellCasesHarness(t *testing.T) {
	overlaytest.RequireBash(t)

	harness, err := filepath.Abs("overlay_shell_cases_test.sh")
	if err != nil {
		t.Fatalf("resolve harness path: %v", err)
	}
	if _, err := os.Stat(harness); err != nil {
		t.Fatalf("harness not found at %s: %v", harness, err)
	}

	output, err := exec.Command("bash", harness).CombinedOutput()
	if err != nil {
		t.Fatalf("shell harness failed: %v\n%s", err, output)
	}
	t.Logf("shell harness output:\n%s", output)
}
