// These tests exercise the merge-settings and uninstall-hooks logic through the settings file
// adapter, using fixture-based temp dirs. Tests NEVER touch the live ~/.claude/settings.json.
package settingsfile_test

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/settings"
	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/settings/settingsfile"
)

// hookCommand is the unique identifier used in tests to represent the deployed
// binary path. It is NOT the real ~/.claude/bin path — tests are isolated.
const testHookCommand = "/home/testuser/.claude/bin/gentle-ai-overlay"

// settingsInstaller binds one settings file and the binary its hooks run to the stateless Installer,
// so a test says m.Install() and not Installer{}.Install(path, binary) every time. It is test code
// only; the production type is Installer.
type settingsInstaller struct{ settingsPath, hookCommand string }

func newSettingsInstaller(settingsPath, hookCommand string) *settingsInstaller {
	return &settingsInstaller{settingsPath: settingsPath, hookCommand: hookCommand}
}

func (m *settingsInstaller) Install() error {
	return settingsfile.Installer{}.Install(m.settingsPath, m.hookCommand)
}

func (m *settingsInstaller) Uninstall() error {
	return settingsfile.Installer{}.Uninstall(m.settingsPath, m.hookCommand)
}

// installerFor creates a settingsInstaller pointed at the given settings path with the test binary path.
func installerFor(t *testing.T, settingsPath string) *settingsInstaller { //nolint:unparam
	t.Helper()
	return newSettingsInstaller(settingsPath, testHookCommand)
}

// parseJSON is a test helper that parses a JSON file and returns the raw map.
func parseJSON(t *testing.T, path string) map[string]interface{} {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("parseJSON: read %s: %v", path, err)
	}
	var out map[string]interface{}
	if err := json.Unmarshal(data, &out); err != nil {
		t.Fatalf("parseJSON: unmarshal %s: %v", path, err)
	}
	return out
}

// entryContainsBinarySubstring returns true if the hook entry has inner
// hooks[].command that contains hookCommand as a substring.
// This matches the verified entry shape:
//
//	{"hooks":[{"type":"command","command":"<bash containing binary>"}]}
//	or
//	{"matcher":"Agent","hooks":[{"type":"command","command":"<bash>"}]}
func entryContainsBinarySubstring(e interface{}, hookCommand string) bool {
	em, ok := e.(map[string]interface{})
	if !ok {
		return false
	}
	innerHooks, ok := em["hooks"].([]interface{})
	if !ok {
		return false
	}
	for _, ih := range innerHooks {
		ihm, ok := ih.(map[string]interface{})
		if !ok {
			continue
		}
		if cmdStr, ok := ihm["command"].(string); ok {
			if strings.Contains(cmdStr, hookCommand) {
				return true
			}
		}
	}
	return false
}

// entryContainsCommandIdentity returns true if any inner hook command contains the
// given identity marker.
func entryContainsCommandIdentity(e interface{}, identity string) bool {
	em, ok := e.(map[string]interface{})
	if !ok {
		return false
	}
	innerHooks, ok := em["hooks"].([]interface{})
	if !ok {
		return false
	}
	for _, ih := range innerHooks {
		ihm, ok := ih.(map[string]interface{})
		if !ok {
			continue
		}
		if cmdStr, ok := ihm["command"].(string); ok {
			if strings.Contains(cmdStr, identity) {
				return true
			}
		}
	}
	return false
}

// countLabdrianIdentityEntries counts hook entries for hookKey that contain our
// hook binary and a specific identity marker.
func countLabdrianIdentityEntries(root map[string]interface{}, hookKey, hookCommand, identity string) int {
	hooks, ok := root["hooks"].(map[string]interface{})
	if !ok {
		return 0
	}
	entries, ok := hooks[hookKey].([]interface{})
	if !ok {
		return 0
	}
	n := 0
	for _, e := range entries {
		if entryContainsBinarySubstring(e, hookCommand) && entryContainsCommandIdentity(e, identity) {
			n++
		}
	}
	return n
}

// containsInnerCommand returns true if hooks[hookKey] has an inner command that
// contains the provided command fragment.
func containsInnerCommand(root map[string]interface{}, hookKey, commandFragment string) bool {
	hooks, ok := root["hooks"].(map[string]interface{})
	if !ok {
		return false
	}
	entries, ok := hooks[hookKey].([]interface{})
	if !ok {
		return false
	}
	for _, e := range entries {
		if entryContainsCommandIdentity(e, commandFragment) {
			return true
		}
	}
	return false
}

// containsOurHook returns true if hooks[hookKey] has an entry containing
// hookCommand as a substring in its inner hooks[].command.
func containsOurHook(root map[string]interface{}, hookKey, hookCommand string) bool {
	hooks, ok := root["hooks"].(map[string]interface{})
	if !ok {
		return false
	}
	entries, ok := hooks[hookKey].([]interface{})
	if !ok {
		return false
	}
	for _, e := range entries {
		if entryContainsBinarySubstring(e, hookCommand) {
			return true
		}
	}
	return false
}

// countOurHooks counts how many entries under hooks[hookKey] contain
// hookCommand as a binary substring — used to verify idempotency.
func countOurHooks(root map[string]interface{}, hookKey, hookCommand string) int {
	hooks, ok := root["hooks"].(map[string]interface{})
	if !ok {
		return 0
	}
	entries, ok := hooks[hookKey].([]interface{})
	if !ok {
		return 0
	}
	n := 0
	for _, e := range entries {
		if entryContainsBinarySubstring(e, hookCommand) {
			n++
		}
	}
	return n
}

// containsHookWithCommand is kept for third-party/other-tool checks where the
// other hook uses a top-level "command" key (old shape used by third-party tools).
func containsHookWithCommand(root map[string]interface{}, hookKey, cmd string) bool {
	hooks, ok := root["hooks"].(map[string]interface{})
	if !ok {
		return false
	}
	entries, ok := hooks[hookKey].([]interface{})
	if !ok {
		return false
	}
	for _, e := range entries {
		if m, ok := e.(map[string]interface{}); ok {
			if m["command"] == cmd {
				return true
			}
		}
	}
	return false
}

// --- TC-SET-1: absent file → create with both hooks ---

func TestMerge_AbsentFile_CreatesWithBothHooks(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "settings.json")
	m := installerFor(t, path)

	if err := m.Install(); err != nil {
		t.Fatalf("Install on absent file: %v", err)
	}

	root := parseJSON(t, path)
	if !containsOurHook(root, "UserPromptSubmit", testHookCommand) {
		t.Errorf("absent file: UserPromptSubmit hook not found in %v", root)
	}
	if !containsOurHook(root, "PreToolUse", testHookCommand) {
		t.Errorf("absent file: PreToolUse hook not found in %v", root)
	}
}

// --- TC-SET-2: preserve existing keys ---

func TestMerge_ExistingKeys_Preserved(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "settings.json")

	// Write a settings.json with arbitrary existing keys.
	existing := map[string]interface{}{
		"env":        map[string]string{"MY_VAR": "hello"},
		"mcpServers": map[string]interface{}{"my-server": map[string]interface{}{"url": "http://localhost"}},
		"theme":      "dark",
	}
	data, _ := json.Marshal(existing)
	if err := os.WriteFile(path, data, 0644); err != nil {
		t.Fatal(err)
	}

	m := installerFor(t, path)
	if err := m.Install(); err != nil {
		t.Fatalf("Install with existing keys: %v", err)
	}

	root := parseJSON(t, path)
	// All original keys must still be present.
	if root["theme"] != "dark" {
		t.Errorf("'theme' key should be preserved; got %v", root["theme"])
	}
	envMap, ok := root["env"].(map[string]interface{})
	if !ok || envMap["MY_VAR"] != "hello" {
		t.Errorf("env.MY_VAR should be preserved; got %v", root["env"])
	}
	// Hooks must also be present.
	if !containsOurHook(root, "UserPromptSubmit", testHookCommand) {
		t.Errorf("UserPromptSubmit hook not found after merge")
	}
}

