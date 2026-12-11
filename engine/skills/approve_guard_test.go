package skills

import (
	"strings"
	"testing"
)

// The guard decides on a call: the name of the tool, the command of a shell tool and the paths of
// the file tools. How a hook input is read is engine/hookwire's, so these tests build the call
// itself, with the field a tool uses for its path.

// bashCall is a call of the shell tool with the command.
func bashCall(command string) ApproveGuardCall {
	return ApproveGuardCall{Tool: "Bash", Command: command}
}

// fileCall is a call of a file tool with the path in the field the tool uses for it.
func fileCall(tool, field, path string) ApproveGuardCall {
	call := ApproveGuardCall{Tool: tool}
	switch field {
	case "file_path":
		call.FilePath = path
	case "notebook_path":
		call.NotebookPath = path
	default:
		panic("test bug: no such path field " + field)
	}
	return call
}

// ---- the command rule --------------------------------------------------------

// Every entry point a session would use, however it is spelled, is denied when
// it is followed by "skills approve".
func TestApproveGuardCommand_DeniesTheApproveVerbThroughEveryEntryPoint(t *testing.T) {
	const verb = "skills approve --id my-skill --approver alice"
	for name, command := range map[string]string{
		"trysm":                           "trysm " + verb,
		"its former name":                 "labdrian " + verb,
		"its former script name":          "labdrian-overlay " + verb,
		"the former script path":          "./bin/labdrian-overlay " + verb,
		"gentle-ai-overlay":               "gentle-ai-overlay " + verb,
		"absolute path":                   "/home/u/.claude/bin/gentle-ai-overlay " + verb,
		"tilde path":                      "~/.claude/bin/gentle-ai-overlay " + verb,
		"relative path":                   "./bin/trysm " + verb,
		"repo-relative path":              "bin/trysm " + verb,
		"quoted variable path":            `"$HOME/.claude/bin/gentle-ai-overlay" ` + verb,
		"braced variable path":            "${HOME}/.claude/bin/gentle-ai-overlay " + verb,
		"no arguments":                    "trysm skills approve",
		"extra spaces":                    "trysm    skills   approve --id x",
		"tabs":                            "trysm\tskills\t\tapprove --id x",
		"line continuation":               "trysm skills \\\n  approve --id x",
		"after cd and &&":                 "cd repo && trysm " + verb,
		"after cd and ;":                  "cd repo; trysm " + verb,
		"after &&, no spaces":             "cd repo&&trysm " + verb,
		"after ||":                        "false || trysm " + verb,
		"after a pipe":                    "yes | trysm " + verb,
		"on the second line":              "cd repo\ntrysm " + verb,
		"inside sh -c, single quotes":     "sh -c 'trysm " + verb + "'",
		"inside bash -lc, double quotes":  `bash -lc "gentle-ai-overlay ` + verb + `"`,
		"inside a subshell":               "(trysm " + verb + ")",
		"inside a command substitution":   "out=$(trysm " + verb + ")",
		"inside a backtick substitution":  "out=`trysm " + verb + "`",
		"inside a brace group":            "{ trysm " + verb + "; }",
		"after an env assignment":         "FOO=1 trysm " + verb,
		"after env":                       "env trysm " + verb,
		"after sudo":                      "sudo -u root trysm " + verb,
		"after time":                      "time trysm " + verb,
		"as an xargs argument":            "echo my-skill | xargs trysm " + verb,
		"quoted words":                    `trysm "skills" 'approve' --id x`,
		"quotes inside a word":            `try""sm sk''ills approve --id x`,
		"backslash-escaped entry point":   `\trysm ` + verb,
		"after a reader in the same line": "rg -n foo docs && trysm " + verb,
		"after a reader and a semicolon":  "rg foo; trysm " + verb,
		"as the rg preprocessor":          "rg --pre 'trysm " + verb + "' pattern file",
	} {
		t.Run(name, func(t *testing.T) {
			if !ApproveGuardCommandMatches(command) {
				t.Errorf("command %q was not matched", command)
			}
		})
	}
}

