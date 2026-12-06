package main

// The 'merge-settings' and 'uninstall-hooks' subcommands: install and remove the hook entries of a Claude Code settings.json.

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