// --- TC-SET-3: idempotent — running twice produces no duplicates ---
//
// We install TWO pairs (minimalism-contract + anti-generic-design), so each
// hook key carries exactly 2 of our entries. Idempotency means a second
// Install adds NO more — the count stays 2, not 4.
func TestMerge_Idempotent(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "settings.json")
	m := installerFor(t, path)

	if err := m.Install(); err != nil {
		t.Fatalf("first Install: %v", err)
	}
	if err := m.Install(); err != nil {
		t.Fatalf("second Install: %v", err)
	}

	root := parseJSON(t, path)
	if n := countOurHooks(root, "UserPromptSubmit", testHookCommand); n != 4 {
		t.Errorf("UserPromptSubmit: expected exactly 4 entries (minimalism + design + projection + registry refresh), got %d", n)
	}
	if n := countOurHooks(root, "PreToolUse", testHookCommand); n != 12 {
		t.Errorf("PreToolUse: expected exactly 12 entries (minimalism + design + review-receipt + 6 projection + 2 approve guard + builder guard), got %d", n)
	}
	// Both pairs must be distinguishable: exactly one entry per identity per key.
	if n := countOurHooks(root, "UserPromptSubmit", settings.LabdrianDesignIdentity); n != 1 {
		t.Errorf("UserPromptSubmit: expected exactly 1 design entry, got %d", n)
	}
	if n := countOurHooks(root, "PreToolUse", settings.LabdrianDesignIdentity); n != 1 {
		t.Errorf("PreToolUse: expected exactly 1 design entry, got %d", n)
	}
	// PreToolUse carries exactly one review-receipt entry; a second Install
	// adds no more.
	if n := countOurHooks(root, "PreToolUse", settings.LabdrianReviewReceiptIdentity); n != 1 {
		t.Errorf("PreToolUse: expected exactly 1 review-receipt entry, got %d", n)
	}
	// SessionEnd carries exactly one sync-trigger entry; a second Install adds
	// no more.
	if n := countOurHooks(root, "SessionEnd", testHookCommand); n != 1 {
		t.Errorf("SessionEnd: expected exactly 1 sync-trigger entry, got %d", n)
	}
}

// --- TC-SET-4: malformed existing settings.json → error, original untouched ---

func TestMerge_MalformedSettings_ErrorAndUntouched(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "settings.json")

	original := []byte("THIS IS NOT JSON {{{")
	if err := os.WriteFile(path, original, 0644); err != nil {
		t.Fatal(err)
	}

	m := installerFor(t, path)
	err := m.Install()
	if err == nil {
		t.Fatal("Install on malformed JSON: expected error, got nil")
	}

	// Original file must be untouched.
	got, _ := os.ReadFile(path)
	if string(got) != string(original) {
		t.Errorf("malformed JSON: original file should be untouched; got %q", string(got))
	}
}

// --- TC-SET-5: atomic write — backup created before overwrite ---

func TestMerge_AtomicWrite_BackupCreated(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "settings.json")
	bakPath := path + ".bak"

	// Write an initial valid settings.json.
	initial := []byte(`{"existing":true}`)
	if err := os.WriteFile(path, initial, 0644); err != nil {
		t.Fatal(err)
	}

	m := installerFor(t, path)
	if err := m.Install(); err != nil {
		t.Fatalf("Install: %v", err)
	}

	// Backup must exist and contain the original content.
	bak, err := os.ReadFile(bakPath)
	if err != nil {
		t.Fatalf("backup not created at %s: %v", bakPath, err)
	}
	if string(bak) != string(initial) {
		t.Errorf("backup content mismatch: got %q want %q", string(bak), string(initial))
	}
}

// --- TC-SET-6: uninstall removes our entries, leaves rest intact ---

func TestUninstall_RemovesOurHooks_LeavesRest(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "settings.json")
	m := installerFor(t, path)

	// Install first to have something to uninstall.
	// Pre-existing third-party hook uses old "command" shape at outer level.
	initial := map[string]interface{}{
		"theme": "dark",
		"hooks": map[string]interface{}{
			"UserPromptSubmit": []interface{}{
				map[string]interface{}{"command": "other-tool", "hooks": []interface{}{}},
			},
		},
	}
	data, _ := json.Marshal(initial)
	os.WriteFile(path, data, 0644)

	if err := m.Install(); err != nil {
		t.Fatalf("Install: %v", err)
	}
	// Sanity: our hooks are present.
	if !containsOurHook(parseJSON(t, path), "UserPromptSubmit", testHookCommand) {
		t.Fatal("hook should be present after Install")
	}

	if err := m.Uninstall(); err != nil {
		t.Fatalf("Uninstall: %v", err)
	}

	root := parseJSON(t, path)
	// Our hooks must be gone.
	if containsOurHook(root, "UserPromptSubmit", testHookCommand) {
		t.Error("UserPromptSubmit hook should be removed after Uninstall")
	}
	if containsOurHook(root, "PreToolUse", testHookCommand) {
		t.Error("PreToolUse hook should be removed after Uninstall")
	}
	// Other hooks and keys must remain.
	if root["theme"] != "dark" {
		t.Errorf("'theme' key should survive Uninstall; got %v", root["theme"])
	}
	if !containsHookWithCommand(root, "UserPromptSubmit", "other-tool") {
		t.Errorf("'other-tool' hook should survive Uninstall; got %v", root["hooks"])
	}
}

// --- TC-SET-6a (W-3): uninstall preserves same-binary third-party hooks ---
//
// Regression guard for broad binary-only matching in removeHooks: third-party
// hooks that invoke the same binary path but do not carry Labdrian ownership
// tokens must be preserved. Extended (Phase 4, PR-3) to also cover the
// anti-generic-design pair: removeHooks must strip it by identity exactly
// like the minimalism pair, while third-party hooks survive. Also covers the
// retired skill-discovery-safety identity (legacyIdentities, settings.go):
// a stale entry from a pre-upgrade install must still be recognized and
// removed even though this overlay no longer installs that pair.
func TestUninstall_PreservesSameBinaryThirdPartyHooksWithoutLabdrianIdentity(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "settings.json")
	m := installerFor(t, path)

	thirdPartyCommand := testHookCommand + " --third-party-tool-hook"
	thirdPartyCommandWithPath := testHookCommand + " --other-arg"
	ownedMinimalCommand := testHookCommand + " --contract-file /foo/bar/minimalism-contract.md"
	legacySafetyCommand := testHookCommand + " --embedded-contract skill-discovery-safety"
	ownedDesignCommand := testHookCommand + " " + settings.LabdrianDesignIdentity

	initial := map[string]interface{}{
		"hooks": map[string]interface{}{
			"UserPromptSubmit": []interface{}{
				map[string]interface{}{"hooks": []interface{}{map[string]interface{}{
					"type":    "command",
					"command": thirdPartyCommand,
				}}},
				map[string]interface{}{"hooks": []interface{}{map[string]interface{}{
					"type":    "command",
					"command": ownedMinimalCommand,
				}}},
				map[string]interface{}{"hooks": []interface{}{map[string]interface{}{
					"type":    "command",
					"command": ownedDesignCommand,
				}}},
			},
			"PreToolUse": []interface{}{
				map[string]interface{}{"matcher": "Agent", "hooks": []interface{}{map[string]interface{}{
					"type":    "command",
					"command": thirdPartyCommandWithPath,
				}}},
				map[string]interface{}{"matcher": "Agent", "hooks": []interface{}{map[string]interface{}{
					"type":    "command",
					"command": legacySafetyCommand,
				}}},
				map[string]interface{}{"matcher": "Agent", "hooks": []interface{}{map[string]interface{}{
					"type":    "command",
					"command": ownedDesignCommand,
				}}},
			},
		},
	}
	data, _ := json.Marshal(initial)
	if err := os.WriteFile(path, data, 0644); err != nil {
		t.Fatal(err)
	}

	if err := m.Uninstall(); err != nil {
		t.Fatalf("Uninstall: %v", err)
	}

	root := parseJSON(t, path)

	if countLabdrianIdentityEntries(root, "UserPromptSubmit", testHookCommand, settings.LabdrianMinimalismIdentity) != 0 {
		t.Errorf("minimalism-owned UserPromptSubmit hook should be removed")
	}
	if countLabdrianIdentityEntries(root, "PreToolUse", testHookCommand, "--embedded-contract skill-discovery-safety") != 0 {
		t.Errorf("legacy safety-owned PreToolUse hook should still be removed")
	}
	if countLabdrianIdentityEntries(root, "UserPromptSubmit", testHookCommand, settings.LabdrianDesignIdentity) != 0 {
		t.Errorf("design-owned UserPromptSubmit hook should be removed by identity")
	}
	if countLabdrianIdentityEntries(root, "PreToolUse", testHookCommand, settings.LabdrianDesignIdentity) != 0 {
		t.Errorf("design-owned PreToolUse hook should be removed by identity")
	}

	if !containsInnerCommand(root, "UserPromptSubmit", thirdPartyCommand) {
		t.Error("same-binary third-party UserPromptSubmit hook should be preserved")
	}
	if !containsInnerCommand(root, "PreToolUse", thirdPartyCommandWithPath) {
		t.Error("same-binary third-party PreToolUse hook should be preserved")
	}
}

