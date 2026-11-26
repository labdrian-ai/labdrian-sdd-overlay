package runtime_test

import (
	"testing"

	engineRuntime "github.com/labdrian-ai/labdrian-sdd-overlay/engine/runtime"
	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/runtime/core"
)

// TestClaudeFromTheRegistryInAnEmptyHome: the adapter the registry builds from a Config whose home
// holds nothing reports what the adapter of an empty machine always reported: Claude has no
// settings file.
func TestClaudeFromTheRegistryInAnEmptyHome(t *testing.T) {
	claude, err := shippedRegistry(t).New(core.TargetClaude, core.Config{Home: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := claude.(engineRuntime.ClaudeAdapter); !ok {
		t.Fatalf("New(claude) = %T, want a ClaudeAdapter", claude)
	}
	if claude.Status().Status != core.CapabilityUnsupported {
		t.Fatalf("Claude status should be unsupported in an empty home, got %q", claude.Status().Status)
	}
}
