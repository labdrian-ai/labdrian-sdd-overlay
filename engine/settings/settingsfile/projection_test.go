package settingsfile_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/projection"
	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/settings"
)

// projectionEntry is one owned projection hook entry read back from settings.
type projectionEntry struct {
	event   string
	matcher string
	command string
	raw     map[string]interface{}
}

// projectionEntries returns every entry carrying the projection identity and
// the test binary, in file order, across all event keys.
func projectionEntries(t *testing.T, root map[string]interface{}) []projectionEntry {
	t.Helper()
	var out []projectionEntry
	hooks, _ := root["hooks"].(map[string]interface{})
	for _, key := range []string{"UserPromptSubmit", "PreToolUse", "SessionEnd", "Stop", "SessionStart", "PostToolUse"} {
		entries, _ := hooks[key].([]interface{})
		for _, e := range entries {
			em, _ := e.(map[string]interface{})
			if em == nil || !entryContainsBinarySubstring(e, testHookCommand) || !entryContainsBinarySubstring(e, settings.ProjectionIdentity) {
				continue
			}
			matcher, _ := em["matcher"].(string)
			inner, _ := em["hooks"].([]interface{})
			var command string
			if len(inner) == 1 {
				ih, _ := inner[0].(map[string]interface{})
				command, _ = ih["command"].(string)
			}
			out = append(out, projectionEntry{event: key, matcher: matcher, command: command, raw: em})
		}
	}
	return out
}

func mustJSON(t *testing.T, v interface{}) string {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func installFresh(t *testing.T) (string, *settingsInstaller) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "settings.json")
	m := installerFor(t, path)
	if err := m.Install(); err != nil {
		t.Fatalf("Install: %v", err)
	}
	return path, m
}

// projectionFamilySize is the number of entries of the projection family: one UserPromptSubmit
// entry and a PreToolUse entry per matcher (the edit tools, the tools that can use a procedural
// skill, and the memorycard reads), one SessionStart entry (C23 M6), and a PostToolUse entry per
// memory-read matcher (C23 M7: the procedural skill tools and the memorycard reads). There is none
// for the tools of longterm-mem (remove-longterm-mem-5) or of Engram (S15 of phase 9).
const projectionFamilySize = 7

// The matchers the projection family carried for the tools of longterm-mem until remove-longterm-mem-5,
// as text: no constant of the settings package names them any more. The tests that build an install
// made before write them, and the tests of the family check that none is installed.
const (
	retiredLongtermQueryMatcher = `^mcp__([A-Za-z0-9-]+_)*longterm-mem__query$`
	retiredLongtermGetMatcher   = `^mcp__([A-Za-z0-9-]+_)*longterm-mem__get$`
)

// The matcher the family carried for the tools of Engram until S15 of phase 9, as text, for the same
// reason: no constant of the settings package names it any more.
const retiredEngramReadMatcher = `^mcp__([A-Za-z0-9-]+_)*engram__(mem_search|mem_context|mem_get_observation|mem_timeline)$`

func TestInstall_AddsTheProjectionFamily(t *testing.T) {
	path, _ := installFresh(t)
	got := projectionEntries(t, parseJSON(t, path))
	if len(got) != projectionFamilySize {
		t.Fatalf("projection entries = %d, want %d: %+v", len(got), projectionFamilySize, got)
	}
	// In file order: the entries of one event key follow each other, in the order of the family.
	want := []struct{ event, matcher, hookEvent string }{
		{"UserPromptSubmit", "", "UserPromptSubmit"},
		{"PreToolUse", settings.ProjectionEditToolMatcher, "PreToolUse"},
		{"PreToolUse", settings.ProjectionProceduralSkillMatcher, "PreToolUse"},
		{"PreToolUse", settings.ProjectionMemorycardReadMatcher, "PreToolUse"},
		{"SessionStart", "", "SessionStart"},
		{"PostToolUse", settings.ProjectionProceduralSkillMatcher, "PostToolUse"},
		{"PostToolUse", settings.ProjectionMemorycardReadMatcher, "PostToolUse"},
	}
	for i, w := range want {
		e := got[i]
		if e.event != w.event || e.matcher != w.matcher {
			t.Errorf("entry %d = %s/%q, want %s/%q", i, e.event, e.matcher, w.event, w.matcher)
		}
		wantTail := testHookCommand + " projection hook --event " + w.hookEvent
		if !strings.Contains(e.command, wantTail) {
			t.Errorf("entry %d command %q does not run %q", i, e.command, wantTail)
		}
		if _, has := e.raw["matcher"]; has != (w.matcher != "") {
			t.Errorf("entry %d matcher key presence = %v, want %v", i, has, w.matcher != "")
		}
	}
}

