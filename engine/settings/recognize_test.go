package settings

import "testing"

// An empty word is mentioned by no command, so a query or a status check handed an empty binary
// path finds nothing instead of answering on the family's token alone.
func TestAnEmptyWordIsMentionedByNoEntry(t *testing.T) {
	root := map[string]interface{}{"hooks": map[string]interface{}{
		"SessionEnd": []interface{}{map[string]interface{}{"hooks": []interface{}{
			map[string]interface{}{"command": "/opt/bin/overlay sync-trigger"}}}},
	}}
	if HasHookContaining(root, "SessionEnd", "", retiredSyncTriggerIdentity) {
		t.Error("HasHookContaining with an empty binary path matched on the token alone")
	}
	if HasOwnedHook(root, "SessionEnd", "", retiredSyncTriggerIdentity) {
		t.Error("HasOwnedHook with an empty binary path matched on the token alone")
	}
	if RetiredSyncTriggerLeft(root, "") {
		t.Error("RetiredSyncTriggerLeft with an empty binary path matched on the token alone")
	}
}

// Every family's written entries are recognized by HasOwnedHook for the binary they were
// written for, quoted path included, and not for another binary or another family's token.
func TestHasOwnedHookRecognizesEachFamilyForItsOwnBinaryAndTokenOnly(t *testing.T) {
	binary := "/p/it's/overlay"
	for _, f := range installedFamilies {
		for event, entries := range f.entries(binary) {
			root := map[string]interface{}{"hooks": map[string]interface{}{event: entries}}
			if !HasOwnedHook(root, event, binary, f.identity) {
				t.Errorf("%s %s: written entries not recognized", f.identity, event)
			}
			if HasOwnedHook(root, event, "/elsewhere/overlay", f.identity) {
				t.Errorf("%s %s: recognized for another binary", f.identity, event)
			}
			if HasOwnedHook(root, event, binary, "no-such-family-token") {
				t.Errorf("%s %s: recognized for another family's token", f.identity, event)
			}
		}
	}
}
