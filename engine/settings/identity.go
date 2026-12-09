package settings

const (
	// Minimalism and design identity tokens are exposed to status checks so
	// caller code can assert provable Trysm ownership without duplicating
	// parsing logic.
	MinimalismIdentity = "minimalism-contract.md"
	DesignIdentity     = "--embedded-contract " + embeddedDesignName
	// ReviewReceiptIdentity is both the review-receipt verb name and
	// the dedup/uninstall identity token for the PreToolUse/Bash review-receipt
	// hook entry: the verb argument itself distinguishes it from every other
	// entry sharing our binary path.
	ReviewReceiptIdentity = "review-receipt"
)

// embeddedDesignName is the engine-owned managed contract that propagates the
// anti-generic-design guard (countering the model's default "Claude/SaaS
// look" design bias). It rides the same propagate/gate-task machinery as the
// minimalism contract but writes a DISTINCT registry block.
const embeddedDesignName = "anti-generic-design"

// The clearance guard was a family of hook entries and a permissions.deny rule of the retired shaper
// role. No version writes either now, but a settings.json written by an older one may still hold them,
// and each names a verb that no longer exists: an entry runs it on every Bash and file-tool call. Merge
// prunes them and Remove finds them, by these two texts.
const (
	retiredClearanceGuardIdentity = "shaper guard-hook"
	retiredClearanceDenyRule      = "Bash(*shaper clearance record*)"
)

// The SessionEnd sync trigger was a hook entry that ran the verb `sync-trigger` at the end of a session. No
// version writes it now (remove-longterm-mem-16) and the verb is gone, but a settings.json written by an older
// one still holds it, and it runs the missing verb at every session end. Merge prunes it, Remove finds it and
// the status check reports it, by this token.
const retiredSyncTriggerIdentity = "sync-trigger"
