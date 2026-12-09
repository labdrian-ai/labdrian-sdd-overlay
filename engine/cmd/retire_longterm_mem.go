package main

// The 'retire-longterm-mem' subcommand (remove-longterm-mem-6): the migration of an installation that has
// longterm-mem, run by the owner once. The work is engine/retirelongterm's; this file reads the command line, finds the
// home, and says what happened.

import (
	"fmt"
	"path/filepath"

	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/brand"
	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/retirelongterm"
)

// runRetireLongtermMem implements 'retire-longterm-mem [--dry-run] [--settings <settings.json>] [--data-dir <dir>]'. The
// settings default to <home>/.claude/settings.json and the data directory to <home>/.trysm. Exit 1 on a bad argument,
// a home it cannot find, or a step that failed; the lines of what was done are on stdout either way.
func runRetireLongtermMem(p process, d deps, args []string) {
	const name = "retire-longterm-mem"
	var dryRun bool
	var settingsPath, dataDir string
	seen := map[string]bool{}
	for i := 0; i < len(args); i++ {
		flag := args[i]
		if seen[flag] {
			fmt.Fprintf(p.stderr, "error: %s: repeated argument %q\n", name, flag)
			p.exit(1)
			return
		}
		seen[flag] = true
		switch flag {
		case "--dry-run":
			dryRun = true
		case "--settings", "--data-dir":
			if i+1 >= len(args) || args[i+1] == "" {
				fmt.Fprintf(p.stderr, "error: %s: %s needs a value (usage: %s [--dry-run] [--settings <settings.json>] [--data-dir <dir>])\n", name, flag, name)
				p.exit(1)
				return
			}
			i++
			if flag == "--settings" {
				settingsPath = args[i]
			} else {
				dataDir = args[i]
			}
		default:
			fmt.Fprintf(p.stderr, "error: %s: unknown argument %q (usage: %s [--dry-run] [--settings <settings.json>] [--data-dir <dir>])\n", name, flag, name)
			p.exit(1)
			return
		}
	}

	home, err := d.userHomeDir()
	if err != nil || !filepath.IsAbs(home) {
		fmt.Fprintf(p.stderr, "error: %s: the home directory cannot be determined\n", name)
		p.exit(1)
		return
	}
	if settingsPath == "" {
		settingsPath = filepath.Join(home, ".claude", "settings.json")
	}
	if dataDir == "" {
		dataDir = filepath.Join(home, brand.DataDirName)
	}
	for _, path := range []string{settingsPath, dataDir} {
		if !filepath.IsAbs(path) {
			fmt.Fprintf(p.stderr, "error: %s: %q is not an absolute path\n", name, path)
			p.exit(1)
			return
		}
	}

	if dryRun {
		fmt.Fprintf(p.stdout, "%s: dry run: nothing was changed\n", name)
	}
	report, err := retirelongterm.Run(retirelongterm.Paths{
		Home:          home,
		DataDir:       dataDir,
		FormerDataDir: filepath.Join(home, brand.LegacyDataDirName),
		Settings:      settingsPath,
	}, dryRun)
	for _, line := range report.Lines {
		fmt.Fprintf(p.stdout, "%s: %s\n", name, line)
	}
	if err != nil {
		fmt.Fprintf(p.stderr, "error: %s: %v\n", name, err)
		p.exit(1)
	}
}
