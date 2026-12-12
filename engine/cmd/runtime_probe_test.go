package main

// Tests for 'runtime probe'. Every file the probe is pointed at is a fixture
// under t.TempDir(); no test names the real home directory. The action is the
// presence prober behind a command: it stats, prints JSON, and opens nothing.

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/workflow"
)

type probeRun struct {
	code   int
	stdout string
	stderr string
}

// runProbeTest drives the probe core with an injected home and PATH. Like the
// other cores it injects a non-terminating exit, so the first exit code wins.
func runProbeTest(home, path string, args ...string) probeRun {
	return runProbeTestWith(probeDeps(home, path), args...)
}

// probeDeps is the deps of a run whose home is home (an empty home is one that cannot be
// determined) and whose PATH is path.
func probeDeps(home, path string) deps {
	d := testDeps()
	d.userHomeDir = func() (string, error) {
		if home == "" {
			return "", errors.New("no home directory")
		}
		return home, nil
	}
	d.getenv = environmentOf(map[string]string{"PATH": path})
	return d
}

func runProbeTestWith(d deps, args ...string) probeRun {
	var out, errBuf bytes.Buffer
	code := -1
	exited := false
	runRuntimeProbe(d, args, &out, &errBuf, func(c int) {
		if !exited {
			code = c
			exited = true
		}
	})
	if !exited {
		code = 0
	}
	return probeRun{code: code, stdout: out.String(), stderr: errBuf.String()}
}

type probeReportJSON struct {
	Version      int                    `json:"version"`
	Observations []workflow.Observation `json:"observations"`
}

func decodeProbe(t *testing.T, r probeRun) probeReportJSON {
	t.Helper()
	if r.code != 0 || r.stderr != "" {
		t.Fatalf("code=%d stderr=%q, want exit 0 and no stderr", r.code, r.stderr)
	}
	var rep probeReportJSON
	dec := json.NewDecoder(strings.NewReader(r.stdout))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&rep); err != nil {
		t.Fatalf("stdout is not a probe report: %v\n%s", err, r.stdout)
	}
	return rep
}

func names(obs []workflow.Observation) []string {
	out := make([]string, len(obs))
	for i, o := range obs {
		out[i] = o.Capability
	}
	return out
}

const probeSecret = "PROBE-SECRET-CONTENT"

