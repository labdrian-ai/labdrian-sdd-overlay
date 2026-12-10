package skills

// New changes are planned in a playbook work's spec.md, and the ODD documents are history
// (playbook-v5-convergence-5). The skills that plan commits and pull requests say so
// (audit-2026-12-10-6).

import (
	"regexp"
	"strings"
	"testing"
)

func TestDeliverySkillsPlanInTheWorksSpec(t *testing.T) {
	root := skillsRepoRoot(t)
	oddWording := regexp.MustCompile(`\bODD\b|Organic Driven|feature document`)

	for _, path := range []string{
		"skills/branch-pr/SKILL.md",
		"skills/work-unit-commits/SKILL.md",
		"skills/chained-pr/SKILL.md",
		"skills/chained-pr/references/chaining-details.md",
	} {
		text := readRepoFile(t, root, path)
		for i, line := range strings.Split(text, "\n") {
			if oddWording.MatchString(line) {
				t.Errorf("%s:%d still plans work in ODD documents: %s", path, i+1, line)
			}
		}
		if strings.HasSuffix(path, "SKILL.md") && !strings.Contains(text, "spec.md") {
			t.Errorf("%s does not name the work's spec.md", path)
		}
	}
}