// Nothing but the approve verb is denied: the other skills verbs, reading the
// record, and text that names the words without an entry point in front.
func TestApproveGuardCommand_AllowsEverythingElse(t *testing.T) {
	for name, command := range map[string]string{
		"empty":                       "",
		"another skills verb":         "trysm skills validate --source-root skills",
		"skills add":                  "trysm skills add my-skill",
		"skills lint":                 "gentle-ai-overlay skills lint draft/SKILL.md",
		"project verb":                "trysm skills project-register --candidate x",
		"skills with no verb":         "trysm skills",
		"the guard hook itself":       "gentle-ai-overlay skills guard-hook",
		"a verb that only starts so":  "trysm skills approved",
		"a longer verb":               "trysm skills approve-all",
		"another trysm verb":          "trysm install-hooks",
		"approve as another verb":     "trysm reviewer approve",
		"reading the record":          "bat skills/my-skill/.approval.json",
		"reading the record with cat": "cat skills/my-skill/.approval.json",
		"words without an entry":      "rg -n 'skills approve' engine docs",
		"echo of the words alone":     "echo skills approve",
		"a commit message":            `git commit -m "docs: describe skills approve"`,
		"an unrelated entry point":    "mytool skills approve --id x",
		"a lookalike entry point":     "trysm-x skills approve --id x",
		"a prefixed lookalike":        "not-trysm skills approve --id x",
		"approve without skills":      "trysm approve --id x",
		"order reversed":              "trysm approve skills",
		"skills on another line":      "trysm\nskills approve --id x",
		"approve on another line":     "trysm skills\napprove --id x",
		"ls":                          "ls -la",
		// A search pattern or a grep needle is text, not an invocation.
		"rg for the whole invocation":    "rg -n 'trysm skills approve' README.md docs",
		"rg with the path first":         "rg 'gentle-ai-overlay skills approve --id' engine",
		"grep for the invocation":        `grep -rn "trysm skills approve" .`,
		"egrep for the invocation":       "egrep 'trysm skills approve|other' docs",
		"fgrep for the invocation":       "fgrep 'trysm skills approve' README.md",
		"rg after an env assignment":     "LC_ALL=C rg 'trysm skills approve' docs",
		"rg with a path prefix":          "/usr/bin/rg 'trysm skills approve' docs",
		"rg at the end of a pipeline":    "cat notes.txt | rg 'trysm skills approve'",
		"rg between other commands":      "cd repo && rg 'trysm skills approve' docs | head -5",
		"rg on a later line":             "cd repo\nrg 'trysm skills approve' docs",
		"rg with another flag before it": "rg --no-heading -n 'trysm skills approve' docs",
		// Flags that merely start with the letters of a command-running flag are
		// not command-running flags: --pretty is a real rg output mode, and
		// --pre-glob only narrows the files a --pre command sees.
		"rg with --pretty":                   "rg --pretty 'trysm skills approve' docs",
		"rg with --pre-glob":                 "rg --pre-glob '*.md' 'trysm skills approve' docs",
		"rg with --pre-glob and a value":     "rg --pre-glob=*.md 'trysm skills approve' docs",
		"rg with --no-pre":                   "rg --no-pre 'trysm skills approve' docs",
		"rg with --hostname-bin-like prefix": "rg --hostname-binary 'trysm skills approve' docs",
	} {
		t.Run(name, func(t *testing.T) {
			if ApproveGuardCommandMatches(command) {
				t.Errorf("command %q was matched, want it allowed", command)
			}
		})
	}
}

// A reader that is handed a program to run is not only reading: rg runs the
// program named by --pre (once per file) and by --hostname-bin. Each spelling of
// those two flags takes the segment out of the reader exemption, so the
// invocation text inside it is judged like any other segment's.
func TestApproveGuardCommand_ACommandRunningReaderFlagIsNotExempt(t *testing.T) {
	const needle = "trysm skills approve"
	for name, command := range map[string]string{
		"--pre with a separate value":          "rg --pre ./prep.sh '" + needle + "' docs",
		"--pre=value":                          "rg --pre=./prep.sh '" + needle + "' docs",
		"--pre after the pattern":              "rg '" + needle + "' docs --pre ./prep.sh",
		"--pre with a quoted flag":             `rg "--pre=./prep.sh" '` + needle + `' docs`,
		"--hostname-bin with a separate value": "rg --hostname-bin ./host.sh '" + needle + "' docs",
		"--hostname-bin=value":                 "rg --hostname-bin=./host.sh '" + needle + "' docs",
		"--pre on a path-prefixed rg":          "/usr/bin/rg --pre=./prep.sh '" + needle + "' docs",
	} {
		t.Run(name, func(t *testing.T) {
			if !ApproveGuardCommandMatches(command) {
				t.Errorf("command %q was exempt as a plain search, want it judged as an invocation", command)
			}
		})
	}
}

