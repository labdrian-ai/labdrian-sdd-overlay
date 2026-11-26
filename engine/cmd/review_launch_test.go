package main

// `review launch` (own-rdd T8c, S9 a-d): the verb that starts the reviewer over the bound candidate and records its reply
// as `review record` does. The tests run it over the real git of a reviewWorld, with a fake in deps.claudeRunner: no test
// starts the real claude (TestNoTestOfThisPackageUsesTheProcessAdapter).

import (
	"context"
	"os"
	"strings"
	"testing"

	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/review/claudeprint"
	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/reviewresult"
)

// fakeClaude is the claudeprint.Runner of the tests. It records what it was asked to start, and where, and answers
// stdout as its reply.
type fakeClaude struct {
	calls    int
	dir, bin string
	args     []string
	stdin    string
	stdout   string
	err      error
}

func (f *fakeClaude) OutputStdinIn(_ context.Context, dir string, _ []string, stdin []byte, bin string, args ...string) ([]byte, []byte, error) {
	f.calls++
	f.dir, f.bin, f.args, f.stdin = dir, bin, append([]string{}, args...), string(stdin)
	return []byte(f.stdout), []byte("claude said something"), f.err
}

// launchWorld is a reviewWorld with a fake claude.
type launchWorld struct {
	*reviewWorld
	claude *fakeClaude
}

func newLaunchWorld(t *testing.T) *launchWorld {
	t.Helper()
	w := &launchWorld{reviewWorld: newReviewWorld(t), claude: &fakeClaude{}}
	t.Setenv("HOME", t.TempDir())
	return w
}

// launch runs `review launch <args>` in-process over the fake runner.
func (w *launchWorld) launch(stdin string, args ...string) (stdout, stderr string, exits []int) {
	w.t.Helper()
	p := newCapturedProcess()
	p.stdin = strings.NewReader(stdin)
	d := testDeps()
	d.getwd = func() (string, error) { return w.cwd, nil }
	d.environ = goldenEnvironment
	d.claudeRunner = w.claude
	run(p.process, d, append([]string{"review", "launch"}, args...))
	return p.out.String(), p.err.String(), p.exits
}

// args are the arguments of a well-formed launch of the candidate of the world.
func (w *launchWorld) args(b reviewBinding) []string {
	return []string{"--runtime", "claude", "--feature", "f", "--base", b.Base, "--head", b.Head, "--rows", "default", "--model", "gpt-5.5"}
}

// brief is a brief that names the whole binding.
func briefOf(b reviewBinding) string {
	return "Review " + b.Base + ".." + b.Head + " (diff_sha256 " + b.DiffSHA256 + ") in " + b.Worktree + "\n"
}

func (w *launchWorld) storedNothing() bool { return len(listNames(w.t, w.results("f"))) == 0 }

func TestLaunchRunsTheReviewerInTheWorktreeAndRecordsItsReply(t *testing.T) {
	w := newLaunchWorld(t)
	b := w.bind()
	good := reply(t, b, nil)
	w.claude.stdout = good

	stdout, stderr, exits := w.launch(briefOf(b), w.args(b)...)

	if w.claude.calls != 1 || w.claude.bin != "claude" || w.claude.dir != b.Worktree {
		t.Fatalf("claude started %d times as %q in %q; want once as claude in %s", w.claude.calls, w.claude.bin, w.claude.dir, b.Worktree)
	}
	if !equalInts(exits, []int{0}) {
		t.Fatalf("exits = %v, stderr = %q; want [0]", exits, stderr)
	}
	head12 := b.Head[:12]
	if names := listNames(t, w.results("f")); len(names) != 1 || names[0] != head12+"-1.json" {
		t.Errorf("stored %v; want [%s-1.json]", names, head12)
	}
	// The twin world records the same reply with `review record`: stdout and stderr are byte for byte the same.
	twin := newReviewWorld(t)
	tb := twin.bind()
	if tb.Head != b.Head || tb.DiffSHA256 != b.DiffSHA256 {
		t.Skipf("the twin world is not the same repository (head %s, want %s)", tb.Head, b.Head)
	}
	wantOut, wantErr, wantExits := twin.run(good, "record", "--feature", "f", "--base", b.Base, "--head", b.Head, "--rows", "default")
	if !equalInts(wantExits, []int{0}) || stdout != wantOut || stderr != wantErr {
		t.Errorf("launch printed %q / %q; review record prints %q / %q", stdout, stderr, wantOut, wantErr)
	}
}

