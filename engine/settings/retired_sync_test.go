package settings

import (
	"reflect"
	"strings"
	"testing"
)

// The SessionEnd sync trigger is not installed any more (remove-longterm-mem-16). An install made
// before this version holds its entry, which runs a verb that is gone: Merge takes it out of the
// SessionEnd list, Remove takes it out, and a SessionEnd entry that is not ours is never touched.

// oldSyncCommand is the command the entry of an older install runs, as that version wrote it.
func oldSyncCommand(binary string) string {
	return `command -v ` + binary + ` >/dev/null 2>&1 && ` + binary + ` sync-trigger --event session-end --cwd "${CLAUDE_PROJECT_DIR:-$PWD}" || true`
}

func oldSyncEntry(binary string) map[string]interface{} {
	return map[string]interface{}{"hooks": []interface{}{map[string]interface{}{"type": "command", "command": oldSyncCommand(binary)}}}
}

// sessionEndOf is the SessionEnd list of a document, nil when it has none.
func sessionEndOf(doc Document) []interface{} {
	hooks, _ := doc.Root()["hooks"].(map[string]interface{})
	list, _ := hooks["SessionEnd"].([]interface{})
	return list
}

// The entries of SessionEnd that are not the sync of longterm-mem: another program's, and one that
// runs our binary with another verb and holds neither the verb nor the word of the sync.
func notOursSessionEnd() []interface{} {
	return []interface{}{
		command("moshi-hook session-end"),
		command(currentBinary + " some-other-verb --event session-end"),
		command("/elsewhere/bin/trysm sync-trigger --event session-end"),
	}
}

func documentWithSessionEnd(t *testing.T, plugin bool, entries ...interface{}) Document {
	t.Helper()
	doc := Empty()
	doc.Root()["hooks"] = map[string]interface{}{"SessionEnd": entries, "Stop": []interface{}{command("say done")}}
	if plugin {
		doc.Root()["enabledPlugins"] = map[string]interface{}{PluginID: true}
	}
	return doc
}

func TestMergeWritesNoSessionEndEntry(t *testing.T) {
	doc := Empty()
	if _, err := doc.Merge(currentBinary); err != nil {
		t.Fatal(err)
	}
	hooks, _ := doc.Root()["hooks"].(map[string]interface{})
	if list, present := hooks["SessionEnd"]; present {
		t.Errorf("a fresh install wrote a SessionEnd list: %v", list)
	}
	if text := commandsIn(t, doc); strings.Contains(text, "sync-trigger") {
		t.Errorf("a fresh install wrote the sync:\n%s", text)
	}
}

func TestMergeTakesTheSyncEntryOfAnOlderInstallAndOnlyThat(t *testing.T) {
	for name, plugin := range map[string]bool{"settings.json holds every hook": false, "the plugin is enabled": true} {
		t.Run(name, func(t *testing.T) {
			stays := notOursSessionEnd()
			doc := documentWithSessionEnd(t, plugin, append([]interface{}{stays[0], oldSyncEntry(currentBinary)}, stays[1:]...)...)

			changed, err := doc.Merge(currentBinary)
			if err != nil || !changed {
				t.Fatalf("Merge = %v, %v, want a change", changed, err)
			}

			if got := sessionEndOf(doc); !reflect.DeepEqual(got, stays) {
				t.Errorf("SessionEnd = %v, want only the entries that are not the sync of this binary: %v", got, stays)
			}
			if again, err := doc.Merge(currentBinary); err != nil || again {
				t.Errorf("a second Merge = %v, %v, want no change", again, err)
			}
		})
	}
}

func TestMergeEmptiesTheSessionEndListOfAnOlderInstallThatHeldOnlyTheSync(t *testing.T) {
	doc := documentWithSessionEnd(t, false, oldSyncEntry(currentBinary))
	if _, err := doc.Merge(currentBinary); err != nil {
		t.Fatal(err)
	}
	hooks, _ := doc.Root()["hooks"].(map[string]interface{})
	if list, present := hooks["SessionEnd"]; present {
		t.Errorf("the SessionEnd list is left, as %v, with nothing in it that is not ours", list)
	}
}

