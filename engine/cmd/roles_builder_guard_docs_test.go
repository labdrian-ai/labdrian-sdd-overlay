package main

// The documentation of the builder guard (own-rdd T11f, S14 h and i): the usage text of the engine, the README, the
// wrapper's install-hooks and uninstall-hooks summaries and help, the table of verbs, the shaper's role files and the
// CHANGELOG. Like the documentation tests of the approve guard and the review stop-hook, they pin what a user must be
// told: what the guard denies and why, what it cites, that it is a speed bump and not a boundary, that install-hooks must be re-run and Claude Code restarted, and that no hook family is left out of the
// summaries of the verbs that manage them.

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/goal"
	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/memoryscope"
	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/overlaytest"
)

// The engine usage says the guard is installed by install-hooks, what it cites, what it denies and its limits.
func TestUsageDocumentsTheBuilderGuardAsInstalled(t *testing.T) {
	var out bytes.Buffer
	usage(&out)
	text := strings.Join(strings.Fields(out.String()), " ")
	block := docSection(t, text, "engine roles builder-guard", "engine memory plan --profile")

	for _, want := range []string{
		"internal Claude Code PreToolUse hook command for the Agent tool (install-hooks installs it",
		"re-run install-hooks and restart Claude Code",
		"Spec: docs/playbook/works/<work>/spec.md, U<n>",
		"define the work and its units first",
		"4194304 bytes",
		"speed bump against building what nobody defined, not a security boundary",
		"exit 0 always, 1 usage error",
	} {
		if !strings.Contains(block, want) {
			t.Errorf("the engine usage of the builder guard lacks %q", want)
		}
	}
	if strings.Contains(block, "not installed yet") {
		t.Error("the engine usage still says the builder guard is not installed")
	}
}

// The help of the engine, the wrapper and the README say the guard checks a unit of a work spec and holds the launch
// to no workflow, and no help names the retired verb 'workflow open' (playbook-v5-convergence-27).
func TestDocsDescribeTheUnitTheBuilderGuardRequires(t *testing.T) {
	var out bytes.Buffer
	usage(&out)
	engine := strings.Join(strings.Fields(out.String()), " ")
	readme := strings.Join(strings.Fields(readRepositoryFile(t, "README.md")), " ")
	wrapper := strings.Join(strings.Fields(readRepositoryFile(t, "bin/lib/usage.sh")), " ")
	for _, doc := range []struct{ name, text, want string }{
		{"the engine usage of the builder guard", docSection(t, engine, "engine roles builder-guard", "engine memory plan --profile"), "The launch is not held to a workflow."},
		{"the README section of the builder guard", docSection(t, readme, "gentle-ai-overlay roles builder-guard", "overlay --help"), "The launch is not held to a workflow."},
		{"the wrapper help", wrapper, "Spec: docs/playbook/works/<work>/spec.md, U<n>"},
	} {
		if !strings.Contains(doc.text, doc.want) {
			t.Errorf("%s does not say %q", doc.name, doc.want)
		}
	}
	for name, text := range map[string]string{"the engine usage": engine, "the README": readme, "the wrapper help": wrapper} {
		if strings.Contains(text, "workflow open") || strings.Contains(text, "open --feature") {
			t.Errorf("%s still names the retired verb workflow open", name)
		}
	}
}

// The guard is installed by install-hooks and run by Claude Code on every Agent call, so the README says what it
// denies, what the prompt must cite, where a unit is defined, what it cannot do, and what a user must do to get it.
func TestDocsDescribeTheBuilderGuard(t *testing.T) {
	section := docSection(t, readRepositoryFile(t, "README.md"), "gentle-ai-overlay roles builder-guard\n", "overlay --help\n")

	for _, want := range []string{
		"roles builder-guard",
		"PreToolUse",
		"Agent",
		"denies launching the builder",
		"Spec: docs/playbook/works/<work>/spec.md, U<n>[, U<n>...]",
		"## Units",
		"define the work first",
		"speed bump",
		"not a security boundary",
		"4 MiB",
		"never blocks by its exit code",
		"re-run install-hooks",
		"restart Claude Code",
		"status-hooks",
	} {
		if !strings.Contains(section, want) {
			t.Errorf("the README section of the builder guard does not say %q", want)
		}
	}
}

// The README says a relative path is resolved from the root of the worktree, not from the session cwd (own-rdd S22 c).
func TestDocsSayARelativeSpecIsRelativeToTheRootOfTheWorktree(t *testing.T) {
	text := normalizeDocText(readRepositoryFile(t, "README.md"))
	if want := "relative to the root of the git worktree that holds the session cwd"; !strings.Contains(text, want) {
		t.Errorf("the README does not say %q", want)
	}
	if bad := "or relative to the session cwd"; strings.Contains(text, bad) {
		t.Errorf("the README still says %q", bad)
	}
}

