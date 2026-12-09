package settings

// The helpers below read a parsed settings.json and say what of the overlay's hooks it holds. They
// take the object as it was decoded (map[string]interface{}) so a caller that has already read the
// file, as the status commands do, needs no second parse. Every one answers by identity, the
// installed binary path together with the family's token, never by position.

// HasOwnedHook reports whether a hook key contains at least one entry
// for the provided identity token.
func HasOwnedHook(root map[string]interface{}, key, hookCommand, identity string) bool {
	hooks, ok := root["hooks"].(map[string]interface{})
	if !ok {
		return false
	}
	family := hookFamily{identity: identity}
	return hasEntryMatching(hooks, key, func(e interface{}) bool { return family.carries(e, hookCommand) })
}

// HasMinimalismHook reports whether key has our minimalism-contract hook.
func HasMinimalismHook(root map[string]interface{}, key, hookCommand string) bool {
	return HasOwnedHook(root, key, hookCommand, MinimalismIdentity)
}

// HasDesignHook reports whether key has our anti-generic-design
// embedded-contract hook.
func HasDesignHook(root map[string]interface{}, key, hookCommand string) bool {
	return HasOwnedHook(root, key, hookCommand, DesignIdentity)
}

// HasReviewReceiptHook reports whether key has our review-receipt hook.
func HasReviewReceiptHook(root map[string]interface{}, key, hookCommand string) bool {
	return HasOwnedHook(root, key, hookCommand, ReviewReceiptIdentity)
}

// RetiredSyncTriggerLeft reports whether the settings still hold the SessionEnd entry of the sync trigger
// that an older version wrote, for the binary at hookCommand or for the one of its former name. No version
// writes it now and the verb it runs is gone: install-hooks and uninstall-hooks take it out, and the status
// check reports it until they do.
func RetiredSyncTriggerLeft(root map[string]interface{}, hookCommand string) bool {
	for _, command := range []string{hookCommand, formerHookCommand(hookCommand)} {
		if HasOwnedHook(root, "SessionEnd", command, retiredSyncTriggerIdentity) {
			return true
		}
	}
	return false
}

// HasSupportedClaudeLifecycleState reports whether settings contain all known
// Trysm-owned Claude hook families: the minimalism pair, the
// anti-generic-design pair, the
// PreToolUse/Bash review-receipt entry, the workflow
// projection family, the skills approve guard, the Stop review stop-hook, the
// PreToolUse/Agent builder guard, and the UserPromptSubmit registry refresh.
func HasSupportedClaudeLifecycleState(root map[string]interface{}, hookCommand string) bool {
	return HasMinimalismHook(root, "UserPromptSubmit", hookCommand) &&
		HasMinimalismHook(root, "PreToolUse", hookCommand) &&
		HasDesignHook(root, "UserPromptSubmit", hookCommand) &&
		HasDesignHook(root, "PreToolUse", hookCommand) &&
		HasReviewReceiptHook(root, "PreToolUse", hookCommand) &&
		HasProjectionHooks(root, hookCommand) &&
		HasApproveGuard(root, hookCommand) &&
		HasReviewStopHook(root, hookCommand) &&
		HasBuilderGuard(root, hookCommand) &&
		HasRegistryRefreshHook(root, hookCommand)
}
