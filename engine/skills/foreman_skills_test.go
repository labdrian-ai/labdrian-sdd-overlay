package skills

// Checks of the wording that names the foreman, the parent of the labdrian role chain (odd/tasks/
// labdrian-orchestrator-opencode.md, S2 and S4, T18): the `foreman` row of the Decision Gates of
// odd-feature-doc, the parent the role-chain skill names and the delivery -> foreman hand-off that
// role-chain and inception-pipeline state. The hand-off is the delivery agent's envelope returning to its
// parent: engine/roles keeps delivery terminal, so no `delivery -> foreman` record exists.

import (
	"strings"
	"testing"
)

// odd-feature-doc gives the foreman its part (S2, derived from L2.4): it writes the feature document and
// its memorycard mirror, and never source, tests or another role's segment.
func TestOddFeatureDocSkillGivesTheForemanItsPart(t *testing.T) {
	_, _, body := oddRoleSkillFile(t, "odd-feature-doc")
	_, under := roleChainSections(body)
	_, rows := oddSkillTable(under["Decision Gates"])
	var row []string
	for _, r := range rows {
		if r[0] == "foreman" {
			row = r
		}
	}
	if row == nil {
		t.Fatalf("the Decision Gates table has no foreman row; rows = %v", rows)
	}
	for _, fragment := range []string{"in the document", "memorycard mirror `odd/<feature>/tasks`", "the owner's words verbatim", "evidence it observed",
		"`[x]`, `commit:` and a Log entry from the builder's report when the brief kept the builder off the document"} {
		if !strings.Contains(row[1], fragment) {
			t.Errorf("what the foreman writes must say %q; got %q", fragment, row[1])
		}
	}
	// the shaper owns the header and L1, the builder owns the box and commit of its own task
	for _, fragment := range []string{"header and `L1`", "`L1`,"} {
		if strings.Contains(row[1], fragment) {
			t.Errorf("what the foreman writes must not say %q: the shaper owns it; got %q", fragment, row[1])
		}
	}
	for _, fragment := range []string{"write source or tests", "any path outside `odd/tasks/` and the mirror", "a `shaped:` segment", "`## Specs`", "a task line"} {
		if !strings.Contains(row[2], fragment) {
			t.Errorf("what the foreman never does must say %q; got %q", fragment, row[2])
		}
	}
}