// Every summary of the verbs that manage the hook families names the builder guard, with the other families, and the
// summaries of the verbs that list the verbs of the engine name its verb.
func TestInstallHooksSummariesNameTheBuilderGuard(t *testing.T) {
	readme := readRepositoryFile(t, "README.md")
	overlay := overlaytest.ScriptText(t)
	sections := map[string]string{
		"README install-hooks":         docSection(t, readme, "overlay install-hooks\n", "overlay uninstall-hooks\n"),
		"README uninstall-hooks":       docSection(t, readme, "overlay uninstall-hooks\n", "overlay status-hooks\n"),
		"README status-hooks":          docSection(t, readme, "overlay status-hooks\n", "overlay doctor"),
		"README table install-hooks":   docSection(t, readme, "| `install-hooks` |", "| `uninstall-hooks` |"),
		"README table uninstall-hooks": docSection(t, readme, "| `uninstall-hooks` |", "| `status-hooks` |"),
		"README table status-hooks":    docSection(t, readme, "| `status-hooks` |", "| `doctor [--fix]` |"),
		"install-hooks summary":        docSection(t, overlay, `echo "install-hooks complete."`, "Run 'labdrian doctor'"),
		"uninstall-hooks summary":      docSection(t, overlay, `echo "uninstall-hooks complete."`, "Run 'labdrian doctor'"),
		"--help for install-hooks":     docSection(t, overlay, "  install-hooks                    Build + deploy", "  uninstall-hooks "),
		"--help for uninstall-hooks":   docSection(t, overlay, "  uninstall-hooks                  Remove our hook entries", "  status-hooks "),
		"--help for status-hooks":      docSection(t, overlay, "  status-hooks                     Read-only check", "  doctor "),
	}
	for name, text := range sections {
		if !strings.Contains(text, "builder guard") {
			t.Errorf("%s does not mention the builder guard", name)
		}
	}
	for _, name := range []string{"README install-hooks", "install-hooks summary", "--help for install-hooks"} {
		if text := sections[name]; !strings.Contains(text, "Agent") {
			t.Errorf("%s does not say the guard is wired into the Agent tool", name)
		}
	}
	for name, text := range map[string]string{
		"README roles verbs": docSection(t, readme, "overlay roles <verb>\n", "overlay review <verb>\n"),
		"--help for roles":   docSection(t, overlay, "  roles <verb>                     Forward reusable-role", "  review <verb> "),
	} {
		if !strings.Contains(text, "builder-guard") {
			t.Errorf("%s does not mention the verb builder-guard", name)
		}
	}
}

// A Goal written as the shaper's sentence says (its keys in order, version, project_id, goal_id and memory_directive
// copied verbatim from the output of 'workflow goal-base', L152) is accepted by goal.Parse, so are the two narrowed
// forms the sentence allows, and a document with any one key missing is refused.
func TestTheGoalTheShaperIsToldToWriteParses(t *testing.T) {
	workflowTestStateHome(t)
	base := runWorkflowTest([]string{"goal-base", "--feature", "sample-feature", "--project", "sample-project"}, t.TempDir())
	if base.code != 0 {
		t.Fatalf("goal-base: code=%d stderr=%q", base.code, base.stderr)
	}
	var printed map[string]json.RawMessage
	if err := json.Unmarshal([]byte(base.stdout), &printed); err != nil {
		t.Fatalf("goal-base printed %q, which is not JSON: %v", base.stdout, err)
	}
	var directive memoryscope.Directive
	if err := json.Unmarshal(printed["memory_directive"], &directive); err != nil || len(directive.Sources) == 0 {
		t.Fatalf("the printed memory_directive %s is not a directive with sources: %v", printed["memory_directive"], err)
	}
	marshal := func(d memoryscope.Directive) string {
		raw, err := json.Marshal(d)
		if err != nil {
			t.Fatal(err)
		}
		return string(raw)
	}
	firstSourceOnly := directive
	firstSourceOnly.Scope = "goal"
	firstSourceOnly.Sources = directive.Sources[:1]
	none := directive
	none.Scope = "none"
	none.Sources = []memoryscope.Source{}

	keys := []string{"version", "project_id", "goal_id", "objective", "scope", "constraints", "non_goals", "acceptance_criteria", "memory_directive", "runtime_scope", "delivery_boundary"}
	values := map[string]string{
		"objective":           `"sample objective"`,
		"scope":               `"sample scope"`,
		"constraints":         `["sample constraint"]`,
		"non_goals":           `["sample non-goal"]`,
		"acceptance_criteria": `["sample criterion"]`,
		"runtime_scope":       `"sample runtime scope"`,
		"delivery_boundary":   `"sample delivery boundary"`,
	}
	for _, key := range []string{"version", "project_id", "goal_id", "memory_directive"} {
		values[key] = string(printed[key])
	}
	document := func(skip, memoryDirective string) []byte {
		var parts []string
		for _, key := range keys {
			value := values[key]
			if key == "memory_directive" && memoryDirective != "" {
				value = memoryDirective
			}
			if key != skip {
				parts = append(parts, fmt.Sprintf("%q: %s", key, value))
			}
		}
		return []byte("{" + strings.Join(parts, ", ") + "}")
	}
	for name, memoryDirective := range map[string]string{"printed": "", "first source only, scope goal": marshal(firstSourceOnly), "scope none, no sources": marshal(none)} {
		if _, err := goal.Parse(document("", memoryDirective)); err != nil {
			t.Errorf("the goal with the %s directive is refused: %v", name, err)
		}
		for _, key := range keys {
			if _, err := goal.Parse(document(key, memoryDirective)); err == nil {
				t.Errorf("a goal with the %s directive and without %s is accepted", name, key)
			}
		}
	}
}

// The CHANGELOG entry says what changed for a user of an existing install: the new Agent entry, the verb, the rule the
// shaper and the document follow, the limits, and that status-hooks warns until install-hooks is run again.
func TestChangelogRecordsTheBuilderGuard(t *testing.T) {
	entry := docSection(t, readRepositoryFile(t, "CHANGELOG.md"), "- `labdrian roles builder-guard`", "\n- ")

	for _, want := range []string{
		"own-rdd T11",
		"PreToolUse",
		"Agent",
		"shaped: L<n>",
		"install-hooks",
		"uninstall-hooks",
		"status-hooks",
		"restart Claude Code",
		"speed bump",
	} {
		if !strings.Contains(entry, want) {
			t.Errorf("the CHANGELOG entry of the builder guard does not say %q", want)
		}
	}
}
