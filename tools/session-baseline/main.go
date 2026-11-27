// Command session-baseline reads Claude Code transcripts (`.jsonl`) and
// prints, per session and per subagent, the tokens and the wall time. It is
// read-only and is not deployed by `labdrian apply` (trysm-efficiency-3).
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"sort"
)

const usage = "usage: session-baseline [-json] <transcript.jsonl|directory>...\n"

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("session-baseline", flag.ContinueOnError)
	fs.SetOutput(stderr)
	asJSON := fs.Bool("json", false, "print JSON instead of a table")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() == 0 {
		fmt.Fprint(stderr, usage)
		return 2
	}
	rep, err := Build(fs.Args())
	if err != nil {
		fmt.Fprintf(stderr, "session-baseline: %v\n", err)
		return 1
	}
	if *asJSON {
		if err := WriteJSON(stdout, rep); err != nil {
			fmt.Fprintf(stderr, "session-baseline: %v\n", err)
			return 1
		}
		return 0
	}
	WriteTable(stdout, rep)
	return 0
}

func sortStrings(s []string) { sort.Strings(s) }

func trimSpace(b []byte) []byte {
	for len(b) > 0 && (b[0] == ' ' || b[0] == '\n' || b[0] == '\r' || b[0] == '\t') {
		b = b[1:]
	}
	for len(b) > 0 && (b[len(b)-1] == ' ' || b[len(b)-1] == '\n' || b[len(b)-1] == '\r' || b[len(b)-1] == '\t') {
		b = b[:len(b)-1]
	}
	return b
}