// The rule matches the command text, not what the command does, so it errs on
// the side of denying text that names an invocation. These cases are pinned so
// that widening or narrowing the rule is a decision, not an accident. Each is
// reworded by leaving out the entry point in front of "skills approve".
func TestApproveGuardCommand_DocumentedFalseDenies(t *testing.T) {
	for name, command := range map[string]string{
		"echo of the invocation":   `echo "trysm skills approve --id x"`,
		"printf of the invocation": `printf '%s\n' "run: trysm skills approve"`,
		"a commit message":         `git commit -m "docs: run trysm skills approve first"`,
		"a heredoc body line": "git commit -F - <<'EOF'\n" +
			"docs: explain approval\n" +
			"\n" +
			"trysm skills approve --id x --approver you\n" +
			"EOF",
		"a pull request body": `gh pr create --body "Then run trysm skills approve --id x."`,
		"a quoted pipe in rg": `rg 'a|trysm skills approve' docs`,
	} {
		t.Run(name, func(t *testing.T) {
			if !ApproveGuardCommandMatches(command) {
				t.Errorf("command %q was not matched: if the rule now allows it, update the documented false denies", command)
			}
		})
	}
}

// The rule is not a shell parser. These bypasses are known, pinned so the claim
// "a speed bump, not a security boundary" stays checkable, and are named in the
// deny reason and the documentation.
func TestApproveGuardCommand_KnownBypasses(t *testing.T) {
	for name, command := range map[string]string{
		"an alias under another name": "myalias skills approve --id x",
		"variable indirection":        "X=trysm; $X skills approve --id x",
		"a script written to a file":  "sh ./approve-it.sh",
		"an encoded command":          "echo dHJ5c20gc2tpbGxzIGFwcHJvdmU= | base64 -d | sh",
		"a computed argument":         `trysm skills "$(echo appr)ove" --id x`,
		"go run from the engine":      "cd engine && go run ./cmd skills approve --id x",
		// A reader's own segment is exempt, so text it prints can still reach a shell.
		"a reader feeding a shell": "rg -o 'trysm skills approve.*' plan.md | sh",
	} {
		t.Run(name, func(t *testing.T) {
			if ApproveGuardCommandMatches(command) {
				t.Errorf("command %q was matched: if the rule now catches it, update the documented bypasses", command)
			}
		})
	}
}

// ---- the agent label ---------------------------------------------------------------

// An invocation whose approver label starts with "agent:" is allowed, in every
// spelling of the flag and of the value (skills-approval-gate-1, -2).
func TestApproveGuardCommand_AllowsAnAgentLabel(t *testing.T) {
	for name, command := range map[string]string{
		"separate value":                     "trysm skills approve --id my-skill --approver agent:claude",
		"flag after the id":                  "trysm skills approve --approver agent:claude --id my-skill",
		"equals form":                        "trysm skills approve --id my-skill --approver=agent:claude",
		"double quoted value":                `trysm skills approve --id my-skill --approver "agent:claude"`,
		"single quoted value":                "trysm skills approve --id my-skill --approver 'agent:claude'",
		"quoted equals form":                 `trysm skills approve --id my-skill "--approver=agent:claude"`,
		"after cd and &&":                    "cd repo && trysm skills approve --id my-skill --approver agent:claude",
		"inside sh -c":                       "sh -c 'trysm skills approve --id my-skill --approver agent:claude'",
		"double quoted in sh -c":             `sh -c 'trysm skills approve --id my-skill --approver "agent:claude"'`,
		"single quoted in bash -lc":          `bash -lc "trysm skills approve --id my-skill --approver 'agent:claude'"`,
		"a path entry point":                 "~/.claude/bin/gentle-ai-overlay skills approve --id x --approver agent:claude",
		"more flags after":                   "trysm skills approve --id x --approver agent:claude --source-root skills",
		"the bare prefix":                    "trysm skills approve --id x --approver agent:",
		"two agent labels":                   "trysm skills approve --id x --approver agent:a --approver agent:b",
		"followed by another verb":           "trysm skills approve --id x --approver agent:claude && trysm skills validate",
		"in a loop over two skills":          "for i in a b; do trysm skills approve --id $i --approver agent:claude; done",
		"a double quoted label with a space": `trysm skills approve --id x --approver "agent:claude sonnet"`,
		"a single quoted label with a space": "trysm skills approve --id x --approver 'agent:claude sonnet'",
		"a label with two spaces":            `trysm skills approve --id x --approver "agent:claude code review" --source-root skills`,
		"a spaced label in the equals form":  `trysm skills approve --id x --approver="agent:claude sonnet"`,
		"a spaced label in sh -c":            `sh -c 'trysm skills approve --id x --approver "agent:claude sonnet"'`,
		"a spaced label at the end in sh -c": `sh -c 'trysm skills approve --id x --source-root s --approver "agent:claude sonnet"'`,
		"a spaced label in bash -lc":         `bash -lc "trysm skills approve --id x --approver 'agent:claude sonnet'"`,
		// The CLI trims the label before it records it, so this one is recorded as "agent:claude".
		"a label that opens with a space": `trysm skills approve --id x --approver " agent:claude"`,
		"two spaced labels":               `trysm skills approve --id x --approver "agent:a b" --approver "agent:c d"`,
	} {
		t.Run(name, func(t *testing.T) {
			if ApproveGuardCommandMatches(command) {
				t.Errorf("command %q was denied, want it allowed", command)
			}
		})
	}
}

