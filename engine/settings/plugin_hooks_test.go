package settings

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/brand"
)

// wantEngine is how every command of the plugin's hooks names the engine.
const wantEngine = `"${CLAUDE_PLUGIN_DATA}/bin/` + brand.EngineBinaryName + `"`

// pluginCommands are the commands of hooks.json, by event.
func pluginCommands(t *testing.T) map[string][]string {
	t.Helper()
	data, err := PluginHooks()
	if err != nil {
		t.Fatal(err)
	}
	var file struct {
		Hooks map[string][]struct {
			Matcher string
			Hooks   []struct{ Type, Command string }
		}
	}
	if err := json.Unmarshal(data, &file); err != nil {
		t.Fatalf("hooks.json is not JSON: %v\n%s", err, data)
	}
	out := map[string][]string{}
	for event, entries := range file.Hooks {
		for _, entry := range entries {
			for _, h := range entry.Hooks {
				if h.Type != "command" {
					t.Errorf("%s: type %q, want command", event, h.Type)
				}
				out[event] = append(out[event], h.Command)
			}
		}
	}
	return out
}

// The plugin carries every hook an install puts in settings.json, and neither holds a SessionEnd
// hook: the sync of longterm-mem is gone (remove-longterm-mem-16).
func TestPluginHooksAreTheInstalledOnes(t *testing.T) {
	doc, err := Parse([]byte(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := doc.Merge("/h/.claude/bin/" + brand.EngineBinaryName); err != nil {
		t.Fatal(err)
	}
	installed, ok := doc.Root()["hooks"].(map[string]interface{})
	if !ok {
		t.Fatal("an install wrote no hooks")
	}

	plugin := pluginCommands(t)

	if _, present := installed["SessionEnd"]; present {
		t.Errorf("an install wrote SessionEnd hooks: %v", installed["SessionEnd"])
	}
	if got := plugin["SessionEnd"]; len(got) != 0 {
		t.Errorf("the plugin has SessionEnd hooks: %v", got)
	}
	for event, entries := range installed {
		want := len(entries.([]interface{}))
		if event == "SessionStart" {
			want++ // the download of the engine, which is the plugin's own
		}
		if got := len(plugin[event]); got != want {
			t.Errorf("%s: the plugin has %d commands, want %d", event, got, want)
		}
	}
}

// The plugin's hooks hold no matcher or command for a tool of longterm-mem (remove-longterm-mem-5):
// the plugin never carried the component, and its gate matchers no longer name one. hooks.json is
// generated from the same families, so this is the check of the file the plugin ships.
func TestPluginHooksNameNoToolOfLongtermMem(t *testing.T) {
	data, err := PluginHooks()
	if err != nil {
		t.Fatal(err)
	}
	if text := string(data); strings.Contains(strings.ToLower(text), "longterm") {
		t.Errorf("the plugin's hooks name longterm-mem:\n%s", text)
	}
}

// The plugin's hooks hold no SessionEnd event and no command of the sync trigger. The plugin never
// carried the sync (trysm-launch-11), so this is a guard on the file, not a change of it.
func TestPluginHooksNameNoSessionEndAndNoSyncTrigger(t *testing.T) {
	data, err := PluginHooks()
	if err != nil {
		t.Fatal(err)
	}
	for _, forbidden := range []string{"SessionEnd", "sync-trigger", "session-end"} {
		if strings.Contains(string(data), forbidden) {
			t.Errorf("the plugin's hooks name %q:\n%s", forbidden, data)
		}
	}
}

// A stranger's machine has nothing under ~/.claude of ours: the engine is in the plugin's data folder and
// the contracts in the plugin's root.
func TestPluginHooksNameThePluginsFoldersAndNothingUnderTheHome(t *testing.T) {
	for event, commands := range pluginCommands(t) {
		for _, command := range commands {
			if command != wantDownload && !strings.Contains(command, wantEngine) {
				t.Errorf("%s: the command does not run %s:\n%s", event, wantEngine, command)
			}
			for _, forbidden := range []string{"~/", "$HOME", ".claude/bin", ".claude/skills", "&>", "@"} {
				if strings.Contains(command, forbidden) {
					t.Errorf("%s: the command holds %q:\n%s", event, forbidden, command)
				}
			}
		}
	}
}

// wantDownload is the one command that does not run the engine: it is what puts it there.
const wantDownload = `sh "${CLAUDE_PLUGIN_ROOT}/hooks/fetch-engine.sh"`

func TestPluginHooksDownloadTheEngineAtTheStartOfASession(t *testing.T) {
	var downloads int
	for event, commands := range pluginCommands(t) {
		for _, command := range commands {
			if command == wantDownload {
				downloads++
				if event != "SessionStart" {
					t.Errorf("the download is under %s", event)
				}
			}
		}
	}
	if downloads != 1 {
		t.Errorf("%d commands download the engine, want 1", downloads)
	}
}

func TestPluginHooksHandTheContractsOfThePluginRoot(t *testing.T) {
	all := ""
	for _, commands := range pluginCommands(t) {
		all += strings.Join(commands, "\n") + "\n"
	}
	for _, want := range []string{
		`--contract-file "${CLAUDE_PLUGIN_ROOT}/skills/_shared/minimalism-contract.md"`,
		`--contract-path "${CLAUDE_PLUGIN_ROOT}/skills/_shared/minimalism-contract.md"`,
		`--contract-path "${CLAUDE_PLUGIN_ROOT}/skills/_shared/anti-generic-design.md"`,
	} {
		if !strings.Contains(all, want) {
			t.Errorf("no command has %s:\n%s", want, all)
		}
	}
}
