package runtime_test

// An installation registered before the data directory changed its name has an MCP entry that names
// the binary under the former one. The move leaves that path linked (trysm-launch-22), so the entry
// is still this overlay's: status reads it as such and install records it again.

import (
	"os"
	"path/filepath"
	"testing"

	engineRuntime "github.com/labdrian-ai/labdrian-sdd-overlay/engine/runtime"
	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/runtime/core"
)

// movedInstallation is a home after the move, whose Claude config names the former binary path.
func movedInstallation(t *testing.T) core.Config {
	t.Helper()
	home := t.TempDir()
	binary := filepath.Join(home, ".trysm", "bin", "longterm-mem")
	if err := os.MkdirAll(filepath.Dir(binary), 0o755); err != nil {
		t.Fatal(err)
	}
	writeFile(t, binary, "#!/bin/sh\n")
	if err := os.Chmod(binary, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(".trysm", filepath.Join(home, ".labdrian-overlay")); err != nil {
		t.Fatal(err)
	}
	former := filepath.Join(home, ".labdrian-overlay", "bin", "longterm-mem")
	writeFile(t, filepath.Join(home, ".claude.json"), `{"mcpServers":{"longterm-mem":{"type":"stdio","command":"`+former+`","args":["mcp"]}}}`)
	return core.Config{Home: home}
}

func TestLongtermMemAdapter_TheEntryNamingTheFormerBinaryPathIsStillOurs(t *testing.T) {
	for name, stateDir := range map[string]func(core.Config) string{
		"no state dir named":             func(core.Config) string { return "" },
		"the default state dir by name":  core.Config.DefaultStateDir,
		"the default state dir with a /": func(c core.Config) string { return c.DefaultStateDir() + "/" },
	} {
		t.Run(name, func(t *testing.T) {
			cfg := movedInstallation(t)
			dir := stateDir(cfg)
			adapter := engineRuntime.NewLongtermMemAdapter(cfg, dir, engineRuntime.LongtermMemBinaryPathForStateDir(dir))

			installed := adapter.Install()
			status := adapter.Status()

			if installed.Status != core.CapabilitySupported || status.Status != core.CapabilitySupported {
				t.Errorf("install = %v\nstatus = %v, want both supported", installed, status)
			}
			if !registrationTargets(t, adapter.StateDir)["claude"] {
				t.Error("install dropped the record of an entry this overlay wrote")
			}
		})
	}
}

func TestLongtermMemAdapter_TheFormerPathIsNotOursUnderAnotherStateDir(t *testing.T) {
	cfg := movedInstallation(t)
	other := filepath.Join(t.TempDir(), "state")
	adapter := engineRuntime.NewLongtermMemAdapter(cfg, other, engineRuntime.LongtermMemBinaryPathForStateDir(other))

	adapter.Install()

	if registrationTargets(t, other)["claude"] {
		t.Error("an entry that names neither binary of this state dir was recorded as ours")
	}
}
