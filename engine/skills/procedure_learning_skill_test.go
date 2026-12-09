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
		"`docs/playbook/works/`",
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
	for _, gone := range []string{"memorycard", "odd/review-results", "Learned: <date>` in"} {
		if strings.Contains(text, gone) {
			t.Errorf("procedure-learning names %q", gone)
		}
	}
}
