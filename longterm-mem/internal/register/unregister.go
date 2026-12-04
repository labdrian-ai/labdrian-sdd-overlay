package register

import (
	"fmt"
	"path/filepath"

	"github.com/labdrian-ai/labdrian-sdd-overlay/longterm-mem/internal/runtimes"
)

// UnregisterOutcome reports what Unregister actually did to one runtime's
// configuration (R-019): it is the registration use case's Removal, the
// vocabulary of the port this package answers (runtimes.Registrar).
type UnregisterOutcome = runtimes.Removal

const (
	// UnregisterNoop: neither the runtime config entry nor an install-state
	// record for this target existed — nothing to do (Decide's
	// ActionInsert outcome, reinterpreted for the uninstall direction: "not
	// installed" reads the same whether you are about to install or
	// already tried to uninstall).
	UnregisterNoop = runtimes.Noop
	// UnregisterRemoved: the ownership-tagged entry (when present) was
	// removed from the runtime's own config, and install-state's record
	// for this target was cleared. Covers both Decide's ActionNoop
	// (entry present, ours, unmodified) and ActionReplace (ours but
	// stale/hand-edited, or the entry was already deleted out from under
	// install-state) outcomes: either way, this target no longer owns
	// anything once Unregister returns.
	UnregisterRemoved = runtimes.Removed
	// UnregisterUnmanaged: a same-named entry exists in the runtime's own
	// config, but install-state has no record for this target — it is not
	// ours, so it is left in place and reported, never removed (Decide's
	// ActionRefuse outcome, reinterpreted the same way ActionInsert is
	// above: "not ours" is the same conflict whether install or
	// unregister asks about it).
	UnregisterUnmanaged = runtimes.Unmanaged
)

// Unregister removes the ownership-tagged longterm-mem MCP entry from target's own runtime configuration (claude,
// the only runtime) and clears its install-state.json record (R-019). jsonUninstall (writer.go) shares Decide
// (decide.go) with jsonInstall, reinterpreted for the uninstall direction; see UnregisterOutcome's own doc comments
// for how each Action maps (12b.7).
func (w Writer) Unregister(target, configRoot, stateDir string) (UnregisterOutcome, error) {
	switch target {
	case claudeTarget:
		configPath := filepath.Join(configRoot, claudeConfigFileName)
		return w.jsonUninstall(claudeTarget, configPath, stateDir, claudeContainerKey, "longterm-mem")
	default:
		return 0, fmt.Errorf("unregister: %s: unknown target", target)
	}
}
