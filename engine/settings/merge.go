package settings

import (
	"path"

	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/brand"
)

// installedFamilies are the families Merge puts in settings.json, in install order. The order is
// the order of the entries a fresh install writes under one event, so it is part of the file's
// bytes; a family added here goes after the ones that exist.
var installedFamilies = []hookFamily{
	minimalismFamily,
	designFamily,
	reviewReceiptFamily,
	projectionFamily,
	approveGuardFamily,
	reviewStopFamily,
	builderGuardFamily,
	registryRefreshFamily,
}

// retiredFamilies are the hook pairs this overlay used to install and no longer does
// (skill-discovery-safety, review-projection-contract: both dropped because gentle-ai now covers
// them natively). Merge never writes them, but Remove still finds them so uninstall stays idempotent
// for a machine that installed them under an older version of this overlay: without them, a stale
// entry from a pre-upgrade install would be recognized by no family and left behind. A retired
// family has an identity and nothing else.
//
// This is a deliberate, fixed, hand-maintained list, not a generic marker or command-prefix scan.
// Retiring a family is exactly the moment its identity belongs here instead of in installedFamilies.
// TestRemoveHooksCleansUpLegacySafetyAndProjectionEntries pins that a stale entry using each of
// these tokens is still removed.
var retiredFamilies = []hookFamily{
	{identity: "--embedded-contract skill-discovery-safety"},
	{identity: "--embedded-contract review-projection-contract"},
}

// prunedFamilies are the retired families whose entries Merge removes, because each runs a verb the
// binary no longer has: an entry left in place fails on every call it matches. A family that still
// runs something stays in retiredFamilies alone. The specs of a pruned family name only the events its
// entries sat under, which are the lists Merge looks in; it writes nothing, so it has no builder.
var prunedFamilies = []hookFamily{
	{identity: retiredClearanceGuardIdentity, specs: []hookSpec{{event: "PreToolUse"}}},
	retiredSyncTriggerFamily,
}

// retiredSyncTriggerFamily is the SessionEnd entry that ran the sync trigger. It was an installed
// family; it is pruned from the files that still hold it (remove-longterm-mem-16). It was never
// installed on Stop, so Merge looks in SessionEnd alone.
var retiredSyncTriggerFamily = hookFamily{
	identity: retiredSyncTriggerIdentity,
	specs:    []hookSpec{{event: "SessionEnd"}},
}

// ownedByAFamily reports whether a hook entry belongs to any family, installed or retired, for the
// binary at hookCommand. Identity is the family's shape, the binary path together with its token,
// not merely any entry that references the same binary path.
func ownedByAFamily(e interface{}, hookCommand string) bool {
	for _, families := range [][]hookFamily{installedFamilies, retiredFamilies, prunedFamilies} {
		for _, family := range families {
			if family.owns(e, hookCommand) {
				return true
			}
		}
	}
	return false
}

// mergeHooks inserts our hook entries if not already present. Returns true if any change was made.
// Each family is put in place as its upkeep says, so a family that keeps what is installed adds
// only what is missing and one that repairs makes itself exact; the entries and the permissions.deny
// rule of the retired clearance guard and the entry of the retired sync trigger are pruned. Entries an
// earlier install wrote for the binary under its former name are taken out first (formerHookCommand),
// so the families write them again.
//
// Where the plugin is enabled, only what it does not carry is put in place (mergeBesideThePlugin),
// which is no hook at all: a hooks object that holds nothing and was not in the file is not written.
//
// Identity matching is entirely by family (hookFamily.owns): dropping a family's support means
// moving it from installedFamilies to retiredFamilies, and Merge simply stops writing it while
// Remove still finds it; a family whose entries run a verb that is gone moves to prunedFamilies, and
// Merge takes them out as well.
func mergeHooks(root map[string]interface{}, hookCommand string) bool {
	found, wasThere := root["hooks"]
	hooks := ensureHooksMap(root)
	var changed bool
	if PluginEnabled(root) {
		changed = mergeBesideThePlugin(root, hooks, hookCommand)
	} else {
		changed = removeEntries(hooks, formerHookCommand(hookCommand))
		for _, family := range installedFamilies {
			if family.merge(hooks, hookCommand) {
				changed = true
			}
		}
	}
	if pruneRetired(root, hooks, hookCommand) {
		changed = true
	}
	if wrapCodegraphPrompt(hooks, hookCommand) {
		changed = true
	}
	switch {
	case len(hooks) > 0:
		root["hooks"] = hooks
	case wasThere:
		root["hooks"] = found // nothing of ours to hold: the key stays as the file had it
	default:
		delete(root, "hooks")
	}
	return changed
}

// pruneRetired removes the entries of prunedFamilies, each from the events its entries sat under, and
// the retired clearance deny rule from an older install. A list that is left empty goes with its key.
// Returns true if anything was removed.
func pruneRetired(root, hooks map[string]interface{}, hookCommand string) bool {
	changed := false
	for _, family := range prunedFamilies {
		for _, event := range family.events() {
			entries, ok := hooks[event].([]interface{})
			if !ok {
				continue
			}
			kept := make([]interface{}, 0, len(entries))
			for _, e := range entries {
				if !family.owns(e, hookCommand) {
					kept = append(kept, e)
				}
			}
			switch {
			case len(kept) == len(entries):
				continue // a list this family has no entry in is not touched
			case len(kept) == 0:
				delete(hooks, event)
			default:
				hooks[event] = kept
			}
			changed = true
		}
	}
	if removeDenyRule(root, retiredClearanceDenyRule) {
		changed = true
	}
	return changed
}