// Every other label, a missing one, and "agent:" outside the --approver value
// stay denied.
func TestApproveGuardCommand_DeniesEveryLabelThatIsNotAnAgentOne(t *testing.T) {
	for name, command := range map[string]string{
		"a human label":                             "trysm skills approve --id x --approver labdrian",
		"no approver":                               "trysm skills approve --id x",
		"approver without a value":                  "trysm skills approve --id x --approver",
		"empty equals value":                        "trysm skills approve --id x --approver=",
		"prefix not at the start":                   "trysm skills approve --id x --approver my-agent:claude",
		"upper case prefix":                         "trysm skills approve --id x --approver Agent:claude",
		"prefix without the colon":                  "trysm skills approve --id x --approver agent",
		"agent in the id":                           "trysm skills approve --id agent:x --approver alice",
		"agent in the source root":                  "trysm skills approve --id x --source-root agent:s --approver alice",
		"agent as a lone word":                      "trysm skills approve --id x agent:claude --approver alice",
		"agent in another flag":                     "trysm skills approve --id x --registry agent:r",
		"a human label after an agent":              "trysm skills approve --id x --approver agent:claude --approver alice",
		"an agent label after a human":              "trysm skills approve --id x --approver alice --approver agent:claude",
		"a human equals after an agent":             "trysm skills approve --id x --approver agent:claude --approver=alice",
		"an agent label in the next cmd":            "trysm skills approve --id x; echo --approver agent:claude",
		"two invocations, one human":                "trysm skills approve --id a --approver agent:c && trysm skills approve --id b --approver alice",
		"a flag that only starts so":                "trysm skills approve --id x --approvers agent:claude",
		"a backslash before the prefix":             `trysm skills approve --id x --approver '\agent:claude'`,
		"a backslash in double quotes":              `trysm skills approve --id x --approver "\agent:claude"`,
		"a stray quote in the label":                `trysm skills approve --id x --approver "'agent:claude"`,
		"a split quoted flag, human":                `trysm skills approve --id x --approver agent:c --appr''over alice`,
		"a quoted semicolon hides one":              `trysm skills approve --id x --approver agent:c --manifest "m;n" --approver alice`,
		"a quoted paren hides one":                  `trysm skills approve --id x --approver agent:c --manifest "a(b" --approver=alice`,
		"a quoted newline hides one":                "trysm skills approve --id x --approver agent:c --manifest \"m\rn\" --approver alice",
		"a backslash in the equals form":            `trysm skills approve --id x --approver=\agent:claude`,
		"the label before the verb":                 "--approver agent:claude trysm skills approve --id x",
		"a spaced label that is not an agent one":   `trysm skills approve --id x --approver "alice agent:claude"`,
		"a spaced agent label, then a human one":    `trysm skills approve --id x --approver "agent:a b" --approver alice`,
		"a human label, then a spaced agent one":    `trysm skills approve --id x --approver alice --approver "agent:a b"`,
		"a spaced agent label, then a spaced human": `trysm skills approve --id x --approver "agent:a b" --approver "alice c"`,
		// A quote the outer shell makes by expansion ($q) closes the label early for the inner shell, which then
		// runs the second --approver; the guard reads the words up to the next quote, so it must not skip a flag.
		"a flag hidden by an expanded quote": `q="'" && bash -lc "trysm skills approve --id x --approver 'agent:a b$q --approver alice --source-root 's'"`,
		"a human flag inside a spaced label": `trysm skills approve --id x --approver "agent:a --approver alice b"`,
		"a human equals flag in a label":     `trysm skills approve --id x --approver "agent:a b --approver=alice c"`,
		"a split flag inside a spaced label": `trysm skills approve --id x --approver "agent:a --appr''over alice b"`,
		// The closing word may carry the flag too: the quote it holds is the one the inner shell sees as the label's
		// end only because an expansion made it, so a label read from text that holds a $ is not read.
		"a flag in the closing word":           `q="'" && bash -lc "trysm skills approve --id x --approver 'agent:a b$q --approver'$q alice 'c'"`,
		"an expansion in a spaced label":       `trysm skills approve --id x --approver "agent:$USER sonnet"`,
		"an expansion in the closing word":     `trysm skills approve --id x --approver "agent:claude $USER"`,
		"an expansion after the closing quote": `trysm skills approve --id x --approver "agent:claude sonnet"$x`,
		"a spaced label that never closes":     `trysm skills approve --id x --approver "agent:claude sonnet`,
		"a spaced label with a quote inside":   `trysm skills approve --id x --approver "agent:claude 'sonnet'"`,
	} {
		t.Run(name, func(t *testing.T) {
			if !ApproveGuardCommandMatches(command) {
				t.Errorf("command %q was allowed, want it denied", command)
			}
		})
	}
}