func TestProjectionMatchersAreTheDocumentedOnes(t *testing.T) {
	if settings.ProjectionEditToolMatcher != "Write|Edit|MultiEdit|NotebookEdit" {
		t.Errorf("ProjectionEditToolMatcher = %q", settings.ProjectionEditToolMatcher)
	}
	if settings.ProjectionProceduralSkillMatcher != "Skill|Read" {
		t.Errorf("ProjectionProceduralSkillMatcher = %q", settings.ProjectionProceduralSkillMatcher)
	}
	if settings.ProjectionMemorycardReadMatcher != `^mcp__([A-Za-z0-9-]+_)*memorycard__(mem_search|mem_context|mem_get)$` {
		t.Errorf("ProjectionMemorycardReadMatcher = %q", settings.ProjectionMemorycardReadMatcher)
	}
}

// TestProjectionMemorycardMatcherIsTheGatePolicy: Claude Code runs the hook only for a tool the
// installed matcher names, so the memorycard matcher names exactly the memorycard tools the gate
// acts on: every one it matches is gate-relevant, and every memorycard read the gate checks is
// matched.
func TestProjectionMemorycardMatcherIsTheGatePolicy(t *testing.T) {
	re := regexp.MustCompile(settings.ProjectionMemorycardReadMatcher)
	for _, prefix := range []string{"", "plugin_", "plugin_x_", "a-b_", "a__", "_"} {
		for _, server := range []string{"memorycard", "memorycardx", "xmemorycard", "engram"} {
			for _, tool := range []string{"mem_search", "mem_context", "mem_get", "mem_save", "mem_update", "mem_session", "mem_get_observation", "mem_getx", ""} {
				name := "mcp__" + prefix + server + "__" + tool
				for _, raw := range []string{name, "x" + name, name + "x", name + "\n"} {
					isMemorycard := strings.Contains(raw, "memorycard__")
					if got, want := re.MatchString(raw), isMemorycard && projection.GateRelevant(nil, raw); got != want {
						t.Errorf("%q: matcher=%v, gate policy for a memorycard tool=%v", raw, got, want)
					}
				}
			}
		}
	}
	for _, read := range []string{"mcp__memorycard__mem_search", "mcp__memorycard__mem_context", "mcp__memorycard__mem_get"} {
		if !re.MatchString(read) {
			t.Errorf("%s must be matched", read)
		}
	}
}

// TestInstall_AddsTheMemorycardMatchersToAnInstallThatPredatesThem: an install of the whole family
// as it was before the memorycard reads lacks exactly their PreToolUse and PostToolUse entries;
// Install appends them and leaves every entry it had as it was.
func TestInstall_AddsTheMemorycardMatchersToAnInstallThatPredatesThem(t *testing.T) {
	path, m := installFresh(t)
	root := parseJSON(t, path)
	hooks := root["hooks"].(map[string]interface{})
	for _, event := range []string{"PreToolUse", "PostToolUse"} {
		var kept []interface{}
		for _, e := range hooks[event].([]interface{}) {
			if e.(map[string]interface{})["matcher"] == settings.ProjectionMemorycardReadMatcher {
				continue
			}
			kept = append(kept, e)
		}
		hooks[event] = kept
	}
	b, _ := json.Marshal(root)
	if err := os.WriteFile(path, b, 0o600); err != nil {
		t.Fatal(err)
	}
	older := projectionEntries(t, parseJSON(t, path))
	if len(older) != projectionFamilySize-2 {
		t.Fatalf("test bug: the older install has %d entries, want %d", len(older), projectionFamilySize-2)
	}
	parts := settings.MissingProjectionHookParts(parseJSON(t, path), testHookCommand)
	wantParts := []string{
		`PreToolUse matcher="` + settings.ProjectionMemorycardReadMatcher + `" projection hook`,
		`PostToolUse matcher="` + settings.ProjectionMemorycardReadMatcher + `" projection hook`,
	}
	if !reflect.DeepEqual(parts, wantParts) {
		t.Fatalf("missing parts = %q, want exactly %q", parts, wantParts)
	}
	if err := m.Install(); err != nil {
		t.Fatal(err)
	}
	after := projectionEntries(t, parseJSON(t, path))
	if len(after) != projectionFamilySize || !settings.HasProjectionHooks(parseJSON(t, path), testHookCommand) {
		t.Fatalf("after Install: %d entries, missing %v", len(after), settings.MissingProjectionHookParts(parseJSON(t, path), testHookCommand))
	}
	var added []string
	for _, e := range after {
		if e.matcher == settings.ProjectionMemorycardReadMatcher {
			added = append(added, e.event)
			if !strings.Contains(e.command, testHookCommand+" projection hook --event "+e.event) {
				t.Errorf("memorycard %s entry command %q", e.event, e.command)
			}
		}
	}
	if !reflect.DeepEqual(added, []string{"PreToolUse", "PostToolUse"}) {
		t.Errorf("memorycard entries = %v, want one PreToolUse and one PostToolUse", added)
	}
	for _, e := range older {
		found := false
		for _, a := range after {
			if reflect.DeepEqual(a.raw, e.raw) {
				found = true
			}
		}
		if !found {
			t.Errorf("entry changed or lost: %s", mustJSON(t, e.raw))
		}
	}
}

