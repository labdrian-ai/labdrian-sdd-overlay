package main

// The 'merge-settings' and 'uninstall-hooks' subcommands: install and remove the hook entries of a Claude Code settings.json.
// And 'plugin-enabled', which says whether one enables the plugin.

import (
	"fmt"

	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/settings"
	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/settings/settingsfile"
)

// parseMergeSettingsArgs extracts --settings and --hook-command from args.
func parseMergeSettingsArgs(args []string) (settingsPath, hookCommand string) {
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--settings":
			i++
			if i < len(args) {
				settingsPath = args[i]
			}
		case "--hook-command":
			i++
			if i < len(args) {
				hookCommand = args[i]
			}
		}
	}
	return
}

// runMergeSettings implements the 'merge-settings' subcommand.
// Fails LOUD on any error (exits 1).
func runMergeSettings(p process, args []string) {
	settingsPath, hookCommand := parseMergeSettingsArgs(args)

	if settingsPath == "" {
		fmt.Fprintln(p.stderr, "error: --settings is required")
		p.exit(1)
		return
	}
	if hookCommand == "" {
		fmt.Fprintln(p.stderr, "error: --hook-command is required")
		p.exit(1)
		return
	}

	wasBare := codegraphPromptIsBare(settingsPath)
	wasFormerStyle := outputStyleKeyIsFormer(settingsPath)
	if err := (settingsfile.Installer{}).Install(settingsPath, hookCommand); err != nil {
		fmt.Fprintf(p.stderr, "error: merge-settings: %v\n", err)
		p.exit(1)
		return
	}
	fmt.Fprintln(p.stdout, "merge-settings: hooks installed successfully")
	if enabled, err := pluginEnabledIn(settingsPath); err == nil && enabled {
		fmt.Fprintf(p.stdout, "merge-settings: the plugin %s is enabled and runs the hooks; %s holds only what it does not carry\n", settings.PluginID, settingsPath)
	}
	noticeOutputStyleMigrated(p, settingsPath, wasFormerStyle)
	noticeCodegraphPromptReplaced(p, settingsPath, wasBare)
}

// codegraphPromptIsBare reports whether the settings at settingsPath hold the bare codegraph prompt hook the
// install is about to replace. A file that cannot be read says no: the install reads it again and reports it.
func codegraphPromptIsBare(settingsPath string) bool {
	doc, _, err := (settingsfile.File{Path: settingsPath}).Read()
	return err == nil && settings.CodegraphPrompt(doc.Root()) == settings.CodegraphPromptBare
}

// noticeCodegraphPromptReplaced says on stderr that the install replaced the bare codegraph command, which
// is an entry another tool owns. It says nothing when there was nothing to replace or the command is not
// wrapped now.
func noticeCodegraphPromptReplaced(p process, settingsPath string, wasBare bool) {
	if !wasBare {
		return
	}
	doc, _, err := (settingsfile.File{Path: settingsPath}).Read()
	if err != nil || settings.CodegraphPrompt(doc.Root()) != settings.CodegraphPromptWrapped {
		return
	}
	fmt.Fprintln(p.stderr, "notice: "+settings.CodegraphPromptReplacedNotice(settingsPath))
}

// runUninstallHooks implements the 'uninstall-hooks' subcommand.
// Fails LOUD on any error (exits 1).
func runUninstallHooks(p process, args []string) {
	settingsPath, hookCommand := parseMergeSettingsArgs(args)

	if settingsPath == "" {
		fmt.Fprintln(p.stderr, "error: --settings is required")
		p.exit(1)
		return
	}
	if hookCommand == "" {
		fmt.Fprintln(p.stderr, "error: --hook-command is required")
		p.exit(1)
		return
	}

	if err := (settingsfile.Installer{}).Uninstall(settingsPath, hookCommand); err != nil {
		fmt.Fprintf(p.stderr, "error: uninstall-hooks: %v\n", err)
		p.exit(1)
		return
	}
	fmt.Fprintln(p.stdout, "uninstall-hooks: hooks removed successfully")
}

// pluginEnabledIn reports whether the settings at settingsPath enable the plugin. A file that is not there
// enables nothing.
func pluginEnabledIn(settingsPath string) (bool, error) {
	doc, _, err := (settingsfile.File{Path: settingsPath}).Read()
	if err != nil {
		return false, err
	}
	return settings.PluginEnabled(doc.Root()), nil
}

// runPluginEnabled implements the 'plugin-enabled' subcommand, which the script asks: exit 0 when the
// settings enable the plugin, 1 when they do not, 2 on a bad command line or a file that cannot be read.
// It writes nothing on stdout.
func runPluginEnabled(p process, args []string) {
	if len(args) != 2 || args[0] != "--settings" || args[1] == "" {
		fmt.Fprintln(p.stderr, "error: usage: plugin-enabled --settings <path>")
		p.exit(2)
		return
	}
	enabled, err := pluginEnabledIn(args[1])
	if err != nil {
		fmt.Fprintf(p.stderr, "error: plugin-enabled: %v\n", err)
		p.exit(2)
		return
	}
	if !enabled {
		p.exit(1)
		return
	}
	p.exit(0)
}