func TestLaunchRefusesARuntimeOtherThanClaude(t *testing.T) {
	for _, runtime := range []string{"cursor", "vim", "Claude", ""} {
		t.Run("runtime "+runtime, func(t *testing.T) {
			w := newLaunchWorld(t)
			b := w.bind()
			args := w.args(b)
			args[1] = runtime

			stdout, stderr, exits := w.launch(briefOf(b), args...)

			want := "error: review launch: --runtime must be claude\n"
			if stdout != "" || stderr != want || !equalInts(exits, []int{1}) || w.claude.calls != 0 || !w.storedNothing() {
				t.Errorf("stdout = %q, stderr = %q, exits = %v, claude calls = %d; want nothing, %q, [1], 0", stdout, stderr, exits, w.claude.calls, want)
			}
		})
	}
}

// The Claude reviewer needs no deployed agent file: the stdin is the lean preamble, a blank line, the brief and its frozen context.
func TestLaunchWithRuntimeClaudeRunsClaudePrintOverTheBriefAndItsFrozenContext(t *testing.T) {
	w := newLaunchWorld(t)
	b := w.bind()
	good := reply(t, b, nil)
	w.claude.stdout = good

	stdout, stderr, exits := w.launch(briefOf(b), w.args(b)...)

	if !equalInts(exits, []int{0}) {
		t.Fatalf("exits = %v, stderr = %q; want [0]", exits, stderr)
	}
	if w.claude.calls != 1 || w.claude.bin != "claude" || w.claude.dir != b.Worktree {
		t.Fatalf("claude started %d times as %q in %q; want claude once in %s", w.claude.calls, w.claude.bin, w.claude.dir, b.Worktree)
	}
	if a := strings.Join(w.claude.args, " "); !strings.HasPrefix(a, "--print --output-format text --tools  --permission-mode dontAsk") || !strings.Contains(a, "--model gpt-5.5") {
		t.Errorf("claude arguments = %q; want the tool-free print run with the model", w.claude.args)
	}
	if !strings.HasPrefix(w.claude.stdin, claudeprint.Preamble()+"\n\n"+briefOf(b)+"\n\n## Frozen context (base "+b.Base+", head "+b.Head+")\n\nchanged paths: "+strings.Join(b.Paths, ", ")+"\n\n```diff\n") {
		t.Errorf("claude stdin = %q; want the lean preamble, a blank line, the brief and its frozen context", w.claude.stdin)
	}
	if strings.Contains(w.claude.stdin, "sub-agent") || !strings.Contains(w.claude.stdin, reviewresult.Schema()) {
		t.Errorf("claude stdin = %q; want the JSON Schema of the reply and no sub-agent text", w.claude.stdin)
	}
	if names := listNames(t, w.results("f")); len(names) != 1 || names[0] != b.Head[:12]+"-1.json" || !strings.Contains(stdout, b.Head[:12]+"-1.json") {
		t.Errorf("stored %v, printed %q; want one result recorded as review record does", names, stdout)
	}
}

func TestLaunchRefusesABriefOfAnotherCandidate(t *testing.T) {
	w := newLaunchWorld(t)
	b := w.bind()
	brief := strings.ReplaceAll(briefOf(b), b.Worktree, "/elsewhere")

	stdout, stderr, exits := w.launch(brief, w.args(b)...)

	want := "error: review launch: the brief does not name the worktree " + b.Worktree + " of the binding, so it is not the brief of this candidate\n"
	if stdout != "" || stderr != want || !equalInts(exits, []int{1}) || w.claude.calls != 0 || !w.storedNothing() {
		t.Errorf("stdout = %q, stderr = %q, exits = %v, claude calls = %d; want nothing, %q, [1], 0", stdout, stderr, exits, w.claude.calls, want)
	}
}

