package projection_test

import (
	"strings"
	"testing"

	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/workflow"
	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/workflowprofile"
)

// A workflow whose log carries a snapshot of its profile (version 2) is projected and gated by that
// snapshot, not by the catalog: the context states the next stage and the memory plan the snapshot
// declares, and the gate holds a memory query to that plan, so the three agree with the lifecycle
// (workflow.ProfileOf), which goes on from the snapshot. A workflow whose log has none is projected by
// the profile its name resolves to, which every other test of this package shows.

// snapshotProfile is a profile that is in no catalog: two stages, a goal-scoped memory default with a
// single source, no review dependency.
func snapshotProfile() workflowprofile.WorkflowProfile {
	return workflowprofile.WorkflowProfile{
		Name:                 "retired-profile",
		Stages:               []workflowprofile.Stage{{Name: "first", DependsOn: []string{}}, {Name: "second", DependsOn: []string{"first"}}},
		Roles:                []string{"role"},
		Checks:               []string{"check"},
		MemoryPolicy:         "memory",
		ReviewPolicy:         "review",
		DeliveryPolicy:       "delivery",
		MemoryDefault:        workflowprofile.MemoryDefault{Scope: workflowprofile.MemoryScopeGoal, Sources: []workflowprofile.MemorySource{workflowprofile.MemorySourceMemorycard}},
		ReliesOnGentleReview: false,
	}
}

// withSnapshot makes w the log of a workflow of version 2 whose profile is p.
func withSnapshot(w *workflow.Loaded, p workflowprofile.WorkflowProfile) *workflow.Loaded {
	snapshot := p.Snapshot()
	w.State.Version = workflow.EventVersionSnapshot
	w.State.Profile = p.Name
	w.State.ProfileSnapshot = &snapshot
	return w
}

func TestProjectContextTakesTheNextStageAndThePlanFromTheSnapshotOfAProfileThatIsInNoCatalog(t *testing.T) {
	ctx := project(ownedBinding(), withSnapshot(loadedWorkflow("", workflow.StatusRunning, "first"), snapshotProfile())).Context
	for _, want := range []string{
		"profile: retired-profile",
		"next stage: second",
		"memory plan (read-only: it executes no query and grants no memory write): scope=goal sources=memorycard project_id=proj-1 goal_id=goal-1 write=none",
	} {
		if !hasLine(ctx, want) {
			t.Errorf("no line %q in:\n%s", want, ctx)
		}
	}
	if strings.Contains(ctx, "not available") {
		t.Errorf("the context says something is not available although the snapshot has all of it:\n%s", ctx)
	}
	done := project(ownedBinding(), withSnapshot(loadedWorkflow("", workflow.StatusRunning, "first", "second"), snapshotProfile())).Context
	if !hasLine(done, "next stage: none: every declared stage is recorded") {
		t.Errorf("no 'every declared stage is recorded' line in:\n%s", done)
	}
}

// The snapshot wins over a catalog profile of the same name, which is what a catalog that has changed
// since the workflow was created is.
func TestProjectContextPrefersTheSnapshotToTheCatalogsProfileOfTheSameName(t *testing.T) {
	changed, err := workflowprofile.Resolve("odd")
	if err != nil {
		t.Fatal(err)
	}
	changed.Stages = []workflowprofile.Stage{{Name: "only", DependsOn: []string{}}}
	changed.MemoryDefault = workflowprofile.MemoryDefault{Scope: workflowprofile.MemoryScopeNone, Sources: []workflowprofile.MemorySource{}}
	ctx := project(ownedBinding(), withSnapshot(loadedWorkflow("odd", workflow.StatusRunning), changed)).Context
	for _, want := range []string{
		"next stage: only",
		"memory plan (read-only: it executes no query and grants no memory write): scope=none sources=none project_id=none goal_id=none write=none",
	} {
		if !hasLine(ctx, want) {
			t.Errorf("no line %q in:\n%s", want, ctx)
		}
	}
	if hasLine(ctx, "next stage: authorize") {
		t.Errorf("the next stage is the catalog's, not the snapshot's:\n%s", ctx)
	}
}

// The prompt hook does not report catalog drift (the owner's decision): the context of a workflow
// whose snapshot differs from the catalog's profile, or whose profile the catalog no longer has, never
// mentions it.
func TestProjectContextDoesNotMentionCatalogDrift(t *testing.T) {
	changed, err := workflowprofile.Resolve("odd")
	if err != nil {
		t.Fatal(err)
	}
	changed.Checks = append(changed.Checks, "a check odd did not have")
	for name, w := range map[string]*workflow.Loaded{
		"a changed profile": withSnapshot(loadedWorkflow("odd", workflow.StatusRunning), changed),
		"a retired profile": withSnapshot(loadedWorkflow("", workflow.StatusRunning), snapshotProfile()),
	} {
		if ctx := project(ownedBinding(), w).Context; strings.Contains(strings.ToLower(ctx), "drift") {
			t.Errorf("%s: the context mentions drift:\n%s", name, ctx)
		}
	}
}

func TestProjectContextStillSaysWhenTheRecordedStagesDoNotFollowTheSnapshot(t *testing.T) {
	ctx := project(ownedBinding(), withSnapshot(loadedWorkflow("", workflow.StatusRunning, "second"), snapshotProfile())).Context
	line := lineWithPrefix(t, ctx, "next stage:")
	if !strings.Contains(line, "not available") || !strings.Contains(line, "retired-profile") {
		t.Errorf("next stage line %q does not say the recorded stages do not follow the declared order of the profile", line)
	}
}

func TestGateHoldsAMemoryQueryToThePlanOfTheSnapshot(t *testing.T) {
	// The catalog's odd would permit proj-1; the snapshot's profile permits no project at all.
	none, err := workflowprofile.Resolve("odd")
	if err != nil {
		t.Fatal(err)
	}
	none.MemoryDefault = workflowprofile.MemoryDefault{Scope: workflowprofile.MemoryScopeNone, Sources: []workflowprofile.MemorySource{}}
	denied(t, "a snapshot with scope none", gate(withSnapshot(loadedWorkflow("odd", workflow.StatusRunning), none), queryTool, named("proj-1")), "scope none")

	// A profile in no catalog is gated by its snapshot: the plan's project is allowed, another is not,
	// and nothing is left unchecked. Its sources are the snapshot's too (C23 M4): procedural-skills
	// alone denies every memorycard read, and with memorycard added the read is held to the project (and to
	// no goal, whatever the snapshot's scope).
	retired := snapshotProfile()
	retired.MemoryDefault.Sources = []workflowprofile.MemorySource{workflowprofile.MemorySourceProceduralSkills}
	denied(t, "a snapshot without engram", gate(withSnapshot(loadedWorkflow("", workflow.StatusRunning), retired), queryTool, named("proj-1")),
		`does not include source "memorycard"`, `profile "retired-profile"`)
	retired.MemoryDefault.Sources = []workflowprofile.MemorySource{workflowprofile.MemorySourceMemorycard, workflowprofile.MemorySourceProceduralSkills}
	w := withSnapshot(loadedWorkflow("", workflow.StatusRunning), retired)
	for _, goal := range []string{"goal-1", ""} {
		if got := gate(w, queryTool, namedWithGoal("proj-1", goal)); got.Deny || got.Warning != "" {
			t.Errorf("a read of the plan's project, goal %q: Gate() = %+v, want an allow without a warning", goal, got)
		}
	}
	denied(t, "another project", gate(w, queryTool, named("proj-2")), "proj-1")
}