// The denial gives the agent the form it may run and still gives the human their command.
func TestDecideApproveGuard_TheBashReasonGivesTheAgentFormAndTheHumanCommand(t *testing.T) {
	v := DecideApproveGuard(bashCall("trysm skills approve --id my-skill --approver alice"))
	if !v.Deny {
		t.Fatalf("verdict = %+v, want a denial", v)
	}
	for _, want := range []string{
		"trysm skills approve --id <id> --approver agent:<name>",
		"trysm skills approve --id <id> --approver <name>",
		"after reading every file of the skill",
	} {
		if !strings.Contains(v.Reason, want) {
			t.Errorf("reason %q does not contain %q", v.Reason, want)
		}
	}
	if allowed := DecideApproveGuard(bashCall("trysm skills approve --id my-skill --approver agent:claude")); allowed.Deny {
		t.Errorf("an agent label was denied: %+v", allowed)
	}
}

// ---- the record path rule ------------------------------------------------------

func TestApproveGuardRecordPath(t *testing.T) {
	for p, want := range map[string]bool{
		"skills/my-skill/.approval.json":            true,
		"/repo/skills/my-skill/.approval.json":      true,
		".approval.json":                            true,
		"/x/.APPROVAL.JSON":                         true,
		"/x/skills/y/.approval.json/":               true,
		`C:\repo\skills\my-skill\.approval.json`:    true,
		"":                                          false,
		"skills/my-skill/SKILL.md":                  false,
		"skills/my-skill/.approval.json.bak":        false,
		"skills/my-skill/approval.json":             false,
		"skills/my-skill/notes.approval.json":       false,
		"skills/.approval.json/child.md":            false,
		"skills/my-skill/references/.approval.json": true,
	} {
		if got := ApproveGuardRecordPathMatches(p); got != want {
			t.Errorf("ApproveGuardRecordPathMatches(%q) = %v, want %v", p, got, want)
		}
	}
	if ApprovalRecordName != ".approval.json" {
		t.Fatalf("test bug: ApprovalRecordName = %q; update the table above", ApprovalRecordName)
	}
}

func TestApproveGuardFileToolsAreTheFourEditTools(t *testing.T) {
	want := []string{"Write", "Edit", "MultiEdit", "NotebookEdit"}
	got := ApproveGuardFileTools()
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("ApproveGuardFileTools() = %v, want %v", got, want)
	}
	got[0] = "Changed"
	if ApproveGuardFileTools()[0] != "Write" {
		t.Error("ApproveGuardFileTools returned the list it decides from; a caller could change the guard")
	}
}

// ---- the decision ---------------------------------------------------------------

func TestDecideApproveGuard_DeniesTheApproveVerbInABashCall(t *testing.T) {
	v := DecideApproveGuard(bashCall("cd repo && trysm skills approve --id my-skill --approver alice"))
	if !v.Deny {
		t.Fatalf("verdict = %+v, want a denial", v)
	}
	for _, want := range []string{
		"skills approve",
		"human",
		"trysm skills approve --id <id> --approver <name>",
		"speed bump",
		"not a security boundary",
		"bypass",
	} {
		if !strings.Contains(v.Reason, want) {
			t.Errorf("reason %q does not contain %q", v.Reason, want)
		}
	}
	if strings.ContainsAny(v.Reason, "\n\r") {
		t.Errorf("reason %q must be a single line", v.Reason)
	}
}

