package skills

import (
	"strings"
	"testing"
)

// procedure-learning adds to playbook's audit-learning only what the baseline of procedural-memory
// U2 found it misses: a failure recovered the same way in two works, and the "Left open by the
// review" sections of the specs. It reads inside the works, needs two different works with one
// pending, cites both ids with their quotes, proposes a rule line or a gotcha for a recovery, accepts
// its own proposals as the agent while audit-learning's stay the owner's (procedural-memory-7, U8),
// keeps no record or count, points to audit-learning's steps instead of restating them, and writes
// the Learned: mark only when it ends without handing over (procedural-memory-1, -2, -8, U5, U9).
func TestProcedureLearningSkillStatesItsContract(t *testing.T) {
	repoRoot := ooQualityContractRepoRoot(t)
	text := strings.Join(strings.Fields(readRepoFile(t, repoRoot, "skills/procedure-learning/SKILL.md")+"\n"+
		readRepoFile(t, repoRoot, "skills/procedure-learning/references/reading.md")), " ")
	for _, want := range []string{
		"name: procedure-learning",
		"description: \"Trigger: learn from the works, repeated failure recovery, before audit-learning.",
		"its brief is the paths of the pending works and `references/reading.md`, and it returns only and writes nothing",
		"The brief of the reading subagent (step 2 of `SKILL.md`)",
		"and take the subjects out of them: each failure or procedure that a pending work names",
		"Grep `docs/playbook/works` for each subject and kept hint",
		"Propose each pair by the rows above",
		"search `CLAUDE.md`, `.claude/rules/`, `skills/` and `.claude/skills/`",
		"and any line of `CLAUDE.md`, `.claude/rules/` or a skill that already covers it",
		"the unit or section; the quote is the evidence",
		"(no `Learned:` line in `spec.md`)",
		"Find repetitions only inside `docs/playbook/works/`",
		"read `CLAUDE.md`, `.claude/rules/` and the skills only to check whether a piece already covers a repetition",
		"Adjusting that piece instead of a new one",
		"An ID is a decision ID, or, for spec text, the work, `spec.md:<line>` and the unit",
		"With none pending, say so in one line and hand over to `audit-learning`",
		"Run the reading in a subagent",
		"Drop a pair whose quotes do not say the same thing",
		"A skill, written with `skill-creator`",
		"Left open by the review of U<n>",
		"Read each pending work's `spec.md`, with every section \"Left open by the review of U<n>\", and `decisions.md`",
		"Return each failure with its recovery, or procedure found only in those sections, that two different works say, at least one of them pending, with both IDs with their quotes",
		"a repetition is two works saying it (step 2)",
		"both IDs with their quotes",
		"The same failure recovered the same way",
		"A rule line",
		"a gotcha of the skill that covers its procedure",
		"Propose, then accept as the agent (procedural-memory-7)",
		"or the gotcha in the skill that covers it, and approve a skill you wrote or changed with `trysm skills approve --approver agent:<name>` after reading every file of it",
		"The proposals `audit-learning` makes itself stay the owner's",
		"accept it as the agent and write it, then record the acceptance as step 5 of `audit-learning` records an answer",
		"Keep no record of its own: no list of candidates, no count, no level, no threshold",
		"Write the mark `Learned: <YYYY-MM-DD>` only in step 5",
		"never when it hands over to `audit-learning`, which writes it at its step 6 (procedural-memory-8)",
		"Decide the end first: it ends here only when the owner said to stop after it or `audit-learning` is not available; otherwise hand over and mark nothing",
		"mark each pending work whose `spec.md` and `decisions.md` the reading reports it read in full",
		"Also return the pending works whose `spec.md` and `decisions.md` you read in full",
		"write one line `Learned: <YYYY-MM-DD>` under the `Status:` line of its `spec.md`, or under the title when it has none",
		"only when that `spec.md` has no `Learned:` line, never a second one and never changing one",
		"run playbook's `check-wiki.sh docs/playbook` and fix what it lists; with no such script, say the check did not run",
		"or, when it ends here, name the works marked `Learned:` and say `audit-learning` no longer reads them in full",
		"before `audit-learning`",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("procedure-learning does not say %q", want)
		}
	}
	for _, gone := range []string{"memorycard", "odd/review-results", "what `audit-learning` already returns", "the owner's yes", "the owner's answer"} {
		if strings.Contains(text, gone) {
			t.Errorf("procedure-learning names %q", gone)
		}
	}
}

// procedure-learning may write the Learned: mark (procedural-memory-8, U9), in the one format
// audit-learning writes, so every mention of the mark in the skill is either the whole line it
// writes, `Learned: <YYYY-MM-DD>`, or the bare `Learned:` that names a line of a spec: a second
// format, such as a date written another way or a mark with another word, fails here.
func TestProcedureLearningSkillNamesTheLearnedMarkInOneFormat(t *testing.T) {
	repoRoot := ooQualityContractRepoRoot(t)
	text := strings.Join(strings.Fields(readRepoFile(t, repoRoot, "skills/procedure-learning/SKILL.md")+"\n"+
		readRepoFile(t, repoRoot, "skills/procedure-learning/references/reading.md")), " ")
	if !strings.Contains(text, "`Learned: <YYYY-MM-DD>`") {
		t.Error("procedure-learning does not give the format of the mark, `Learned: <YYYY-MM-DD>`")
	}
	for _, other := range []string{"Learned: <date>", "<YYYY-MM-DD>` mark", "Learned on", "Learned -"} {
		if strings.Contains(text, other) {
			t.Errorf("procedure-learning gives the mark in another format: %q", other)
		}
	}
	for i := 0; i < len(text); {
		at := strings.Index(text[i:], "Learned")
		if at < 0 {
			break
		}
		rest := text[i+at+len("Learned"):]
		if !strings.HasPrefix(rest, ": <YYYY-MM-DD>`") && !strings.HasPrefix(rest, ":`") {
			end := min(len(rest), 24)
			t.Errorf("procedure-learning names the Learned mark in a format other than `Learned: <YYYY-MM-DD>` or the bare `Learned:`: Learned%s", rest[:end])
		}
		i += at + len("Learned")
	}
}
