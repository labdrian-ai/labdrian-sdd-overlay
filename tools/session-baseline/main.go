// Command session-baseline reads Claude Code transcripts (`.jsonl`) and
// prints, per session and per subagent, the tokens and the wall time, and
// the latency and output size of hooks and verbs. It is
// read-only and is not deployed by `labdrian apply` (trysm-efficiency-3).
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"regexp"
	"sort"
	"strings"
)

const usage = `usage:
  session-baseline sessions [-json] <transcript.jsonl|directory>...
  session-baseline hooks [-json] [-n N] [-dir DIR] [-run REGEXP] [-command LABEL=CMD]... [-file PATH]... <settings.json|hooks.json>...
`

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, usage)
		return 2
	}
	switch args[0] {
	case "sessions":
		return runSessions(args[1:], stdout, stderr)
	case "hooks":
		return runHooks(args[1:], stdout, stderr)
	}
	fmt.Fprint(stderr, usage)
	return 2
}

func runSessions(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("sessions", flag.ContinueOnError)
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

type listFlag []string

func (l *listFlag) String() string     { return strings.Join(*l, ",") }
func (l *listFlag) Set(v string) error { *l = append(*l, v); return nil }

func runHooks(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("hooks", flag.ContinueOnError)
	fs.SetOutput(stderr)
	asJSON := fs.Bool("json", false, "print JSON instead of a table")
	n := fs.Int("n", 5, "runs per command")
	dir := fs.String("dir", ".", "working directory of every run")
	runRe := fs.String("run", "", "run the hooks whose command matches this regexp; the others are only listed")
	var verbs, files listFlag
	fs.Var(&verbs, "command", "verb to measure, as LABEL=COMMAND LINE (repeatable)")
	fs.Var(&files, "file", "file loaded at session start whose size is reported (repeatable)")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() == 0 {
		fmt.Fprint(stderr, usage)
		return 2
	}
	opts := Options{Runs: *n, Dir: *dir, Files: files}
	if *runRe != "" {
		re, err := regexp.Compile(*runRe)
		if err != nil {
			fmt.Fprintf(stderr, "session-baseline: -run: %v\n", err)
			return 2
		}
		opts.RunMatch = re
	}
	for _, v := range verbs {
		label, cmd, ok := strings.Cut(v, "=")
		if !ok || label == "" || cmd == "" {
			fmt.Fprintf(stderr, "session-baseline: -command %q is not LABEL=COMMAND\n", v)
			return 2
		}
		opts.Verbs = append(opts.Verbs, NamedCommand{Label: label, Command: cmd})
	}
	rep, err := MeasureHooks(fs.Args(), opts)
	if err != nil {
		fmt.Fprintf(stderr, "session-baseline: %v\n", err)
		return 1
	}
	if *asJSON {
		if err := WriteHooksJSON(stdout, rep); err != nil {
			fmt.Fprintf(stderr, "session-baseline: %v\n", err)
			return 1
		}
		return 0
	}
	WriteHooksTable(stdout, rep)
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
