package main

// The user documents of `review launch` (own-rdd T8c, S9 d and e): the engine usage, the help of the wrapper, the README
// entry and the header comment of review.go. A fragment is written on one line with no code marks, because the texts are compared after normalizeDocText.

import (
	"bytes"
	"os"
	"strings"
	"testing"
)

// launchFacts are what every help of the verb says, in the words they share.
var launchFacts = []string{
	"the one verb that starts a reviewer, on Claude Code with no tool",
	"--strict-mcp-config",
	"--runtime must be claude.",
	"its stdin the lean preamble (the JSON Schema of the reply; no agent file is read)",
	"## Frozen context",
	"git diff --no-renames -U3",
	"over the 150000-byte limit of one launch",
	"does not name the full base, the full head, the diff_sha256 and the worktree path of the binding",
	"names claude and repeats what it printed on stderr",
}

func TestUsageDocumentsReviewLaunch(t *testing.T) {
	var out bytes.Buffer
	usage(&out)
	section := docSection(t, out.String(), "  engine review launch", "  engine review stop-hook")

	for _, want := range append([]string{
		"engine review launch --runtime claude --feature <name> --base <rev> --head <rev> --rows <id,id> --model <model> [--cwd <repo>]",
		"exit 0 stored, 2 reply refused, 1 usage error or any other failure",
	}, launchFacts...) {
		if !strings.Contains(section, want) {
			t.Errorf("the engine usage of review launch does not say %q", want)
		}
	}
	if text := normalizeDocText(out.String()); strings.Contains(text, "No verb launches an agent or dispatches work") {
		t.Errorf("the engine usage still says that no verb launches an agent")
	}
}

func TestWrapperUsageOfReviewLaunchSaysWhatTheEngineUsageSays(t *testing.T) {
	section := docSection(t, readRepositoryFile(t, "bin/lib/usage.sh"), "                                   launch --runtime", "                                   stop-hook\n")

	for _, want := range append([]string{
		"launch --runtime claude --feature NAME --base REV --head REV --rows ID,ID --model MODEL [--cwd REPO]",
		"(exit 0 stored, 2 reply refused, 1 usage error or any other failure)",
	}, launchFacts...) {
		if !strings.Contains(section, want) {
			t.Errorf("bin/lib/usage.sh does not say %q about review launch", want)
		}
	}
	if text := normalizeDocText(readRepositoryFile(t, "bin/lib/usage.sh")); strings.Contains(text, "No verb launches an agent or dispatches work.") {
		t.Errorf("bin/lib/usage.sh still says that no verb launches an agent")
	}
}

func TestReadmeDocumentsReviewLaunch(t *testing.T) {
	readme := readRepositoryFile(t, "docs/reference.md")
	section := docSection(t, readme, "    launch --runtime", "    stop-hook\n")

	for _, want := range append([]string{
		"launch --runtime claude --feature <name> --base <rev> --head <rev> --rows <id,id> --model <model> [--cwd <repo>]",
		"Exit 0 stored, 2 reply refused, 1 usage error or any other failure",
	}, launchFacts...) {
		if !strings.Contains(section, want) {
			t.Errorf("the README entry of review launch does not say %q", want)
		}
	}
	intro := docSection(t, readme, "overlay review <verb>\n", "    bind   --base")
	if !strings.Contains(intro, "launch is the one verb that starts a reviewer, on Claude Code with no tool") || strings.Contains(intro, "No verb launches an agent or dispatches work") {
		t.Errorf("the README intro of review <verb> does not name launch as the one verb that starts a reviewer: %q", intro)
	}
}

func TestReviewHeaderCommentNamesLaunch(t *testing.T) {
	data, err := os.ReadFile("review.go")
	if err != nil {
		t.Fatal(err)
	}
	header := normalizeDocText(strings.ReplaceAll(strings.SplitN(string(data), "\nimport (", 2)[0], "\n//", "\n"))
	for _, want := range []string{"'review launch --runtime claude", "launch is the one verb that starts a reviewer, on Claude Code with no tool"} {
		if !strings.Contains(header, want) {
			t.Errorf("the header comment of review.go does not say %q", want)
		}
	}
	if strings.Contains(header, "No verb launches an agent") {
		t.Errorf("the header comment of review.go still says that no verb launches an agent")
	}
}
