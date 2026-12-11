package retirelongterm_test

// The deployed copies of the skill that went with longterm-mem (remove-longterm-mem-20): apply copies the
// files of the manifest and never removes one, so an installation keeps them, and they send an agent to
// tools that are gone. The migration moves them into the archive.

import (
	"errors"
	"os"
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

// A directory under skills/ that is a link leads into a tree that is somebody else's, a checkout or a
// dotfiles repository: nothing in it is moved, and the link stays.
func TestACopyReachedThroughALinkedDirectoryStays(t *testing.T) {
	for _, linked := range []string{"skills", filepath.Join("skills", "knowledge-ingestion")} {
		t.Run(linked, func(t *testing.T) {
			w := newWorld(t)
			skill, _, archivedSkill, _ := w.skillCopies()
			link := filepath.Join(filepath.Dir(w.settings), linked)
			elsewhere := filepath.Join(w.home, "dotfiles")
			if err := os.Rename(link, elsewhere); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(elsewhere, link); err != nil {
				t.Fatal(err)
			}

			report := w.run(false)

			if w.read(skill) != deployedSkill || w.exists(archivedSkill) {
				t.Error("a file reached through a linked directory was moved")
			}
			if target, err := os.Readlink(link); err != nil || target != elsewhere {
				t.Errorf("the link is gone or changed: %q, %v", target, err)
			}
			if !strings.Contains(strings.Join(report.Lines, "\n"), skill+" stays: it is reached through the link "+link) {
				t.Errorf("the report does not say why it stays: %v", report.Lines)
			}
		})
	}
}

func TestACopyThatIsALinkStays(t *testing.T) {
	w := newWorld(t)
	skill, _, archivedSkill, _ := w.skillCopies()
	elsewhere := filepath.Join(w.home, "mine.md")
	w.write(elsewhere, deployedSkill, 0o644)
	if err := os.Remove(skill); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(elsewhere, skill); err != nil {
		t.Fatal(err)
	}

	w.run(false)

	if target, err := os.Readlink(skill); err != nil || target != elsewhere || w.exists(archivedSkill) || w.read(elsewhere) != deployedSkill {
		t.Errorf("a link at the name of the skill must stay, and its target too: %q, %v", target, err)
	}
}

// The directory of the skill goes whether the run that empties it is this one or an earlier one that stopped,
// and a dry run says it would go.
func TestTheEmptyDirectoryOfTheRetiredSkillIsRemoved(t *testing.T) {
	w := newWorld(t)
	dir := filepath.Join(filepath.Dir(w.settings), "skills", "knowledge-ingestion")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}

	w.run(false)

	if w.exists(dir) {
		t.Error("the empty directory an earlier run left is still there")
	}

	again := newWorld(t)
	skill, _, _, _ := again.skillCopies()
	report := again.run(true)
	if !strings.Contains(strings.Join(report.Lines, "\n"), "would remove the empty directory "+filepath.Dir(skill)) {
		t.Errorf("the dry run does not say the directory would go: %v", report.Lines)
	}
}

// What is at the name of an archived copy is never written over, a link that leads nowhere included.
func TestALinkAtTheNameOfTheArchivedCopyStopsTheRun(t *testing.T) {
	w := newWorld(t)
	skill, _, archivedSkill, _ := w.skillCopies()
	if err := os.MkdirAll(filepath.Dir(archivedSkill), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(w.home, "nowhere"), archivedSkill); err != nil {
		t.Fatal(err)
	}

	for _, dryRun := range []bool{true, false} {
		if _, err := retirelongterm.Run(w.paths(), dryRun); !errors.Is(err, retirelongterm.ErrArchiveHasIt) {
			t.Fatalf("dry run %v: error = %v, want ErrArchiveHasIt", dryRun, err)
		}
	}
	if w.read(skill) != deployedSkill {
		t.Error("the deployed copy must stay")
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
