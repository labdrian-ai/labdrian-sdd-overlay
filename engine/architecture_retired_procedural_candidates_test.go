package guard

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// The September skill of procedural candidates and its shared detector contract are retired
// (procedural-memory-4, U3): procedural memory rides playbook's audit-learning instead. This guard
// reads every file git tracks, hidden folders such as .github/ included, and fails on a line that
// names the skill or the contract again, so nothing can still deploy, ship, inject or pin them.
// Untracked files are not read, so a scratch file never fails it. History keeps the words: odd/,
// edd/ (the stored reviews and receipts, odd/ before edd-rename), openspec/, docs/architecture/, the works and pages of docs/playbook/, and the CHANGELOG describe
// what was decided and shipped then.
var retiredProceduralCandidates = "procedural-" + "candidate"

// guardedByTheProceduralCandidatesGuard says whether the guard reads the tracked file at rel, a path
// relative to the repository root with forward slashes.
func guardedByTheProceduralCandidatesGuard(rel string) bool {
	if rel == "CHANGELOG.md" {
		return false
	}
	for _, history := range []string{"odd/", "edd/", "openspec/", "docs/architecture/", "docs/playbook/"} {
		if strings.HasPrefix(rel, history) {
			return false
		}
	}
	return true
}

func TestTheProceduralCandidatesGuardReadsEveryTrackedFileOutsideTheHistory(t *testing.T) {
	for rel, want := range map[string]bool{
		".github/workflows/ci.yml":                          true,
		".claude-plugin/marketplace.json":                   true,
		"docs/reference.md":                                 true,
		"engine/cmd/usage.go":                               true,
		"skills/memory-plan/SKILL.md":                       true,
		"odd/review-results/procedural-memory/x.json":       false,
		"edd/review-results/procedural-memory/x.json":       false,
		"edd/review-receipts/consolidation-phase9/x.json":   false,
		"openspec/specs/procedural-skill-drafting/spec.md":  false,
		"docs/architecture/adr-c23-m10-skill-candidates.md": false,
		"docs/playbook/works/procedural-memory/spec.md":     false,
		"CHANGELOG.md":        false,
		"docs/playbookish.md": true,
	} {
		if got := guardedByTheProceduralCandidatesGuard(rel); got != want {
			t.Errorf("guarded(%q) = %v, want %v", rel, got, want)
		}
	}
}

func TestNoFileNamesTheRetiredProceduralCandidates(t *testing.T) {
	root := filepath.Join("..")
	out, err := exec.Command("git", "-C", root, "ls-files", "-z").Output()
	if err != nil {
		t.Fatalf("git ls-files: %v", err)
	}
	read := 0
	for _, rel := range strings.Split(strings.TrimSuffix(string(out), "\x00"), "\x00") {
		if rel == "" || !guardedByTheProceduralCandidatesGuard(rel) {
			continue
		}
		info, err := os.Lstat(filepath.Join(root, filepath.FromSlash(rel)))
		if err != nil {
			if os.IsNotExist(err) {
				continue // deleted in the working tree and not yet committed
			}
			t.Fatal(err)
		}
		if !info.Mode().IsRegular() {
			continue
		}
		data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
		if err != nil {
			t.Fatal(err)
		}
		read++
		if strings.IndexByte(string(data), 0) >= 0 {
			continue
		}
		for i, line := range strings.Split(string(data), "\n") {
			if strings.Contains(strings.ToLower(line), retiredProceduralCandidates) {
				t.Errorf("%s:%d names the retired skill of procedural candidates or its contract: %s", rel, i+1, strings.TrimSpace(line))
			}
		}
	}
	if read == 0 {
		t.Fatal("the guard read no tracked file")
	}
}
