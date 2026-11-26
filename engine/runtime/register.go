package runtime

import (
	"fmt"

	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/runtime/core"
)

// The Register functions add one runtime each to a Registry the composition root owns. The
// Registry, its Factory and the Config a factory is handed are the core's (runtime/core); what
// belongs here is knowing which adapter answers to which target.

// RegisterClaude registers the Claude runtime, which reaches the hooks of its settings.json only
// through the port. It refuses a nil one: an adapter built without it would fail at the first
// lifecycle step it runs, long after the program was wired.
func RegisterClaude(r *core.Registry, hooks HookInstaller) error {
	if missing(hooks) {
		return fmt.Errorf("runtime %q registered with no hook installer", core.TargetClaude)
	}
	return r.Register(core.TargetClaude, func(cfg core.Config) core.Adapter { return NewClaudeAdapter(cfg.ClaudeRoot(), hooks) })
}
