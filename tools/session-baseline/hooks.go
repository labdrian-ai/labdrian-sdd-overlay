package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

// HookSpec is one hook entry of a settings.json or a plugin hooks.json.
type HookSpec struct {
	Source     string `json:"source"`
	Event      string `json:"event"`
	Matcher    string `json:"matcher,omitempty"`
	Type       string `json:"type"`
	Command    string `json:"command,omitempty"`
	TimeoutSec int    `json:"timeout_seconds,omitempty"`
	Async      bool   `json:"async,omitempty"`
}

// Result is the measure of one command: a hook, or a verb given with
// -command. A command that was listed but not run has Ran false and a Reason.
type Result struct {
	Kind       string  `json:"kind"` // "hook" or "verb"
	Source     string  `json:"source,omitempty"`
	Event      string  `json:"event,omitempty"`
	Matcher    string  `json:"matcher,omitempty"`
	Label      string  `json:"label,omitempty"`
	Command    string  `json:"command"`
	Ran        bool    `json:"ran"`
	Reason     string  `json:"reason,omitempty"`
	Runs       int     `json:"runs,omitempty"`
	MedianMS   float64 `json:"median_ms,omitempty"`
	MaxMS      float64 `json:"max_ms,omitempty"`
	StdoutB    int     `json:"stdout_bytes"`
	StderrB    int     `json:"stderr_bytes"`
	Failed     int     `json:"failed_runs,omitempty"`
	LastExit   int     `json:"last_exit,omitempty"`
	TimedOut   bool    `json:"timed_out,omitempty"`
	Async      bool    `json:"async,omitempty"`
	SessionCtx bool    `json:"-"`
}

// FileSize is the size of a file loaded into the context at session start.
type FileSize struct {
	Path   string `json:"path"`
	Bytes  int    `json:"bytes"`
	Reason string `json:"reason,omitempty"`
}

// HooksReport is the output of the `hooks` subcommand.
type HooksReport struct {
	Results []Result   `json:"results"`
	Files   []FileSize `json:"files"`
	// SessionStartBytes is what a session start puts into the context by what
	// this run measured: the stdout of the SessionStart hooks that ran plus the
	// listed files.
	SessionStartBytes int `json:"session_start_bytes"`
}

