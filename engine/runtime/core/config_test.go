package core_test

import (
	"path/filepath"
	"testing"

	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/runtime/core"
)

func TestDefaultRootsAreUnderTheHome(t *testing.T) {
	cfg := core.Config{Home: "/home/x"}
	if got, want := filepath.ToSlash(cfg.DefaultClaudeRoot()), "/home/x/.claude"; got != want {
		t.Errorf("claude root = %q, want %q", got, want)
	}
}

func TestWithoutAHomeThereIsNoDefaultRoot(t *testing.T) {
	var cfg core.Config
	for name, got := range map[string]string{
		"claude":   cfg.DefaultClaudeRoot(),
		"claude()": cfg.ClaudeRoot(),
	} {
		if got != "" {
			t.Errorf("%s root = %q without a home, want none", name, got)
		}
	}
}

// TestConfigRootNamesTheDirectoryTheRuntimeWorksIn: --config-root replaces the default root of the
// Claude runtime.
func TestConfigRootNamesTheDirectoryTheRuntimeWorksIn(t *testing.T) {
	cfg := core.Config{Home: "/home/x", StateDir: "/s", ConfigRoot: "/given"}
	if got := cfg.ClaudeRoot(); got != "/given" {
		t.Errorf("claude root = %q with --config-root /given, want it", got)
	}
}

// The name is the one people set and scripts export; changing it is a change of interface.
func TestTheOverlayVariableKeepsItsName(t *testing.T) {
	if core.OverlayDirVariable != "TRYSM_OVERLAY_DIR" {
		t.Errorf("OverlayDirVariable = %q, want TRYSM_OVERLAY_DIR", core.OverlayDirVariable)
	}
}
