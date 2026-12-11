package skills

// The approve guard: the pure decision of whether an agent's tool call may go
// ahead, made for the Claude Code PreToolUse hook `skills guard-hook` (see
// engine/cmd). `skills approve` records that someone reviewed the exact bytes of
// a skill. An agent may run it only with an approver label that starts with
// `agent:` (ApproverAgentPrefix), so the record says who approved; the guard
// denies every other label, and denies the agent writing the record file by hand.
//
// THE GUARD IS A SPEED BUMP, NOT A SECURITY BOUNDARY. It matches the text of a
// Bash command and the base name of a file tool's path. It is not a shell
// parser and it does not see what a command does, so it can be bypassed (an
// alias under another name, a variable that holds the entry point, a script
// written to a file and run, an encoded command, a Bash redirection into the
// record) and it can deny text that only mentions the verb. What it does is
// stop an agent from approving a skill in passing, and put in front of it, in
// the tool result, which label an agent's approval must carry. The record's real guarantee
// is unchanged and is tested elsewhere: it matches the exact bytes of the skill
// it sits next to.
//
// Choices, each pinned by a test:
//   - The invocation is the token sequence "<entry point> skills approve", where
//     the entry point is brand.Name, brand.LegacyName, brand.LegacyScriptName, or brand.LegacyEngineBinaryName by
//     base name (so any path prefix, quoting, or variable path ends up the
//     same). It is found anywhere in the command text, so sh -c, xargs, sudo,
//     env, time, and a cd in front are all caught without modeling them. The
//     verb must be exactly "approve": skills approved and skills approve-all
//     are not it.
//   - An invocation is allowed when it names an approver label that starts with
//     "agent:", as "--approver agent:x" or "--approver=agent:x", quoted or not.
//     Every --approver written in the command text must, so a second flag
//     written there cannot override the first (one that a shell expansion
//     adds, such as $(echo --approver alice), is not in the text and does:
//     the CLI keeps the last, and the record then says that label); a missing label, a human label, and "agent:" in any
//     other word are denied. The words read are those of the invocation's own
//     segment that follow "approve", so a command substitution before the flag
//     (the guard cuts at its parentheses) hides the flag: put --approver first.
//     The label is read as written, so '\agent:x' is not an agent label. The
//     "=" spelling is tolerated, but the CLI itself accepts only "--approver value".
//   - A command is cut into segments at ; & | ( ), a backtick, and a new
//     line, without regard to quoting, and quotes and backslashes are dropped
//     from each word, as the shell would when it glues 'sk''ills' together.
//   - A segment whose command is grep, egrep, fgrep, or rg is exempt, because
//     the entry point there is a search pattern, not an invocation, and an agent
//     searching the repository for the hint text is common. rg is not exempt
//     when the segment carries --pre or --hostname-bin (bare or with =value),
//     the two rg flags that make it run a program. Only those exact spellings
//     count: --pretty and --pre-glob are ordinary rg flags.
//   - Nothing else is exempt. echo and printf are not, because their output can
//     be piped to a shell; git and gh are not, so a commit message or a pull
//     request body that spells the entry point followed by "skills approve" is
//     denied, and so is a heredoc line that does. Reword the text, or leave the
//     entry point out.
//   - Input the hook cannot decode is an allow, and input over the bound the
//     hook reads is a denial (ApproveGuardTooLarge). The hook runs on every
//     Bash and file-edit call, and a guard that blocked what it could not
//     decode would block the session; but the agent controls the length of its
//     own command, and a guard that padding could switch off would guard
//     nothing, so what is too large to be judged is denied. What the guard decides
//     on is a call (ApproveGuardCall); reading the hook input into one, and
//     answering for what cannot be read, is the hook adapter's
//     (engine/hookwire, engine/cmd).

import (
	"fmt"
	"path"
	"strings"

	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/brand"
)

// approveGuardEntryPoints are the base names of the executables a session would
// use to run `skills approve`: the command, the two names it had before, which
// no longer run it from a current checkout but may from an older one, and the former
// name of the engine binary, whose current name is brand.Name.
var approveGuardEntryPoints = map[string]bool{
	brand.Name:                   true,
	brand.LegacyName:             true,
	brand.LegacyScriptName:       true,
	brand.LegacyEngineBinaryName: true,
}

// approveGuardReaders are the commands whose arguments are a search pattern, so
// an entry point followed by "skills approve" in them is text, not an
// invocation.
var approveGuardReaders = map[string]bool{
	"rg":    true,
	"grep":  true,
	"egrep": true,
	"fgrep": true,
}

