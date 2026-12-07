// Package brand holds every spelling of the product's name that the engine emits, reads or
// writes, so that a rename changes this file and bin/lib/brand.sh and nothing else
// (trysm-launch-19, trysm-launch-20). Import paths, comments and Go identifiers are not covered.
// TestNoBrandLiteralOutsideTheBrandFiles (engine/architecture_brand_test.go) keeps it so.
package brand

// What the product is called. A rename changes these values.
const (
	// Name is the command a person types, the file of that command under bin/, and what begins the
	// messages and the temporary files of the engine.
	Name = "trysm"
	// LegacyName and LegacyScriptName are what the command was typed and filed as. Both keep
	// working as aliases of Name for one version (trysm-launch-3).
	LegacyName       = "labdrian"
	LegacyScriptName = "labdrian-overlay"
	// DataDirName is the directory under the home where the product keeps what it deploys, and
	// LegacyDataDirName what it was called: engine/homemigration moves an installation that holds
	// it, and leaves the old path linked to the new one for one version (trysm-launch-22).
	DataDirName       = ".trysm"
	LegacyDataDirName = ".labdrian-overlay"
	// EnvPrefix begins the name of every environment variable of the product.
	EnvPrefix = "TRYSM"
	// LegacyEnvPrefix is read as an alias of EnvPrefix.
	LegacyEnvPrefix = "LABDRIAN"
)

// Spellings that an installation or a project that exists already holds. Each is written out and
// none is derived from the names above: changing one needs a way to read, or to move, what is
// already there.
const (
	// StateNamespace is the product's directory under the XDG state home, and LegacyStateNamespace
	// what it was called: it is moved as DataDirName is.
	StateNamespace       = "trysm"
	LegacyStateNamespace = "labdrian"
	// ProjectDirName is the product's directory in a project, and LegacyProjectDirName what it was
	// called: a project that keeps its lock there goes on keeping it there, so that no working tree
	// is changed under its owner (trysm-launch-21).
	ProjectDirName       = ".trysm"
	LegacyProjectDirName = ".labdrian"
	// OutputStyleName is the output style the product deploys and a value it owns in the
	// "outputStyle" key of Claude Code's settings. LegacyOutputStyleName is the other one: what an
	// older install wrote, so an uninstall removes the key under either name (trysm-launch-3).
	OutputStyleName       = "trysm"
	LegacyOutputStyleName = "labdrian"
	// OutputStyleTitle is OutputStyleName as the name of a Go test spells it. The capability
	// declarations quote such names as their evidence, so renaming it means renaming those tests.
	OutputStyleTitle = "Trysm"
	// OwnerRulesOpen and OwnerRulesClose are the marker lines of the owner rules in CLAUDE.md, and
	// the Legacy pair what an earlier install wrote: a block between those is rewritten between
	// these by the next install or update (trysm-launch-21).
	OwnerRulesOpen        = "<!-- trysm:owner-rules -->"
	OwnerRulesClose       = "<!-- /trysm:owner-rules -->"
	LegacyOwnerRulesOpen  = "<!-- labdrian:owner-rules -->"
	LegacyOwnerRulesClose = "<!-- /labdrian:owner-rules -->"
	// EngineBinaryName is the file of the engine under <claude home>/bin, which every hook entry
	// of settings.json runs, and LegacyEngineBinaryName what it was called (trysm-launch-32): an
	// install replaces the entries that run that one, and the script leaves the old path linked to
	// the new one, so a session that has not installed again keeps its hooks.
	EngineBinaryName       = "trysm"
	LegacyEngineBinaryName = "gentle-ai-overlay"
	// ManagedBy signs the registration record of longterm-mem. Nothing reads it back: install
	// writes the record whole.
	ManagedBy = "trysm"
	// ProceduralAuthor is the metadata.author of a procedural skill in a project, and
	// LegacyProceduralAuthor the one a skill made under the former name keeps when it is revised.
	ProceduralAuthor       = "trysm procedural"
	LegacyProceduralAuthor = "labdrian-overlay procedural"
)

// Repository is the GitHub repository the plugin's marketplace is added from.
const Repository = "labdrian-ai/labdrian-sdd-overlay"

// OverlayDirVariable names, without a prefix, the checkout the owner rules are read from.
const OverlayDirVariable = "OVERLAY_DIR"

// EnvNames are the names the product's variable is read under, the one that wins first.
func EnvNames(variable string) []string {
	return []string{EnvPrefix + "_" + variable, LegacyEnvPrefix + "_" + variable}
}

// Env is the value of the product's variable as getenv gives it: the first of EnvNames that is
// not empty, as set, neither trimmed nor judged; empty when none is.
func Env(getenv func(string) string, variable string) string {
	for _, name := range EnvNames(variable) {
		if value := getenv(name); value != "" {
			return value
		}
	}
	return ""
}