// probeFixture returns a home holding every signal and a PATH holding gentle-ai. It also holds the
// registration record longterm-mem left, which the probe does not look for any more
// (remove-longterm-mem-5): the tests below list the capabilities it does report.
func probeFixture(t *testing.T) (home, path string) {
	t.Helper()
	home = t.TempDir()
	for _, rel := range [][]string{
		{".memorycard", "memory.db"},
		{".trysm", "longterm-mem-registration.json"},
		{".claude", ".credentials.json"},
	} {
		p := filepath.Join(append([]string{home}, rel...)...)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(probeSecret), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	bin := t.TempDir()
	name := "gentle-ai"
	if runtime.GOOS == "windows" {
		name = "gentle-ai.exe"
	}
	if err := os.WriteFile(filepath.Join(bin, name), []byte(probeSecret), 0o755); err != nil {
		t.Fatal(err)
	}
	return home, bin
}

func TestRuntimeProbeDefaultsToAllTargetsAndReportsPresenceOnly(t *testing.T) {
	home, path := probeFixture(t)
	r := runProbeTest(home, path)
	rep := decodeProbe(t, r)
	if rep.Version != 1 {
		t.Errorf("version = %d, want 1", rep.Version)
	}
	want := []string{"credentials:claude-code", "memory:memorycard", "memory:procedural-skills", "gentle-ai-review"}
	if got := names(rep.Observations); !reflect.DeepEqual(got, want) {
		t.Fatalf("capabilities = %v, want %v", got, want)
	}
	for _, o := range rep.Observations {
		wantStatus := workflow.ObservationAvailable
		if o.Capability == "memory:procedural-skills" {
			wantStatus = workflow.ObservationUnavailable
		}
		if o.Status != wantStatus || o.Detail == "" {
			t.Errorf("observation %+v, want %s with a detail", o, wantStatus)
		}
	}
	for _, leak := range []string{probeSecret, home, path} {
		if strings.Contains(r.stdout, leak) {
			t.Errorf("stdout leaks %q", leak)
		}
	}
	if explicit := runProbeTest(home, path, "--target", "all"); explicit.stdout != r.stdout {
		t.Errorf("--target all differs from the default:\n%s\nvs\n%s", explicit.stdout, r.stdout)
	}
}

func TestRuntimeProbeTargetSelectsTheCredentialsSignalAndKeepsTheOthers(t *testing.T) {
	home, path := probeFixture(t)
	for target, credentials := range map[string]string{"claude": "credentials:claude-code"} {
		rep := decodeProbe(t, runProbeTest(home, path, "--target", target))
		want := []string{credentials, "memory:memorycard", "memory:procedural-skills", "gentle-ai-review"}
		if got := names(rep.Observations); !reflect.DeepEqual(got, want) {
			t.Errorf("--target %s: capabilities = %v, want %v", target, got, want)
		}
	}
}

func TestRuntimeProbeReportsAbsenceWithoutInventingPresence(t *testing.T) {
	rep := decodeProbe(t, runProbeTest(t.TempDir(), t.TempDir()))
	for _, o := range rep.Observations {
		if o.Status != workflow.ObservationUnavailable {
			t.Errorf("observation %+v, want unavailable for an empty home and PATH", o)
		}
	}
	// An unknown home and an empty PATH are the same: nothing is guessed.
	rep = decodeProbe(t, runProbeTest("", ""))
	for _, o := range rep.Observations {
		if o.Status != workflow.ObservationUnavailable {
			t.Errorf("observation %+v, want unavailable with no home and no PATH", o)
		}
	}
}

func TestRuntimeProbeRefusals(t *testing.T) {
	home, path := probeFixture(t)
	for name, tc := range map[string]struct {
		args []string
		code int
		want string
	}{
		"unknown target value":               {[]string{"--target", "bogus"}, 2, `unknown target "bogus"`},
		"another runtime has no credentials": {[]string{"--target", "cursor"}, 2, `unknown target "cursor"`},
		"empty target value":                 {[]string{"--target", ""}, 2, "unknown target"},
		"unknown flag":                       {[]string{"--bogus"}, 1, `unknown flag "--bogus"`},
		"capabilities flag":                  {[]string{"--config-root", "x"}, 1, "unknown flag"},
		"target without value":               {[]string{"--target"}, 1, "--target requires a value"},
		"positional argument":                {[]string{"claude"}, 1, `unexpected argument "claude"`},
	} {
		t.Run(name, func(t *testing.T) {
			r := runProbeTest(home, path, tc.args...)
			if r.code != tc.code || r.stdout != "" || !strings.Contains(r.stderr, tc.want) {
				t.Errorf("code=%d stdout=%q stderr=%q, want exit %d, no stdout, stderr containing %q", r.code, r.stdout, r.stderr, tc.code, tc.want)
			}
		})
	}
}

func TestRuntimeProbeTakesTheLastOfARepeatedTargetAndTrimsIt(t *testing.T) {
	home, path := probeFixture(t)
	rep := decodeProbe(t, runProbeTest(home, path, "--target", "all", "--target", " claude "))
	if got := names(rep.Observations)[0]; got != "credentials:claude-code" {
		t.Errorf("first capability = %q, want credentials:claude-code (the last --target, trimmed)", got)
	}
}

func TestRuntimeProbeIsDeterministic(t *testing.T) {
	home, path := probeFixture(t)
	if a, b := runProbeTest(home, path), runProbeTest(home, path); a.stdout != b.stdout {
		t.Errorf("two runs differ:\n%s\nvs\n%s", a.stdout, b.stdout)
	}
}

func TestRuntimeProbeExitsOneWhenTheReportCannotBeWritten(t *testing.T) {
	home, path := probeFixture(t)
	var errBuf bytes.Buffer
	var codes []int
	runRuntimeProbe(probeDeps(home, path), nil, failingMemoryWriter{}, &errBuf, func(c int) { codes = append(codes, c) })
	if len(codes) == 0 || codes[0] != 1 || !strings.Contains(errBuf.String(), "writing report") {
		t.Errorf("exits %v, stderr %q, want exit 1 naming the failed write", codes, errBuf.String())
	}
}

// TestRuntimeProbeIsDispatchedFromTheRuntimeVerb: 'runtime probe' is reachable
// through the same entry point as the other runtime actions, before the
// lifecycle flags are parsed. The home and PATH it looks at are the deps': with the
// signals in the home of the deps they are present, with an empty home they are not.
func TestRuntimeProbeIsDispatchedFromTheRuntimeVerb(t *testing.T) {
	home, path := probeFixture(t)
	for _, tc := range []struct {
		name string
		deps deps
		want string
	}{
		{"the signals are in the home of the deps", probeDeps(home, path), workflow.ObservationAvailable},
		{"an isolated home holds none", probeDeps(t.TempDir(), t.TempDir()), workflow.ObservationUnavailable},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var out, errBuf bytes.Buffer
			code := -1
			runRuntimeCore(tc.deps, []string{"probe", "--target", "claude"}, &out, &errBuf, func(c int) {
				if code == -1 {
					code = c
				}
			})
			if code != -1 && code != 0 {
				t.Fatalf("code=%d stderr=%q, want exit 0", code, errBuf.String())
			}
			rep := decodeProbe(t, probeRun{stdout: out.String(), stderr: errBuf.String()})
			if got := names(rep.Observations)[0]; got != "credentials:claude-code" {
				t.Errorf("first capability = %q, want credentials:claude-code", got)
			}
			for _, o := range rep.Observations {
				if o.Capability == "credentials:claude-code" && o.Status != tc.want {
					t.Errorf("credentials:claude-code = %+v, want %s", o, tc.want)
				}
			}
		})
	}
}

