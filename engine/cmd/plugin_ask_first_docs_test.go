package main

// What the plugin's ask-first hook does, as README.md and docs/reference.md say it (trysm-ask-first-3).

import (
	"strings"
	"testing"
)

func TestTheDocsSayThePluginAddsTheAskFirstRule(t *testing.T) {
	readme := flatText(readRepositoryFile(t, "README.md"))
	reference := flatText(readRepositoryFile(t, "docs/reference.md"))
	for _, c := range []struct{ where, text, sentence string }{
		{"README.md (what it does)", readme, "**Asks before it writes code.** At the start of each session it adds one rule: before writing code the agent reads the repository, and when something that changes the result is still undefined, it asks and waits."},
		{"README.md (what it does not do)", readme, "What it does not do: it adds no other rule to your sessions, so how the agent talks comes from playbook and your own `CLAUDE.md`."},
		{"docs/reference.md (the hook)", reference, "Another SessionStart hook runs no engine: it prints `hooks/ask-first.md`, which Claude Code adds to the session when it starts, resumes, is cleared or is compacted."},
		{"docs/reference.md (its source)", reference, "The file is the ask-first line of instructions/owner-rules.md; the generator fails unless that file holds exactly one such line."},
	} {
		if !strings.Contains(c.text, c.sentence) {
			t.Errorf("%s does not say: %s", c.where, c.sentence)
		}
	}
}