// TestRemoveHooksCleansUpLegacySafetyAndProjectionEntries pins the
// backward-compat carve-out documented on legacyIdentities (settings.go): a
// machine that installed the now-retired skill-discovery-safety and
// review-projection-contract hook pairs under an older version of this
// overlay must still have those stale entries removed by Uninstall, even
// though mergeHooks no longer installs them and no isSafetyEntry/
// isProjectionEntry predicate exists anymore.
func TestRemoveHooksCleansUpLegacySafetyAndProjectionEntries(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "settings.json")
	m := installerFor(t, path)

	legacySafetyCommand := testHookCommand + " --embedded-contract skill-discovery-safety"
	legacyProjectionCommand := testHookCommand + " --embedded-contract review-projection-contract"

	initial := map[string]interface{}{
		"hooks": map[string]interface{}{
			"UserPromptSubmit": []interface{}{
				map[string]interface{}{"hooks": []interface{}{map[string]interface{}{
					"type":    "command",
					"command": legacySafetyCommand,
				}}},
				map[string]interface{}{"hooks": []interface{}{map[string]interface{}{
					"type":    "command",
					"command": legacyProjectionCommand,
				}}},
			},
			"PreToolUse": []interface{}{
				map[string]interface{}{"matcher": "Agent", "hooks": []interface{}{map[string]interface{}{
					"type":    "command",
					"command": legacySafetyCommand,
				}}},
				map[string]interface{}{"matcher": "Agent", "hooks": []interface{}{map[string]interface{}{
					"type":    "command",
					"command": legacyProjectionCommand,
				}}},
			},
		},
	}
	data, _ := json.Marshal(initial)
	if err := os.WriteFile(path, data, 0644); err != nil {
		t.Fatal(err)
	}

	if err := m.Uninstall(); err != nil {
		t.Fatalf("Uninstall: %v", err)
	}

	root := parseJSON(t, path)
	for _, key := range []string{"UserPromptSubmit", "PreToolUse"} {
		if containsInnerCommand(root, key, legacySafetyCommand) {
			t.Errorf("legacy skill-discovery-safety %s entry should have been removed", key)
		}
		if containsInnerCommand(root, key, legacyProjectionCommand) {
			t.Errorf("legacy review-projection-contract %s entry should have been removed", key)
		}
	}

	// Idempotent: a second Uninstall against the now-clean file is a no-op.
	if err := m.Uninstall(); err != nil {
		t.Fatalf("second Uninstall: %v", err)
	}
}

// --- TC-SET-7: uninstall is idempotent ---

func TestUninstall_Idempotent(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "settings.json")
	m := installerFor(t, path)

	if err := m.Install(); err != nil {
		t.Fatalf("Install: %v", err)
	}
	if err := m.Uninstall(); err != nil {
		t.Fatalf("first Uninstall: %v", err)
	}
	if err := m.Uninstall(); err != nil {
		t.Fatalf("second Uninstall: %v", err)
	}
	// No panic, no error, no duplicate removal.
}

// --- TC-SET-8: absent file on Uninstall is a no-op (not an error) ---

func TestUninstall_AbsentFile_NoOp(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "nonexistent.json")
	m := installerFor(t, path)

	if err := m.Uninstall(); err != nil {
		t.Fatalf("Uninstall on absent file: expected no error, got %v", err)
	}
}

// --- TC-SET-9: existing other hooks under same key are preserved after merge ---

func TestMerge_ExistingHooksUnderSameKey_Preserved(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "settings.json")

	// Pre-existing settings with other hooks under the same keys we add to.
	// These use the old outer "command" shape (third-party tools).
	initial := map[string]interface{}{
		"hooks": map[string]interface{}{
			"UserPromptSubmit": []interface{}{
				map[string]interface{}{"command": "other-prompt-tool"},
			},
			"PreToolUse": []interface{}{
				map[string]interface{}{"command": "other-pre-tool"},
			},
		},
	}
	data, _ := json.Marshal(initial)
	os.WriteFile(path, data, 0644)

	m := installerFor(t, path)
	if err := m.Install(); err != nil {
		t.Fatalf("Install: %v", err)
	}

	root := parseJSON(t, path)
	// Our hooks present.
	if !containsOurHook(root, "UserPromptSubmit", testHookCommand) {
		t.Error("our UserPromptSubmit hook not found")
	}
	// Other hooks still present.
	if !containsHookWithCommand(root, "UserPromptSubmit", "other-prompt-tool") {
		t.Error("other-prompt-tool hook should be preserved")
	}
	if !containsHookWithCommand(root, "PreToolUse", "other-pre-tool") {
		t.Error("other-pre-tool hook should be preserved")
	}
}

// --- TC-SET-10: merged JSON is valid (parseable) before rename ---

func TestMerge_OutputIsValidJSON(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "settings.json")
	m := installerFor(t, path)

	if err := m.Install(); err != nil {
		t.Fatalf("Install: %v", err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var v interface{}
	if err := json.Unmarshal(data, &v); err != nil {
		t.Errorf("output is not valid JSON: %v\n%s", err, string(data))
	}
}

// --- TC-SET-11 (W-1): uninstall of sole entry removes the hook key entirely ---
//
// Regression guard for the "null array" bug: when removing the only entry
// under a hook key, the key must be DELETED from the map, not set to null
// (uninitialized []interface{}) or []. Writing null would break Claude Code's
// settings parser.

func TestUninstall_EmptiedHookKey_IsRemoved(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "settings.json")
	m := installerFor(t, path)

	// Install so both hook keys exist with our entry as the sole occupant.
	if err := m.Install(); err != nil {
		t.Fatalf("Install: %v", err)
	}

	// Sanity: both keys present before uninstall.
	before := parseJSON(t, path)
	if !containsOurHook(before, "UserPromptSubmit", testHookCommand) {
		t.Fatal("precondition: UserPromptSubmit hook should be present before Uninstall")
	}
	if !containsOurHook(before, "PreToolUse", testHookCommand) {
		t.Fatal("precondition: PreToolUse hook should be present before Uninstall")
	}

	if err := m.Uninstall(); err != nil {
		t.Fatalf("Uninstall: %v", err)
	}

	root := parseJSON(t, path)
	hooks, ok := root["hooks"].(map[string]interface{})
	if !ok {
		// hooks key absent entirely is also acceptable.
		return
	}

	// The keys must be gone, not null. A null value would unmarshal as nil,
	// not a []interface{}, so checking for the key's existence is sufficient.
	if val, exists := hooks["UserPromptSubmit"]; exists {
		t.Errorf("UserPromptSubmit key should be removed when emptied; got %T %v", val, val)
	}
	if val, exists := hooks["PreToolUse"]; exists {
		t.Errorf("PreToolUse key should be removed when emptied; got %T %v", val, val)
	}
}

