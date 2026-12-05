package core

import (
	"path/filepath"

	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/brand"
)

// OverlayDirVariable is the name of the environment variable that Config.LabdrianOverlayDir is read
// from, the name under brand.LegacyEnvPrefix being its alias. The adapters quote it in the messages
// they give, so the two cannot drift apart.
const OverlayDirVariable = brand.EnvPrefix + "_" + brand.OverlayDirVariable

// Config is what a runtime adapter is given about the machine it runs on. The composition root
// reads the environment once and fills it; an adapter never reads the environment itself, so the
// same adapter can be pointed at a temporary directory by a test or at another machine's layout
// by a caller.
//
// Every field is a value as the environment gave it, or empty when it gave none. The rules that
// turn them into directories (a relative XDG_CONFIG_HOME is ignored, a blank home is no home) are
// the methods below, so they sit with the adapters that need them and need no file system.
type Config struct {
	// Home is the home directory of the person the process runs as, empty when it cannot be
	// determined. An empty home gives an adapter no default location rather than a guessed one.
	Home string
	// LabdrianOverlayDir is $TRYSM_OVERLAY_DIR, or its alias $LABDRIAN_OVERLAY_DIR, as set, not trimmed or judged: the overlay
	// checkout whose instructions/owner-rules.md the Claude adapter writes into CLAUDE.md. The
	// adapter reads it and reports a value that is not an absolute path; empty means the nearest
	// checkout above the working directory.
	LabdrianOverlayDir string
	// StateDir is $STATE_DIR as set: where the overlay keeps what it deploys.
	StateDir string
	// ConfigRoot is the --config-root the caller gave, empty when it gave none. It names the
	// directory the Claude adapter keeps its files in.
	ConfigRoot string
}

// DefaultClaudeRoot is ~/.claude, or empty without a home.
func (c Config) DefaultClaudeRoot() string {
	return underHome(c.Home, ".claude")
}

// DefaultStateDir is ~/.trysm, the directory every overlay-owned record lives in, or empty
// without a home.
func (c Config) DefaultStateDir() string {
	return underHome(c.Home, brand.DataDirName)
}

// FormerStateDir is DefaultStateDir under its former name, or empty without a home.
func (c Config) FormerStateDir() string {
	return underHome(c.Home, brand.LegacyDataDirName)
}

// DefaultClaudeMCPConfig is ~/.claude.json, the Claude Code MCP server registry, or empty without
// a home. It is a different file from the settings.json under ClaudeRoot (hooks): a sibling of
// ~/.claude, not a file inside it, and --config-root does not move it.
func (c Config) DefaultClaudeMCPConfig() string {
	return underHome(c.Home, ".claude.json")
}

// ClaudeRoot is the directory the Claude adapter keeps its settings in.
func (c Config) ClaudeRoot() string { return firstNonEmpty(c.ConfigRoot, c.DefaultClaudeRoot()) }

// underHome joins elems under home, and is empty when there is no home.
func underHome(home string, elems ...string) string {
	if home == "" {
		return ""
	}
	return filepath.Join(append([]string{home}, elems...)...)
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}
	return ""
}
