package main

import (
	"os"
	"path/filepath"

	"github.com/labdrian-ai/labdrian-sdd-overlay/longterm-mem/internal/runtimes"
)

// This file holds what `register` and `unregister` ask of this machine -- where the
// runtime's configuration, the install-state record and the installed binary live
// when the corresponding flag is not given. They are
// separated from cmd_register.go so they can be pinned directly, without a config
// file, a temp directory or an exit code in the way: a default-path rule that
// silently resolves to the wrong place is invisible in an end-to-end test that
// passes --config-root, and an unresolvable one is only observable here as an
// empty string. Which target a --target value names is the use case's
// (runtimes.Expand).

// thisMachine is the runtimes.Machine of the machine the program runs on.
type thisMachine struct{}

var _ runtimes.Machine = thisMachine{}

func (thisMachine) ConfigRoot(target string) string { return defaultRegisterConfigRoot(target) }
func (thisMachine) StateDir() string                { return defaultRegisterStateDir() }
func (thisMachine) Binary() string                  { return defaultRegisterBinaryPath() }

// defaultRegisterStateDir returns ~/.labdrian-overlay/longterm-mem, the
// directory install-state.json lives in (D9's module-owned state file).
// An empty result means "unresolvable", never "use the current directory"
// -- cmd_register.go refuses on it rather than writing the ownership
// record wherever the process happens to be running.
func defaultRegisterStateDir() string {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return ""
	}
	return filepath.Join(home, ".labdrian-overlay", "longterm-mem")
}

// defaultRegisterBinaryPath returns the documented persistent install
// path, ~/.labdrian-overlay/bin/longterm-mem. Empty means unresolvable,
// with the same fail-closed contract as defaultRegisterStateDir.
func defaultRegisterBinaryPath() string {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return ""
	}
	return filepath.Join(home, ".labdrian-overlay", "bin", "longterm-mem")
}

// defaultRegisterConfigRoot resolves target's runtime config root when
// --config-root is not given: $HOME for claude (~/.claude.json is a direct
// child of $HOME, a sibling of ~/.claude/). Any other target has none.
func defaultRegisterConfigRoot(target string) string {
	if target != "claude" {
		return ""
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return home
}