func TestUsageDocumentsRuntimeProbe(t *testing.T) {
	usageText := captureUsage(t)
	for _, want := range []string{
		"engine runtime probe [--target claude|all]",
		"(stat only)",
		"whether the project's procedural skills lock can be read",
		"never opens another file",
		"exit 0 success, 2 unknown --target value, 1 usage error including an unknown flag",
	} {
		if !strings.Contains(usageText, want) {
			t.Errorf("usage does not contain %q", want)
		}
	}
	readme, err := os.ReadFile(filepath.Join("..", "..", "docs", "reference.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"runtime probe [--target claude|all]", "never opens, reads, hashes, or prints the contents", "the one file it reads, through the same reader session start uses"} {
		if !strings.Contains(string(readme), want) {
			t.Errorf("README does not contain %q", want)
		}
	}
}

// TestRuntimeProbeSourceOpensNoFile: the probe verb takes its home and PATH
// from the deps it is handed (the environment is main's) and hands them to the
// presence prober. Its source uses nothing of package os, imports no os/exec or
// net, and calls no function that opens or reads a file.
func TestRuntimeProbeSourceOpensNoFile(t *testing.T) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "runtime_probe.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, spec := range file.Imports {
		path, _ := strconv.Unquote(spec.Path.Value)
		if path == "os/exec" || path == "io/ioutil" || path == "syscall" || path == "net" || strings.HasPrefix(path, "net/") {
			t.Errorf("runtime_probe.go imports %s", path)
		}
	}
	ast.Inspect(file, func(n ast.Node) bool {
		sel, ok := n.(*ast.SelectorExpr)
		if !ok {
			return true
		}
		if id, ok := sel.X.(*ast.Ident); ok && id.Name == "os" {
			t.Errorf("runtime_probe.go uses os.%s; it reaches the machine through its deps only", sel.Sel.Name)
		}
		return true
	})
}

// hangingStatFS models a filesystem whose stat never returns, as on a hung
// network mount: a context cannot interrupt a blocked syscall, so only a
// deadline enforced around the whole probe bounds the command.
type hangingStatFS struct{ release chan struct{} }

func (h hangingStatFS) Lstat(name string) (fs.FileInfo, error) {
	<-h.release
	return nil, fs.ErrNotExist
}

func (h hangingStatFS) Stat(name string) (fs.FileInfo, error) { return h.Lstat(name) }

func TestRuntimeProbeReturnsWithinItsDeadlineWhenAStatHangs(t *testing.T) {
	release := make(chan struct{})
	t.Cleanup(func() { close(release) })
	d := probeDeps(t.TempDir(), "")
	d.probeFS, d.probeTimeout = hangingStatFS{release: release}, 50*time.Millisecond

	start := time.Now()
	r := runProbeTestWith(d)
	if elapsed := time.Since(start); elapsed > 2*time.Second {
		t.Fatalf("runtime probe took %v with a hung stat, want it bounded by the deadline", elapsed)
	}
	rep := decodeProbe(t, r)
	if len(rep.Observations) == 0 {
		t.Fatal("no observations, want one per capability, each unavailable")
	}
	for _, o := range rep.Observations {
		if o.Status != workflow.ObservationUnavailable || !strings.Contains(o.Detail, "did not finish") {
			t.Errorf("observation %+v, want unavailable with a detail saying the probe did not finish", o)
		}
	}
	var _ context.Context = context.Background()
}