// approveGuardFileToolList is the one list of file tools the guard watches for a
// write to the approval record. The settings matcher that routes those tools to
// the hook retypes it; a test checks the copy.
var approveGuardFileToolList = []string{"Write", "Edit", "MultiEdit", "NotebookEdit"}

// ApproveGuardFileTools returns the file tools the guard watches, in a stable
// order. The result is a copy: editing it never changes the guard.
func ApproveGuardFileTools() []string {
	return append([]string(nil), approveGuardFileToolList...)
}

// ApproveGuardVerdict is the guard's decision for one hook input. Reason is set
// only for a denial and is a single line.
type ApproveGuardVerdict struct {
	Deny   bool
	Reason string
}

const approveGuardSpeedBump = "This guard matches text only, so it is a speed bump, not a security boundary"

// approveGuardBashReason and approveGuardFileReason explain a denial to the
// agent. They name the verb and give the agent the form it may run, after it
// has read every file of the skill, and the human the command to run themselves.
var (
	approveGuardBashReason = brand.Name + " skills approve guard: an agent may run \"skills approve\" only with an approver label that starts with \"" +
		ApproverAgentPrefix + "\", after reading every file of the skill: " + approveAgentHint("<id>") + ". " +
		"Any other label is a human's: ask the person to review skills/<id>/SKILL.md and run this themselves in a terminal: " +
		approveHint("<id>") + ". " + approveGuardSpeedBump + ": it matches the command text, so it can be bypassed, " +
		"and it also denies a command that only spells an entry point followed by \"skills approve\" (reword such a command)."

	approveGuardFileReason = brand.Name + " skills approve guard: " + ApprovalRecordName + " is the approval record that \"skills approve\" writes " +
		"for whoever reviewed the exact SKILL.md bytes (a human, or an agent that says so in its label), so the agent must not write it by hand. After reading every file of the skill, " +
		"run " + approveAgentHint("<id>") + ", or ask the person to review skills/<id>/SKILL.md and run this themselves in a terminal: " +
		approveHint("<id>") + ". " + approveGuardSpeedBump +
		": it matches the tool and the file name, so a shell command can still write the file."
)

// ApproveGuardTooLarge is the verdict for a call the hook did not judge because it is longer than
// the bound bytes the hook reads. It is a denial, in one line like the others: it names the verb,
// the bound, and what to do. The agent controls the length of its own command, so a call that
// size cannot be allowed unchecked.
func ApproveGuardTooLarge(bound int) ApproveGuardVerdict {
	return ApproveGuardVerdict{Deny: true, Reason: fmt.Sprintf(brand.Name+" skills approve guard: this tool call is too large to be checked "+
		"(the guard reads at most %d bytes), so it could not be checked for \"skills approve\" or for a write of the approval record %s, "+
		"and it was denied. Send a smaller call, or ask the person to run what it does themselves in a terminal. %s.",
		bound, ApprovalRecordName, approveGuardSpeedBump)}
}

// ApproveGuardCall is the tool call the guard decides about: the name of the tool, the
// command of a shell tool, and the path fields of the file tools. A field the call does not
// have is empty. What is written to a file is not part of it.
type ApproveGuardCall struct {
	// Tool is the name of the tool, which decides which of the fields is read.
	Tool string
	// Command is the command of the shell tool.
	Command string
	// FilePath is the path of the file tools that write a file.
	FilePath string
	// NotebookPath is the path of the notebook tool.
	NotebookPath string
}

// DecideApproveGuard decides one tool call. It denies a Bash call whose command invokes
// `skills approve` without an agent label (ApproveGuardCommandMatches) and a file-tool call whose path is an approval
// record (ApproveGuardRecordPathMatches). Everything else is a silent allow. File contents are
// never inspected, so writing documentation that mentions the verb is allowed, and reading the
// record is not a file-edit call at all.
func DecideApproveGuard(call ApproveGuardCall) ApproveGuardVerdict {
	switch {
	case call.Tool == "Bash":
		if ApproveGuardCommandMatches(call.Command) {
			return ApproveGuardVerdict{Deny: true, Reason: approveGuardBashReason}
		}
	case isApproveGuardFileTool(call.Tool):
		if ApproveGuardRecordPathMatches(call.FilePath) || ApproveGuardRecordPathMatches(call.NotebookPath) {
			return ApproveGuardVerdict{Deny: true, Reason: approveGuardFileReason}
		}
	}
	return ApproveGuardVerdict{}
}

func isApproveGuardFileTool(name string) bool {
	for _, t := range approveGuardFileToolList {
		if name == t {
			return true
		}
	}
	return false
}