// TestUninstall_EmptiedKey_OtherEntriesPreserved ensures that a hook key
// retaining other entries is preserved with those entries intact after we
// remove only our own entry.
func TestUninstall_EmptiedKey_OtherEntriesPreserved(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "settings.json")
	m := installerFor(t, path)

	// Start with a settings file that has a third-party entry under
	// UserPromptSubmit (old "command" outer shape), then install, then uninstall.
	initial := map[string]interface{}{
		"hooks": map[string]interface{}{
			"UserPromptSubmit": []interface{}{
				map[string]interface{}{"command": "third-party-tool"},
			},
		},
	}
	data, _ := json.Marshal(initial)
	if err := os.WriteFile(path, data, 0644); err != nil {
		t.Fatal(err)
	}

	if err := m.Install(); err != nil {
		t.Fatalf("Install: %v", err)
	}
	if err := m.Uninstall(); err != nil {
		t.Fatalf("Uninstall: %v", err)
	}

	root := parseJSON(t, path)

	// Our entry must be gone.
	if containsOurHook(root, "UserPromptSubmit", testHookCommand) {
		t.Error("our UserPromptSubmit hook should be removed after Uninstall")
	}

	// The third-party entry must survive.
	if !containsHookWithCommand(root, "UserPromptSubmit", "third-party-tool") {
		t.Error("third-party-tool hook should be preserved after Uninstall")
	}

	// The UserPromptSubmit key must still exist (it has remaining entries).
	hooks, ok := root["hooks"].(map[string]interface{})
	if !ok {
		t.Fatal("hooks map should still exist")
	}
	entries, ok := hooks["UserPromptSubmit"].([]interface{})
	if !ok {
		t.Fatalf("UserPromptSubmit should be a non-null array; got %T", hooks["UserPromptSubmit"])
	}
	if len(entries) != 1 {
		t.Errorf("UserPromptSubmit should have exactly 1 remaining entry; got %d", len(entries))
	}

	// PreToolUse was emptied — its key should be removed.
	if val, exists := hooks["PreToolUse"]; exists {
		t.Errorf("PreToolUse key should be removed when emptied; got %T %v", val, val)
	}
}

// TC-SET-UNINSTALL-COUNT: after Install then Uninstall, both hook keys must
// contain exactly zero of our entries. This asserts the pair
// (minimalism + design) is fully removed — previously no count assertion
// existed. Also asserts the SessionEnd sync-trigger entry is fully removed.
func TestUninstall_CountIsZeroAfterInstall(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "settings.json")
	m := installerFor(t, path)

	if err := m.Install(); err != nil {
		t.Fatalf("Install: %v", err)
	}

	// Precondition: both keys carry exactly 2 of our entries after Install,
	// and SessionEnd carries exactly 1 (the sync-trigger entry).
	before := parseJSON(t, path)
	if n := countOurHooks(before, "SessionEnd", testHookCommand); n != 1 {
		t.Fatalf("precondition: expected 1 SessionEnd entry after Install, got %d", n)
	}
	if n := countOurHooks(before, "UserPromptSubmit", testHookCommand); n != 4 {
		t.Fatalf("precondition: expected 4 UserPromptSubmit entries after Install, got %d", n)
	}
	if n := countOurHooks(before, "PreToolUse", testHookCommand); n != 12 {
		t.Fatalf("precondition: expected 12 PreToolUse entries after Install, got %d", n)
	}

	if err := m.Uninstall(); err != nil {
		t.Fatalf("Uninstall: %v", err)
	}

	after := parseJSON(t, path)
	if n := countOurHooks(after, "UserPromptSubmit", testHookCommand); n != 0 {
		t.Errorf("after Uninstall: expected 0 UserPromptSubmit entries, got %d", n)
	}
	if n := countOurHooks(after, "PreToolUse", testHookCommand); n != 0 {
		t.Errorf("after Uninstall: expected 0 PreToolUse entries, got %d", n)
	}
	if n := countOurHooks(after, "SessionEnd", testHookCommand); n != 0 {
		t.Errorf("after Uninstall: expected 0 SessionEnd entries, got %d", n)
	}
}

// --- TC-SET-12 (W-2): emitted UserPromptSubmit command uses robust registry path ---
//
// Regression guard for the CWD-relative registry path bug. The emitted command
// must use "${CLAUDE_PROJECT_DIR:-.}/.atl/skill-registry.md" so that the hook
// resolves the registry against the project root regardless of the CWD Claude
// Code uses when firing the hook.

func TestBuildUserPromptSubmitEntry_RegistryPathIsRobust(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "settings.json")
	m := installerFor(t, path)

	if err := m.Install(); err != nil {
		t.Fatalf("Install: %v", err)
	}

	root := parseJSON(t, path)
	hooks, ok := root["hooks"].(map[string]interface{})
	if !ok {
		t.Fatal("hooks map not found")
	}
	entries, ok := hooks["UserPromptSubmit"].([]interface{})
	if !ok {
		t.Fatal("UserPromptSubmit is not an array")
	}

	// Find our entry by binary substring in inner hooks[].command.
	var ourEntry map[string]interface{}
	for _, e := range entries {
		em, ok := e.(map[string]interface{})
		if !ok {
			continue
		}
		if entryContainsBinarySubstring(e, testHookCommand) {
			ourEntry = em
			break
		}
	}
	if ourEntry == nil {
		t.Fatal("our UserPromptSubmit entry not found")
	}

	// Drill into hooks[0].command to get the bash command string.
	innerHooks, ok := ourEntry["hooks"].([]interface{})
	if !ok || len(innerHooks) == 0 {
		t.Fatalf("inner hooks not found or empty: %v", ourEntry["hooks"])
	}
	innerCmd, ok := innerHooks[0].(map[string]interface{})
	if !ok {
		t.Fatalf("inner hook entry is not a map: %T", innerHooks[0])
	}
	cmdStr, ok := innerCmd["command"].(string)
	if !ok {
		t.Fatalf("inner hook command is not a string: %T", innerCmd["command"])
	}

	// Must contain the CLAUDE_PROJECT_DIR-anchored form.
	const robustFragment = `${CLAUDE_PROJECT_DIR:-.}/.atl/skill-registry.md`
	if !strings.Contains(cmdStr, robustFragment) {
		t.Errorf("UserPromptSubmit command should contain %q for robust path resolution; got:\n%s", robustFragment, cmdStr)
	}

	// Must NOT use the bare relative form.
	const badFragment = `--registry .atl/skill-registry.md`
	if strings.Contains(cmdStr, badFragment) {
		t.Errorf("UserPromptSubmit command must not use bare relative path %q; got:\n%s", badFragment, cmdStr)
	}

	// Missing-binary guard must still be intact.
	if !strings.Contains(cmdStr, "command -v") {
		t.Errorf("missing-binary guard 'command -v' must still be present; got:\n%s", cmdStr)
	}
	if !strings.Contains(cmdStr, "|| true") {
		t.Errorf("'|| true' exit-0 guard must still be present; got:\n%s", cmdStr)
	}
}

// --- TC-SCHEMA: emitted settings entry has correct shape (F-MATCHER + F-SCHEMA) ---
//
// Verifies:
//   - PreToolUse entry has matcher:"Agent" (not "Task")
//   - PreToolUse entry shape: {"matcher":"Agent","hooks":[{"type":"command","command":"..."}]}
//   - No outer "type" or "command" keys on the entry
//   - UserPromptSubmit entry shape: {"hooks":[{"type":"command","command":"..."}]}
//   - Install×2 is idempotent (no duplicates)
//   - Uninstall removes by binary substring

func TestSchema_PreToolUse_MatcherIsAgent(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "settings.json")
	m := installerFor(t, path)

	if err := m.Install(); err != nil {
		t.Fatalf("Install: %v", err)
	}

	root := parseJSON(t, path)
	hooks, ok := root["hooks"].(map[string]interface{})
	if !ok {
		t.Fatal("hooks map not found")
	}
	preToolUseEntries, ok := hooks["PreToolUse"].([]interface{})
	if !ok {
		t.Fatal("PreToolUse is not an array")
	}

	// Find our PreToolUse entry.
	var ourEntry map[string]interface{}
	for _, e := range preToolUseEntries {
		if entryContainsBinarySubstring(e, testHookCommand) {
			ourEntry, _ = e.(map[string]interface{})
			break
		}
	}
	if ourEntry == nil {
		t.Fatal("our PreToolUse entry not found")
	}

	// F-MATCHER: matcher must be "Agent".
	if ourEntry["matcher"] != "Agent" {
		t.Errorf("PreToolUse entry matcher must be 'Agent'; got: %v", ourEntry["matcher"])
	}

	// F-SCHEMA: no outer "type" or "command" keys.
	if _, hasType := ourEntry["type"]; hasType {
		t.Errorf("PreToolUse entry must NOT have outer 'type' key; got: %v", ourEntry)
	}
	if _, hasCmd := ourEntry["command"]; hasCmd {
		t.Errorf("PreToolUse entry must NOT have outer 'command' key; got: %v", ourEntry)
	}

	// Must have inner hooks array.
	innerHooks, ok := ourEntry["hooks"].([]interface{})
	if !ok || len(innerHooks) == 0 {
		t.Fatalf("PreToolUse entry must have inner hooks array; got: %v", ourEntry)
	}
	innerHook, ok := innerHooks[0].(map[string]interface{})
	if !ok {
		t.Fatalf("inner hook must be a map; got: %T", innerHooks[0])
	}
	if innerHook["type"] != "command" {
		t.Errorf("inner hook type must be 'command'; got: %v", innerHook["type"])
	}
	cmdStr, ok := innerHook["command"].(string)
	if !ok {
		t.Fatalf("inner hook command must be a string; got: %T", innerHook["command"])
	}
	if !strings.Contains(cmdStr, testHookCommand) {
		t.Errorf("inner hook command must contain binary path; got: %s", cmdStr)
	}

	// F-PATH: must pass --contract-path with absolute $HOME-anchored path.
	const absPathFragment = `--contract-path "$HOME/.claude/skills/_shared/minimalism-contract.md"`
	if !strings.Contains(cmdStr, absPathFragment) {
		t.Errorf("PreToolUse command must contain absolute contract-path flag; got:\n%s", cmdStr)
	}
}

