package settings

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
)

// KeyState is what the settings say about a top-level key the overlay may own.
type KeyState int

const (
	// KeyMissing: the key is absent.
	KeyMissing KeyState = iota
	// KeyOwned: the key holds exactly one of the values the product owns.
	KeyOwned
	// KeyConflict: the key holds another value, which is not ours to change.
	KeyConflict
)

// ownedKey is a top-level settings key that the product owns only while it holds one of its exact
// values (the main-session agent, the output style): name, or former, the value an install under the
// former name wrote, when there is one. Ownership is by value alone: any other value, null and a value that
// is not a string included, belongs to someone else, so Merge never overwrites it, Remove keeps it,
// and status reports the conflict.
type ownedKey struct {
	key    string
	name   string
	former string
}

func (k ownedKey) state(root map[string]interface{}) KeyState {
	v, ok := root[k.key]
	if !ok {
		return KeyMissing
	}
	if v == k.name || (k.former != "" && v == k.former) {
		return KeyOwned
	}
	return KeyConflict
}

// valueJSON is the value of the key in root as JSON, for a message that names it: a string in quotes,
// anything else as it would be written in the file. It is empty when the key is absent.
func (k ownedKey) valueJSON(root map[string]interface{}) string {
	v, ok := root[k.key]
	if !ok {
		return ""
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return fmt.Sprintf("%v", v)
	}
	return strings.TrimSuffix(buf.String(), "\n")
}

// remove deletes the key only when it holds an owned value and reports whether it did.
func (k ownedKey) remove(root map[string]interface{}) bool {
	if k.state(root) != KeyOwned {
		return false
	}
	delete(root, k.key)
	return true
}

// holdsFormer reports whether the key holds exactly the former value.
func (k ownedKey) holdsFormer(root map[string]interface{}) bool {
	return k.former != "" && root[k.key] == k.former
}

// migrate puts the current name in the key when it holds exactly the former value and reports
// whether it did. Any other value, the current name included, is left as it is.
func (k ownedKey) migrate(root map[string]interface{}) bool {
	if !k.holdsFormer(root) {
		return false
	}
	root[k.key] = k.name
	return true
}
