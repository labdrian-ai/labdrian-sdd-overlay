package settings

import (
	"fmt"

	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/brand"
)

// OutputStyleKey is the top-level settings key that names the output style of a Claude Code session,
// and OutputStyleName is the style that output-styles/trysm.md deploys to ~/.claude/output-styles
// (T27). The product owns the key while it holds that name or brand.LegacyOutputStyleName. Ownership is
// by value alone, as for the main-session agent: any other value ("Gentleman" is the one the owner had)
// belongs to someone else, so Merge leaves it alone, Remove keeps it, and status reports the conflict
// (L57).
const (
	OutputStyleKey  = "outputStyle"
	OutputStyleName = brand.OutputStyleName
)

// outputStyleKey is the key as the shared ownership rules (ownedKey) read it.
var outputStyleKey = ownedKey{key: OutputStyleKey, name: OutputStyleName, former: brand.LegacyOutputStyleName}

// OutputStyleState is what the settings say about the output style key.
type OutputStyleState = KeyState

const (
	// OutputStyleMissing: the key is absent.
	OutputStyleMissing = KeyMissing
	// OutputStyleOwned: the key holds OutputStyleName or the former name.
	OutputStyleOwned = KeyOwned
	// OutputStyleConflict: the key holds another value, which is not ours to change.
	OutputStyleConflict = KeyConflict
)

// OutputStyle reports the state of the output style key in root.
func OutputStyle(root map[string]interface{}) OutputStyleState { return outputStyleKey.state(root) }

// OutputStyleValueJSON is the value of the key in root as JSON, for a message that names it: a string
// in quotes, anything else as it would be written in the file. It is empty when the key is absent.
func OutputStyleValueJSON(root map[string]interface{}) string { return outputStyleKey.valueJSON(root) }

// ForeignOutputStyleNotice is the sentence an install says when the key at location (the settings file)
// holds the foreign value valueJSON: it was left as it is, so the trysm output style was not enabled.
func ForeignOutputStyleNotice(location, valueJSON string) string {
	return fmt.Sprintf("%s holds \"%s\": %s; it was left as it is, so the "+OutputStyleName+" output style was not enabled (set it to %q or remove the key, then run install-hooks again)",
		location, OutputStyleKey, valueJSON, OutputStyleName)
}

// OutputStyleHoldsFormerName reports whether the key in root holds exactly brand.LegacyOutputStyleName, the
// value an install under the former name wrote.
func OutputStyleHoldsFormerName(root map[string]interface{}) bool {
	return outputStyleKey.holdsFormer(root)
}

// removeOutputStyle deletes the key only when it holds a name the product owns and reports whether it did.
func removeOutputStyle(root map[string]interface{}) bool { return outputStyleKey.remove(root) }
