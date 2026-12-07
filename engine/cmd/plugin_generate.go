package main

// The 'plugin-generate' subcommand: write plugins/trysm/ from the sources of the repository, or check
// that the committed folder is what would be written (engine/plugingen, trysm-launch-33).

import (
	"fmt"

	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/plugingen"
)

// runPluginGenerate implements 'plugin-generate [--check]'. OVERLAY_DIR names the repository, as for
// gadu-generate. Anything but --check is a usage error: without it the verb writes, so a mistyped flag
// must not.
func runPluginGenerate(p process, d deps, args []string) {
	check := false
	for _, a := range args {
		if a != "--check" {
			fmt.Fprintf(p.stderr, "plugin-generate: unknown argument %q\n", a)
			p.exit(1)
			return
		}
		check = true
	}
	root, err := overlayRoot(d.env)
	if err != nil {
		fmt.Fprintf(p.stderr, "plugin-generate: %v\n", err)
		p.exit(1)
		return
	}
	run, done := plugingen.Generate, plugingen.Dir+" written"
	if check {
		run, done = plugingen.Check, "OK ("+plugingen.Dir+" matches its sources)"
	}
	if err := run(root); err != nil {
		fmt.Fprintf(p.stderr, "plugin-generate: %v\n", err)
		p.exit(1)
		return
	}
	fmt.Fprintln(p.stdout, "plugin-generate: "+done)
}
