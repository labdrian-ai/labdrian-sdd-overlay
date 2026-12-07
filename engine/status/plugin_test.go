package status

import (
	"testing"

	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/settings"
)

// Where the plugin is enabled it runs the hooks and carries the contract, so their absence from
// settings.json and from the home is not a fault (trysm-launch-39).

const (
	labelPlugin = "plugin: " + settings.PluginID
	labelPrefix = "codegraph prompt-hook"
)

// migrated is the world of a machine after the migration: the plugin enabled, the merge run, no contract
// under the home.
func migrated(t *testing.T) *world {
	t.Helper()
	w := complete(t)
	w.editSettings(t, func(root map[string]interface{}) {
		root["enabledPlugins"] = map[string]interface{}{settings.PluginID: true}
	})
	doc := w.settings.docs[settingsPath]
	if _, err := doc.Merge(binaryPath); err != nil {
		t.Fatal(err)
	}
	delete(w.files.modes, contractPath)
	delete(w.files.contents, contractPath)
	return w
}

func labels(report Report) map[string]Check {
	out := map[string]Check{}
	for _, c := range report.Checks {
		out[c.Label] = c
	}
	return out
}

func TestAMigratedInstallationIsHealthy(t *testing.T) {
	report := migrated(t).check()
	if report.Outcome() != Healthy {
		t.Errorf("outcome = %v, want healthy: %+v", report.Outcome(), report.Checks)
	}
	got := labels(report)
	for _, label := range []string{labelBinary, labelPlugin, labelSession, labelRegistry} {
		if _, ok := got[label]; !ok {
			t.Errorf("no check %q: %+v", label, report.Checks)
		}
	}
	for _, label := range []string{labelPrompt, labelAgent, labelReceipt, labelProj, labelApprove, labelStop, labelBuilder, labelRefresh, labelContract} {
		if _, ok := got[label]; ok {
			t.Errorf("check %q asks settings.json or the home for what the plugin carries", label)
		}
	}
}

func TestAPluginBesideTheHooksOfAnInstallWarnsThatTheyRunTwice(t *testing.T) {
	w := complete(t)
	w.editSettings(t, func(root map[string]interface{}) {
		root["enabledPlugins"] = map[string]interface{}{settings.PluginID: true}
	})
	wantCheck(t, labels(w.check())[labelPlugin], Warn,
		"settings.json still holds hooks the plugin runs too, so they run twice; run 'trysm install-hooks'")
}
