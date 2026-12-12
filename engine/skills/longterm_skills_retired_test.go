package skills

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// knowledge-ingestion ended by promoting what it saved into a longterm-mem vault, and it went with
// the vault (remove-longterm-mem-7): no file, manifest row, registry entry or lint baseline id of it
// stays.
func TestKnowledgeIngestionIsGone(t *testing.T) {
	repoRoot := ooQualityContractRepoRoot(t)

	for _, rel := range []string{"skills/knowledge-ingestion", "skills/_shared/ingested-observation-contract.md"} {
		if _, err := os.Lstat(filepath.Join(repoRoot, rel)); !os.IsNotExist(err) {
			t.Errorf("%s is still there (stat error: %v)", rel, err)
		}
	}
	for _, rel := range []string{"skills.registry.yaml", "overlay.manifest"} {
		text := readRepoFile(t, repoRoot, rel)
		for _, gone := range []string{"knowledge-ingestion", "ingested-observation"} {
			if strings.Contains(text, gone) {
				t.Errorf("%s still names %q", rel, gone)
			}
		}
	}
	if inLintBaseline("knowledge-ingestion") {
		t.Error("the lint baseline still lists knowledge-ingestion")
	}
}

// memory-plan is stated for the store that is there, memorycard, and names none of the tools that
// went with longterm-mem. The plan limits reads and asks for no store of its own.
func TestMemoryPlanSkillIsStatedForMemorycard(t *testing.T) {
	repoRoot := ooQualityContractRepoRoot(t)
	text := strings.Join(strings.Fields(readRepoFile(t, repoRoot, "skills/memory-plan/SKILL.md")), " ")

	for _, gone := range []string{"longterm", "promote", "mem_session_summary"} {
		if strings.Contains(text, gone) {
			t.Errorf("memory-plan still says %q", gone)
		}
	}
	for _, required := range []string{
		"memorycard is the source `memorycard`",
		"The plan requires no memory store",
		"`topic_key` that begins with `goal:<goal id>/`",
		"beside `mem_session`",
	} {
		if !strings.Contains(text, required) {
			t.Errorf("memory-plan does not say %q", required)
		}
	}
}
