package main

// A project that registered its first skill under the product's former name goes on being read and
// written under it (trysm-launch-21): its lock stays where it is, a revision keeps the author the
// skill was made under, and only what is new is born under the new name. Counted: the files of one
// project after register, revise and retire.

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/skills"
)

// formerProject is a world whose project holds one registered skill as the former version left it:
// the lock under .labdrian and the skill authored under the former name.
func formerProject(t *testing.T) projectCLIWorld {
	t.Helper()
	w := newProjectCLIWorld(t)
	w.registered()
	read := func(path string) string {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	skill := read(w.target("claude"))
	former := strings.Replace(skill, skills.ProceduralAuthor, skills.LegacyProceduralAuthor, 1)
	if former == skill {
		t.Fatalf("the registered skill does not carry the author:\n%s", skill)
	}
	writeTestFile(t, w.target("claude"), former)
	lock := read(skills.ProjectLockPath(w.root))
	lock = strings.ReplaceAll(lock, skills.HashSkill([]byte(skill)), skills.HashSkill([]byte(former)))
	writeTestFile(t, filepath.Join(w.root, filepath.FromSlash(skills.LegacyProjectLockRelPath)), lock)
	if err := os.RemoveAll(filepath.Dir(skills.ProjectLockPath(w.root))); err != nil {
		t.Fatal(err)
	}
	return w
}

func (w projectCLIWorld) assertKeptUnderTheFormerName(stdout string) {
	w.t.Helper()
	if _, err := os.Lstat(filepath.Join(w.root, ".trysm")); !os.IsNotExist(err) {
		w.t.Errorf("the verb made a .trysm directory in a project that keeps its lock under .labdrian (%v)", err)
	}
	if !strings.Contains(stdout, skills.LegacyProjectLockRelPath) {
		w.t.Errorf("stdout = %q, want it to name the lock it wrote", stdout)
	}
}

func TestAProjectOfTheFormerNameKeepsItsLockAndItsSkillsAuthor(t *testing.T) {
	w := formerProject(t)

	revised := w.run(skillsProjectRevise, w.deps(noopOverlayLocker{}), w.reviseArgs()...)

	if revised.code() != 0 {
		t.Fatalf("project-revise: exit %d, stderr %q", revised.code(), revised.stderr)
	}
	w.assertKeptUnderTheFormerName(revised.stdout)
	skill, err := os.ReadFile(w.target("claude"))
	if err != nil || !strings.Contains(string(skill), `author: "`+skills.LegacyProceduralAuthor+`"`) || !strings.Contains(string(skill), "before handing it to a reviewer") {
		t.Errorf("the revised skill = %q, %v, want the new text under the author it was made under", skill, err)
	}
	status := w.run(skillsProjectStatus, w.deps(noopOverlayLocker{}), w.statusArgs("")...)
	if status.code() != 0 || !strings.Contains(status.stdout, projectTidyID) {
		t.Errorf("project-status = %d %q %q, want the skill of the former lock", status.code(), status.stdout, status.stderr)
	}
	retired := w.run(skillsProjectRetire, w.deps(noopOverlayLocker{}), w.retireArgs(projectTidyID, "--reason", "done")...)
	if retired.code() != 0 {
		t.Fatalf("project-retire: exit %d, stderr %q", retired.code(), retired.stderr)
	}
	lock, err := os.ReadFile(filepath.Join(w.root, filepath.FromSlash(skills.LegacyProjectLockRelPath)))
	if err != nil || strings.Contains(string(lock), projectTidyID) {
		t.Errorf("the former lock after project-retire = %q, %v, want it there without the skill", lock, err)
	}
	if _, err := os.Lstat(filepath.Join(w.root, ".trysm")); !os.IsNotExist(err) {
		t.Errorf("project-retire made a .trysm directory (%v)", err)
	}
}

func TestAProjectWithALockUnderBothNamesIsRefused(t *testing.T) {
	w := formerProject(t)
	writeTestFile(t, skills.ProjectLockPath(w.root), `{"version": 1, "skills": []}`+"\n")
	before := w.tree()

	got := w.run(skillsProjectRevise, w.deps(noopOverlayLocker{}), w.reviseArgs()...)

	if got.code() != 1 || !strings.Contains(got.stderr, "has a lock at both") {
		t.Errorf("project-revise = %d %q, want a refusal that names both", got.code(), got.stderr)
	}
	if after := w.tree(); !sameTree(before, after) {
		t.Errorf("a refused verb changed the project: %v, was %v", after, before)
	}
}

func sameTree(a, b map[string]string) bool {
	if len(a) != len(b) {
		return false
	}
	for path, content := range a {
		if b[path] != content {
			return false
		}
	}
	return true
}