// TestInstall_AddsTheMemoryReadMatchersToAnInstallThatPredatesThem: an install made before C23 M4
// holds the prompt entry and the edit matcher alone (and a matcher of the retired longterm-mem query,
// which the family has no spec for now, is not part of this test: see
// TestInstall_RemovesTheLongtermMemEntriesOfAnOlderInstall). Status reports exactly the matchers it
// lacks, and Install appends them and leaves the two it had as they were.
func TestInstall_AddsTheMemoryReadMatchersToAnInstallThatPredatesThem(t *testing.T) {
	path, m := installFresh(t)
	root := parseJSON(t, path)
	hooks := root["hooks"].(map[string]interface{})
	var kept []interface{}
	for _, e := range hooks["PreToolUse"].([]interface{}) {
		em := e.(map[string]interface{})
		if entryContainsBinarySubstring(e, settings.ProjectionIdentity) && em["matcher"] != settings.ProjectionEditToolMatcher {
			continue
		}
		kept = append(kept, e)
	}
	hooks["PreToolUse"] = kept
	// An install made before M4 predates the SessionStart entry of M6 and the PostToolUse entries of
	// M7 too.
	delete(hooks, "SessionStart")
	delete(hooks, "PostToolUse")
	b, _ := json.Marshal(root)
	if err := os.WriteFile(path, b, 0o600); err != nil {
		t.Fatal(err)
	}
	older := projectionEntries(t, parseJSON(t, path))
	if len(older) != 2 {
		t.Fatalf("test bug: the older install has %d entries, want 2", len(older))
	}
	parts := settings.MissingProjectionHookParts(parseJSON(t, path), testHookCommand)
	wantParts := []string{
		`PreToolUse matcher="Skill|Read" projection hook`,
		`PreToolUse matcher="` + settings.ProjectionMemorycardReadMatcher + `" projection hook`,
		"SessionStart projection hook",
		`PostToolUse matcher="Skill|Read" projection hook`,
		`PostToolUse matcher="` + settings.ProjectionMemorycardReadMatcher + `" projection hook`,
	}
	if !reflect.DeepEqual(parts, wantParts) {
		t.Fatalf("missing parts = %q, want exactly %q", parts, wantParts)
	}

	if err := m.Install(); err != nil {
		t.Fatal(err)
	}
	after := projectionEntries(t, parseJSON(t, path))
	if len(after) != projectionFamilySize || !settings.HasProjectionHooks(parseJSON(t, path), testHookCommand) {
		t.Fatalf("after Install: %d entries, missing %v", len(after), settings.MissingProjectionHookParts(parseJSON(t, path), testHookCommand))
	}
	for i, e := range older {
		if !reflect.DeepEqual(after[i].raw, e.raw) {
			t.Errorf("entry %d changed: %s, was %s", i, mustJSON(t, after[i].raw), mustJSON(t, e.raw))
		}
	}
}

func TestProjectionCommandNeverBlocksAndSkipsAMissingBinary(t *testing.T) {
	path, _ := installFresh(t)
	for _, e := range projectionEntries(t, parseJSON(t, path)) {
		// Missing binary: command -v fails, so the || true arm makes the hook a
		// no-op. The projection hooks decide by JSON output, never by exit code
		// 2, so a masked exit status cannot hide a denial.
		wantPrefix := "command -v " + testHookCommand + " >/dev/null 2>&1 && " + testHookCommand + " projection hook --event "
		if !strings.HasPrefix(e.command, wantPrefix) || !strings.HasSuffix(e.command, " || true") {
			t.Errorf("command %q is not the guarded never-blocking form", e.command)
		}
	}
}

func TestInstall_ProjectionFamilyIsIdempotent(t *testing.T) {
	path, m := installFresh(t)
	first, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := m.Install(); err != nil {
		t.Fatal(err)
	}
	second, _ := os.ReadFile(path)
	if string(first) != string(second) {
		t.Errorf("second Install changed the file")
	}
	if n := len(projectionEntries(t, parseJSON(t, path))); n != projectionFamilySize {
		t.Errorf("projection entries after two installs = %d, want %d", n, projectionFamilySize)
	}
}