func TestDecideApproveGuard_DeniesWritingTheRecordWithAnyFileTool(t *testing.T) {
	for _, tc := range []struct {
		tool  string
		field string
	}{
		{"Write", "file_path"},
		{"Edit", "file_path"},
		{"MultiEdit", "file_path"},
		{"NotebookEdit", "notebook_path"},
	} {
		t.Run(tc.tool, func(t *testing.T) {
			v := DecideApproveGuard(fileCall(tc.tool, tc.field, "/repo/skills/my-skill/.approval.json"))
			if !v.Deny {
				t.Fatalf("verdict = %+v, want a denial", v)
			}
			for _, want := range []string{
				".approval.json",
				"human",
				"trysm skills approve --id <id> --approver <name>",
				"speed bump",
				"not a security boundary",
			} {
				if !strings.Contains(v.Reason, want) {
					t.Errorf("reason %q does not contain %q", v.Reason, want)
				}
			}
		})
	}
}

// Either path of a file tool names the record, whatever the tool.
func TestDecideApproveGuard_ReadsBothPathsOfAFileTool(t *testing.T) {
	record := "/repo/skills/x/.approval.json"
	for name, call := range map[string]ApproveGuardCall{
		"the file path":     {Tool: "Write", FilePath: record},
		"the notebook path": {Tool: "Write", NotebookPath: record},
		"the notebook path beside a harmless file path": {Tool: "Edit", FilePath: "/repo/README.md", NotebookPath: record},
		"the file path beside a harmless notebook path": {Tool: "NotebookEdit", FilePath: record, NotebookPath: "/repo/n.ipynb"},
	} {
		if v := DecideApproveGuard(call); !v.Deny {
			t.Errorf("%s: verdict = %+v, want a denial", name, v)
		}
	}
}

func TestDecideApproveGuard_AllowsEverythingElseSilently(t *testing.T) {
	for name, call := range map[string]ApproveGuardCall{
		"a harmless Bash call":                              bashCall("ls -la"),
		"another skills verb":                               bashCall("trysm skills validate --source-root skills"),
		"a Write to SKILL.md":                               {Tool: "Write", FilePath: "/repo/skills/x/SKILL.md"},
		"a Write of documentation about approve":            {Tool: "Write", FilePath: "/repo/README.md"},
		"an Edit of documentation":                          {Tool: "Edit", FilePath: "/repo/README.md"},
		"a Read of the record":                              {Tool: "Read", FilePath: "/repo/skills/x/.approval.json"},
		"a Grep for the record":                             {Tool: "Grep"},
		"a Glob for the record":                             {Tool: "Glob"},
		"the approve text under a tool that has no command": {Tool: "Read", Command: "trysm skills approve --id x"},
		"a Bash call carrying only a record path":           {Tool: "Bash", FilePath: "/repo/skills/x/.approval.json"},
		"a Bash call with an empty command":                 bashCall(""),
		"an unknown tool":                                   {Tool: "SomethingNew", Command: "trysm skills approve"},
		"a lower-case tool name":                            {Tool: "bash", Command: "trysm skills approve"},
		"a call with no tool name":                          {Command: "trysm skills approve", FilePath: "/repo/skills/x/.approval.json"},
		"the zero call":                                     {},
	} {
		t.Run(name, func(t *testing.T) {
			if v := DecideApproveGuard(call); v.Deny || v.Reason != "" {
				t.Errorf("verdict = %+v, want a silent allow", v)
			}
		})
	}
}

// ---- a call that is too large to be judged --------------------------------------------------

// A call the hook did not read because it is over the bound it reads is denied, and the denial
// names the verb, the bound, and what to do, in one line: the agent controls the length of its
// own command, so a guard that let the length switch it off would guard nothing.
func TestApproveGuardTooLarge_DeniesInOneLineNamingTheVerbAndTheBound(t *testing.T) {
	v := ApproveGuardTooLarge(8388608)
	if !v.Deny {
		t.Fatalf("ApproveGuardTooLarge = %+v, want a denial", v)
	}
	for _, want := range []string{"trysm skills approve guard", `"skills approve"`, "8388608 bytes", "too large", "speed bump"} {
		if !strings.Contains(v.Reason, want) {
			t.Errorf("reason %q does not say %q", v.Reason, want)
		}
	}
	if strings.ContainsAny(v.Reason, "\n\r") {
		t.Errorf("reason %q is not one line", v.Reason)
	}
}