func TestLaunchStoresNothingWhenClaudeDoesNotAnswer(t *testing.T) {
	w := newLaunchWorld(t)
	b := w.bind()
	w.claude.err = os.ErrDeadlineExceeded

	stdout, stderr, exits := w.launch(briefOf(b), w.args(b)...)

	if stdout != "" || !equalInts(exits, []int{1}) || !strings.HasPrefix(stderr, "error: review launch: ") || !strings.Contains(stderr, "claude") || !w.storedNothing() {
		t.Errorf("stdout = %q, stderr = %q, exits = %v; want nothing, error: review launch: ... claude ..., [1], nothing stored", stdout, stderr, exits)
	}
}

func TestLaunchRefusesAReplyAsRecordDoes(t *testing.T) {
	w := newLaunchWorld(t)
	b := w.bind()
	other := reply(t, b, func(o map[string]any) { o["candidate"].(map[string]any)["diff_sha256"] = strings.Repeat("0", 64) })
	w.claude.stdout = other

	stdout, stderr, exits := w.launch(briefOf(b), w.args(b)...)

	if stdout != "" || !equalInts(exits, []int{2}) || !strings.HasPrefix(stderr, "error: review launch: ") || !w.storedNothing() {
		t.Errorf("stdout = %q, stderr = %q, exits = %v; want nothing, error: review launch: ..., [2], nothing stored", stdout, stderr, exits)
	}
}

// A command line the verb cannot read is a usage error: exit 1, one line, before git is asked anything.
func TestReviewLaunchRefusesACommandLineItCannotRead(t *testing.T) {
	full := []string{"--runtime", "claude", "--feature", "f", "--base", "a", "--head", "b", "--rows", "default"}
	for _, tc := range []struct {
		name string
		args []string
		want string
	}{
		{"no model", full, "error: review launch: --model is required\n"},
		{"the model twice", append(append([]string{}, full...), "--model", "m", "--model", "n"), "error: review launch: --model given twice\n"},
		{"an empty model", append(append([]string{}, full...), "--model", ""), "error: review launch: --model is required\n"},
		{"a model with no value", append(append([]string{}, full...), "--model"), "error: review launch: --model requires a value\n"},
		{"no runtime", []string{"--feature", "f", "--base", "a", "--head", "b", "--rows", "default", "--model", "m"}, "error: review launch: --runtime is required\n"},
		{"an unknown flag", append(append([]string{}, full...), "--model", "m", "--onto", "x"), "error: review launch: unknown flag \"--onto\"\n"},
		{"a positional argument", append(append([]string{}, full...), "--model", "m", "extra"), "error: review launch: unexpected argument \"extra\"\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := newLaunchWorld(t)

			stdout, stderr, exits := w.launch("", tc.args...)

			if stdout != "" || stderr != tc.want || !equalInts(exits, []int{1}) || w.claude.calls != 0 {
				t.Errorf("stdout = %q, stderr = %q, exits = %v, claude calls = %d; want nothing, %q, [1], 0", stdout, stderr, exits, w.claude.calls, tc.want)
			}
		})
	}
}

// --runtime and --model belong to `review launch` alone: every other review verb still refuses them as flags it does not
// know.
func TestOtherReviewVerbsStillRefuseRuntimeAndModel(t *testing.T) {
	for _, verb := range []string{"bind", "record", "verify", "check", "exempt", "sweep", "anchor"} {
		for _, flag := range [][]string{{"--runtime", "claude"}, {"--model", "x"}} {
			t.Run(verb+" "+flag[0], func(t *testing.T) {
				w := newCheckedWorld(t)

				stdout, stderr, exits := w.run("", append([]string{verb}, flag...)...)

				want := "error: review " + verb + ": unknown flag \"" + flag[0] + "\"\n"
				if stdout != "" || stderr != want || !equalInts(exits, []int{1}) {
					t.Errorf("stdout = %q, stderr = %q, exits = %v; want nothing, %q, [1]", stdout, stderr, exits, want)
				}
			})
		}
	}
}
