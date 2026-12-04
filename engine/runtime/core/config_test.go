package core_test

import (
	"path/filepath"
	"testing"

	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/runtime/core"
)

func TestDefaultRootsAreUnderTheHome(t *testing.T) {
	cfg := core.Config{Home: "/home/x"}
	for name, c := range map[string]struct{ got, want string }{
		"claude": {cfg.DefaultClaudeRoot(), "/home/x/.claude"},
		"state":  {cfg.DefaultStateDir(), "/home/x/.labdrian-overlay"},
		// A sibling of ~/.claude, not a file inside it.
		"claude MCP registry": {cfg.DefaultClaudeMCPConfig(), "/home/x/.claude.json"},
	} {
		if filepath.ToSlash(c.got) != c.want {
			t.Errorf("%s root = %q, want %q", name, c.got, c.want)
		}
	}
}

func TestWithoutAHomeThereIsNoDefaultRoot(t *testing.T) {
	var cfg core.Config
	for name, got := range map[string]string{
		"claude":              cfg.DefaultClaudeRoot(),
		"state":               cfg.DefaultStateDir(),
		"claude MCP registry": cfg.DefaultClaudeMCPConfig(),
		"claude()":            cfg.ClaudeRoot(),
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
	if core.LabdrianOverlayDirVariable != "LABDRIAN_OVERLAY_DIR" {
		t.Errorf("LabdrianOverlayDirVariable = %q, want LABDRIAN_OVERLAY_DIR", core.LabdrianOverlayDirVariable)
	}
}
