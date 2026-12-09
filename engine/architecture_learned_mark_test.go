package guard

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// The Learned: mark says a work was read by the learning loop. audit-learning writes it at its step 6
// and procedure-learning may write it when it ends without handing over (procedural-memory-8, U9), so
// two skills write one line. A work is pending for audit-learning while its spec.md has no line
// Learned:, so a second mark, a mark in another format, or one that a reader would miss would break
// that test or hide a work from it. This guard holds every tracked spec.md of a work to the one format.
var (
	// learnedMarkLike matches a line that is, or looks like, a mark: the word Learned in any case,
	// after the markup a line may start with, followed by a colon or by a digit.
	learnedMarkLike = regexp.MustCompile(`(?i)^[\s>*_#|-]*learned(\s*:|\s+\d)`)
	// learnedMarkLine is the one format of the mark: the word, a colon, a space and a date.
	learnedMarkLine = regexp.MustCompile(`^Learned: \d{4}-\d{2}-\d{2}$`)
)

// learnedMarkProblems lists what is wrong with the marks of one spec.md: a mark that is not the
// format of the line, a second mark, and a mark below the first section, where neither skill writes
// it (both write it under Status: or the title). A spec.md with no mark is pending and has no problem.
func learnedMarkProblems(spec string) []string {
	var problems []string
	firstSection := -1
	var marks []int
	lines := strings.Split(spec, "\n")
	for i, line := range lines {
		line = strings.TrimSuffix(line, "\r")
		if firstSection < 0 && strings.HasPrefix(line, "## ") {
			firstSection = i
		}
		if !learnedMarkLike.MatchString(line) {
			continue
		}
		marks = append(marks, i)
		if !learnedMarkLine.MatchString(line) {
			problems = append(problems, "line "+strconv.Itoa(i+1)+": a mark that is not the line `Learned: <YYYY-MM-DD>`: "+strings.TrimSpace(line))
		}
		if firstSection >= 0 && i > firstSection {
			problems = append(problems, "line "+strconv.Itoa(i+1)+": a mark below the first section")
		}
	}
	if len(marks) > 1 {
		problems = append(problems, "a second mark, at line "+strconv.Itoa(marks[1]+1))
	}
	return problems
}

func TestTheLearnedMarkGuardFindsASecondMarkAnotherFormatAndAMarkBelowTheFirstSection(t *testing.T) {
	for name, tc := range map[string]struct {
		spec string
		want int // the number of problems
	}{
		"no mark, a pending work":    {"# w\n\nStatus: open.\n\n## What\n", 0},
		"a mark under the title":     {"# w\n\nLearned: 2026-12-02\n\n## What\n", 0},
		"a mark under the status":    {"# w\n\nStatus: accepted.\nLearned: 2026-12-09\n\n## What\n", 0},
		"the mark named in prose":    {"# w\n\nLearned: 2026-12-02\n\n## What\n\nThe line `Learned: <date>` says it.\n", 0},
		"a second mark":              {"# w\n\nLearned: 2026-12-02\nLearned: 2026-12-09\n\n## What\n", 1},
		"a date written another way": {"# w\n\nLearned: 2026-12-9\n\n## What\n", 1},
		"another word case":          {"# w\n\nlearned: 2026-12-02\n\n## What\n", 1},
		"no colon":                   {"# w\n\nLearned 2026-12-02\n\n## What\n", 1},
		"a note after the date":      {"# w\n\nLearned: 2026-12-02 (by procedure-learning)\n\n## What\n", 1},
		"bold":                       {"# w\n\n**Learned:** 2026-12-02\n\n## What\n", 1},
		"a mark below a section":     {"# w\n\n## What\n\nLearned: 2026-12-02\n", 1},
		"a second mark in another format below a section": {"# w\n\nLearned: 2026-12-02\n\n## What\n\nlearned: today\n", 3},
	} {
		if got := learnedMarkProblems(tc.spec); len(got) != tc.want {
			t.Errorf("%s: %d problems %q, want %d", name, len(got), got, tc.want)
		}
	}
}

func TestEveryTrackedSpecHoldsAtMostOneLearnedMarkInItsFormat(t *testing.T) {
	root := filepath.Join("..")
	out, err := exec.Command("git", "-C", root, "ls-files", "-z", "--", "docs/playbook/works").Output()
	if err != nil {
		t.Fatalf("git ls-files: %v", err)
	}
	read := 0
	for _, rel := range strings.Split(strings.TrimSuffix(string(out), "\x00"), "\x00") {
		parts := strings.Split(rel, "/")
		if len(parts) != 5 || parts[4] != "spec.md" {
			continue // only the spec.md at the top of a work
		}
		data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
		if err != nil {
			if os.IsNotExist(err) {
				continue // deleted in the working tree and not yet committed
			}
			t.Fatal(err)
		}
		read++
		for _, problem := range learnedMarkProblems(string(data)) {
			t.Errorf("%s: %s", rel, problem)
		}
	}
	if read == 0 {
		t.Fatal("the guard read no spec.md of a work")
	}
}