// ApproveGuardRecordPathMatches reports whether p names an approval record: its
// base name is ApprovalRecordName, compared without regard to case (a
// case-insensitive filesystem reaches the same file) and with either kind of
// path separator. Only the base name is read, so the same name anywhere else is
// denied too; an empty path is not a match.
func ApproveGuardRecordPathMatches(p string) bool {
	if p == "" {
		return false
	}
	return strings.EqualFold(path.Base(strings.ReplaceAll(p, `\`, "/")), ApprovalRecordName)
}

// ApproveGuardCommandMatches reports whether a Bash command invokes
// `skills approve` through one of the approve guard's entry points without an
// approver label that starts with ApproverAgentPrefix, which is what the guard
// denies. See the package comment above for the rule, its exemption, and its
// limits: it reads text, it is not a shell parser, and it can be bypassed.
func ApproveGuardCommandMatches(command string) bool {
	text := strings.ReplaceAll(command, "\\\n", " ")
	invoked := false
	var others [][2][]string // the segments with no invocation: words and raw words
	for _, segment := range strings.FieldsFunc(text, isApproveGuardSeparator) {
		words, raw := approveGuardWords(segment)
		if approveGuardIsReader(words) {
			continue
		}
		segmentInvokes := false
		for i := 0; i+2 < len(words); i++ {
			if approveGuardEntryPoints[path.Base(words[i])] && words[i+1] == "skills" && words[i+2] == "approve" {
				if !approveGuardAgentLabelled(words[i+3:], raw[i+3:]) {
					return true
				}
				segmentInvokes = true
			}
		}
		invoked = invoked || segmentInvokes
		if !segmentInvokes {
			others = append(others, [2][]string{words, raw})
		}
	}
	if !invoked {
		return false
	}
	// A separator inside quotes cuts a segment too, so a second --approver can land in a
	// segment of its own, where the shell still passes it to the same invocation and the
	// last one wins. With an invocation in the command, any other segment that names
	// --approver must carry an agent label as well: this only adds denials.
	for _, o := range others {
		if approveGuardNamesApprover(o[0]) && !approveGuardAgentLabelled(o[0], o[1]) {
			return true
		}
	}
	return false
}

// approveGuardNamesApprover reports whether a word is the --approver flag, alone or
// with a value attached by "=".
func approveGuardNamesApprover(words []string) bool {
	for _, w := range words {
		if name, _, _ := strings.Cut(w, "="); name == "--approver" {
			return true
		}
	}
	return false
}

// approveGuardAgentLabelled reports whether the words after "approve" name at
// least one --approver and every one of them has a value that starts with
// ApproverAgentPrefix, in the "--approver value" or the "--approver=value"
// spelling. A flag with no value after it is not labelled. The flag is found in
// the stripped words, as the shell would see it; the value is read as written,
// with at most one pair of outer quotes removed, and a value that still holds a
// quote or a backslash is not labelled, because the shell would pass the
// character on to the label ('\agent:x' is the label \agent:x, not agent:x).
func approveGuardAgentLabelled(words, raw []string) bool {
	found := false
	for i := 0; i < len(words); i++ {
		name, _, hasValue := strings.Cut(words[i], "=")
		if name != "--approver" {
			continue
		}
		var rawValue string
		if hasValue {
			_, v, _ := strings.Cut(approveGuardOuterUnquote(raw[i]), "=")
			rawValue = v
		} else {
			if i+1 >= len(words) {
				return false
			}
			i++
			rawValue = raw[i]
		}
		value := approveGuardOuterUnquote(rawValue)
		if spaced, last, ok := approveGuardSpacedValue(rawValue, words, raw, i+1); ok {
			value, i = spaced, last
		} else if i == len(raw)-1 && strings.ContainsAny(value, "'\"") {
			// The last word of a segment may carry the quote that closes an enclosing
			// sh -c '...' or bash -lc "..." argument, around a label that has quotes of
			// its own: drop one closing quote of the word, then the pair around the label.
			closed := rawValue
			if strings.HasSuffix(closed, "'") {
				closed = strings.TrimSuffix(closed, "'")
			} else {
				closed = strings.TrimSuffix(closed, `"`)
			}
			if v := approveGuardOuterUnquote(closed); !strings.ContainsAny(v, "'\"") {
				value = v
			}
		}
		if strings.ContainsAny(value, "'\"\\") || !strings.HasPrefix(value, ApproverAgentPrefix) {
			return false
		}
		found = true
	}
	return found
}

