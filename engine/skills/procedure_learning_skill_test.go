package skills

import (
	"strings"
	"testing"
)

// procedure-learning adds to playbook's audit-learning only what the baseline of procedural-memory
// U2 found it misses: a failure recovered the same way in two works, and the "Left open by the
// review" sections of the specs. It reads inside the works, needs two different works with one
// pending, cites both ids with their quotes, proposes a rule line or a gotcha for a recovery, writes
// nothing before the owner's yes, keeps no record or count, points to audit-learning's steps instead
// of restating them, and never writes the Learned: mark (procedural-memory-1, -2, U5).
func TestProcedureLearningSkillStatesItsContract(t *testing.T) {
	repoRoot := ooQualityContractRepoRoot(t)
	text := strings.Join(strings.Fields(readRepoFile(t, repoRoot, "skills/procedure-learning/SKILL.md")), " ")
	for _, want := range []string{
		"name: procedure-learning",
		"description: \"Trigger: learn from the works, repeated failure recovery, before audit-learning.",
		"its brief lists the paths of the pending works",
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
		"`decisions.md`",
		"two different works, at least one of them pending",
		"both IDs with their quotes",
		"The same failure recovered the same way",
		"A rule line",
		"a gotcha of the skill that covers its procedure",
		"Write nothing without the owner's yes",
		"Keep no record of its own: no list of candidates, no count, no level, no threshold",
		"steps 3 to 5 of `audit-learning`",
		"Never write `Learned:`",
		"before `audit-learning`",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("procedure-learning does not say %q", want)
		}
	}
	for _, gone := range []string{"memorycard", "odd/review-results", "what `audit-learning` already returns"} {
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
	if strings.Contains(rest, "Learned:") {
		t.Error("procedure-learning names `Learned:` outside the refusal to write it and the test of a pending work")
	}
}