// foreignSettings holds entries that share our event keys, our binary path, and
// even our matchers, but carry no projection identity.
func foreignSettings() (string, []interface{}, []interface{}) {
	ups := []interface{}{
		map[string]interface{}{"hooks": []interface{}{map[string]interface{}{"type": "command", "command": "/opt/other/ups --flag"}}},
		map[string]interface{}{"hooks": []interface{}{map[string]interface{}{"type": "command", "command": testHookCommand + " something-else"}}},
	}
	pre := []interface{}{
		map[string]interface{}{"matcher": settings.ProjectionEditToolMatcher, "hooks": []interface{}{map[string]interface{}{"type": "command", "command": "/opt/other/edit-guard", "timeout": float64(5)}}},
		map[string]interface{}{"matcher": settings.ProjectionMemorycardReadMatcher, "hooks": []interface{}{map[string]interface{}{"type": "command", "command": "/opt/other/mem-guard"}}},
		// A foreign entry of the matcher the family used for the Engram reads is as foreign as any.
		map[string]interface{}{"matcher": retiredEngramReadMatcher, "hooks": []interface{}{map[string]interface{}{"type": "command", "command": "/opt/other/engram-guard"}}},
		// A foreign entry of the matcher the family used for the longterm-mem query is as foreign as any.
		map[string]interface{}{"matcher": retiredLongtermQueryMatcher, "hooks": []interface{}{map[string]interface{}{"type": "command", "command": "/opt/other/ltm-guard"}}},
		map[string]interface{}{"matcher": "Bash", "hooks": []interface{}{map[string]interface{}{"type": "command", "command": testHookCommand + " other verb"}}},
	}
	doc := map[string]interface{}{
		"model": "opus",
		"hooks": map[string]interface{}{"UserPromptSubmit": ups, "PreToolUse": pre, "Notification": []interface{}{map[string]interface{}{"hooks": []interface{}{}}}},
	}
	b, _ := json.Marshal(doc)
	return string(b), ups, pre
}

func TestProjectionFamilyPreservesForeignEntriesByteForByte(t *testing.T) {
	doc, ups, pre := foreignSettings()
	path := filepath.Join(t.TempDir(), "settings.json")
	if err := os.WriteFile(path, []byte(doc), 0o600); err != nil {
		t.Fatal(err)
	}
	m := installerFor(t, path)

	check := func(stage string) {
		t.Helper()
		root := parseJSON(t, path)
		hooks := root["hooks"].(map[string]interface{})
		for _, c := range []struct {
			key  string
			want []interface{}
		}{{"UserPromptSubmit", ups}, {"PreToolUse", pre}} {
			have := map[string]bool{}
			for _, e := range hooks[c.key].([]interface{}) {
				have[mustJSON(t, e)] = true
			}
			for _, f := range c.want {
				if !have[mustJSON(t, f)] {
					t.Errorf("%s: foreign %s entry lost or altered: %s", stage, c.key, mustJSON(t, f))
				}
			}
		}
		if root["model"] != "opus" || hooks["Notification"] == nil {
			t.Errorf("%s: foreign top-level keys lost: %v", stage, root)
		}
	}

	if err := m.Install(); err != nil {
		t.Fatal(err)
	}
	check("after Install")
	if n := len(projectionEntries(t, parseJSON(t, path))); n != projectionFamilySize {
		t.Errorf("projection entries = %d, want %d next to same-matcher foreign entries", n, projectionFamilySize)
	}
	if err := m.Uninstall(); err != nil {
		t.Fatal(err)
	}
	check("after Uninstall")
	if n := len(projectionEntries(t, parseJSON(t, path))); n != 0 {
		t.Errorf("projection entries survive Uninstall: %d", n)
	}
}

