package main

// Tests for 'roles builder-guard', the Claude Code PreToolUse hook that denies launching the builder on a
// unit that is no row of a work spec (playbook-v5-convergence-27). The decision is engine/oddtask's and is tested there;
// these tests pin the hook's contract with Claude Code through the public verb: what it prints, its exit
// code, which agents it leaves alone, and that a builder launch it cannot check is denied. Everything runs in
// process on injected streams, in temporary repositories.

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/hookwire"
	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/oddtask"
)

const bgDoc = "## Tasks\n\n- [ ] T1 — S14 — delegated — designed — shaped: L5 — commit: -\n- [ ] T2 — S14 — delegated — not designed — commit: -\n" +
	"- [ ] T6b1 — S14 — delegated — lettered and numbered — shaped: L5 — commit: -\n- [ ] T6b — S14 — delegated — prefix, not designed — commit: -\n" +
	"- [ ] T1b — S20 — delegated — second subtask of the shaper entry of T1 — shaped: L5 — commit: -\n\n" +
	"## Log\n\n- **L5** (2026-10-28, shaper): design\n"

// bgSpec is the spec of the work f: U1 and U6b1 are units of its table, and U1b a later one; U2 is not one.
const bgSpec = "# f\n\n## Units\n\n| # | Unit | Check | State |\n|---|---|---|---|\n| U1 | one | check | Pending |\n" +
	"| U6b1 | lettered and numbered | check | Pending |\n| U1b | second part of U1 | check | Pending |\n\n## Done when\n\nall.\n"

