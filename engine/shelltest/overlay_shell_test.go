// Package shelltest carries no production code. It exists so the shell-level
// tests for bin/trysm run in CI without a workflow change: the
// existing "Engine Tests" job already runs `go test ./...` from engine/, and
// these tests drive the script next to it. The dispatch of the
// engine's commands (overlay_dispatch_test.go) is a table in Go, one row for
// each command. The world the tests run the script in (where it is, an
// environment, a repository, a fake engine, a run that keeps the streams
// apart) is engine/overlaytest's.
package shelltest

import (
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