func TestMergeTakesTheSyncEntryOfTheFormerBinaryName(t *testing.T) {
	doc := documentWithSessionEnd(t, false, oldSyncEntry(formerBinary), command("moshi-hook session-end"))
	if _, err := doc.Merge(currentBinary); err != nil {
		t.Fatal(err)
	}
	if got, want := sessionEndOf(doc), []interface{}{command("moshi-hook session-end")}; !reflect.DeepEqual(got, want) {
		t.Errorf("SessionEnd = %v, want %v", got, want)
	}
}

func TestRemoveTakesTheSyncEntryOfAnOlderInstallAndOnlyThat(t *testing.T) {
	stays := notOursSessionEnd()
	doc := documentWithSessionEnd(t, false, append([]interface{}{oldSyncEntry(currentBinary)}, stays...)...)

	changed, err := doc.Remove(currentBinary)
	if err != nil || !changed {
		t.Fatalf("Remove = %v, %v, want a change", changed, err)
	}

	if got := sessionEndOf(doc); !reflect.DeepEqual(got, stays) {
		t.Errorf("SessionEnd = %v, want only the entries that are not the sync of this binary: %v", got, stays)
	}
}

// The older entry is told apart from every other by the binary and the verb, so an entry that holds
// the verb of the sync with a binary that is not the one given is left, and so is one on Stop, where
// the sync was never installed.
func TestTheSyncEntryOfAnotherBinaryOrAnotherEventIsNotTouched(t *testing.T) {
	onStop := oldSyncEntry(currentBinary)
	doc := documentWithSessionEnd(t, false, oldSyncEntry("/elsewhere/bin/trysm"))
	doc.Root()["hooks"].(map[string]interface{})["Stop"] = []interface{}{onStop}
	want := commandsIn(t, doc)

	if changed, err := doc.Merge(currentBinary); err != nil || !changed {
		t.Fatalf("Merge = %v, %v: it writes the other families, so it changes the file", changed, err)
	}
	if _, err := doc.Remove(currentBinary); err != nil {
		t.Fatal(err)
	}

	text := commandsIn(t, doc)
	if !strings.Contains(text, "/elsewhere/bin/trysm sync-trigger") {
		t.Errorf("the entry of another binary was removed; the file was\n%s\nand is now\n%s", want, text)
	}
	if got := doc.Root()["hooks"].(map[string]interface{})["Stop"]; !reflect.DeepEqual(got, []interface{}{onStop}) {
		t.Errorf("the entry on Stop was changed: %v", got)
	}
}

// The plugin does not run the sync, so an older entry of it is not one of the entries that run twice.
func TestTheSyncEntryOfAnOlderInstallIsNotOneThePluginRuns(t *testing.T) {
	doc := documentWithSessionEnd(t, true, oldSyncEntry(currentBinary))
	delete(doc.Root()["hooks"].(map[string]interface{}), "Stop")
	if PluginEntriesLeft(doc.Root(), currentBinary) {
		t.Errorf("PluginEntriesLeft = true for an entry the plugin does not run:\n%s", commandsIn(t, doc))
	}
}

// Merging beside the plugin leaves no hooks object that holds nothing when there was none to start with.
func TestMergeWithThePluginWritesNoEmptyHooksObject(t *testing.T) {
	doc, err := Parse([]byte(`{"enabledPlugins":{"trysm@trysm":true},"outputStyle":"` + PluginOutputStyle + `"}`))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := doc.Merge(currentBinary); err != nil {
		t.Fatal(err)
	}
	if hooks, present := doc.Root()["hooks"]; present {
		t.Errorf("a hooks object was written: %v", hooks)
	}
}
