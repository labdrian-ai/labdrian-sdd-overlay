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
			want += 2 // the download of the engine and the ask-first rule, which are the plugin's own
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
			if command != wantDownload && command != wantAskFirst && !strings.Contains(command, wantEngine) {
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

// wantDownload and wantAskFirst are the commands that do not run the engine: the first is what puts it there,
// and the second has to reach the session that downloads it (trysm-ask-first-3).
const (
	wantDownload = `sh "${CLAUDE_PLUGIN_ROOT}/hooks/fetch-engine.sh"`
	wantAskFirst = `cat "${CLAUDE_PLUGIN_ROOT}/hooks/ask-first.md"`
)

// A SessionStart hook with no matcher runs when a session starts, resumes, is cleared or is compacted, and
// what it prints is added to the session. An install from a clone has the rule in CLAUDE.md, not as a hook.
func TestPluginHooksAddTheAskFirstRuleToEverySession(t *testing.T) {
	data, err := PluginHooks()
	if err != nil {
		t.Fatal(err)
	}
	var file struct {
		Hooks map[string][]struct {
			Matcher *string
			Hooks   []struct{ Command string }
		}
	}
	if err := json.Unmarshal(data, &file); err != nil {
		t.Fatal(err)
	}
	var found int
	for event, entries := range file.Hooks {
		for _, entry := range entries {
			for _, h := range entry.Hooks {
				if h.Command != wantAskFirst {
					continue
				}
				found++
				if event != "SessionStart" || entry.Matcher != nil {
					t.Errorf("the rule is under %s with matcher %v, want SessionStart with none", event, entry.Matcher)
				}
			}
		}
	}
	if found != 1 {
		t.Errorf("%d commands print the ask-first rule, want 1", found)
	}

	doc, err := Parse([]byte(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := doc.Merge("/h/.claude/bin/" + brand.EngineBinaryName); err != nil {
		t.Fatal(err)
	}
	if installed := commandsIn(t, doc); strings.Contains(installed, "ask-first.md") {
		t.Errorf("an install writes the plugin's rule:\n%s", installed)
	}
}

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

// The hooks of the plugin that judge an Agent call by its agent say they are the plugin's, so that they
// leave an agent of the user's alone (trysm-launch-48); the ones an install writes do not.
func TestOnlyThePluginsAgentHooksJudgeThePluginsAgentsAlone(t *testing.T) {
	judging := 0
	for _, command := range pluginCommands(t)["PreToolUse"] {
		if strings.Contains(command, " gate-task ") || strings.Contains(command, " roles builder-guard") {
			judging++
			if !strings.Contains(command, " --plugin") {
				t.Errorf("the plugin's hook judges every agent of its role:\n%s", command)
			}
		} else if strings.Contains(command, "--plugin") {
			t.Errorf("a hook that judges no agent has --plugin:\n%s", command)
		}
	}
	if judging != 3 {
		t.Errorf("%d hooks of the plugin judge an agent, want 3", judging)
	}

	doc, err := Parse([]byte(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := doc.Merge("/h/.claude/bin/" + brand.EngineBinaryName); err != nil {
		t.Fatal(err)
	}
	installed, err := json.Marshal(doc.Root())
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(installed), "--plugin") {
		t.Errorf("an install writes a plugin's hook:\n%s", installed)
	}
}