// approveGuardSpacedValue reads a label that holds white space, as in "agent:claude sonnet": the
// words were split on white space, so the value opens with a quote that its own word does not
// close. It joins the words from next on up to the first one that holds the closing quote, and
// returns the text between the quotes, the index of the word that closes it, and true. The text
// after the closing quote is dropped: only the start of a label is read. A value that does not
// open with a quote, that the word closes itself, or that nothing closes is not spaced, and the
// caller reads it as one word, which a quote left open denies. Neither is a value that holds a $ or
// swallows a word naming --approver: a quote the shell makes by an expansion can close the label
// earlier than the guard does, and the flag it leaves outside would then be the one the CLI keeps,
// so only text written out is read as a label with spaces.
func approveGuardSpacedValue(rawValue string, words, raw []string, next int) (value string, last int, ok bool) {
	if rawValue == "" || (rawValue[0] != '"' && rawValue[0] != '\'') || strings.Contains(rawValue, "$") {
		return "", 0, false
	}
	quote := rawValue[0]
	if strings.IndexByte(rawValue[1:], quote) >= 0 {
		return "", 0, false
	}
	parts := []string{rawValue[1:]}
	for j := next; j < len(raw); j++ {
		if strings.Contains(raw[j], "$") || approveGuardNamesApprover(words[j:j+1]) {
			return "", 0, false
		}
		if k := strings.IndexByte(raw[j], quote); k >= 0 {
			return strings.Join(append(parts, raw[j][:k]), " "), j, true
		}
		parts = append(parts, raw[j])
	}
	return "", 0, false
}

// approveGuardOuterUnquote removes one pair of matching quotes around a word.
func approveGuardOuterUnquote(w string) string {
	if len(w) >= 2 && (w[0] == '"' || w[0] == '\'') && w[len(w)-1] == w[0] {
		return w[1 : len(w)-1]
	}
	return w
}

// isApproveGuardSeparator reports the characters that end a command segment. It
// ignores quoting on purpose: a separator inside quotes splits the segment too. A
// part cut off that way is read on its own, so ApproveGuardCommandMatches also checks
// the segments that hold no invocation for a stray --approver.
func isApproveGuardSeparator(r rune) bool {
	switch r {
	case ';', '&', '|', '(', ')', '`', '\n', '\r':
		return true
	}
	return false
}

// approveGuardWords splits a segment into words the way the shell would before
// it strips quotes: on white space. It returns each word twice, aligned: with
// quote and backslash characters removed (what the shell would glue together),
// and as written. A word that is empty once stripped is dropped from both.
func approveGuardWords(segment string) (words, raw []string) {
	for _, w := range strings.Fields(segment) {
		stripped := strings.Map(func(r rune) rune {
			if r == '\'' || r == '"' || r == '\\' {
				return -1
			}
			return r
		}, w)
		if stripped != "" {
			words = append(words, stripped)
			raw = append(raw, w)
		}
	}
	return words, raw
}

// approveGuardIsReader reports whether a segment runs one of the search
// commands, after any NAME=value assignments, so its words are a pattern and not
// an invocation. A segment that hands rg a program to run (--pre or
// --hostname-bin, see approveGuardCommandFlag) is not exempt.
func approveGuardIsReader(words []string) bool {
	i := 0
	for i < len(words) && isEnvAssignment(words[i]) {
		i++
	}
	if i >= len(words) || !approveGuardReaders[path.Base(words[i])] {
		return false
	}
	for _, w := range words[i+1:] {
		if approveGuardCommandFlag(w) {
			return false
		}
	}
	return true
}

// approveGuardCommandFlag reports whether a word is one of the rg flags that
// name a program for rg to run: --pre COMMAND (a preprocessor, run once per
// file) and --hostname-bin COMMAND (run to learn the host name for hyperlinks),
// in either the separate-value or the --flag=value spelling. rg does not accept
// abbreviated flags, so an exact match on the flag name is the whole rule;
// --pretty and --pre-glob, which only start with the same letters, do not run
// anything.
func approveGuardCommandFlag(word string) bool {
	name, _, _ := strings.Cut(word, "=")
	return name == "--pre" || name == "--hostname-bin"
}

// isEnvAssignment reports whether a word has the shape NAME=value.
func isEnvAssignment(w string) bool {
	eq := strings.IndexByte(w, '=')
	if eq <= 0 {
		return false
	}
	for i, r := range w[:eq] {
		switch {
		case r == '_', r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z':
		case r >= '0' && r <= '9' && i > 0:
		default:
			return false
		}
	}
	return true
}
