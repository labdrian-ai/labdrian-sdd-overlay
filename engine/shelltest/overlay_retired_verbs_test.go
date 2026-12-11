package shelltest

import (
	"strings"
	"testing"

	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/overlaytest"
)

// TestRetiredPrespecVerbIsAnUnknownCommand runs the real wrapper: the prespec verbs were retired
// with the prespec-malandra skill (clarify-request calls none), so `prespec` must be refused as an
// unknown command, whatever form a route to it could have been written in. It runs with HOME and
// STATE_DIR in the test's scratch directory, never the developer's real state.
func TestRetiredPrespecVerbIsAnUnknownCommand(t *testing.T) {
	env, _ := targetsHermeticEnv(t)
	got := overlaytest.Run(t, overlayScript(t), env, "", "prespec", "rank")

	if got.Exit != 1 {
		t.Errorf("prespec rank exit = %d, want 1\nstdout: %s\nstderr: %s", got.Exit, got.Stdout, got.Stderr)
	}
	if !strings.Contains(got.Stderr, "Unknown command: prespec") {
		t.Errorf("prespec rank stderr = %q, want the unknown-command error", got.Stderr)
	}
	if got.Stdout != "" {
		t.Errorf("prespec rank stdout = %q, want nothing", got.Stdout)
	}
}

// TestRetiredLongtermMemVerbIsAnUnknownCommand: the verb `longterm-mem` (install, status, uninstall, sync-trigger)
// went with the component (remove-longterm-mem). An installation that still has the component is taken off it by
// `retire-longterm-mem`, which is the one verb that names it now.
func TestRetiredLongtermMemVerbIsAnUnknownCommand(t *testing.T) {
	for _, verb := range []string{"status", "install", "uninstall", "sync-trigger"} {
		t.Run(verb, func(t *testing.T) {
			env, _ := targetsHermeticEnv(t)
			got := overlaytest.Run(t, overlayScript(t), env, "", "longterm-mem", verb)

			if got.Exit != 1 {
				t.Errorf("longterm-mem %s exit = %d, want 1\nstdout: %s\nstderr: %s", verb, got.Exit, got.Stdout, got.Stderr)
			}
			if !strings.Contains(got.Stderr, "Unknown command: longterm-mem") {
				t.Errorf("longterm-mem %s stderr = %q, want the unknown-command error", verb, got.Stderr)
			}
		})
	}
}
