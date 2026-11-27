package main

import (
	"bytes"
	"encoding/json"
	"regexp"
	"strings"
	"testing"
	"time"
)

const settings = "testdata/settings.json"

func TestLoadHooksListsEveryEntry(t *testing.T) {
	specs, err := LoadHooks(settings)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, s := range specs {
		got = append(got, s.Event+"/"+s.Matcher+"/"+s.Type)
	}
	want := "PreToolUse/Bash|Edit/command SessionStart//command SessionStart//command Stop//prompt SubagentStop//command"
	if strings.Join(got, " ") != want {
		t.Fatalf("got %v", got)
	}
}

func TestLoadHooksErrors(t *testing.T) {
	if _, err := LoadHooks("testdata/missing.json"); err == nil {
		t.Fatal("missing file: want error")
	}
	if _, err := LoadHooks("testdata/context.txt"); err == nil {
		t.Fatal("not JSON: want error")
	}
}

func TestNothingRunsWithoutRun(t *testing.T) {
	rep, err := MeasureHooks([]string{settings}, Options{Runs: 3, Dir: "."})
	if err != nil {
		t.Fatal(err)
	}
	if len(rep.Results) != 5 {
		t.Fatalf("results = %d, want every hook listed", len(rep.Results))
	}
	for _, r := range rep.Results {
		if r.Ran || r.Reason == "" {
			t.Fatalf("ran without -run: %+v", r)
		}
	}
}

func TestRunMeasuresBytesExitAndPayload(t *testing.T) {
	opts := Options{Runs: 3, Dir: ".", RunMatch: regexp.MustCompile(`^(printf|cat)`)}
	rep, err := MeasureHooks([]string{settings}, opts)
	if err != nil {
		t.Fatal(err)
	}
	by := map[string]Result{}
	for _, r := range rep.Results {
		by[r.Command] = r
	}
	hello := by["printf hello"]
	if !hello.Ran || hello.Runs != 3 || hello.StdoutB != 5 || hello.Failed != 0 {
		t.Fatalf("hello = %+v", hello)
	}
	bad := by["printf err >&2; exit 3"]
	if bad.StderrB != 3 || bad.Failed != 3 || bad.LastExit != 3 {
		t.Fatalf("bad = %+v", bad)
	}
	cat := by["cat"]
	payload := hookPayload(HookSpec{Event: "PreToolUse", Matcher: "Bash|Edit"}, ".")
	if cat.StdoutB != len(payload) || !strings.Contains(string(payload), `"tool_name":"Bash"`) {
		t.Fatalf("cat = %+v, payload %s", cat, payload)
	}
	if by["sleep 5"].Ran {
		t.Fatal("sleep must not run: -run did not select it")
	}
	if !strings.Contains(by["(prompt hook)"].Reason, "not a command hook") {
		t.Fatalf("prompt hook = %+v", by["(prompt hook)"])
	}
}

func TestTimeoutStopsTheHook(t *testing.T) {
	opts := Options{Runs: 1, Dir: ".", RunMatch: regexp.MustCompile(`sleep`)}
	start := time.Now()
	rep, err := MeasureHooks([]string{settings}, opts)
	if err != nil {
		t.Fatal(err)
	}
	if time.Since(start) > 4*time.Second {
		t.Fatal("the 1 s timeout did not stop the hook")
	}
	for _, r := range rep.Results {
		if r.Command == "sleep 5" && (!r.TimedOut || !r.Async || r.MaxMS < 900) {
			t.Fatalf("sleep = %+v", r)
		}
	}
}

func TestPluginRootIsTheParentOfTheHooksDirectory(t *testing.T) {
	opts := Options{Runs: 1, Dir: ".", RunMatch: regexp.MustCompile(`.`)}
	rep, err := MeasureHooks([]string{"testdata/plugin/hooks/hooks.json"}, opts)
	if err != nil {
		t.Fatal(err)
	}
	if rep.Results[0].StdoutB != len("testdata/plugin") {
		t.Fatalf("stdout bytes = %d", rep.Results[0].StdoutB)
	}
}

func TestVerbsFilesAndSessionStartBytes(t *testing.T) {
	opts := Options{
		Runs: 2, Dir: ".",
		RunMatch: regexp.MustCompile(`^printf hello`),
		Verbs:    []NamedCommand{{"version", "printf 1234567"}},
		Files:    []string{"testdata/context.txt", "testdata/nope.md"},
	}
	rep, err := MeasureHooks([]string{settings}, opts)
	if err != nil {
		t.Fatal(err)
	}
	last := rep.Results[len(rep.Results)-1]
	if last.Kind != "verb" || last.Label != "version" || last.StdoutB != 7 || last.Runs != 2 {
		t.Fatalf("verb = %+v", last)
	}
	if rep.Files[0].Bytes != 12 || rep.Files[1].Reason == "" {
		t.Fatalf("files = %+v", rep.Files)
	}
	// 12 (file) + 5 (the SessionStart hook that ran); the verb is not counted.
	if rep.SessionStartBytes != 17 {
		t.Fatalf("session start bytes = %d", rep.SessionStartBytes)
	}
}

func TestStats(t *testing.T) {
	ms := time.Millisecond
	if m, x := stats([]time.Duration{30 * ms, 10 * ms, 20 * ms}); m != 20*ms || x != 30*ms {
		t.Fatalf("odd: %v %v", m, x)
	}
	if m, x := stats([]time.Duration{10 * ms, 40 * ms, 20 * ms, 30 * ms}); m != 25*ms || x != 40*ms {
		t.Fatalf("even: %v %v", m, x)
	}
}

func TestRunHooksCLI(t *testing.T) {
	var out, errb bytes.Buffer
	args := []string{"hooks", "-n", "1", "-run", "^printf hello", "-command", "v=printf abc", "-file", "testdata/context.txt", settings}
	if code := run(args, &out, &errb); code != 0 {
		t.Fatalf("code %d: %s", code, errb.String())
	}
	for _, want := range []string{"SessionStart", "PreToolUse", "Bash|Edit", "SubagentStop", "(prompt hook)", "not selected by -run", "SESSION_START_BYTES  17", "testdata/context.txt"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("table lacks %q:\n%s", want, out.String())
		}
	}
	out.Reset()
	args[len(args)-1] = "-json"
	args = append([]string{"hooks", "-json"}, args[1:len(args)-1]...)
	args = append(args, settings)
	if code := run(args, &out, &errb); code != 0 {
		t.Fatalf("json code %d: %s", code, errb.String())
	}
	var rep HooksReport
	if err := json.Unmarshal(out.Bytes(), &rep); err != nil || len(rep.Results) != 6 || rep.SessionStartBytes != 17 {
		t.Fatalf("json: %v %+v", err, rep)
	}
}

func TestRunHooksCLIErrors(t *testing.T) {
	cases := [][]string{
		{"hooks"},
		{"hooks", "-command", "nolabel", settings},
		{"hooks", "-run", "(", settings},
		{"bogus"},
	}
	for _, args := range cases {
		var out, errb bytes.Buffer
		if code := run(args, &out, &errb); code != 2 || errb.Len() == 0 {
			t.Errorf("%v: code %d, stderr %q", args, code, errb.String())
		}
	}
	var out, errb bytes.Buffer
	if code := run([]string{"hooks", "testdata/missing.json"}, &out, &errb); code != 1 {
		t.Errorf("missing settings: code %d", code)
	}
}
