package main

import (
	"errors"
	"fmt"
	"io"

	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/brand"
	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/homemigration"
	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/statestore"
)

// migrateHomeCommand is the subcommand that does the move of an installation under the old name and
// nothing else: the overlay script runs it before a command of its own reads or writes what moves.
const migrateHomeCommand = "migrate-home"

// start runs a command line of the program. An installation under the old name is moved before any
// subcommand reads or writes it, so that no subcommand makes the new directory beside the old one. A
// move that fails is said on stderr and the subcommand runs: a hook must not stop the session. A
// command line that asks for the usage and nothing else moves nothing.
func start(p process, d deps, args []string) {
	if !asksOnlyForUsage(args) && args[0] != migrateHomeCommand {
		_ = migrateHome(p.stderr, d)
	}
	run(p, d, args)
}

// asksOnlyForUsage says whether the command line names no subcommand: it is empty, or it is the flag
// the script takes for its own usage.
func asksOnlyForUsage(args []string) bool {
	return len(args) == 0 || args[0] == "--help" || args[0] == "-h"
}

// runMigrateHome is `engine migrate-home`: exit 0 when nothing failed, 1 when a move failed.
func runMigrateHome(p process, d deps, args []string) {
	if len(args) > 0 {
		fmt.Fprintf(p.stderr, "error: %s takes no argument, got %q\n", migrateHomeCommand, args[0])
		p.exit(1)
		return
	}
	if err := migrateHome(p.stderr, d); err != nil {
		p.exit(1)
	}
}

// migrateHome applies every move of the installation under the home and the state home the
// environment names, and says each on w. A directory left under the old name beside one under the new
// name is a warning and no error.
func migrateHome(w io.Writer, d deps) error {
	home, err := d.userHomeDir()
	if err != nil {
		home = ""
	}
	stateHome, err := statestore.HomeFrom(d.getenv)
	if err != nil {
		// The stores refuse this state home too, so nothing is kept under it to move.
		stateHome = ""
	}
	var failed []error
	for _, move := range homemigration.Moves(home, stateHome) {
		moved, err := homemigration.Apply(move)
		switch {
		case errors.Is(err, homemigration.ErrBothExist):
			fmt.Fprintf(w, "%s: %v; %s uses %s and leaves the other as it is: move what you need out of it, then delete it\n", brand.Name, err, brand.Name, move.To)
		case err != nil:
			fmt.Fprintf(w, "%s: %s could not be moved to %s: %v\n", brand.Name, move.From, move.To, err)
			failed = append(failed, err)
		case moved:
			fmt.Fprintf(w, "%s: moved %s to %s; the old path is now a link to it\n", brand.Name, move.From, move.To)
		}
	}
	return errors.Join(failed...)
}