func TestSchema_UserPromptSubmit_NoOuterKeys(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "settings.json")
	m := installerFor(t, path)

	if err := m.Install(); err != nil {
		t.Fatalf("Install: %v", err)
	}

	root := parseJSON(t, path)
	hooks, ok := root["hooks"].(map[string]interface{})
	if !ok {
		t.Fatal("hooks map not found")
	}
	upsEntries, ok := hooks["UserPromptSubmit"].([]interface{})
	if !ok {
		t.Fatal("UserPromptSubmit is not an array")
	}

	var ourEntry map[string]interface{}
	for _, e := range upsEntries {
		if entryContainsBinarySubstring(e, testHookCommand) {
			ourEntry, _ = e.(map[string]interface{})
			break
		}
	}
	if ourEntry == nil {
		t.Fatal("our UserPromptSubmit entry not found")
	}

	// F-SCHEMA: no outer "type" or "command" keys.
	if _, hasType := ourEntry["type"]; hasType {
		t.Errorf("UserPromptSubmit entry must NOT have outer 'type' key; got: %v", ourEntry)
	}
	if _, hasCmd := ourEntry["command"]; hasCmd {
		t.Errorf("UserPromptSubmit entry must NOT have outer 'command' key; got: %v", ourEntry)
	}

	// Must have inner hooks array with type:command.
	innerHooks, ok := ourEntry["hooks"].([]interface{})
	if !ok || len(innerHooks) == 0 {
		t.Fatalf("UserPromptSubmit entry must have inner hooks array; got: %v", ourEntry)
	}
	innerHook, ok := innerHooks[0].(map[string]interface{})
	if !ok {
		t.Fatalf("inner hook must be a map; got: %T", innerHooks[0])
	}
	if innerHook["type"] != "command" {
		t.Errorf("inner hook type must be 'command'; got: %v", innerHook["type"])
	}
}

func TestSchema_InstallTwice_Idempotent(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "settings.json")
	m := installerFor(t, path)

	if err := m.Install(); err != nil {
		t.Fatalf("first Install: %v", err)
	}
	if err := m.Install(); err != nil {
		t.Fatalf("second Install: %v", err)
	}

	root := parseJSON(t, path)
	// Two pairs install (minimalism + design) → 2 entries per key; a second
	// Install adds no more.
	if n := countOurHooks(root, "UserPromptSubmit", testHookCommand); n != 4 {
		t.Errorf("Install×2: UserPromptSubmit should have exactly 4 entries; got %d", n)
	}
	if n := countOurHooks(root, "PreToolUse", testHookCommand); n != 12 {
		t.Errorf("Install×2: PreToolUse should have exactly 12 entries (3 families + 6 projection + 2 approve guard + builder guard); got %d", n)
	}
	if n := countOurHooks(root, "SessionEnd", testHookCommand); n != 1 {
		t.Errorf("Install×2: SessionEnd should have exactly 1 entry; got %d", n)
	}
}

func TestInstall_DoesNotEnableOOQualityHookIdentityByDefault(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "settings.json")
	m := installerFor(t, path)

	if err := m.Install(); err != nil {
		t.Fatalf("Install: %v", err)
	}

	root := parseJSON(t, path)
	for _, hookKey := range []string{"UserPromptSubmit", "PreToolUse"} {
		if countLabdrianIdentityEntries(root, hookKey, testHookCommand, "oo-quality-contract.md") != 0 {
			t.Fatalf("%s must not install OO quality hook identity unless explicitly enabled", hookKey)
		}
	}
}

func TestSchema_Uninstall_RemovesByBinarySubstring(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "settings.json")
	m := installerFor(t, path)

	if err := m.Install(); err != nil {
		t.Fatalf("Install: %v", err)
	}
	if !containsOurHook(parseJSON(t, path), "PreToolUse", testHookCommand) {
		t.Fatal("PreToolUse hook should be present after Install")
	}

	if err := m.Uninstall(); err != nil {
		t.Fatalf("Uninstall: %v", err)
	}

	root := parseJSON(t, path)
	if containsOurHook(root, "UserPromptSubmit", testHookCommand) {
		t.Error("UserPromptSubmit hook should be gone after Uninstall")
	}
	if containsOurHook(root, "PreToolUse", testHookCommand) {
		t.Error("PreToolUse hook should be gone after Uninstall")
	}
}

// ---------------------------------------------------------------------------
// T-18: HasSupportedClaudeLifecycleState recognizes the anti-generic-design
// pair (Phase 3, PR-2 of the anti-generic-design-runtime-wiring chain).
// ---------------------------------------------------------------------------

// buildRootWithPairs builds a raw settings root map carrying exactly the
// requested set of Labdrian-owned hook pairs (minimalism, design), each
// present in both UserPromptSubmit and PreToolUse. This mirrors the on-disk
// hook entry shape without depending on Installer.Install(), so any partial
// pre-upgrade state can be represented for the direct
// HasSupportedClaudeLifecycleState and upgrade-path tests.
func buildRootWithPairs(hookCommand string, includeMinimalism, includeDesign bool) map[string]interface{} {
	var promptEntries, preToolEntries []interface{}

	addPair := func(identity string) {
		command := hookCommand + " " + identity
		promptEntries = append(promptEntries, map[string]interface{}{
			"hooks": []interface{}{map[string]interface{}{
				"type":    "command",
				"command": command,
			}},
		})
		preToolEntries = append(preToolEntries, map[string]interface{}{
			"matcher": "Agent",
			"hooks": []interface{}{map[string]interface{}{
				"type":    "command",
				"command": command,
			}},
		})
	}

	if includeMinimalism {
		addPair("--contract-file /foo/bar/minimalism-contract.md")
	}
	if includeDesign {
		addPair(settings.LabdrianDesignIdentity)
	}

	return map[string]interface{}{
		"hooks": map[string]interface{}{
			"UserPromptSubmit": promptEntries,
			"PreToolUse":       preToolEntries,
		},
	}
}

// TestHasSupportedClaudeLifecycleState_RequiresDesignPair asserts the
// lifecycle-state check returns false when the anti-generic-design pair is
// absent. "both" no longer proves true here — the SessionEnd sync-trigger
// family is also required (TestHasSupportedClaudeLifecycleState_RequiresEveryOwnedFamily
// covers the true case).
func TestHasSupportedClaudeLifecycleState_RequiresDesignPair(t *testing.T) {
	onlyMinimalism := buildRootWithPairs(testHookCommand, true, false)
	if settings.HasSupportedClaudeLifecycleState(onlyMinimalism, testHookCommand) {
		t.Error("HasSupportedClaudeLifecycleState: expected false when the design pair is absent")
	}

	both := buildRootWithPairs(testHookCommand, true, true)
	if settings.HasSupportedClaudeLifecycleState(both, testHookCommand) {
		t.Error("HasSupportedClaudeLifecycleState: expected false when the SessionEnd sync-trigger family is absent")
	}
}