func TestUninstall_RemovesOnlyTheProjectionFamilyWhenTheRestIsGone(t *testing.T) {
	path, m := installFresh(t)
	root := parseJSON(t, path)
	hooks := root["hooks"].(map[string]interface{})
	// Keep only the projection entries plus one foreign entry per key.
	for _, key := range []string{"UserPromptSubmit", "PreToolUse", "SessionStart", "PostToolUse"} {
		kept := []interface{}{map[string]interface{}{"hooks": []interface{}{map[string]interface{}{"type": "command", "command": "/x/foreign-" + key}}}}
		for _, e := range hooks[key].([]interface{}) {
			if entryContainsBinarySubstring(e, settings.ProjectionIdentity) {
				kept = append(kept, e)
			}
		}
		hooks[key] = kept
	}
	b, _ := json.Marshal(root)
	if err := os.WriteFile(path, b, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := m.Uninstall(); err != nil {
		t.Fatal(err)
	}
	after := parseJSON(t, path)
	if n := len(projectionEntries(t, after)); n != 0 {
		t.Errorf("projection entries left: %d", n)
	}
	for _, key := range []string{"UserPromptSubmit", "PreToolUse", "SessionStart", "PostToolUse"} {
		entries := after["hooks"].(map[string]interface{})[key].([]interface{})
		if len(entries) != 1 || !strings.Contains(mustJSON(t, entries[0]), "/x/foreign-"+key) {
			t.Errorf("%s = %s, want only the foreign entry", key, mustJSON(t, entries))
		}
	}
}

func TestHasProjectionHooks_ReportsMissingAndDriftedParts(t *testing.T) {
	path, _ := installFresh(t)
	full := parseJSON(t, path)
	if !settings.HasProjectionHooks(full, testHookCommand) {
		t.Fatalf("HasProjectionHooks = false after Install; missing %v", settings.MissingProjectionHookParts(full, testHookCommand))
	}
	if parts := settings.MissingProjectionHookParts(full, testHookCommand); len(parts) != 0 {
		t.Fatalf("missing parts after Install = %v", parts)
	}
	if !settings.HasSupportedClaudeLifecycleState(full, testHookCommand) {
		t.Fatalf("lifecycle state unsupported after a full Install")
	}

	mutate := func(fn func(hooks map[string]interface{})) map[string]interface{} {
		root := parseJSON(t, path)
		fn(root["hooks"].(map[string]interface{}))
		return root
	}
	dropWhere := func(hooks map[string]interface{}, key string, drop func(map[string]interface{}) bool) {
		var kept []interface{}
		for _, e := range hooks[key].([]interface{}) {
			em := e.(map[string]interface{})
			if entryContainsBinarySubstring(e, settings.ProjectionIdentity) && drop(em) {
				continue
			}
			kept = append(kept, e)
		}
		hooks[key] = kept
	}
	cases := []struct {
		name string
		root map[string]interface{}
		want string
	}{
		{"user prompt entry removed", mutate(func(h map[string]interface{}) {
			dropWhere(h, "UserPromptSubmit", func(map[string]interface{}) bool { return true })
		}), "UserPromptSubmit"},
		{"edit matcher removed", mutate(func(h map[string]interface{}) {
			dropWhere(h, "PreToolUse", func(e map[string]interface{}) bool { return e["matcher"] == settings.ProjectionEditToolMatcher })
		}), settings.ProjectionEditToolMatcher},
		{"memorycard read matcher removed", mutate(func(h map[string]interface{}) {
			dropWhere(h, "PreToolUse", func(e map[string]interface{}) bool { return e["matcher"] == settings.ProjectionMemorycardReadMatcher })
		}), settings.ProjectionMemorycardReadMatcher},
		{"skill matcher removed", mutate(func(h map[string]interface{}) {
			dropWhere(h, "PreToolUse", func(e map[string]interface{}) bool { return e["matcher"] == settings.ProjectionProceduralSkillMatcher })
		}), settings.ProjectionProceduralSkillMatcher},
		{"memorycard read matcher narrowed", mutate(func(h map[string]interface{}) {
			for _, e := range h["PreToolUse"].([]interface{}) {
				em := e.(map[string]interface{})
				if em["matcher"] == settings.ProjectionMemorycardReadMatcher {
					em["matcher"] = "mcp__memorycard__mem_search"
				}
			}
		}), "drifted"},
		{"command edited", mutate(func(h map[string]interface{}) {
			for _, e := range h["UserPromptSubmit"].([]interface{}) {
				if entryContainsBinarySubstring(e, settings.ProjectionIdentity) {
					ih := e.(map[string]interface{})["hooks"].([]interface{})[0].(map[string]interface{})
					ih["command"] = ih["command"].(string) + " --extra"
				}
			}
		}), "drifted"},
	}
	for _, c := range cases {
		if settings.HasProjectionHooks(c.root, testHookCommand) {
			t.Errorf("%s: HasProjectionHooks = true", c.name)
		}
		if settings.HasSupportedClaudeLifecycleState(c.root, testHookCommand) {
			t.Errorf("%s: lifecycle state reported supported", c.name)
		}
		joined := strings.Join(settings.MissingProjectionHookParts(c.root, testHookCommand), "|")
		if !strings.Contains(joined, c.want) {
			t.Errorf("%s: missing parts %q do not name %q", c.name, joined, c.want)
		}
	}
	if settings.HasProjectionHooks(map[string]interface{}{}, testHookCommand) {
		t.Errorf("empty settings reported as having the projection hooks")
	}
}

func TestInstall_RepairsADriftedProjectionFamilyWithoutDuplicates(t *testing.T) {
	path, m := installFresh(t)
	root := parseJSON(t, path)
	hooks := root["hooks"].(map[string]interface{})
	for _, e := range hooks["PreToolUse"].([]interface{}) {
		em := e.(map[string]interface{})
		if em["matcher"] == settings.ProjectionMemorycardReadMatcher {
			em["matcher"] = "mcp__memorycard__mem_search"
		}
	}
	// A duplicated user-prompt entry is drift too.
	for _, e := range hooks["UserPromptSubmit"].([]interface{}) {
		if entryContainsBinarySubstring(e, settings.ProjectionIdentity) {
			hooks["UserPromptSubmit"] = append(hooks["UserPromptSubmit"].([]interface{}), e)
			break
		}
	}
	b, _ := json.Marshal(root)
	if err := os.WriteFile(path, b, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := m.Install(); err != nil {
		t.Fatal(err)
	}
	after := parseJSON(t, path)
	if !settings.HasProjectionHooks(after, testHookCommand) {
		t.Fatalf("still drifted: %v", settings.MissingProjectionHookParts(after, testHookCommand))
	}
	if n := len(projectionEntries(t, after)); n != projectionFamilySize {
		t.Errorf("projection entries after repair = %d, want %d", n, projectionFamilySize)
	}
}

// TestTheProjectionFamilyHoldsNoLongtermMem (remove-longterm-mem-5): what Install writes names no tool
// of longterm-mem, in a matcher or in a command.
func TestTheProjectionFamilyHoldsNoLongtermMem(t *testing.T) {
	path, _ := installFresh(t)
	got := projectionEntries(t, parseJSON(t, path))
	if len(got) != projectionFamilySize {
		t.Fatalf("projection entries = %d, want %d", len(got), projectionFamilySize)
	}
	for _, e := range got {
		if text := mustJSON(t, e.raw); strings.Contains(text, "longterm") {
			t.Errorf("the %s entry of the projection family names longterm-mem: %s", e.event, text)
		}
		if e.matcher == retiredLongtermQueryMatcher || e.matcher == retiredLongtermGetMatcher {
			t.Errorf("the family still has a %s entry of the matcher %q", e.event, e.matcher)
		}
	}
}

// withRetiredLongtermEntries appends to the PreToolUse and PostToolUse entries of the file at path the
// four entries an install made before remove-longterm-mem-5 held for the longterm-mem query and get:
// the entries of the projection family, as that version wrote them.
func withRetiredLongtermEntries(t *testing.T, path string) {
	t.Helper()
	root := parseJSON(t, path)
	hooks := root["hooks"].(map[string]interface{})
	for _, event := range []string{"PreToolUse", "PostToolUse"} {
		entries, _ := hooks[event].([]interface{})
		for _, matcher := range []string{retiredLongtermQueryMatcher, retiredLongtermGetMatcher} {
			entries = append(entries, map[string]interface{}{
				"matcher": matcher,
				"hooks":   []interface{}{map[string]interface{}{"type": "command", "command": settings.ProjectionCommand(testHookCommand, event)}},
			})
		}
		hooks[event] = entries
	}
	b, err := json.Marshal(root)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, b, 0o600); err != nil {
		t.Fatal(err)
	}
}

// TestInstall_RemovesTheLongtermMemEntriesOfAnOlderInstall (remove-longterm-mem-5): an install made
// before the source was retired holds a PreToolUse and a PostToolUse entry for the longterm-mem
// query and for its get. The family has no spec for them now, so they are entries of ours that match
// none: status reports them as drifted, and Install takes them out, with no duplicate and nothing else
// touched, while an entry of another program that shares their matcher stays.
func TestInstall_RemovesTheLongtermMemEntriesOfAnOlderInstall(t *testing.T) {
	path, m := installFresh(t)
	root := parseJSON(t, path)
	foreign := map[string]interface{}{"matcher": retiredLongtermQueryMatcher, "hooks": []interface{}{map[string]interface{}{"type": "command", "command": "/opt/other/ltm-guard"}}}
	hooks := root["hooks"].(map[string]interface{})
	hooks["PreToolUse"] = append(hooks["PreToolUse"].([]interface{}), foreign)
	b, _ := json.Marshal(root)
	if err := os.WriteFile(path, b, 0o600); err != nil {
		t.Fatal(err)
	}
	withRetiredLongtermEntries(t, path)

	older := parseJSON(t, path)
	if settings.HasProjectionHooks(older, testHookCommand) {
		t.Fatal("an install that holds the longterm-mem entries was reported as exactly the family")
	}
	joined := strings.Join(settings.MissingProjectionHookParts(older, testHookCommand), "|")
	for _, want := range []string{"2 drifted or duplicate PreToolUse projection hook entries", "2 drifted or duplicate PostToolUse projection hook entries"} {
		if !strings.Contains(joined, want) {
			t.Errorf("missing parts %q do not say %q", joined, want)
		}
	}
	if n := len(projectionEntries(t, older)); n != projectionFamilySize+4 {
		t.Fatalf("test bug: the older install has %d entries of the family, want %d", n, projectionFamilySize+4)
	}

	if err := m.Install(); err != nil {
		t.Fatal(err)
	}
	after := parseJSON(t, path)
	if !settings.HasProjectionHooks(after, testHookCommand) {
		t.Fatalf("still drifted after Install: %v", settings.MissingProjectionHookParts(after, testHookCommand))
	}
	entries := projectionEntries(t, after)
	if len(entries) != projectionFamilySize {
		t.Errorf("projection entries after Install = %d, want %d", len(entries), projectionFamilySize)
	}
	for _, e := range entries {
		if e.matcher == retiredLongtermQueryMatcher || e.matcher == retiredLongtermGetMatcher {
			t.Errorf("a %s entry of the retired matcher %q survived Install", e.event, e.matcher)
		}
	}
	if !strings.Contains(mustJSON(t, after["hooks"]), "/opt/other/ltm-guard") {
		t.Error("the entry of another program with the retired query matcher was removed")
	}
	if err := m.Uninstall(); err != nil {
		t.Fatal(err)
	}
	if n := len(projectionEntries(t, parseJSON(t, path))); n != 0 {
		t.Errorf("projection entries survive Uninstall: %d", n)
	}

	// An older install is taken out by Uninstall too, without an Install first.
	path2, m2 := installFresh(t)
	withRetiredLongtermEntries(t, path2)
	if err := m2.Uninstall(); err != nil {
		t.Fatal(err)
	}
	if n := len(projectionEntries(t, parseJSON(t, path2))); n != 0 {
		t.Errorf("Uninstall of an older install left %d entries of the family", n)
	}
}

// withRetiredEngramEntries appends to the PreToolUse and PostToolUse entries of the file at path the two
// entries an install made before S15 of phase 9 held for the Engram reads: entries of the projection
// family, as that version wrote them.
func withRetiredEngramEntries(t *testing.T, path string) {
	t.Helper()
	root := parseJSON(t, path)
	hooks := root["hooks"].(map[string]interface{})
	for _, event := range []string{"PreToolUse", "PostToolUse"} {
		entries, _ := hooks[event].([]interface{})
		entries = append(entries, map[string]interface{}{
			"matcher": retiredEngramReadMatcher,
			"hooks":   []interface{}{map[string]interface{}{"type": "command", "command": settings.ProjectionCommand(testHookCommand, event)}},
		})
		hooks[event] = entries
	}
	b, err := json.Marshal(root)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, b, 0o600); err != nil {
		t.Fatal(err)
	}
}

