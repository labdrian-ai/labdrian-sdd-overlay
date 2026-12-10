package retirelongterm_test

// The deployed copies of the skill that went with longterm-mem (remove-longterm-mem-20): apply copies the
// files of the manifest and never removes one, so an installation keeps them, and they send an agent to
// tools that are gone. The migration moves them into the archive.

import (
	"errors"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/retirelongterm"
)

const (
	deployedSkill    = "---\nname: knowledge-ingestion\n---\nPromote it with `longterm-mem`'s `promote`.\n"
	deployedContract = "# Ingested-Observation Contract\n\nThe Go package `longterm-mem/internal/ingest`.\n"
)

// skillCopies writes what apply deployed under the Claude Code home, beside what stays there.
func (w world) skillCopies() (skill, contract, archivedSkill, archivedContract string) {
	w.t.Helper()
	claude := filepath.Dir(w.settings)
	skill = filepath.Join(claude, "skills", "knowledge-ingestion", "SKILL.md")
	contract = filepath.Join(claude, "skills", "_shared", "ingested-observation-contract.md")
	w.write(skill, deployedSkill, 0o644)
	w.write(contract, deployedContract, 0o644)
	w.write(filepath.Join(claude, "skills", "_shared", "minimalism-contract.md"), "# stays\n", 0o644)
	w.write(filepath.Join(claude, "skills", "memory-plan", "SKILL.md"), "stays\n", 0o644)
	archive := filepath.Join(w.data, "archive", "longterm-mem", "skills")
	return skill, contract, filepath.Join(archive, "knowledge-ingestion", "SKILL.md"), filepath.Join(archive, "_shared", "ingested-observation-contract.md")
}

func (w world) run(dryRun bool) retirelongterm.Report {
	w.t.Helper()
	report, err := retirelongterm.Run(w.paths(), dryRun)
	if err != nil {
		w.t.Fatal(err)
	}
	return report
}

func TestTheDeployedCopiesOfTheRetiredSkillAreMovedToTheArchive(t *testing.T) {
	w := newWorld(t)
	skill, contract, archivedSkill, archivedContract := w.skillCopies()

	w.run(false)

	if w.exists(skill) || w.exists(contract) || w.exists(filepath.Dir(skill)) {
		t.Error("a deployed copy of the retired skill, or its empty directory, is still there")
	}
	if got := w.read(archivedSkill); got != deployedSkill {
		t.Errorf("the archived skill = %q", got)
	}
	if got := w.read(archivedContract); got != deployedContract {
		t.Errorf("the archived contract = %q", got)
	}
	claude := filepath.Dir(w.settings)
	for _, stays := range []string{filepath.Join(claude, "skills", "_shared", "minimalism-contract.md"), filepath.Join(claude, "skills", "memory-plan", "SKILL.md")} {
		if !w.exists(stays) {
			t.Errorf("%s must stay", stays)
		}
	}
	if report := w.run(false); !report.NothingToDo() {
		t.Errorf("a second run found something to do: %v", report.Lines)
	}
}

func TestADryRunSaysItWouldMoveTheDeployedCopiesAndLeavesThem(t *testing.T) {
	w := newWorld(t)
	skill, _, _, _ := w.skillCopies()
	before := snapshot(t, w.home)

	report := w.run(true)

	if !strings.Contains(strings.Join(report.Lines, "\n"), "would move "+skill+" -> ") {
		t.Errorf("the dry run does not say it would move the skill: %v", report.Lines)
	}
	if after := snapshot(t, w.home); !reflect.DeepEqual(before, after) {
		t.Error("a dry run changed the home")
	}
}

func TestAFileOfThatNameThatDoesNotNameLongtermMemStays(t *testing.T) {
	w := newWorld(t)
	skill, _, archivedSkill, _ := w.skillCopies()
	const own = "---\nname: knowledge-ingestion\n---\nA skill the owner wrote.\n"
	w.write(skill, own, 0o644)

	report := w.run(false)

	if w.read(skill) != own || w.exists(archivedSkill) {
		t.Error("a skill this product did not deploy was moved")
	}
	if !strings.Contains(strings.Join(report.Lines, "\n"), skill+" stays: it does not name longterm-mem") {
		t.Errorf("the report does not say why it stays: %v", report.Lines)
	}
}

func TestTheDirectoryOfTheRetiredSkillStaysWhileItHoldsAnotherFile(t *testing.T) {
	w := newWorld(t)
	skill, _, _, _ := w.skillCopies()
	note := filepath.Join(filepath.Dir(skill), "note.md")
	w.write(note, "mine\n", 0o644)

	w.run(false)

	if w.exists(skill) || w.read(note) != "mine\n" {
		t.Error("the skill must be moved and the other file of its directory must stay")
	}
}

func TestADeployedCopyIsNeverWrittenOverTheArchive(t *testing.T) {
	w := newWorld(t)
	skill, _, archivedSkill, _ := w.skillCopies()
	w.write(archivedSkill, "an earlier longterm-mem skill\n", 0o644)

	_, err := retirelongterm.Run(w.paths(), false)

	if !errors.Is(err, retirelongterm.ErrArchiveHasIt) {
		t.Fatalf("error = %v, want ErrArchiveHasIt", err)
	}
	if w.read(skill) != deployedSkill || w.read(archivedSkill) != "an earlier longterm-mem skill\n" {
		t.Error("the deployed copy and the archived one must both stay as they were")
	}
}

// A run that stopped between the write of the archived copy and the removal of the deployed one leaves both,
// the same: the next run finishes the move.
func TestADeployedCopyTheArchiveAlreadyHoldsIsRemoved(t *testing.T) {
	w := newWorld(t)
	skill, _, archivedSkill, _ := w.skillCopies()
	w.write(archivedSkill, deployedSkill, 0o644)

	w.run(false)

	if w.exists(skill) || w.read(archivedSkill) != deployedSkill {
		t.Error("the deployed copy must go and the archived one must stay")
	}
}