// withSyncTriggerFamily adds a SessionEnd sync-trigger entry, shaped like
// the real builders' output, to root's hooks map and returns root. Used to
// compose a root built via buildRootWithPairs (which only knows about the
// UserPromptSubmit/PreToolUse pairs) with the third owned family.
func withSyncTriggerFamily(root map[string]interface{}, hookCommand string) map[string]interface{} {
	hooks, ok := root["hooks"].(map[string]interface{})
	if !ok {
		hooks = map[string]interface{}{}
		root["hooks"] = hooks
	}
	command := fmt.Sprintf(
		`command -v %s &>/dev/null && %s %s --event session-end --cwd "${CLAUDE_PROJECT_DIR:-.}" || true`,
		hookCommand, hookCommand, settings.LabdrianSyncTriggerIdentity,
	)
	existing, _ := hooks["SessionEnd"].([]interface{})
	hooks["SessionEnd"] = append(existing, map[string]interface{}{
		"hooks": []interface{}{map[string]interface{}{
			"type":    "command",
			"command": command,
		}},
	})
	return root
}

// withReviewReceiptFamily adds a PreToolUse/Bash review-receipt entry,
// shaped like the real builders' output, to root's hooks map and returns
// root. Used to compose a root with the fourth owned family.
func withReviewReceiptFamily(root map[string]interface{}, hookCommand string) map[string]interface{} {
	hooks, ok := root["hooks"].(map[string]interface{})
	if !ok {
		hooks = map[string]interface{}{}
		root["hooks"] = hooks
	}
	command := fmt.Sprintf(
		`command -v %s >/dev/null 2>&1 || exit 0; %s %s hook --cwd "${CLAUDE_PROJECT_DIR:-$PWD}"`,
		hookCommand, hookCommand, settings.LabdrianReviewReceiptIdentity,
	)
	existing, _ := hooks["PreToolUse"].([]interface{})
	hooks["PreToolUse"] = append(existing, map[string]interface{}{
		"matcher": "Bash",
		"hooks": []interface{}{map[string]interface{}{
			"type":    "command",
			"command": command,
		}},
	})
	return root
}

// The retired clearance guard of the shaper role, as an older install wrote it: two PreToolUse entries
// that run a verb no version has now, and the permissions.deny rule that backed them up. The texts are
// those of settings.retiredClearanceGuardIdentity and settings.retiredClearanceDenyRule.
const (
	retiredClearanceGuardIdentity = "shaper guard-hook"
	retiredClearanceDenyRule      = "Bash(*shaper clearance record*)"
)

// withRetiredClearanceGuard adds the two PreToolUse entries and the deny rule an older install wrote to
// root and returns root.
func withRetiredClearanceGuard(root map[string]interface{}, hookCommand string) map[string]interface{} {
	hooks := root["hooks"].(map[string]interface{})
	existing, _ := hooks["PreToolUse"].([]interface{})
	for _, matcher := range []string{"Bash", "Write|Edit|MultiEdit|NotebookEdit"} {
		existing = append(existing, map[string]interface{}{
			"matcher": matcher,
			"hooks": []interface{}{map[string]interface{}{
				"type":    "command",
				"command": hookCommand + " " + retiredClearanceGuardIdentity,
			}},
		})
	}
	hooks["PreToolUse"] = existing
	perms, _ := root["permissions"].(map[string]interface{})
	if perms == nil {
		perms = map[string]interface{}{}
		root["permissions"] = perms
	}
	deny, _ := perms["deny"].([]interface{})
	perms["deny"] = append(deny, retiredClearanceDenyRule)
	return root
}

// TestHasSupportedClaudeLifecycleState_RequiresEveryOwnedFamily asserts the
// lifecycle-state check returns true only once all nine owned families
// (minimalism pair, design pair, SessionEnd sync-trigger, PreToolUse/Bash
// review-receipt, projection, approve guard, Stop review stop-hook, PreToolUse/Agent
// builder guard, UserPromptSubmit registry refresh) are present: it adds them
// one at a time and requires false until the last.
func TestHasSupportedClaudeLifecycleState_RequiresEveryOwnedFamily(t *testing.T) {
	twoFamilies := buildRootWithPairs(testHookCommand, true, true)
	if settings.HasSupportedClaudeLifecycleState(twoFamilies, testHookCommand) {
		t.Error("HasSupportedClaudeLifecycleState: expected false with only two families")
	}

	threeFamilies := withSyncTriggerFamily(buildRootWithPairs(testHookCommand, true, true), testHookCommand)
	if settings.HasSupportedClaudeLifecycleState(threeFamilies, testHookCommand) {
		t.Error("HasSupportedClaudeLifecycleState: expected false with only three families (review-receipt missing)")
	}

	allFour := withReviewReceiptFamily(threeFamilies, testHookCommand)
	if settings.HasSupportedClaudeLifecycleState(allFour, testHookCommand) {
		t.Error("HasSupportedClaudeLifecycleState: expected false with four families (projection family missing)")
	}

	allFive := withProjectionFamily(allFour, testHookCommand)
	if settings.HasSupportedClaudeLifecycleState(allFive, testHookCommand) {
		t.Error("HasSupportedClaudeLifecycleState: expected false with five families (approve guard missing)")
	}

	allSix := withApproveGuardFamily(allFive, testHookCommand)
	if settings.HasSupportedClaudeLifecycleState(allSix, testHookCommand) {
		t.Error("HasSupportedClaudeLifecycleState: expected false with six families (review stop-hook missing)")
	}

	allSeven := withReviewStopFamily(allSix, testHookCommand)
	if settings.HasSupportedClaudeLifecycleState(allSeven, testHookCommand) {
		t.Error("HasSupportedClaudeLifecycleState: expected false with seven families (builder guard missing)")
	}

	allEight := withBuilderGuardFamily(allSeven, testHookCommand)
	if settings.HasSupportedClaudeLifecycleState(allEight, testHookCommand) {
		t.Error("HasSupportedClaudeLifecycleState: expected false with eight families (registry refresh missing)")
	}

	allNine := withRegistryRefreshFamily(allEight, testHookCommand)
	if !settings.HasSupportedClaudeLifecycleState(allNine, testHookCommand) {
		t.Error("HasSupportedClaudeLifecycleState: expected true once all nine families exist")
	}
}

// An older install left the clearance guard of the retired shaper role in settings.json. Install prunes
// its two entries and its deny rule, keeps every other entry and rule, and a second install changes
// nothing; Uninstall of such a file removes them as well.
func TestInstallPrunesTheRetiredClearanceGuardOfAnOlderInstall(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	if err := newSettingsInstaller(path, testHookCommand).Install(); err != nil {
		t.Fatal(err)
	}
	root := parseJSON(t, path)
	withRetiredClearanceGuard(root, testHookCommand)
	root["permissions"].(map[string]interface{})["deny"] = append(root["permissions"].(map[string]interface{})["deny"].([]interface{}), "Bash(rm -rf /)")
	data, err := json.Marshal(root)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}

	for pass := 1; pass <= 2; pass++ {
		if err := newSettingsInstaller(path, testHookCommand).Install(); err != nil {
			t.Fatal(err)
		}
		got := parseJSON(t, path)
		for _, e := range got["hooks"].(map[string]interface{})["PreToolUse"].([]interface{}) {
			if entryContainsBinarySubstring(e, retiredClearanceGuardIdentity) {
				t.Errorf("pass %d: an entry of the retired clearance guard is still there: %v", pass, e)
			}
		}
		deny, _ := got["permissions"].(map[string]interface{})["deny"].([]interface{})
		if len(deny) != 1 || deny[0] != "Bash(rm -rf /)" {
			t.Errorf("pass %d: deny rules = %v, want only the one that is not the overlay's", pass, deny)
		}
		if !settings.HasSupportedClaudeLifecycleState(got, testHookCommand) {
			t.Errorf("pass %d: the pruned file lost a family the overlay installs", pass)
		}
	}

	stale := withRetiredClearanceGuard(parseJSON(t, path), testHookCommand)
	data, _ = json.Marshal(stale)
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := newSettingsInstaller(path, testHookCommand).Uninstall(); err != nil {
		t.Fatal(err)
	}
	left := parseJSON(t, path)
	if hooks, _ := left["hooks"].(map[string]interface{}); len(hooks) != 0 {
		t.Errorf("uninstall left hooks behind: %v", hooks)
	}
	if perms, ok := left["permissions"].(map[string]interface{}); ok {
		if deny, _ := perms["deny"].([]interface{}); len(deny) != 1 || deny[0] != "Bash(rm -rf /)" {
			t.Errorf("deny rules after uninstall = %v, want only the one that is not the overlay's", deny)
		}
	}
}

