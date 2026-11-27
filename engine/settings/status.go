package settings

// The helpers below read a parsed settings.json and say what of the overlay's hooks it holds. They
// take the object as it was decoded (map[string]interface{}) so a caller that has already read the
// file, as the status commands do, needs no second parse. Every one answers by identity, the
// installed binary path together with the family's token, never by position.

// HasLabdrianOwnedHook reports whether a hook key contains at least one entry
// for the provided identity token.
func HasLabdrianOwnedHook(root map[string]interface{}, key, hookCommand, identity string) bool {
	hooks, ok := root["hooks"].(map[string]interface{})
	if !ok {
		return false
	}
	family := hookFamily{identity: identity}
	return hasEntryMatching(hooks, key, func(e interface{}) bool { return family.carries(e, hookCommand) })
}

// HasLabdrianMinimalismHook reports whether key has our minimalism-contract hook.
func HasLabdrianMinimalismHook(root map[string]interface{}, key, hookCommand string) bool {
	return HasLabdrianOwnedHook(root, key, hookCommand, LabdrianMinimalismIdentity)
}

// HasLabdrianDesignHook reports whether key has our anti-generic-design
// embedded-contract hook.
func HasLabdrianDesignHook(root map[string]interface{}, key, hookCommand string) bool {
	return HasLabdrianOwnedHook(root, key, hookCommand, LabdrianDesignIdentity)
}

// HasLabdrianSyncTriggerHook reports whether key has our sync-trigger hook.
func HasLabdrianSyncTriggerHook(root map[string]interface{}, key, hookCommand string) bool {
	return HasLabdrianOwnedHook(root, key, hookCommand, LabdrianSyncTriggerIdentity)
}

// HasLabdrianReviewReceiptHook reports whether key has our review-receipt hook.
func HasLabdrianReviewReceiptHook(root map[string]interface{}, key, hookCommand string) bool {
	return HasLabdrianOwnedHook(root, key, hookCommand, LabdrianReviewReceiptIdentity)
}

// HasSupportedClaudeLifecycleState reports whether settings contain all known
// Labdrian-owned Claude hook families: the minimalism pair, the
// anti-generic-design pair, the SessionEnd sync-trigger entry, the
// PreToolUse/Bash review-receipt entry, the workflow
// projection family, the skills approve guard, the Stop review stop-hook, the
// PreToolUse/Agent builder guard, and the UserPromptSubmit registry refresh.
func HasSupportedClaudeLifecycleState(root map[string]interface{}, hookCommand string) bool {
	return HasLabdrianMinimalismHook(root, "UserPromptSubmit", hookCommand) &&
		HasLabdrianMinimalismHook(root, "PreToolUse", hookCommand) &&
		HasLabdrianDesignHook(root, "UserPromptSubmit", hookCommand) &&
		HasLabdrianDesignHook(root, "PreToolUse", hookCommand) &&
		HasLabdrianSyncTriggerHook(root, "SessionEnd", hookCommand) &&
		HasLabdrianReviewReceiptHook(root, "PreToolUse", hookCommand) &&
		HasProjectionHooks(root, hookCommand) &&
		HasApproveGuard(root, hookCommand) &&
		HasReviewStopHook(root, hookCommand) &&
		HasBuilderGuard(root, hookCommand) &&
		HasRegistryRefreshHook(root, hookCommand)
}

func hasDenyRule(root map[string]interface{}, rule string) bool {
	perms, _ := root["permissions"].(map[string]interface{})
	deny, _ := perms["deny"].([]interface{})
	for _, r := range deny {
		if r == rule {
			return true
		}
	}
	return false
}