// bgBareRepo is a git repository whose docs/playbook/works/f/spec.md is bgSpec, whose odd/tasks/f.md is bgDoc and odd/goals/f.json is a goal of the feature f,
// in a world of its own: HOME, XDG_STATE_HOME and XDG_CONFIG_HOME are under a temporary directory, so no
// workflow, binding or chain outside it is read or written. Nothing is bound in it. It returns its root.
func bgBareRepo(t *testing.T) string {
	t.Helper()
	base := t.TempDir()
	for env, dir := range map[string]string{"HOME": "home", "XDG_STATE_HOME": "state", "XDG_CONFIG_HOME": "config"} {
		if err := os.MkdirAll(filepath.Join(base, dir), 0o755); err != nil {
			t.Fatal(err)
		}
		t.Setenv(env, filepath.Join(base, dir))
	}
	root := fixtureRepo(t, "repo")
	for rel, content := range map[string]string{"docs/playbook/works/f/spec.md": bgSpec, "odd/tasks/f.md": bgDoc, "odd/goals/f.json": memoryTestGoalJSON("proj-1", "f")} {
		path := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

// bgRepo is bgBareRepo with the workflow f-t1 created, started and bound: running, of the goal f, over the
// empty role chain f-t1, which is at the builder.
func bgRepo(t *testing.T) string {
	t.Helper()
	root := bgBareRepo(t)
	goal := filepath.Join(root, "odd", "goals", "f.json")
	bgWorkflowCmd(t, root, "create", "--project", "proj-1", "--workflow", "f-t1", "--goal", goal, "--profile", "odd", "--role-chain", "f-t1")
	bgWorkflowCmd(t, root, "start", "--project", "proj-1", "--workflow", "f-t1")
	bgWorkflowCmd(t, root, "bind", "--project", "proj-1", "--workflow", "f-t1")
	return root
}

// bgCall is the hook input of an Agent call.
func bgCall(t *testing.T, cwd, agent, prompt string) string {
	t.Helper()
	data, err := json.Marshal(map[string]any{
		"session_id":      "s-1",
		"cwd":             cwd,
		"hook_event_name": "PreToolUse",
		"tool_name":       "Agent",
		"tool_input":      map[string]any{"description": "d", "subagent_type": agent, "prompt": prompt},
	})
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func bgRun(stdin string, args ...string) guardRun {
	var out, errBuf bytes.Buffer
	var codes []int
	runRolesCore(append([]string{"builder-guard"}, args...), strings.NewReader(stdin), &out, &errBuf, func(c int) { codes = append(codes, c) }, nil)
	return guardRun{codes: codes, stdout: out.String(), stderr: errBuf.String()}
}

func TestBuilderGuardAllowsABuilderLaunchOnAUnitOfTheWorkSpec(t *testing.T) {
	root := bgRepo(t)
	for name, prompt := range map[string]string{
		"a relative path":  "Do U1.\nSpec: docs/playbook/works/f/spec.md, U1\n",
		"an absolute path": "Spec: " + filepath.Join(root, "docs", "playbook", "works", "f", "spec.md") + ", U1",
	} {
		assertGuardSilent(t, name, bgRun(bgCall(t, root, "builder", prompt)))
	}
}

func TestBuilderGuardAllowsABuilderLaunchCitingAUnitIdWithLettersAndDigits(t *testing.T) {
	root := bgRepo(t)
	assertGuardSilent(t, "U6b1", bgRun(bgCall(t, root, "builder", "Spec: docs/playbook/works/f/spec.md, U6b1")))
	// U6b1 is a row; U6b is its prefix and is not: the lookup is by the whole id.
	reason := decodeGuardDenial(t, bgRun(bgCall(t, root, "builder", "Spec: docs/playbook/works/f/spec.md, U6b")))
	if !strings.Contains(reason, "unit U6b is not a row of the ## Units table of ") {
		t.Fatalf("reason = %q, want U6b refused as no row", reason)
	}
}

func TestBuilderGuardDeniesABuilderLaunchWithTheExactJSONAndExit0(t *testing.T) {
	root := bgRepo(t)
	r := bgRun(bgCall(t, root, "builder", "Spec: docs/playbook/works/f/spec.md, U2"))
	reason := decodeGuardDenial(t, r)
	path := filepath.Join(root, "docs", "playbook", "works", "f", "spec.md")
	want := "labdrian builder guard: unit U2 is not a row of the ## Units table of " + path + ". " +
		`The builder never designs: define the work and its units first (/playbook:define), then launch the builder with the line "Spec: docs/playbook/works/<work>/spec.md, U<n>" in its prompt. ` +
		`This guard reads text only, so it is a speed bump, not a security boundary.`
	if reason != want {
		t.Fatalf("reason = %q, want %q", reason, want)
	}
	var out struct {
		HookSpecificOutput struct {
			HookEventName, PermissionDecision, PermissionDecisionReason string
		} `json:"hookSpecificOutput"`
	}
	if err := json.Unmarshal([]byte(r.stdout), &out); err != nil {
		t.Fatal(err)
	}
	if got := out.HookSpecificOutput; got.HookEventName != "PreToolUse" || got.PermissionDecision != "deny" {
		t.Fatalf("hookSpecificOutput = %+v, want a PreToolUse deny", got)
	}
}

func TestBuilderGuardDeniesABuilderLaunchThatCitesNothing(t *testing.T) {
	root := bgRepo(t)
	for name, c := range map[string]struct {
		prompt string
		reason oddtask.Reason
	}{
		"no citation":  {"just build it", oddtask.ReasonNoCitation},
		"two citation": {"Spec: docs/playbook/works/f/spec.md, U1\nSpec: docs/playbook/works/f/spec.md, U1", oddtask.ReasonManyCitations},
		"a bad one":    {"Spec: docs/playbook/works/f/spec.md", oddtask.ReasonBadCitation},
	} {
		if got := decodeGuardDenial(t, bgRun(bgCall(t, root, "builder", c.prompt))); got != oddtask.Message(c.reason) {
			t.Errorf("%s: reason = %q, want %q", name, got, oddtask.Message(c.reason))
		}
	}
}

func TestBuilderGuardDeniesWhenTheDocumentCannotBeRead(t *testing.T) {
	root := bgRepo(t)
	gone := filepath.Join(root, "docs", "playbook", "works", "gone", "spec.md")
	got := decodeGuardDenial(t, bgRun(bgCall(t, root, "builder", "Spec: docs/playbook/works/gone/spec.md, U1")))
	if want := oddtask.Message(oddtask.UnreadableReason(gone, oddtask.CauseNotFound)); got != want {
		t.Fatalf("reason = %q, want %q", got, want)
	}
	// A relative path with a session that has no cwd cannot be resolved.
	got = decodeGuardDenial(t, bgRun(bgCall(t, "", "builder", "Spec: docs/playbook/works/f/spec.md, U1")))
	if want := oddtask.Message(oddtask.UnreadableReason("docs/playbook/works/f/spec.md", oddtask.CauseNoCwd)); got != want {
		t.Fatalf("reason = %q, want %q", got, want)
	}
}

// A relative citation is resolved from the root of the git worktree that holds the session cwd (own-rdd S22 b).
func TestBuilderGuardResolvesARelativeSpecFromTheRootOfTheWorktree(t *testing.T) {
	root := bgRepo(t)
	sub := filepath.Join(root, "engine")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	assertGuardSilent(t, "a unit from a subdirectory", bgRun(bgCall(t, sub, "builder", "Spec: docs/playbook/works/f/spec.md, U1")))
	got := decodeGuardDenial(t, bgRun(bgCall(t, sub, "builder", "Spec: docs/playbook/works/f/spec.md, U2")))
	path := filepath.Join(root, "docs", "playbook", "works", "f", "spec.md")
	if !strings.Contains(got, "unit U2 is not a row of the ## Units table of "+path) {
		t.Fatalf("reason = %q, want U2 refused as no row, naming %s", got, path)
	}
}

// A relative citation that leaves the worktree, or that no repository holds, is refused naming the path as cited.
func TestBuilderGuardRefusesARelativeSpecThatLeavesTheRepositoryOrHasNone(t *testing.T) {
	root := bgRepo(t)
	sub := filepath.Join(root, "engine")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	got := decodeGuardDenial(t, bgRun(bgCall(t, sub, "builder", "Spec: ../docs/playbook/works/f/spec.md, U1")))
	if want := oddtask.Message(oddtask.UnreadableReason("../docs/playbook/works/f/spec.md", oddtask.CauseOutsideRepository)); got != want {
		t.Fatalf("reason = %q, want %q", got, want)
	}
	got = decodeGuardDenial(t, bgRun(bgCall(t, t.TempDir(), "builder", "Spec: docs/playbook/works/f/spec.md, U1")))
	if want := oddtask.Message(oddtask.UnreadableReason("docs/playbook/works/f/spec.md", oddtask.CauseNoRepository)); got != want {
		t.Fatalf("reason = %q, want %q", got, want)
	}
}

func TestBuilderGuardLeavesEveryOtherAgentAloneAndReadsNothing(t *testing.T) {
	root := bgRepo(t)
	for _, agent := range []string{"verifier", "reviewer", "general-purpose", "Builder", "builder ", "builders", ""} {
		for _, prompt := range []string{"no citation at all", "Spec: docs/playbook/works/gone/spec.md, U9", "Spec: docs/playbook/works/f/spec.md, U2"} {
			assertGuardSilent(t, agent+" "+prompt, bgRun(bgCall(t, root, agent, prompt)))
		}
	}
}

func TestBuilderGuardDeniesABuilderLaunchWhenItPanics(t *testing.T) {
	var out, errBuf bytes.Buffer
	var codes []int
	runRolesBuilderGuard(nil, strings.NewReader(bgCall(t, "/repo", "builder", "Spec: docs/playbook/works/f/spec.md, U1")), &out, &errBuf,
		func(c int) { codes = append(codes, c) }, panickingDocs{})
	r := guardRun{codes: codes, stdout: out.String(), stderr: errBuf.String()}
	if !strings.Contains(r.stderr, "internal error") {
		t.Errorf("stderr = %q, want the panic reported", r.stderr)
	}
	r.stderr = ""
	if got := decodeGuardDenial(t, r); got != oddtask.Message(oddtask.ReasonInternal) {
		t.Fatalf("reason = %q, want %q", got, oddtask.Message(oddtask.ReasonInternal))
	}
}

type panickingDocs struct{}

func (panickingDocs) Read(string, string) (oddtask.File, error) { panic("boom") }

func TestBuilderGuardLetsThroughWhatItCannotTellIsABuilder(t *testing.T) {
	for name, in := range map[string]string{
		"not json":             "not json",
		"empty":                "",
		"no tool_input":        `{"tool_name":"Agent"}`,
		"a prompt of a number": `{"tool_name":"Agent","tool_input":{"subagent_type":"builder","prompt":3}}`,
		"a type of a number":   `{"tool_name":"Agent","tool_input":{"subagent_type":3,"prompt":"x"}}`,
		"input cut short":      `{"tool_name":"Agent","tool_input":{"subagent_type":"builder","prompt":"Spec`,
	} {
		r := bgRun(in)
		if r.stdout != "" || !reflect.DeepEqual(r.codes, []int{0}) {
			t.Errorf("%s: exits %v, stdout %q, want an allow with exit 0", name, r.codes, r.stdout)
		}
		if strings.Count(r.stderr, "\n") != 1 || !strings.HasPrefix(r.stderr, "roles builder-guard:") {
			t.Errorf("%s: stderr = %q, want one line that says the call was not checked", name, r.stderr)
		}
	}
}

func TestBuilderGuardLetsThroughAStdinThatFails(t *testing.T) {
	var out, errBuf bytes.Buffer
	var codes []int
	runRolesCore([]string{"builder-guard"}, failingReader{}, &out, &errBuf, func(c int) { codes = append(codes, c) }, nil)
	if out.String() != "" || !reflect.DeepEqual(codes, []int{0}) || strings.Count(errBuf.String(), "\n") != 1 {
		t.Fatalf("exits %v, stdout %q, stderr %q, want an allow with exit 0 and one line on stderr", codes, out.String(), errBuf.String())
	}
}

func TestBuilderGuardDeniesAnAgentCallOverTheBoundWhateverTheAgent(t *testing.T) {
	root := bgRepo(t)
	want := oddtask.Message(oddtask.TooLargeReason(hookwire.MaxAgentCallBytes))
	big := strings.Repeat("x", hookwire.MaxAgentCallBytes)
	for _, agent := range []string{"builder", "verifier"} {
		if got := decodeGuardDenial(t, bgRun(bgCall(t, root, agent, "Spec: docs/playbook/works/f/spec.md, U1\n"+big))); got != want {
			t.Errorf("%s: reason = %q, want %q", agent, got, want)
		}
	}
	// An endless input is cut at the bound, not read to its end.
	if got := decodeGuardDenial(t, bgRun(strings.Repeat(" ", hookwire.MaxAgentCallBytes+10))); got != want {
		t.Errorf("padding: reason = %q, want %q", got, want)
	}
}

// bgEndlessReader never ends and counts what is read from it.
type bgEndlessReader struct{ n int }

func (e *bgEndlessReader) Read(p []byte) (int, error) {
	for i := range p {
		p[i] = ' '
	}
	e.n += len(p)
	return len(p), nil
}

func TestBuilderGuardReadsOneByteMoreThanTheBoundOfAnEndlessInput(t *testing.T) {
	in := &bgEndlessReader{}
	var out, errBuf bytes.Buffer
	var codes []int
	runRolesCore([]string{"builder-guard"}, in, &out, &errBuf, func(c int) { codes = append(codes, c) }, nil)
	if in.n != hookwire.MaxAgentCallBytes+1 {
		t.Fatalf("read %d bytes of an endless input, want %d", in.n, hookwire.MaxAgentCallBytes+1)
	}
	if !strings.Contains(out.String(), `"permissionDecision":"deny"`) || !reflect.DeepEqual(codes, []int{0}) {
		t.Fatalf("exits %v, stdout %q, want a denial with exit 0", codes, out.String())
	}
}

func TestBuilderGuardTakesNoArgument(t *testing.T) {
	r := bgRun(bgCall(t, "/repo", "builder", "x"), "--now")
	if !reflect.DeepEqual(r.codes, []int{1}) || r.stdout != "" || !strings.Contains(r.stderr, `unexpected argument "--now"`) {
		t.Fatalf("exits %v, stdout %q, stderr %q, want exit 1 and the argument named", r.codes, r.stdout, r.stderr)
	}
}

// The verbs that existed before keep their answers when no verb or an unknown one is given: builder-guard is a
// hook command, not one a person runs, so the usage lines do not list it.
func TestRolesPreviousVerbsStillAnswerAsBefore(t *testing.T) {
	cases := map[string]struct {
		args []string
		want string
	}{
		"no verb":      {nil, "error: roles requires a verb: validate, next, resume, append\n"},
		"unknown verb": {[]string{"bogus"}, "error: roles: unknown verb \"bogus\" (expected validate, next, resume, or append)\n"},
		"validate":     {[]string{"validate"}, "error: roles validate: --file is required\n"},
	}
	for name, c := range cases {
		var out, errBuf bytes.Buffer
		var codes []int
		runRolesCore(c.args, strings.NewReader(""), &out, &errBuf, func(n int) { codes = append(codes, n) }, nil)
		if errBuf.String() != c.want || out.String() != "" || !reflect.DeepEqual(codes, []int{1}) {
			t.Errorf("%s: exits %v, stdout %q, stderr %q, want exit 1 and %q", name, codes, out.String(), errBuf.String(), c.want)
		}
	}
}

// bgWorkflowCmd runs a workflow verb in the world of the test and requires exit 0.
func bgWorkflowCmd(t *testing.T, root string, args ...string) {
	t.Helper()
	if r := runWorkflowTestWith(testDeps(), args, root); r.code != 0 {
		t.Fatalf("workflow %v: code=%d stderr=%q", args, r.code, r.stderr)
	}
}

// The launch is held to no workflow: a unit of the work spec is allowed in a repository bound to nothing, bound
// to a paused workflow, or bound to a workflow of another goal.
func TestBuilderGuardAllowsAUnitWhateverTheWorkflowOfTheRepository(t *testing.T) {
	call := func(root string) guardRun {
		return bgRun(bgCall(t, root, "builder", "Spec: docs/playbook/works/f/spec.md, U1"))
	}
	assertGuardSilent(t, "bound to nothing", call(bgBareRepo(t)))
	root := bgRepo(t)
	assertGuardSilent(t, "bound to a running workflow", call(root))
	bgWorkflowCmd(t, root, "pause", "--project", "proj-1", "--workflow", "f-t1")
	assertGuardSilent(t, "bound to a paused workflow", call(root))
}

// A unit that is no row of the table is refused with the reason of the spec, whatever the workflow.
func TestBuilderGuardDeniesAUnitThatIsNoRowOfTheTable(t *testing.T) {
	root := bgBareRepo(t)
	path := filepath.Join(root, "docs", "playbook", "works", "f", "spec.md")
	want := "labdrian builder guard: unit U2 is not a row of the ## Units table of " + path + ". " +
		`The builder never designs: define the work and its units first (/playbook:define), then launch the builder with the line "Spec: docs/playbook/works/<work>/spec.md, U<n>" in its prompt. ` +
		`This guard reads text only, so it is a speed bump, not a security boundary.`
	if got := decodeGuardDenial(t, bgRun(bgCall(t, root, "builder", "Spec: docs/playbook/works/f/spec.md, U2"))); got != want {
		t.Fatalf("reason = %q, want %q", got, want)
	}
	for _, agent := range []string{"verifier", "reviewer", "general-purpose"} {
		assertGuardSilent(t, agent, bgRun(bgCall(t, root, agent, "Spec: docs/playbook/works/f/spec.md, U2")))
	}
}