// withRegistryRefreshFamily adds the UserPromptSubmit registry refresh entry to root and returns root.
func withRegistryRefreshFamily(root map[string]interface{}, hookCommand string) map[string]interface{} {
	hooks := root["hooks"].(map[string]interface{})
	existing, _ := hooks["UserPromptSubmit"].([]interface{})
	hooks["UserPromptSubmit"] = append(existing, settings.RegistryRefreshHookEntries(hookCommand)["UserPromptSubmit"]...)
	return root
}

// extractCommand returns the inner hooks[0].command string of a hook entry
// built like findEntry's result, failing the test if the shape is wrong.
func extractCommand(t *testing.T, entry map[string]interface{}) string {
	t.Helper()
	innerHooks, ok := entry["hooks"].([]interface{})
	if !ok || len(innerHooks) == 0 {
		t.Fatalf("extractCommand: entry has no inner hooks: %#v", entry)
	}
	ihm, ok := innerHooks[0].(map[string]interface{})
	if !ok {
		t.Fatalf("extractCommand: inner hook is not a map: %#v", innerHooks[0])
	}
	cmd, ok := ihm["command"].(string)
	if !ok {
		t.Fatalf("extractCommand: inner hook has no command string: %#v", ihm)
	}
	return cmd
}

// TestBuildSyncTriggerSessionEndEntry_UsesPwdFallbackAndPosixGuard asserts
// (F1) the emitted SessionEnd command falls back to $PWD, not the relative
// ".", when CLAUDE_PROJECT_DIR is unset -- a relative fallback made
// synctrigger.Run reject the cwd as error:usage before the log ever opened
// -- and (F2) the missing-binary guard uses the POSIX-portable
// ">/dev/null 2>&1" form rather than the bash-only "&>/dev/null", because
// Claude Code invokes hooks via "sh -c" (dash), where "&>" is inert.
func TestBuildSyncTriggerSessionEndEntry_UsesPwdFallbackAndPosixGuard(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "settings.json")
	m := installerFor(t, path)
	if err := m.Install(); err != nil {
		t.Fatalf("Install: %v", err)
	}
	root := parseJSON(t, path)
	entry := findEntry(t, root, "SessionEnd", testHookCommand, settings.LabdrianSyncTriggerIdentity)
	cmd := extractCommand(t, entry)

	const wantCwdFallback = `${CLAUDE_PROJECT_DIR:-$PWD}`
	if !strings.Contains(cmd, wantCwdFallback) {
		t.Errorf("command %q does not contain %q (relative \".\" fallback disables the sync silently)", cmd, wantCwdFallback)
	}
	if strings.Contains(cmd, "${CLAUDE_PROJECT_DIR:-.}") {
		t.Errorf("command %q still uses the relative \".\" fallback", cmd)
	}

	const wantPosixGuard = ">/dev/null 2>&1"
	if !strings.Contains(cmd, wantPosixGuard) {
		t.Errorf("command %q does not contain the POSIX guard %q", cmd, wantPosixGuard)
	}
	if strings.Contains(cmd, "&>/dev/null") {
		t.Errorf("command %q still uses the bash-only \"&>/dev/null\" guard", cmd)
	}
}

// findEntry locates the single hook entry under hooks[hookKey] that carries
// both hookCommand and identity, and fails the test unless exactly one such
// entry exists. Used to extract entries for field-for-field comparison.
func findEntry(t *testing.T, root map[string]interface{}, hookKey, hookCommand, identity string) map[string]interface{} {
	t.Helper()
	hooks, ok := root["hooks"].(map[string]interface{})
	if !ok {
		t.Fatalf("findEntry: hooks map not found in root")
	}
	entries, ok := hooks[hookKey].([]interface{})
	if !ok {
		t.Fatalf("findEntry: %s is not an array", hookKey)
	}
	var found map[string]interface{}
	count := 0
	for _, e := range entries {
		if entryContainsBinarySubstring(e, hookCommand) && entryContainsCommandIdentity(e, identity) {
			em, ok := e.(map[string]interface{})
			if !ok {
				continue
			}
			found = em
			count++
		}
	}
	if count != 1 {
		t.Fatalf("findEntry: expected exactly 1 matching entry for %s/%q, got %d", hookKey, identity, count)
	}
	return found
}

// TestInstall_UpgradesOnePairToTwo_PreservesExisting covers the real-world
// upgrade path (spec R-105, "Existing hook entries untouched" scenario;
// design.md Migration/Rollout section): a machine already carries only the
// minimalism hook pair, and a rebuilt binary re-runs Install(), which must
// add the design pair while leaving the pre-existing minimalism entries
// completely unchanged.
func TestInstall_UpgradesOnePairToTwo_PreservesExisting(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "settings.json")

	// Seed fixture: minimalism pair only, no design pair yet.
	seed := buildRootWithPairs(testHookCommand, true, false)
	data, err := json.Marshal(seed)
	if err != nil {
		t.Fatalf("marshal seed fixture: %v", err)
	}
	if err := os.WriteFile(path, data, 0644); err != nil {
		t.Fatal(err)
	}

	// Capture the pre-existing entries verbatim before Install for later
	// field-for-field comparison.
	before := parseJSON(t, path)
	origMinimalismPrompt := findEntry(t, before, "UserPromptSubmit", testHookCommand, settings.LabdrianMinimalismIdentity)
	origMinimalismPreTool := findEntry(t, before, "PreToolUse", testHookCommand, settings.LabdrianMinimalismIdentity)

	m := installerFor(t, path)
	if err := m.Install(); err != nil {
		t.Fatalf("Install on pre-existing minimalism-only fixture: %v", err)
	}

	root := parseJSON(t, path)

	// The design pair must now be present, exactly once, in both hook keys.
	// This is the assertion that proves an already-installed machine actually
	// acquires the anti-generic-design guard on re-install rather than
	// silently keeping its one-pair state.
	if n := countLabdrianIdentityEntries(root, "UserPromptSubmit", testHookCommand, settings.LabdrianDesignIdentity); n != 1 {
		t.Errorf("expected exactly 1 design entry under UserPromptSubmit after upgrade install; got %d", n)
	}
	if n := countLabdrianIdentityEntries(root, "PreToolUse", testHookCommand, settings.LabdrianDesignIdentity); n != 1 {
		t.Errorf("expected exactly 1 design entry under PreToolUse after upgrade install; got %d", n)
	}

	// The seed's minimalism entries are an older command line, so the install
	// repairs them in place: each becomes the entry this version writes, and a
	// second install leaves them as they are.
	newMinimalismPrompt := findEntry(t, root, "UserPromptSubmit", testHookCommand, settings.LabdrianMinimalismIdentity)
	newMinimalismPreTool := findEntry(t, root, "PreToolUse", testHookCommand, settings.LabdrianMinimalismIdentity)

	if reflect.DeepEqual(origMinimalismPrompt, newMinimalismPrompt) {
		t.Errorf("minimalism UserPromptSubmit entry was left as the older command line: %v", newMinimalismPrompt)
	}
	if reflect.DeepEqual(origMinimalismPreTool, newMinimalismPreTool) {
		t.Errorf("minimalism PreToolUse entry was left as the older command line: %v", newMinimalismPreTool)
	}
	if err := m.Install(); err != nil {
		t.Fatalf("second Install: %v", err)
	}
	again := parseJSON(t, path)
	if !reflect.DeepEqual(root, again) {
		t.Errorf("a second install changed the repaired file:\nfirst:  %v\nsecond: %v", root, again)
	}

	// Sanity: exactly one minimalism entry remains per key — the upgrade
	// install must not duplicate the pre-existing pair.
	if n := countLabdrianIdentityEntries(root, "UserPromptSubmit", testHookCommand, settings.LabdrianMinimalismIdentity); n != 1 {
		t.Errorf("expected exactly 1 minimalism entry under UserPromptSubmit; got %d", n)
	}
	if n := countLabdrianIdentityEntries(root, "PreToolUse", testHookCommand, settings.LabdrianMinimalismIdentity); n != 1 {
		t.Errorf("expected exactly 1 minimalism entry under PreToolUse; got %d", n)
	}
}

