package settings

import "github.com/labdrian-ai/labdrian-sdd-overlay/engine/brand"

// Where the plugin is enabled in a Claude Code home, the plugin runs the product's hooks and carries its
// skills, agents and output style, so settings.json holds only what the plugin does not (trysm-launch-39).

const (
	// PluginID is how enabledPlugins names the plugin: its name at its marketplace's.
	PluginID = brand.Name + "@" + brand.Name
	// PluginOutputStyle is the output style the plugin carries, as the "outputStyle" key names it.
	PluginOutputStyle = brand.Name + ":" + brand.OutputStyleName
)

// PluginEnabled reports whether the settings enable the plugin.
func PluginEnabled(root map[string]interface{}) bool {
	enabled, _ := root["enabledPlugins"].(map[string]interface{})
	on, _ := enabled[PluginID].(bool)
	return on
}

// PluginEntriesLeft reports whether the settings still hold an entry the plugin runs too, for the binary
// at hookCommand or for the one of its former name: that hook runs twice while the plugin is enabled.
func PluginEntriesLeft(root map[string]interface{}, hookCommand string) bool {
	hooks, _ := root["hooks"].(map[string]interface{})
	for _, command := range []string{hookCommand, formerHookCommand(hookCommand)} {
		if command == "" {
			continue
		}
		for event := range hooks {
			if hasEntryMatching(hooks, event, func(e interface{}) bool { return carriedByThePlugin(event, e, command) }) {
				return true
			}
		}
	}
	return false
}

// carriedByThePlugin reports whether the entry e of event is ours for the binary at hookCommand and the
// plugin runs it too: every entry of ours but the retired sync trigger, which nothing runs, the plugin
// included. That entry is pruned (pruneRetired) and reported on its own (RetiredSyncTriggerLeft).
func carriedByThePlugin(event string, e interface{}, hookCommand string) bool {
	return removable(event, e, hookCommand) && !retiredSyncTriggerFamily.owns(e, hookCommand)
}

// mergeBesideThePlugin is mergeHooks where the plugin is enabled: the entries the plugin runs too are
// taken out, every entry of the former binary with them, and an output style of ours becomes the one the
// plugin carries. Nothing is put in place: the plugin carries every hook.
func mergeBesideThePlugin(root, hooks map[string]interface{}, hookCommand string) bool {
	changed := removeEntries(hooks, formerHookCommand(hookCommand))
	if removeEntriesWhere(hooks, func(event string, e interface{}) bool { return carriedByThePlugin(event, e, hookCommand) }) {
		changed = true
	}
	if outputStyleKey.state(root) == KeyOwned {
		root[OutputStyleKey] = PluginOutputStyle
		changed = true
	}
	return changed
}
