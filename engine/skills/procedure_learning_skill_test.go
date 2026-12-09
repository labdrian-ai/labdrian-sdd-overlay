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
// keeps no record or count, points to audit-learning's steps instead of restating them, and never
// writes the Learned: mark (procedural-memory-1, -2, U5).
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
		"approved with `trysm skills approve --approver agent:<name>`",
		"The proposals `audit-learning` makes itself stay the owner's",
		"accept it as the agent and write it, then record the acceptance as step 5 of `audit-learning` records an answer",
		"Keep no record of its own: no list of candidates, no count, no level, no threshold",
		"Never write `Learned:`",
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
	// The mark appears only where the skill refuses to write it or reads its absence: any other
	// mention could be an instruction to write it.
	rest := text
	for _, allowed := range []string{"Never write `Learned:`;", "(no `Learned:` line in `spec.md`)"} {
		rest = strings.ReplaceAll(rest, allowed, "")
	}
	if strings.Contains(rest, "Learned") || strings.Count(text, "Learned") != 2 {
		t.Error("procedure-learning names the Learned mark other than once in the refusal to write it and once in the test of a pending work")
	}
}
