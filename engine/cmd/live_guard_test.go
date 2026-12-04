package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestMain isolates every test in this package from the developer's live machine. Individual
// tests may still override the environment with t.Setenv. HOME, STATE_DIR and OVERLAY_DIR are
// pinned under a temporary directory, and XDG_STATE_HOME and XDG_CONFIG_HOME under the temporary
// HOME too, so no test can write the real shaper clearance store or the real XDG config.
func TestMain(m *testing.M) {
	home, err := os.MkdirTemp("", "engine-test-home-*")
	if err != nil {
		panic(err)
	}
	os.Setenv("HOME", home)
	os.Setenv("STATE_DIR", filepath.Join(home, ".labdrian-overlay"))
	os.Unsetenv("OVERLAY_DIR")
	// The SessionStart probe of source engram asks memorycard; a hook the tests start with this
	// environment must never see the store of whoever runs them (the path is never created).
	os.Setenv("MEMORYCARD_DB", filepath.Join(home, "memorycard", "memory.db"))
	os.Setenv("XDG_STATE_HOME", filepath.Join(home, ".local", "state"))
	os.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	os.Unsetenv("GENTLE_PI_AGENTS_CHILD")
	// os.Exit does not run deferred calls, so what the run made is removed before it.
	code := m.Run()
	os.RemoveAll(home)
	removeEngineBinary()
	os.Exit(code)
}

// TestLiveGuard_MemorycardStoreIsUnderTheTestHome proves the TestMain guard points MEMORYCARD_DB at a
// path under the temporary home that nothing created: a test that starts the engine's SessionStart
// hook with the process environment probes that path, never the store of whoever runs the tests.
func TestLiveGuard_MemorycardStoreIsUnderTheTestHome(t *testing.T) {
	store := os.Getenv("MEMORYCARD_DB")
	if store == "" || !strings.HasPrefix(store, os.Getenv("HOME")+string(filepath.Separator)) {
		t.Fatalf("MEMORYCARD_DB is %q, want a path under the temporary HOME %q", store, os.Getenv("HOME"))
	}
	if _, err := os.Stat(store); err == nil {
		t.Fatalf("the memorycard store %s exists: the guard path must never be created", store)
	}
}
