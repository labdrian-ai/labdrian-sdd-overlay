package skills

// T18 fixed the lint budget of role-chain by deleting rules; the review of b2575e8d required them back, with only
// examples and explanations moved to its references. One assertion per restored rule, and one per moved passage in its
// new home.

import (
	"strings"
	"testing"
)

func TestRoleChainRestoredDuties(t *testing.T) {
	_, _, body := roleChainSkill(t)
	_, under := roleChainSections(body)
	for _, want := range []string{
		"`reviewer → builder` (rework), the file as ledger.",
		"`review check` recomputes `diff_sha256` and trusts the record only on equality.",
	} {
		t.Run(want, func(t *testing.T) {
			if !strings.Contains(under["Binding"], want) {
				t.Errorf("the Binding section must carry %q", want)
			}
		})
	}
}