// TestInstall_RemovesTheEngramReadEntriesOfAnOlderInstall (S15 of phase 9): an install made before the
// gate stopped checking Engram holds a PreToolUse and a PostToolUse entry for the Engram reads. The
// family has no spec for them now, so they are entries of ours that match none: status reports them
// as drifted, and Install takes out only them, with every foreign value kept as it was, an entry of
// another program that shares their matcher among them. Uninstall takes them out too.
func TestInstall_RemovesTheEngramReadEntriesOfAnOlderInstall(t *testing.T) {
	path, m := installFresh(t)
	root := parseJSON(t, path)
	foreign := map[string]interface{}{"matcher": retiredEngramReadMatcher, "hooks": []interface{}{map[string]interface{}{"type": "command", "command": "/opt/other/engram-guard"}}}
	hooks := root["hooks"].(map[string]interface{})
	hooks["PreToolUse"] = append(hooks["PreToolUse"].([]interface{}), foreign)
	b, _ := json.Marshal(root)
	if err := os.WriteFile(path, b, 0o600); err != nil {
		t.Fatal(err)
	}
	withRetiredEngramEntries(t, path)

	older := parseJSON(t, path)
	if settings.HasProjectionHooks(older, testHookCommand) {
		t.Fatal("an install that holds the Engram entries was reported as exactly the family")
	}
	joined := strings.Join(settings.MissingProjectionHookParts(older, testHookCommand), "|")
	for _, want := range []string{"1 drifted or duplicate PreToolUse projection hook entries", "1 drifted or duplicate PostToolUse projection hook entries"} {
		if !strings.Contains(joined, want) {
			t.Errorf("missing parts %q do not say %q", joined, want)
		}
	}
	if n := len(projectionEntries(t, older)); n != projectionFamilySize+2 {
		t.Fatalf("test bug: the older install has %d entries of the family, want %d", n, projectionFamilySize+2)
	}

	if err := m.Install(); err != nil {
		t.Fatal(err)
	}
	after := parseJSON(t, path)
	if !settings.HasProjectionHooks(after, testHookCommand) {
		t.Fatalf("still drifted after Install: %v", settings.MissingProjectionHookParts(after, testHookCommand))
	}
	entries := projectionEntries(t, after)
	if len(entries) != projectionFamilySize {
		t.Errorf("projection entries after Install = %d, want %d", len(entries), projectionFamilySize)
	}
	for _, e := range entries {
		if e.matcher == retiredEngramReadMatcher {
			t.Errorf("a %s entry of the retired Engram matcher survived Install", e.event)
		}
	}
	if !strings.Contains(mustJSON(t, after["hooks"]), "/opt/other/engram-guard") {
		t.Error("the entry of another program with the Engram matcher was removed")
	}
	if err := m.Uninstall(); err != nil {
		t.Fatal(err)
	}
	if n := len(projectionEntries(t, parseJSON(t, path))); n != 0 {
		t.Errorf("projection entries survive Uninstall: %d", n)
	}

	// An older install is taken out by Uninstall too, without an Install first.
	path2, m2 := installFresh(t)
	withRetiredEngramEntries(t, path2)
	if err := m2.Uninstall(); err != nil {
		t.Fatal(err)
	}
	if n := len(projectionEntries(t, parseJSON(t, path2))); n != 0 {
		t.Errorf("Uninstall of an older install left %d entries of the family", n)
	}
}

