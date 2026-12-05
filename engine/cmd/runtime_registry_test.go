package main

import (
	"errors"
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/capability"
	runtimecore "github.com/labdrian-ai/labdrian-sdd-overlay/engine/runtime/core"
	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/settings/settingsfile"
)

// TestNewRuntimeRegistry_RegistersTheDeclaredRuntimesInTheOrderAllExpandsTo: the roster the
// program ships is the capability vocabulary, so a target declared and never registered, or the
// reverse, fails here; and `all` acts on the runtimes in the order they have always been acted on.
func TestNewRuntimeRegistry_RegistersTheDeclaredRuntimesInTheOrderAllExpandsTo(t *testing.T) {
	reg, err := newRuntimeRegistry(settingsfile.Installer{})
	if err != nil {
		t.Fatalf("newRuntimeRegistry: %v", err)
	}

	wantOrder := []runtimecore.Target{runtimecore.TargetClaude}
	if got := reg.Expand(runtimecore.TargetAll); !reflect.DeepEqual(got, wantOrder) {
		t.Errorf("Expand(all) = %v, want %v", got, wantOrder)
	}

	var registered []string
	for _, target := range reg.Targets() {
		registered = append(registered, string(target))
	}
	declared := capability.Targets()
	sort.Strings(registered)
	sort.Strings(declared)
	if !reflect.DeepEqual(registered, declared) {
		t.Errorf("registered runtimes = %v, declared targets = %v; they must be the same set", registered, declared)
	}
}

func TestRuntimeConfigFromEnv(t *testing.T) {
	environ := map[string]string{
		"HOME":      "  /home/p  ",
		"STATE_DIR": "/state",
		// The checkout the owner rules are read from. It is handed down as set; the adapter judges it.
		"LABDRIAN_OVERLAY_DIR": "  relative/overlay  ",
	}
	env := func(k string) string { return environ[k] }
	failing := func() (string, error) { return "", errors.New("no home") }
	profile := func() (string, error) { return "/from/profile", nil }

	t.Run("reads each value once, trims the home and leaves ConfigRoot to the command line", func(t *testing.T) {
		got := runtimeConfigFromEnv(env, failing)
		want := runtimecore.Config{
			Home: "/home/p", StateDir: "/state", LabdrianOverlayDir: "  relative/overlay  ",
		}
		if got != want {
			t.Errorf("runtimeConfigFromEnv = %+v, want %+v", got, want)
		}
	})

	t.Run("the checkout is read under either name of its variable", func(t *testing.T) {
		for _, name := range []string{"TRYSM_OVERLAY_DIR", "LABDRIAN_OVERLAY_DIR"} {
			got := runtimeConfigFromEnv(environmentOf(map[string]string{"HOME": "/home/p", name: "/checkout"}), failing)
			if got.LabdrianOverlayDir != "/checkout" {
				t.Errorf("with %s set, LabdrianOverlayDir = %q, want /checkout", name, got.LabdrianOverlayDir)
			}
		}
	})

	t.Run("a blank HOME falls back to the user's profile directory", func(t *testing.T) {
		environ["HOME"] = "   "
		defer func() { environ["HOME"] = "  /home/p  " }()
		if got := runtimeConfigFromEnv(env, profile).Home; got != "/from/profile" {
			t.Errorf("Home = %q, want the profile directory", got)
		}
	})

	t.Run("a home that cannot be determined stays empty", func(t *testing.T) {
		environ["HOME"] = ""
		defer func() { environ["HOME"] = "  /home/p  " }()
		if got := runtimeConfigFromEnv(env, failing).Home; got != "" {
			t.Errorf("Home = %q, want none: an unknown home is not a place to guess", got)
		}
	})
}

// TestBuildRuntimeAdapters_BuildsAllOrNone: a target the registry cannot build is the error and no
// adapter is handed back, so a command over `all` never acts on the first targets and then stops.
func TestBuildRuntimeAdapters_BuildsAllOrNone(t *testing.T) {
	reg, err := newRuntimeRegistry(settingsfile.Installer{})
	if err != nil {
		t.Fatal(err)
	}
	cfg := runtimecore.Config{Home: t.TempDir()}

	got, err := buildRuntimeAdapters(reg, reg.Expand(runtimecore.TargetAll), cfg)
	if err != nil || len(got) != 1 {
		t.Fatalf("buildRuntimeAdapters(all) = %d adapters, %v, want 1", len(got), err)
	}
	for i, target := range reg.Expand(runtimecore.TargetAll) {
		if got[i].Target() != target {
			t.Errorf("adapter %d answers for %q, want %q: the order of the targets is kept", i, got[i].Target(), target)
		}
	}

	got, err = buildRuntimeAdapters(reg, []runtimecore.Target{runtimecore.TargetClaude, "future"}, cfg)
	if err == nil || !strings.Contains(err.Error(), "not registered") || got != nil {
		t.Fatalf("buildRuntimeAdapters(claude, future) = %v, %v, want no adapter and a not-registered error", got, err)
	}
}
