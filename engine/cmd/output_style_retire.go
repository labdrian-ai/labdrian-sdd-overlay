package main

// The 'retire-output-style' subcommand, and the notice merge-settings gives when it changes the output style key:
// the two halves of moving an installation from the output style of the former name to the current one.

import (
	"fmt"
	"path/filepath"

	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/brand"
	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/settings"
	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/settings/settingsfile"
)

// runRetireOutputStyle implements the 'retire-output-style' subcommand: it removes the style file of the former
// name from the output styles directory --dir when it is a copy this product shipped and settings.json does not
// name that style any more (settingsfile.RetireFormerOutputStyle). A file that stays is said with its reason on
// stdout and is not a failure. Exit 1 on a bad argument or a file that could not be removed.
func runRetireOutputStyle(p process, args []string) {
	dir, seen := "", false
	for i := 0; i < len(args); i++ {
		if args[i] != "--dir" || i+1 >= len(args) || seen {
			fmt.Fprintf(p.stderr, "error: retire-output-style: unknown, incomplete or repeated argument %q (usage: retire-output-style --dir <output-styles directory>)\n", args[i])
			p.exit(1)
			return
		}
		i++
		dir, seen = args[i], true
	}
	if dir == "" {
		fmt.Fprintln(p.stderr, "error: --dir is required")
		p.exit(1)
		return
	}
	file := filepath.Join(dir, brand.LegacyOutputStyleName+".md")
	outcome, err := settingsfile.RetireFormerOutputStyle(dir)
	if outcome == settingsfile.RetiredUnread {
		fmt.Fprintf(p.stdout, "retire-output-style: %s stays: it cannot be decided, because a file it needs cannot be read (%v)\n", file, err)
		return
	}
	if err != nil {
		fmt.Fprintf(p.stderr, "error: retire-output-style: %v\n", err)
		p.exit(1)
		return
	}
	switch outcome {
	case settingsfile.RetiredRemoved:
		fmt.Fprintf(p.stdout, "retire-output-style: removed %s, a copy of the style this product shipped under the former name\n", file)
	case settingsfile.RetiredInUse:
		fmt.Fprintf(p.stdout, "retire-output-style: %s stays: \"outputStyle\" in settings.json still names \"%s\"; run '%s install-hooks' to set it to \"%s\", then apply again\n",
			file, brand.LegacyOutputStyleName, brand.Name, brand.OutputStyleName)
	case settingsfile.RetiredKept:
		fmt.Fprintf(p.stdout, "retire-output-style: %s stays: it is not a copy of a style this product shipped (it was edited, or it is not a regular file)\n", file)
	}
}

// outputStyleKeyIsFormer reports whether the settings at settingsPath hold the former name in the output style key
// that the install is about to change. A file that cannot be read says no: the install reads it again and reports it.
func outputStyleKeyIsFormer(settingsPath string) bool {
	doc, _, err := (settingsfile.File{Path: settingsPath}).Read()
	return err == nil && settings.OutputStyleHoldsFormerName(doc.Root())
}

// noticeOutputStyleMigrated says on stdout that the install changed the key from the former name to the current
// one. It says nothing when the key did not hold the former name before, and says what is missing when it still
// does: the style file of the current name is not deployed yet.
func noticeOutputStyleMigrated(p process, settingsPath string, wasFormer bool) {
	if !wasFormer {
		return
	}
	doc, _, err := (settingsfile.File{Path: settingsPath}).Read()
	if err != nil {
		return
	}
	if settings.OutputStyleHoldsFormerName(doc.Root()) {
		fmt.Fprintf(p.stdout, "merge-settings: \"outputStyle\" still names \"%s\": there is no file %s.md in %s; run '%s apply' to deploy it, then install-hooks again\n",
			brand.LegacyOutputStyleName, brand.OutputStyleName, filepath.Join(filepath.Dir(settingsPath), "output-styles"), brand.Name)
		return
	}
	fmt.Fprintf(p.stdout, "merge-settings: \"outputStyle\" changed from \"%s\" to %s\n", brand.LegacyOutputStyleName, settings.OutputStyleValueJSON(doc.Root()))
}