// removeDenyRule takes rule out of permissions.deny, dropping the list and the permissions object when
// that leaves them empty. Returns true if the rule was there.
func removeDenyRule(root map[string]interface{}, rule string) bool {
	perms, ok := root["permissions"].(map[string]interface{})
	if !ok {
		return false
	}
	deny, ok := perms["deny"].([]interface{})
	if !ok {
		return false
	}
	var kept []interface{}
	for _, r := range deny {
		if r != rule {
			kept = append(kept, r)
		}
	}
	if len(kept) == len(deny) {
		return false
	}
	if len(kept) == 0 {
		delete(perms, "deny")
	} else {
		perms["deny"] = kept
	}
	if len(perms) == 0 {
		delete(root, "permissions")
	}
	return true
}

// removeHooks removes our hook entries. Returns true if any change was made.
// Identity is Trysm-owned entry shape: an entry of any family, installed or
// retired (ownedByAFamily), not merely any entry that happens to reference the
// same binary path. SessionEnd, SessionStart and PostToolUse are scanned alongside
// UserPromptSubmit/PreToolUse so the SessionEnd entry of the retired sync trigger an
// older install wrote, or the projection family's SessionStart (C23 M6) and PostToolUse
// (C23 M7) entries, is removed the same way. Stop is scanned for the entry of the review stop-hook alone (removable):
// nothing else was ever installed there, and an entry of another family that an
// older version left on Stop stays, as it always has.
func removeHooks(root map[string]interface{}, hookCommand string) bool {
	changed := removeMainAgent(root)
	if removeOutputStyle(root) {
		changed = true
	}
	hooks, ok := root["hooks"].(map[string]interface{})
	if !ok {
		return changed
	}
	if restoreCodegraphPrompt(hooks) {
		changed = true
	}
	if removeEntries(hooks, hookCommand) {
		changed = true
	}
	if removeEntries(hooks, formerHookCommand(hookCommand)) {
		changed = true
	}
	if removeDenyRule(root, retiredClearanceDenyRule) {
		changed = true
	}

	root["hooks"] = hooks
	return changed
}

// formerHookCommand is the path an earlier install wrote for the binary at hookCommand: the file of
// the former name beside it (brand.LegacyEngineBinaryName), the rest spelled as hookCommand spells it,
// because the entries are matched by their text. A path that does not name the binary by its current
// name has none, and neither has the empty string.
func formerHookCommand(hookCommand string) string {
	dir, name := path.Split(hookCommand)
	if name != brand.EngineBinaryName {
		return ""
	}
	return dir + brand.LegacyEngineBinaryName
}

// removeEntries takes out of hooks every entry removable says is ours for the binary at
// hookCommand, and reports whether it took any. With no path no entry is ours.
func removeEntries(hooks map[string]interface{}, hookCommand string) bool {
	if hookCommand == "" {
		return false
	}
	return removeEntriesWhere(hooks, func(event string, e interface{}) bool { return removable(event, e, hookCommand) })
}

// removeEntriesWhere takes out of the events the overlay writes to every entry out says is to go, and
// reports whether it took any.
func removeEntriesWhere(hooks map[string]interface{}, out func(event string, e interface{}) bool) bool {
	changed := false
	for _, key := range []string{"UserPromptSubmit", "PreToolUse", "SessionEnd", "SessionStart", "PostToolUse", "Stop"} {
		entries, ok := hooks[key].([]interface{})
		if !ok {
			continue
		}
		var filtered []interface{}
		for _, e := range entries {
			if out(key, e) {
				changed = true
				continue
			}
			filtered = append(filtered, e)
		}
		if len(filtered) == 0 {
			// Remove the key entirely rather than writing null or an empty
			// array — avoids structural noise in the emitted JSON.
			delete(hooks, key)
		} else {
			hooks[key] = filtered
		}
	}
	return changed
}

// removable reports whether removeHooks takes the entry e out of the list of event: an entry of any
// family, installed or retired, under the events the overlay has always scanned, and under Stop the
// entry of the review stop-hook only.
func removable(event string, e interface{}, hookCommand string) bool {
	if event == "Stop" {
		return reviewStopFamily.owns(e, hookCommand)
	}
	return ownedByAFamily(e, hookCommand)
}

// ensureHooksMap retrieves or creates the "hooks" map in root.
func ensureHooksMap(root map[string]interface{}) map[string]interface{} {
	if h, ok := root["hooks"].(map[string]interface{}); ok {
		return h
	}
	h := map[string]interface{}{}
	root["hooks"] = h
	return h
}

// hasEntryMatching reports whether hooks[key] already contains an entry for
// which the predicate returns true. Used to dedup each of our hook pairs by its
// own identity so adding a second pair does not collapse into the first.
func hasEntryMatching(hooks map[string]interface{}, key string, match func(interface{}) bool) bool {
	entries, ok := hooks[key].([]interface{})
	if !ok {
		return false
	}
	for _, e := range entries {
		if match(e) {
			return true
		}
	}
	return false
}