// LoadHooks reads the `hooks` of a settings.json or a plugin hooks.json.
// JSON objects have no order, so the events are sorted by name and the
// entries of one event keep their file order.
func LoadHooks(path string) ([]HookSpec, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var doc struct {
		Hooks map[string][]struct {
			Matcher string `json:"matcher"`
			Hooks   []struct {
				Type    string `json:"type"`
				Command string `json:"command"`
				Timeout int    `json:"timeout"`
				Async   bool   `json:"async"`
			} `json:"hooks"`
		} `json:"hooks"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	events := make([]string, 0, len(doc.Hooks))
	for e := range doc.Hooks {
		events = append(events, e)
	}
	sort.Strings(events)
	var out []HookSpec
	for _, e := range events {
		for _, group := range doc.Hooks[e] {
			for _, h := range group.Hooks {
				out = append(out, HookSpec{Source: path, Event: e, Matcher: group.Matcher,
					Type: h.Type, Command: h.Command, TimeoutSec: h.Timeout, Async: h.Async})
			}
		}
	}
	return out, nil
}

// Options controls one `hooks` run.
type Options struct {
	Runs     int
	Dir      string
	RunMatch *regexp.Regexp // hooks whose command matches are run; nil runs none
	Verbs    []NamedCommand
	Files    []string
}

// NamedCommand is a verb to measure: `label=command line`.
type NamedCommand struct{ Label, Command string }

const defaultTimeout = 60 * time.Second

// MeasureHooks lists every hook of the given files and runs those selected by
// opts.RunMatch, then runs each verb, then sizes each file.
func MeasureHooks(settings []string, opts Options) (HooksReport, error) {
	var rep HooksReport
	for _, p := range settings {
		specs, err := LoadHooks(p)
		if err != nil {
			return rep, err
		}
		for _, s := range specs {
			rep.Results = append(rep.Results, measureHook(s, opts))
		}
	}
	for _, v := range opts.Verbs {
		r := Result{Kind: "verb", Label: v.Label, Command: v.Command}
		runCommand(&r, v.Command, nil, opts, defaultTimeout, nil)
		rep.Results = append(rep.Results, r)
	}
	for _, f := range opts.Files {
		fs := FileSize{Path: f}
		if info, err := os.Stat(f); err != nil {
			fs.Reason = err.Error()
		} else {
			fs.Bytes = int(info.Size())
		}
		rep.Files = append(rep.Files, fs)
		rep.SessionStartBytes += fs.Bytes
	}
	for _, r := range rep.Results {
		if r.Kind == "hook" && r.Event == "SessionStart" && r.Ran {
			rep.SessionStartBytes += r.StdoutB
		}
	}
	return rep, nil
}

func measureHook(s HookSpec, opts Options) Result {
	r := Result{Kind: "hook", Source: s.Source, Event: s.Event, Matcher: s.Matcher, Command: s.Command, Async: s.Async}
	switch {
	case s.Type != "command":
		r.Command = "(" + s.Type + " hook)"
		r.Reason = "not a command hook"
		return r
	case opts.RunMatch == nil || !opts.RunMatch.MatchString(s.Command):
		r.Reason = "not selected by -run"
		return r
	}
	timeout := defaultTimeout
	if s.TimeoutSec > 0 {
		timeout = time.Duration(s.TimeoutSec) * time.Second
	}
	// Plugin hooks name their files with ${CLAUDE_PLUGIN_ROOT}: the plugin
	// directory is the parent of the `hooks` directory that holds hooks.json.
	env := []string{"CLAUDE_PLUGIN_ROOT=" + filepath.Dir(filepath.Dir(s.Source))}
	runCommand(&r, s.Command, hookPayload(s, opts.Dir), opts, timeout, env)
	return r
}

// hookPayload is the JSON a hook receives on stdin, reduced to the fields
// every event carries.
func hookPayload(s HookSpec, dir string) []byte {
	p := map[string]any{"hook_event_name": s.Event, "session_id": "session-baseline", "cwd": dir}
	if s.Event == "PreToolUse" || s.Event == "PostToolUse" {
		p["tool_name"] = strings.SplitN(s.Matcher, "|", 2)[0]
		p["tool_input"] = map[string]any{}
	}
	b, _ := json.Marshal(p)
	return b
}

func runCommand(r *Result, command string, stdin []byte, opts Options, timeout time.Duration, env []string) {
	n := opts.Runs
	if n < 1 {
		n = 1
	}
	var durs []time.Duration
	for i := 0; i < n; i++ {
		d, out, errOut, exit, timedOut := runOnce(command, stdin, opts.Dir, timeout, env)
		durs = append(durs, d)
		if len(out) > r.StdoutB {
			r.StdoutB = len(out)
		}
		if len(errOut) > r.StderrB {
			r.StderrB = len(errOut)
		}
		r.LastExit = exit
		if exit != 0 {
			r.Failed++
		}
		if timedOut {
			r.TimedOut = true
		}
	}
	r.Ran, r.Runs = true, n
	med, max := stats(durs)
	r.MedianMS, r.MaxMS = ms(med), ms(max)
}

func runOnce(command string, stdin []byte, dir string, timeout time.Duration, env []string) (time.Duration, []byte, []byte, int, bool) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, "sh", "-c", command)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), env...)
	cmd.Stdin = bytes.NewReader(stdin)
	var out, errOut bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errOut
	cmd.WaitDelay = time.Second
	start := time.Now()
	err := cmd.Run()
	d := time.Since(start)
	exit := 0
	if err != nil {
		exit = -1
		if ee, ok := err.(*exec.ExitError); ok {
			exit = ee.ExitCode()
		}
	}
	return d, out.Bytes(), errOut.Bytes(), exit, ctx.Err() != nil
}

// stats returns the median and the slowest of ds. The median of an even
// count is the mean of the two middle values.
func stats(ds []time.Duration) (median, max time.Duration) {
	s := append([]time.Duration(nil), ds...)
	sort.Slice(s, func(i, j int) bool { return s[i] < s[j] })
	max = s[len(s)-1]
	if len(s)%2 == 1 {
		return s[len(s)/2], max
	}
	return (s[len(s)/2-1] + s[len(s)/2]) / 2, max
}

func ms(d time.Duration) float64 { return float64(d.Microseconds()) / 1000 }

// WriteHooksJSON prints the report as indented JSON.
func WriteHooksJSON(w io.Writer, rep HooksReport) error {
	if rep.Results == nil {
		rep.Results = []Result{}
	}
	if rep.Files == nil {
		rep.Files = []FileSize{}
	}
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(rep)
}

// WriteHooksTable prints one row per hook or verb, then the files.
func WriteHooksTable(w io.Writer, rep HooksReport) {
	rows := [][]string{{"KIND", "EVENT", "MATCHER", "MEDIAN_MS", "MAX_MS", "STDOUT_B", "STDERR_B", "EXIT", "COMMAND"}}
	for _, r := range rep.Results {
		name := r.Event
		if r.Kind == "verb" {
			name = r.Label
		}
		if !r.Ran {
			rows = append(rows, []string{r.Kind, name, r.Matcher, "-", "-", "-", "-", "-", clip(r.Command) + "  (" + r.Reason + ")"})
			continue
		}
		cmd := clip(r.Command)
		if r.TimedOut {
			cmd += "  (timed out)"
		}
		rows = append(rows, []string{r.Kind, name, r.Matcher, fmt.Sprintf("%.1f", r.MedianMS), fmt.Sprintf("%.1f", r.MaxMS),
			itoa(int64(r.StdoutB)), itoa(int64(r.StderrB)), itoa(int64(r.LastExit)), cmd})
	}
	printRows(w, rows, 8)
	if len(rep.Files) > 0 {
		fmt.Fprintln(w)
		frows := [][]string{{"FILE", "BYTES"}}
		for _, f := range rep.Files {
			b := itoa(int64(f.Bytes))
			if f.Reason != "" {
				b = "missing"
			}
			frows = append(frows, []string{f.Path, b})
		}
		printRows(w, frows, 1)
	}
	fmt.Fprintf(w, "\nSESSION_START_BYTES  %d\n", rep.SessionStartBytes)
}

// printRows left-aligns the first column and the last, right-aligns the ones
// between; the last column (cols) is free text and is not padded.
func printRows(w io.Writer, rows [][]string, numeric int) {
	widths := make([]int, len(rows[0]))
	for _, r := range rows {
		for i, c := range r {
			if len(c) > widths[i] {
				widths[i] = len(c)
			}
		}
	}
	for _, r := range rows {
		var b strings.Builder
		for i, c := range r {
			switch {
			case i == len(r)-1 && len(r) > numeric:
				b.WriteString("  " + c)
			case i >= 3 && i <= numeric:
				b.WriteString("  " + strings.Repeat(" ", widths[i]-len(c)) + c)
			case i == 0:
				b.WriteString(c + strings.Repeat(" ", widths[i]-len(c)))
			default:
				b.WriteString("  " + c + strings.Repeat(" ", widths[i]-len(c)))
			}
		}
		fmt.Fprintln(w, strings.TrimRight(b.String(), " "))
	}
}

func clip(s string) string {
	if len(s) > 70 {
		return s[:67] + "..."
	}
	return s
}