func TestInstall_AddsTheProjectionFamilyToAnOlderInstall(t *testing.T) {
	path, m := installFresh(t)
	root := parseJSON(t, path)
	hooks := root["hooks"].(map[string]interface{})
	for _, key := range []string{"UserPromptSubmit", "PreToolUse"} {
		var kept []interface{}
		for _, e := range hooks[key].([]interface{}) {
			if !entryContainsBinarySubstring(e, settings.ProjectionIdentity) {
				kept = append(kept, e)
			}
		}
		hooks[key] = kept
	}
	b, _ := json.Marshal(root)
	if err := os.WriteFile(path, b, 0o600); err != nil {
		t.Fatal(err)
	}
	if settings.HasSupportedClaudeLifecycleState(parseJSON(t, path), testHookCommand) {
		t.Fatal("an install without the projection family reported supported")
	}
	before := parseJSON(t, path)
	if err := m.Install(); err != nil {
		t.Fatal(err)
	}
	after := parseJSON(t, path)
	if !settings.HasSupportedClaudeLifecycleState(after, testHookCommand) {
		t.Fatalf("re-running Install did not complete the state")
	}
	// Every pre-existing entry is still there, unchanged.
	for _, key := range []string{"UserPromptSubmit", "PreToolUse"} {
		have := map[string]bool{}
		for _, e := range after["hooks"].(map[string]interface{})[key].([]interface{}) {
			have[mustJSON(t, e)] = true
		}
		for _, e := range before["hooks"].(map[string]interface{})[key].([]interface{}) {
			if !have[mustJSON(t, e)] {
				t.Errorf("%s: older entry changed: %s", key, mustJSON(t, e))
			}
		}
	}
	if reflect.DeepEqual(before, after) {
		t.Errorf("Install changed nothing")
	}
}

// withProjectionFamily adds exactly the projection entries Install writes to a
// hand-built root. It takes them from a real Install into a temp file, because
// the family is only complete when its entries are exactly what Install writes.
func withProjectionFamily(root map[string]interface{}, hookCommand string) map[string]interface{} {
	tmp, err := os.MkdirTemp("", "projection-family-")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(tmp)
	p := filepath.Join(tmp, "settings.json")
	if err := newSettingsInstaller(p, hookCommand).Install(); err != nil {
		panic(err)
	}
	data, _ := os.ReadFile(p)
	var full map[string]interface{}
	if err := json.Unmarshal(data, &full); err != nil {
		panic(err)
	}
	hooks := root["hooks"].(map[string]interface{})
	for _, key := range []string{"UserPromptSubmit", "PreToolUse", "SessionStart", "PostToolUse"} {
		existing, _ := hooks[key].([]interface{})
		for _, e := range full["hooks"].(map[string]interface{})[key].([]interface{}) {
			if entryContainsBinarySubstring(e, settings.ProjectionIdentity) {
				existing = append(existing, e)
			}
		}
		hooks[key] = existing
	}
	return root
}
