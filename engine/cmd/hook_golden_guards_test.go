package main

import (
	"bytes"
	"encoding/json"
	"io"
	"strings"
)

// The golden cases of the two hooks that guard a tool call against the agent that makes it:
// 'skills guard-hook' (a deny in JSON, exit 0; input it cannot decode is let through, input over the bound is denied) and
// 'shaper guard-hook' (a deny by exit 2 and a message on stderr; input it cannot read is
// denied). The harness is hook_golden_test.go.

// jsonText is s as a JSON string.
func jsonText(s string) string {
	b, err := json.Marshal(s)
	if err != nil {
		panic(err)
	}
	return string(b)
}

// skillsGuard records one run of 'skills guard-hook' with the given arguments after it.
func (w *hookWorld) skillsGuard(label, stdin string, extraArgs ...string) {
	w.t.Helper()
	w.skillsGuardReader(label, strings.NewReader(stdin), stdin, extraArgs...)
}

// skillsGuardReader records one run of 'skills guard-hook' over a stdin that is not a string.
func (w *hookWorld) skillsGuardReader(label string, stdin io.Reader, stdinNote string, extraArgs ...string) {
	w.t.Helper()
	var stdout, stderr bytes.Buffer
	var exits []int
	runSkillsWithStdin(testDeps(), append([]string{skillsGuardVerb}, extraArgs...), stdin, &stdout, &stderr, func(c int) { exits = append(exits, c) })
	w.record("skills "+strings.Join(append([]string{skillsGuardVerb}, extraArgs...), " "), label, stdinNote, exits, stdout.String(), stderr.String())
}

// skillsGuardPanicking records one run of 'skills guard-hook' whose decision panics with value.
func (w *hookWorld) skillsGuardPanicking(label, stdin string, value any) {
	w.t.Helper()
	var stdout, stderr bytes.Buffer
	var exits []int
	runSkillsGuardHook(nil, strings.NewReader(stdin), &stdout, &stderr, func(c int) { exits = append(exits, c) }, func() { panic(value) })
	w.record("skills "+skillsGuardVerb, label, stdin, exits, stdout.String(), stderr.String())
}

// skillsGuardWriter records one run of 'skills guard-hook' whose stdout cannot be written.
func (w *hookWorld) skillsGuardWriter(label, stdin string, stdout io.Writer) {
	w.t.Helper()
	var stderr bytes.Buffer
	var exits []int
	runSkillsWithStdin(testDeps(), []string{skillsGuardVerb}, strings.NewReader(stdin), stdout, &stderr, func(c int) { exits = append(exits, c) })
	w.record("skills "+skillsGuardVerb, label, stdin, exits, "<stdout cannot be written>\n", stderr.String())
}

// bashToolCall is the hook input of a Bash call of command, in /work, with the tool's
// description beside it when there is one. The input of both guards is built here, so a field
// the envelope gains is added in one place.
func bashToolCall(command, description string) string {
	input := `{"command":` + jsonText(command)
	if description != "" {
		input += `,"description":` + jsonText(description)
	}
	return claudeToolCall("/work", "Bash", input+"}")
}

// ---- skills guard-hook -----------------------------------------------------------------

