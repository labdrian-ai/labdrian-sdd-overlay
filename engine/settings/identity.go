package settings

const (
	// Minimalism, design, and sync-trigger identity tokens are exposed to
	// status checks so caller code can assert provable Labdrian ownership
	// without duplicating parsing logic.
	LabdrianMinimalismIdentity = "minimalism-contract.md"
	LabdrianDesignIdentity     = "--embedded-contract " + embeddedDesignName
	// LabdrianSyncTriggerIdentity is both the sync-trigger verb name and the
	// dedup/uninstall identity token for the SessionEnd hook entry — the verb
	// argument itself distinguishes it from every other entry sharing our
	// binary path.
	LabdrianSyncTriggerIdentity = "sync-trigger"
	// LabdrianReviewReceiptIdentity is both the review-receipt verb name and
	// the dedup/uninstall identity token for the PreToolUse/Bash review-receipt
	// hook entry, mirroring LabdrianSyncTriggerIdentity's role for its family.
	LabdrianReviewReceiptIdentity = "review-receipt"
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