// TestInstall_UpgradesTwoFamiliesToThree_PreservesExisting covers the
// post-#291 upgrade path (design.md "Migration / Rollout"): a machine
// already carries both owned pairs (minimalism + design) but no SessionEnd
// sync-trigger entry, and a rebuilt binary re-runs Install(), which must add
// the SessionEnd family while leaving the pre-existing pairs completely
// unchanged.
func TestInstall_UpgradesTwoFamiliesToThree_PreservesExisting(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "settings.json")

	// Seed fixture: both pairs, no SessionEnd family yet.
	seed := buildRootWithPairs(testHookCommand, true, true)
	data, err := json.Marshal(seed)
	if err != nil {
		t.Fatalf("marshal seed fixture: %v", err)
	}
	if err := os.WriteFile(path, data, 0644); err != nil {
		t.Fatal(err)
	}

	before := parseJSON(t, path)
	origMinimalismPrompt := findEntry(t, before, "UserPromptSubmit", testHookCommand, settings.LabdrianMinimalismIdentity)
	origDesignPreTool := findEntry(t, before, "PreToolUse", testHookCommand, settings.LabdrianDesignIdentity)

	m := installerFor(t, path)
	if err := m.Install(); err != nil {
		t.Fatalf("Install on pre-existing two-family fixture: %v", err)
	}

	root := parseJSON(t, path)

	// The SessionEnd sync-trigger entry must now be present, exactly once.
	if n := countOurHooks(root, "SessionEnd", testHookCommand); n != 1 {
		t.Errorf("expected exactly 1 SessionEnd sync-trigger entry after upgrade install; got %d", n)
	}

	// The seed's pairs are an older command line, so each entry is repaired to
	// the one this version writes, and still there exactly once.
	newMinimalismPrompt := findEntry(t, root, "UserPromptSubmit", testHookCommand, settings.LabdrianMinimalismIdentity)
	newDesignPreTool := findEntry(t, root, "PreToolUse", testHookCommand, settings.LabdrianDesignIdentity)

	if reflect.DeepEqual(origMinimalismPrompt, newMinimalismPrompt) {
		t.Errorf("minimalism UserPromptSubmit entry was left as the older command line: %v", newMinimalismPrompt)
	}
	if reflect.DeepEqual(origDesignPreTool, newDesignPreTool) {
		t.Errorf("design PreToolUse entry was left as the older command line: %v", newDesignPreTool)
	}
}

// buildForeignSessionEndStopFixture returns a raw settings root pre-seeded
// with a matcher-less SessionEnd entry owned by "moshi-hook", and a Stop key
// carrying entries owned by "moshi-hook" and "gentle-ai" — the coexistence
// fixture required by the SessionEnd Sync Trigger requirement.
func buildForeignSessionEndStopFixture() map[string]interface{} {
	return map[string]interface{}{
		"hooks": map[string]interface{}{
			"SessionEnd": []interface{}{
				map[string]interface{}{
					"hooks": []interface{}{map[string]interface{}{
						"type":    "command",
						"command": "moshi-hook session-end",
					}},
				},
			},
			"Stop": []interface{}{
				map[string]interface{}{
					"hooks": []interface{}{map[string]interface{}{
						"type":    "command",
						"command": "moshi-hook stop",
					}},
				},
				map[string]interface{}{
					"hooks": []interface{}{map[string]interface{}{
						"type":    "command",
						"command": "gentle-ai review-stop",
					}},
				},
			},
		},
	}
}

// TestMerge_AddsSessionEndSyncTrigger_CoexistsWithForeign asserts Install
// adds our SessionEnd sync-trigger entry alongside a pre-existing
// foreign-owned SessionEnd entry, never puts the sync-trigger on Stop (per the
// requirement: "MUST NOT install any entry on Stop" for it), and puts on Stop
// only the entry of the review stop-hook (own-rdd T6a), beside the foreign ones.
func TestMerge_AddsSessionEndSyncTrigger_CoexistsWithForeign(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "settings.json")

	seed := buildForeignSessionEndStopFixture()
	data, err := json.Marshal(seed)
	if err != nil {
		t.Fatalf("marshal seed fixture: %v", err)
	}
	if err := os.WriteFile(path, data, 0644); err != nil {
		t.Fatal(err)
	}

	m := installerFor(t, path)
	if err := m.Install(); err != nil {
		t.Fatalf("Install: %v", err)
	}

	root := parseJSON(t, path)

	if n := countOurHooks(root, "SessionEnd", testHookCommand); n != 1 {
		t.Errorf("expected exactly 1 owned SessionEnd entry after Install; got %d", n)
	}
	if !containsInnerCommand(root, "SessionEnd", "moshi-hook session-end") {
		t.Error("foreign SessionEnd entry (moshi-hook) should be preserved")
	}

	hooks, ok := root["hooks"].(map[string]interface{})
	if !ok {
		t.Fatal("hooks map should exist")
	}
	stopEntries, ok := hooks["Stop"].([]interface{})
	if !ok || len(stopEntries) != 3 {
		t.Fatalf("Stop entries should be the 2 foreign entries and the review stop-hook; got %v", hooks["Stop"])
	}
	if !containsInnerCommand(root, "Stop", "moshi-hook stop") {
		t.Error("foreign Stop entry (moshi-hook) should be preserved")
	}
	if !containsInnerCommand(root, "Stop", "gentle-ai review-stop") {
		t.Error("foreign Stop entry (gentle-ai) should be preserved")
	}
	if settings.HasLabdrianSyncTriggerHook(root, "Stop", testHookCommand) {
		t.Error("the sync-trigger should never be installed on Stop")
	}
	if n := countOurHooks(root, "Stop", testHookCommand); n != 1 {
		t.Errorf("exactly one owned entry, the review stop-hook, should be installed on Stop; got %d", n)
	}
}

// TestUninstall_RemovesSessionEndSyncTrigger_LeavesForeign asserts Uninstall
// removes only our SessionEnd sync-trigger entry, leaving the foreign
// SessionEnd entry and both Stop entries byte-for-byte intact.
func TestUninstall_RemovesSessionEndSyncTrigger_LeavesForeign(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "settings.json")

	seed := buildForeignSessionEndStopFixture()
	data, err := json.Marshal(seed)
	if err != nil {
		t.Fatalf("marshal seed fixture: %v", err)
	}
	if err := os.WriteFile(path, data, 0644); err != nil {
		t.Fatal(err)
	}

	m := installerFor(t, path)
	if err := m.Install(); err != nil {
		t.Fatalf("Install: %v", err)
	}

	before := parseJSON(t, path)
	if n := countOurHooks(before, "SessionEnd", testHookCommand); n != 1 {
		t.Fatalf("precondition: expected 1 owned SessionEnd entry after Install, got %d", n)
	}
	if n := countOurHooks(before, "Stop", testHookCommand); n != 1 {
		t.Fatalf("precondition: expected 1 owned Stop entry (the review stop-hook) after Install, got %d", n)
	}

	if err := m.Uninstall(); err != nil {
		t.Fatalf("Uninstall: %v", err)
	}

	root := parseJSON(t, path)

	if n := countOurHooks(root, "SessionEnd", testHookCommand); n != 0 {
		t.Errorf("owned SessionEnd entry should be removed after Uninstall; got %d", n)
	}
	if n := countOurHooks(root, "Stop", testHookCommand); n != 0 {
		t.Errorf("owned Stop entry should be removed after Uninstall; got %d", n)
	}
	if !containsInnerCommand(root, "SessionEnd", "moshi-hook session-end") {
		t.Error("foreign SessionEnd entry (moshi-hook) should survive Uninstall")
	}

	hooks, ok := root["hooks"].(map[string]interface{})
	if !ok {
		t.Fatal("hooks map should exist")
	}
	stopEntries, ok := hooks["Stop"].([]interface{})
	if !ok || len(stopEntries) != 2 {
		t.Fatalf("Stop entries should remain untouched (2 foreign entries); got %v", hooks["Stop"])
	}
	if !containsInnerCommand(root, "Stop", "moshi-hook stop") {
		t.Error("foreign Stop entry (moshi-hook) should survive Uninstall")
	}
	if !containsInnerCommand(root, "Stop", "gentle-ai review-stop") {
		t.Error("foreign Stop entry (gentle-ai) should survive Uninstall")
	}
}
