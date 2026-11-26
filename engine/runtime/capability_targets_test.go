package runtime_test

import (
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/capability"
	engineRuntime "github.com/labdrian-ai/labdrian-sdd-overlay/engine/runtime"
	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/runtime/core"
	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/settings/settingsfile"
)

// shippedRegistry registers every runtime this package ships, the way the composition root does.
func shippedRegistry(t *testing.T) *core.Registry {
	t.Helper()
	r := core.NewRegistry()
	for _, register := range []func(*core.Registry) error{
		func(r *core.Registry) error { return engineRuntime.RegisterClaude(r, settingsfile.Installer{}) },
	} {
		if err := register(r); err != nil {
			t.Fatalf("register a shipped runtime: %v", err)
		}
	}
	return r
}

// TestShippedRuntimesAreExactlyTheDeclaredTargets keeps the vocabulary total in both directions:
// a target capability declares has an adapter this package registers, and an adapter this package
// registers is a declared target. Adding a runtime to one and not the other fails here, so a
// fifth runtime cannot ship without stating what it supports.
func TestShippedRuntimesAreExactlyTheDeclaredTargets(t *testing.T) {
	var registered []string
	for _, target := range shippedRegistry(t).Targets() {
		registered = append(registered, string(target))
	}
	sort.Strings(registered)

	declared := capability.Targets()
	sort.Strings(declared)

	if strings.Join(registered, ",") != strings.Join(declared, ",") {
		t.Fatalf("registered runtimes = %v, declared targets = %v; they must be the same set", registered, declared)
	}
}

// TestALabelThatIsNotARuntimeIsNotATarget: the longterm-mem component labels its own aggregate
// result and is selected by --component, never by --target, so no registry holds it and no
// capability declares it.
func TestALabelThatIsNotARuntimeIsNotATarget(t *testing.T) {
	name := string(engineRuntime.TargetLongtermMem)
	if _, err := shippedRegistry(t).Parse(name); err == nil {
		t.Errorf("Parse(%q) accepted a label that is not a runtime", name)
	}
	if _, err := capability.Declare(name); err == nil {
		t.Errorf("capability declares %q, which is not a runtime", name)
	}
}

// TestEveryRuntimeBuildsItsOwnAdapter: each Register function binds the factory of its own
// runtime, and the factory takes the directory the adapter works in from the Config.
func TestEveryRuntimeBuildsItsOwnAdapter(t *testing.T) {
	r := shippedRegistry(t)
	for _, target := range r.Targets() {
		adapter, err := r.New(target, core.Config{ConfigRoot: t.TempDir()})
		if err != nil {
			t.Fatalf("New(%q): %v", target, err)
		}
		if adapter.Target() != target {
			t.Errorf("New(%q).Target() = %q", target, adapter.Target())
		}
	}
}

func TestTheClaudeFactoryWorksInTheConfigRoot(t *testing.T) {
	root := t.TempDir()
	adapter, err := shippedRegistry(t).New(core.TargetClaude, core.Config{ConfigRoot: root})
	if err != nil {
		t.Fatal(err)
	}
	if result := adapter.Install(); result.Status != core.CapabilityRestartRequired {
		t.Fatalf("Install() = %#v", result)
	}
	if got := parseClaudeSettingsFile(t, filepath.Join(root, "settings.json")); got["hooks"] == nil {
		t.Fatalf("no hooks were written under the config root %s", root)
	}
}
