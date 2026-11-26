package runtime_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/runtime/core"
)

func writeSettingsMap(t *testing.T, path string, root map[string]interface{}) {
	t.Helper()
	data, err := json.Marshal(root)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
}

func settingsPathOf(root string) string { return filepath.Join(root, "settings.json") }

func foreignAgentNotice(path, value string) string {
	return path + ` holds "agent": ` + value + `; it was left as it is, so the foreman main session was not enabled (set it to "foreman" or remove the key, then run install-hooks again)`
}

func installedWith(t *testing.T, edit func(root map[string]interface{})) (string, string) {
	t.Helper()
	root := t.TempDir()
	if result := newClaudeAdapter(root).Install(); result.Status != core.CapabilityRestartRequired {
		t.Fatalf("Install() = %#v", result)
	}
	rootSettings := parseClaudeSettingsFile(t, settingsPathOf(root))
	edit(rootSettings)
	writeSettingsMap(t, settingsPathOf(root), rootSettings)
	return root, settingsPathOf(root)
}

func TestClaudeInstallSaysNothingExtraWhenTheForemanIsSet(t *testing.T) {
	root := t.TempDir()
	result := newClaudeAdapter(root).Install()
	if result.Message != "Claude lifecycle hooks installed; restart Claude to load hook changes" {
		t.Errorf("Install message = %q", result.Message)
	}
}
