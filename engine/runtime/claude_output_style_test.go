package runtime_test

import (
	"testing"

	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/runtime/core"
)

// The Claude adapter keeps the top-level "outputStyle" key of settings.json (T27 commit b, L57's
// ownership rules): install and update write "labdrian", uninstall removes the key only while it holds
// exactly that, a foreign value such as "Gentleman" is kept and announced, and status reports the key.

func foreignStyleNotice(path, value string) string {
	return path + ` holds "outputStyle": ` + value + `; it was left as it is, so the labdrian output style was not enabled (set it to "labdrian" or remove the key, then run install-hooks again)`
}

func TestClaudeUninstallRemovesTheOutputStyleKeyOnlyWhenItIsLabdrian(t *testing.T) {
	for _, tc := range []struct {
		name  string
		value string
		kept  bool
	}{{"owned", "labdrian", false}, {"foreign", "Gentleman", true}} {
		root, path := installedWith(t, func(r map[string]interface{}) { r["outputStyle"] = tc.value })
		if result := newClaudeAdapter(root).Uninstall(); result.Status != core.CapabilityRestartRequired {
			t.Fatalf("%s: Uninstall() = %#v", tc.name, result)
		}
		got, present := parseClaudeSettingsFile(t, path)["outputStyle"]
		if present != tc.kept || (tc.kept && got != tc.value) {
			t.Errorf("%s: outputStyle = %v, %v; want kept=%v with %q", tc.name, got, present, tc.kept, tc.value)
		}
	}
}

func TestClaudeStatusIsSupportedWhenBothKeysAreOurs(t *testing.T) {
	root := t.TempDir()
	newClaudeAdapter(root).Install()
	if status := newClaudeAdapter(root).Status(); status.Status != core.CapabilitySupported {
		t.Errorf("Status() = %v %q, want supported", status.Status, status.Message)
	}
}