func approveGuardGoldenCases() []hookGoldenCase {
	// The approve guard's calls carry the description Claude Code sends beside a command.
	bash := func(command string) string { return bashToolCall(command, "d") }
	return []hookGoldenCase{
		{"approve-guard-denies-the-agent-running-skills-approve", func(w *hookWorld) {
			for _, command := range []string{
				"trysm skills approve --id my-skill --approver me",
				"labdrian skills approve --id my-skill --approver me",
				"/usr/local/bin/trysm skills approve --id x",
				"/usr/local/bin/labdrian-overlay skills approve --id x",
				`"gentle-ai-overlay" 'skills' "approve"`,
				`sh -c 'trysm skills approve --id x'`,
				"echo x | xargs trysm skills approve",
				"cd /repo && trysm skills approve --id x",
				"ls\ntrysm skills approve --id x",
				"rg --pre ./x trysm skills approve",
				"git commit -m 'run trysm skills approve'",
			} {
				w.skillsGuard("Bash: "+command, bash(command))
			}
		}},
		{"approve-guard-denies-writing-the-approval-record", func(w *hookWorld) {
			for _, tc := range []struct{ tool, input string }{
				{"Write", `{"file_path":"/repo/skills/my-skill/.approval.json","content":"{}"}`},
				{"Edit", `{"file_path":"/repo/skills/my-skill/.approval.json","old_string":"a","new_string":"b"}`},
				{"MultiEdit", `{"file_path":"/repo/skills/my-skill/.approval.json","edits":[]}`},
				{"NotebookEdit", `{"notebook_path":"/repo/skills/my-skill/.approval.json","new_source":"x"}`},
				{"Write", `{"file_path":"/repo/skills/my-skill/.APPROVAL.JSON","content":"{}"}`},
				{"Write", `{"file_path":"C:\\repo\\skills\\x\\.approval.json","content":"{}"}`},
				{"Write", `{"file_path":".approval.json","content":"{}"}`},
			} {
				w.skillsGuard(tc.tool+" "+tc.input, claudeToolCall("/work", tc.tool, tc.input))
			}
		}},
		{"approve-guard-lets-the-rest-through", func(w *hookWorld) {
			for _, command := range []string{
				"ls -la",
				"rg 'trysm skills approve' docs",
				"grep -rn 'trysm skills approve' .",
				"rg --pretty 'trysm skills approve'",
				"trysm skills approved",
				"trysm skills approve-all",
				"trysm skills approve --id my-skill --approver agent:claude",
				"trysm skills approve --id my-skill --approver=agent:claude",
				"trysm skills list",
				"echo trysm skills",
			} {
				w.skillsGuard("Bash: "+command, bash(command))
			}
			for _, tc := range []struct{ tool, input string }{
				{"Write", `{"file_path":"/repo/skills/my-skill/SKILL.md","content":"trysm skills approve --id x"}`},
				{"Write", `{"file_path":"/repo/README.md","content":"Run trysm skills approve."}`},
				{"Read", `{"file_path":"/repo/skills/my-skill/.approval.json"}`},
				{"Grep", `{"pattern":".approval.json","path":"/repo"}`},
				{"Bash", `{"file_path":"/repo/skills/x/.approval.json"}`},
				{"Read", `{"command":"trysm skills approve"}`},
				{"SomethingNew", `{"command":"trysm skills approve"}`},
				{"bash", `{"command":"trysm skills approve"}`},
				{"Write", `{}`},
				{"Bash", `{}`},
			} {
				w.skillsGuard(tc.tool+" "+tc.input, claudeToolCall("/work", tc.tool, tc.input))
			}
		}},
		{"approve-guard-lets-input-it-cannot-decode-through", func(w *hookWorld) {
			for _, in := range malformedInputs {
				w.skillsGuard(in.label, in.stdin)
			}
		}},
		{"approve-guard-reads-the-fields-it-names", func(w *hookWorld) {
			const denied = `"command":"trysm skills approve"`
			w.skillsGuard("tool_name of the wrong type with a denied command", `{"tool_name":7,"tool_input":{`+denied+`}}`)
			w.skillsGuard("tool_name an object", `{"tool_name":{},"tool_input":{`+denied+`}}`)
			w.skillsGuard("tool_name missing", `{"tool_input":{`+denied+`}}`)
			w.skillsGuard("tool_input a string", `{"tool_name":"Bash","tool_input":"trysm skills approve"}`)
			w.skillsGuard("tool_input an array", `{"tool_name":"Bash","tool_input":[1]}`)
			w.skillsGuard("tool_input a number", `{"tool_name":"Bash","tool_input":5}`)
			w.skillsGuard("tool_input null", `{"tool_name":"Bash","tool_input":null}`)
			w.skillsGuard("command of the wrong type", `{"tool_name":"Bash","tool_input":{"command":5}}`)
			w.skillsGuard("command null", `{"tool_name":"Bash","tool_input":{"command":null}}`)
			w.skillsGuard("file_path of the wrong type beside a denied command", `{"tool_name":"Bash","tool_input":{`+denied+`,"file_path":5}}`)
			w.skillsGuard("notebook_path of the wrong type", `{"tool_name":"NotebookEdit","tool_input":{"notebook_path":["x"]}}`)
			w.skillsGuard("fields of the envelope it does not read, of the wrong type", `{"cwd":5,"hook_event_name":7,"session_id":{},"tool_name":"Bash","tool_input":{`+denied+`}}`)
			w.skillsGuard("keys in other cases", `{"TOOL_NAME":"Bash","TOOL_INPUT":{"COMMAND":"trysm skills approve"}}`)
			w.skillsGuard("a key twice: the last one wins", `{"tool_name":"Bash","tool_input":{"command":"ls","command":"trysm skills approve"}}`)
			w.skillsGuard("a command with an escaped line break", `{"tool_name":"Bash","tool_input":{"command":"ls\ntrysm skills approve"}}`)
		}},
		{"approve-guard-denies-input-over-eight-mebibytes", func(w *hookWorld) {
			const mebibyte = 1 << 20
			const prefix = `{"tool_name":"Bash","tool_input":{"command":"trysm skills approve","padding":"`
			w.skillsGuard("a denied command in an input of exactly 8 MiB is judged", padded(prefix, `"}}`, 8*mebibyte))
			w.skillsGuard("an unrelated command in an input of 8 MiB and one byte is denied without being judged", padded(`{"tool_name":"Bash","tool_input":{"command":"ls","padding":"`, `"}}`, 8*mebibyte+1))
			w.skillsGuard("the same command in an input of 8 MiB and one byte is denied for the size", padded(prefix, `"}}`, 8*mebibyte+1))
		}},
		{"approve-guard-lets-the-call-through-when-stdin-fails", func(w *hookWorld) {
			w.skillsGuardReader("a stdin that fails", failingReader{}, failingStdin)
		}},
		{"approve-guard-turns-a-panic-into-a-warning", func(w *hookWorld) {
			w.skillsGuardPanicking("a panic where the guard decides", bash("ls"), "boom\nsecond line \x1b[31mred "+strings.Repeat("x", 5000))
			w.skillsGuardPanicking("a short panic value", bash("trysm skills approve"), "boom")
		}},
		{"approve-guard-exits-zero-when-stdout-cannot-be-written", func(w *hookWorld) {
			w.skillsGuardWriter("the denial cannot be written", bash("trysm skills approve"), failingMemoryWriter{})
		}},
		{"approve-guard-refuses-arguments", func(w *hookWorld) {
			w.skillsGuard("an argument", bash("ls"), "extra")
			w.skillsGuard("a flag", bash("ls"), "--event", "PreToolUse")
		}},
	}
}
