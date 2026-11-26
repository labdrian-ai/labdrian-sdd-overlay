package runtime_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/enginetest"
)

// TestMain isolates every test in this package from the developer's live machine: HOME and
// STATE_DIR are pinned to a temporary directory, and the memorycard store of the run is a path
// under it that nothing creates. Individual tests may still override the environment with
// t.Setenv.
func TestMain(m *testing.M) {
	home, err := os.MkdirTemp("", "engine-test-home-*")
	if err != nil {
		panic(err)
	}
	os.Setenv("HOME", home)
	os.Setenv("STATE_DIR", filepath.Join(home, ".labdrian-overlay"))
	os.Setenv("MEMORYCARD_DB", filepath.Join(home, "memorycard", "memory.db"))

	code := m.Run()
	enginetest.Cleanup()
	os.RemoveAll(home)
	os.Exit(code)
}

// TestLiveGuard_MemorycardStoreIsUnderTheTestHome proves the TestMain guard points MEMORYCARD_DB at a
// path under the temporary home that nothing created, never the store of whoever runs the tests.
func TestLiveGuard_MemorycardStoreIsUnderTheTestHome(t *testing.T) {
	store := os.Getenv("MEMORYCARD_DB")
	if store == "" || !strings.HasPrefix(store, os.Getenv("HOME")+string(filepath.Separator)) {
		t.Fatalf("MEMORYCARD_DB is %q, want a path under the temporary HOME %q", store, os.Getenv("HOME"))
	}
	if _, err := os.Stat(store); err == nil {
		t.Fatalf("the memorycard store %s exists: the guard path must never be created", store)
	}
}
