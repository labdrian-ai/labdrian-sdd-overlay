package settings

import (
	"strings"
	"testing"

	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/brand"
)

// Where the plugin is enabled, its hooks.json runs the product's hooks, so the same entries in
// settings.json would run them twice (trysm-launch-36, -39). What the plugin does not carry stays there.

const foreignStop = `{"hooks":[{"type":"command","command":"say done"}]}`

// installedThenEnabled is the document an install left for the binary at installedAs, with the plugin
// enabled afterwards, as `claude plugin install` writes it.
func installedThenEnabled(t *testing.T, installedAs, style string) Document {
	t.Helper()
	doc, err := Parse([]byte(`{"outputStyle":"` + style + `","hooks":{"Stop":[` + foreignStop + `]}}`))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := doc.Merge(installedAs); err != nil {
		t.Fatal(err)
	}
	doc.Root()["enabledPlugins"] = map[string]interface{}{PluginID: true}
	return doc
}

func TestPluginEnabled(t *testing.T) {
	for _, c := range []struct {
		name string
		json string
		want bool
	}{
		{"enabled", `{"enabledPlugins":{"trysm@trysm":true}}`, true},
		{"disabled", `{"enabledPlugins":{"trysm@trysm":false}}`, false},
		{"another plugin", `{"enabledPlugins":{"playbook@playbook":true}}`, false},
		{"no key", `{}`, false},
		{"null", `null`, false},
		{"not an object", `{"enabledPlugins":["trysm@trysm"]}`, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			doc, err := Parse([]byte(c.json))
			if err != nil {
				t.Fatal(err)
			}
			if got := PluginEnabled(doc.Root()); got != c.want {
				t.Errorf("PluginEnabled(%s) = %v, want %v", c.json, got, c.want)
			}
		})
	}
}

func TestMergeWithThePluginLeavesOnlyWhatThePluginDoesNotCarry(t *testing.T) {
	for name, installedAs := range map[string]string{"current binary": currentBinary, "former binary": formerBinary} {
		t.Run(name, func(t *testing.T) {
			doc := installedThenEnabled(t, installedAs, brand.OutputStyleName)

			changed, err := doc.Merge(currentBinary)
			if err != nil || !changed {
				t.Fatalf("Merge = %v, %v, want a change", changed, err)
			}

			text := commandsIn(t, doc)
			if strings.Contains(text, formerBinary) {
				t.Errorf("an entry still runs the former binary:\n%s", text)
			}
			root := doc.Root()
			if !HasSyncTriggerHook(root, "SessionEnd", currentBinary) {
				t.Errorf("the longterm-mem sync, which the plugin does not carry, is gone:\n%s", text)
			}
			hooks, _ := root["hooks"].(map[string]interface{})
			for event, list := range hooks {
				// The sync under SessionEnd and the foreign entry under Stop are all there is.
				if entries, _ := list.([]interface{}); len(entries) != 1 || (event != "SessionEnd" && event != "Stop") {
					t.Errorf("an entry of a family the plugin carries is left under %s:\n%s", event, text)
				}
			}
			if !strings.Contains(text, "say done") {
				t.Errorf("a foreign entry was removed:\n%s", text)
			}
			if got := root[OutputStyleKey]; got != PluginOutputStyle {
				t.Errorf("outputStyle = %v, want %q", got, PluginOutputStyle)
			}
			if again, err := doc.Merge(currentBinary); err != nil || again {
				t.Errorf("a second Merge = %v, %v, want no change", again, err)
			}
		})
	}
}

func TestMergeWithThePluginAndNoInstallWritesOnlyTheSync(t *testing.T) {
	doc, err := Parse([]byte(`{"enabledPlugins":{"trysm@trysm":true}}`))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := doc.Merge(currentBinary); err != nil {
		t.Fatal(err)
	}
	hooks, _ := doc.Root()["hooks"].(map[string]interface{})
	if len(hooks) != 1 || !HasSyncTriggerHook(doc.Root(), "SessionEnd", currentBinary) {
		t.Errorf("hooks = %v, want the SessionEnd sync alone", hooks)
	}
	if _, ok := doc.Root()[OutputStyleKey]; ok {
		t.Errorf("an output style was selected for someone who had none")
	}
}

func TestMergeWithThePluginSelectsTheStyleOfThePluginOnlyForOurNames(t *testing.T) {
	for _, c := range []struct{ held, want string }{
		{brand.LegacyOutputStyleName, PluginOutputStyle},
		{brand.OutputStyleName, PluginOutputStyle},
		{PluginOutputStyle, PluginOutputStyle},
		{"Gentleman", "Gentleman"},
	} {
		doc := installedThenEnabled(t, currentBinary, c.held)
		if _, err := doc.Merge(currentBinary); err != nil {
			t.Fatal(err)
		}
		if got := doc.Root()[OutputStyleKey]; got != c.want {
			t.Errorf("outputStyle %q became %v, want %q", c.held, got, c.want)
		}
	}
}

func TestPluginEntriesLeftSaysWhetherTheHooksRunTwice(t *testing.T) {
	doc := installedThenEnabled(t, currentBinary, brand.OutputStyleName)
	if !PluginEntriesLeft(doc.Root(), currentBinary) {
		t.Errorf("PluginEntriesLeft = false for a whole install beside the plugin")
	}
	if _, err := doc.Merge(currentBinary); err != nil {
		t.Fatal(err)
	}
	if PluginEntriesLeft(doc.Root(), currentBinary) {
		t.Errorf("PluginEntriesLeft = true after the merge:\n%s", commandsIn(t, doc))
	}
	former := installedThenEnabled(t, formerBinary, brand.OutputStyleName)
	if !PluginEntriesLeft(former.Root(), currentBinary) {
		t.Errorf("PluginEntriesLeft = false for the entries of the former binary")
	}
}
