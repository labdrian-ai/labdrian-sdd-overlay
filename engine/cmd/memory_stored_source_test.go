package main

import (
	"os"
	"strings"
	"testing"

	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/workflowprofile"
)

// trysm-cleanup U10: the plan names memorycard where it named engram. A workflow log written before
// holds the former name in the profile snapshot of its created event (and the digest of the snapshot
// and the chain of the log are over those bytes), so the program reads it as memorycard and rewrites
// nothing: the plan and the instructions of that workflow name memorycard, its log verifies, the file
// is byte for byte what it was, and the dependencies a verb records after it are named memory:memorycard.

// storedEngramProfile is the odd profile as a workflow created before U10 recorded it: the former
// name of the source, and the memory policy it had.
func storedEngramProfile(t *testing.T) workflowprofile.WorkflowProfile {
	t.Helper()
	p := driftProfileChanged(t)
	p.Checks = p.Checks[:len(p.Checks)-1]
	p.ReliesOnGentleReview = true
	p.MemoryPolicy = strings.NewReplacer("memorycard", "Engram").Replace(p.MemoryPolicy)
	p.MemoryDefault.Sources = []workflowprofile.MemorySource{workflowprofile.MemorySourceLegacyEngram, workflowprofile.MemorySourceProceduralSkills}
	return p
}

func TestAWorkflowStoredWithTheFormerNameOfMemorycardIsReadAsMemorycard(t *testing.T) {
	w := newDriftWorld(t, engineBinary(t), storedEngramProfile(t))
	logPath := w.workflowLogPath()
	before, err := os.ReadFile(logPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(before), `"sources":["engram","procedural-skills"]`) {
		t.Fatalf("test bug: the log does not hold the former name: %s", before)
	}

	code, plan, stderr := w.exec("memory", "plan", "--project", "proj-1", "--workflow", "wf-1")
	if code != 0 {
		t.Fatalf("memory plan: code=%d stderr=%q, want 0", code, stderr)
	}
	if !strings.Contains(plan, `"memorycard"`) || strings.Contains(plan, "engram") || !strings.Contains(plan, `"procedural-skills"`) {
		t.Errorf("the plan of the stored workflow is %s, want memorycard and procedural-skills", plan)
	}

	code, instructions, stderr := w.exec("memory", "plan", "--instructions", "--project", "proj-1", "--workflow", "wf-1")
	if code != 0 {
		t.Fatalf("memory plan --instructions: code=%d stderr=%q, want 0", code, stderr)
	}
	if !strings.Contains(instructions, "- Read memory only from: memorycard, procedural-skills.") || strings.Contains(strings.ToLower(instructions), "engram") {
		t.Errorf("the instructions of the stored workflow are %s, want memorycard and no engram", instructions)
	}

	if code, _, stderr := w.exec("workflow", "status", "--project", "proj-1", "--workflow", "wf-1"); code != 0 {
		t.Errorf("workflow status of the stored workflow: code=%d stderr=%q, want 0", code, stderr)
	}
	if code, _, stderr := w.exec("workflow", "verify", "--project", "proj-1", "--workflow", "wf-1", "--goal", w.goal); code != 0 {
		t.Errorf("workflow verify of the stored workflow: code=%d stderr=%q, want 0 (the digest and the chain are over the stored bytes)", code, stderr)
	}

	// A verb that appends records its dependencies by the current name, after the stored events.
	if code, _, stderr := w.exec("workflow", "pause", "--project", "proj-1", "--workflow", "wf-1"); code != 0 {
		t.Fatalf("workflow pause: code=%d stderr=%q, want 0", code, stderr)
	}
	after, err := os.ReadFile(logPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(string(after), string(before)) {
		t.Errorf("the events written before changed:\nbefore %s\nafter  %s", before, after)
	}
	appended := strings.TrimPrefix(string(after), string(before))
	if !strings.Contains(appended, `"capability":"memory:memorycard"`) || strings.Contains(appended, "engram") {
		t.Errorf("the event appended is %s, want the dependencies named memory:memorycard and no engram", appended)
	}
}

func TestTheDocsSayTheStoredNameOfMemorycardIsReadAsMemorycard(t *testing.T) {
	reference := flatText(readRepositoryFile(t, "docs/reference.md"))
	for _, sentence := range []string{
		"The source of memorycard is named `memorycard`. A directive, a Goal, a handoff or a workflow log written while the plan named it `engram` is read as `memorycard`, and nothing is rewritten:",
		"and what a verb appends after them names `memorycard`: the dependencies (`memory:memorycard`) and the directives of a Goal or a role handoff that `create` and `narrow` copy into the event, which are written under `memorycard` while the Goal and the handoff stay as they are. A directive that lists both names lists the source twice and is refused.",
		"whether the memorycard store (memory:memorycard, `~/.memorycard/memory.db`) and the gentle-ai binary on PATH (gentle-ai-review) are present",
	} {
		if !strings.Contains(reference, sentence) {
			t.Errorf("docs/reference.md does not say: %s", sentence)
		}
	}
}
