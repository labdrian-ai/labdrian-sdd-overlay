package main

// The documentation of the builder guard (own-rdd T11f, S14 h and i): the usage text of the engine, the README, the
// wrapper's install-hooks and uninstall-hooks summaries and help, the table of verbs, the role files and the
// CHANGELOG. Like the documentation tests of the approve guard and the review stop-hook, they pin what a user must be
// told: what the guard denies and why, what it cites, that it is a speed bump and not a boundary, that install-hooks must be re-run and Claude Code restarted, and that no hook family is left out of the
// summaries of the verbs that manage them.

import (
	"bytes"
	"strings"
	"testing"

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
		"--plugin is how the plugin's hook runs it",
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
	readme := strings.Join(strings.Fields(readRepositoryFile(t, "docs/reference.md")), " ")
	wrapper := strings.Join(strings.Fields(readRepositoryFile(t, "bin/lib/usage.sh")), " ")
	for _, doc := range []struct{ name, text, want string }{
		{"the engine usage of the builder guard", docSection(t, engine, "engine roles builder-guard", "engine memory plan --profile"), "The launch is not held to a workflow."},
		{"the README section of the builder guard", docSection(t, readme, "engine roles builder-guard", "overlay --help"), "The launch is not held to a workflow."},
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
	section := docSection(t, readRepositoryFile(t, "docs/reference.md"), "engine roles builder-guard\n", "overlay --help\n")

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
		"with --plugin: they then judge only the plugin's own",
	} {
		if !strings.Contains(section, want) {
			t.Errorf("the README section of the builder guard does not say %q", want)
		}
	}
}

// The README says a relative path is resolved from the root of the worktree, not from the session cwd (own-rdd S22 c).
func TestDocsSayARelativeSpecIsRelativeToTheRootOfTheWorktree(t *testing.T) {
	text := normalizeDocText(readRepositoryFile(t, "docs/reference.md"))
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
	readme := readRepositoryFile(t, "docs/reference.md")
	table := readRepositoryFile(t, "docs/development.md")
	overlay := overlaytest.ScriptText(t)
	sections := map[string]string{
		"README install-hooks":         docSection(t, readme, "overlay install-hooks\n", "overlay uninstall-hooks\n"),
		"README uninstall-hooks":       docSection(t, readme, "overlay uninstall-hooks\n", "overlay status-hooks\n"),
		"README status-hooks":          docSection(t, readme, "overlay status-hooks\n", "overlay doctor"),
		"README table install-hooks":   docSection(t, table, "| `install-hooks` |", "| `uninstall-hooks` |"),
		"README table uninstall-hooks": docSection(t, table, "| `uninstall-hooks` |", "| `status-hooks` |"),
		"README table status-hooks":    docSection(t, table, "| `status-hooks` |", "| `doctor [--fix]` |"),
		"install-hooks summary":        docSection(t, overlay, `echo "install-hooks complete."`, "Run '$BRAND_NAME doctor'"),
		"uninstall-hooks summary":      docSection(t, overlay, `echo "uninstall-hooks complete."`, "Run '$BRAND_NAME doctor'"),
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

// The CHANGELOG entry says what changed for a user of an existing install: the new Agent entry, the verb, the rule the
// citation follows, the limits, and that status-hooks warns until install-hooks is run again.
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
