package app_test

// Tests for the use case 'workflow open' (own-rdd S19 b) at the seams the CLI tests cannot reach: a stage
// that fails partway, and a role chain that stays empty. The rest of its behavior is pinned through the CLI
// (engine/cmd/workflow_open_test.go).

import (
	"errors"
	"strings"
	"testing"

	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/goal"
	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/projection"
	projapp "github.com/labdrian-ai/labdrian-sdd-overlay/engine/projection/app"
	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/roles"
	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/roles/filechain"
	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/workflow"
	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/workflow/app"
)

const openGoal = `{
  "version": 2, "project_id": "p", "goal_id": "f", "objective": "o", "scope": "s", "constraints": [],
  "non_goals": [], "acceptance_criteria": ["a"], "memory_scope": "goal", "runtime_scope": "r", "delivery_boundary": "d"
}`

const openDoc = "## Tasks\n\n- [ ] T1 — S1 — inline — x — shaped: L1 — commit: -\n\n## Log\n\n- **L1** (2026-10-29, shaper): design\n"

type fakeSources struct{ doc string }

func (fakeSources) Goal(string, string) ([]byte, error) { return []byte(openGoal), nil }
func (f fakeSources) Document(string) ([]byte, error)   { return []byte(f.doc), nil }

// fakeWorkflows records what Open asks of the workflow and fails the stage named failOn.
type fakeWorkflows struct {
	failOn string
	stages []string
}

func (fakeWorkflows) Create(string, string, string, goal.Goal, string, string) (workflow.State, error) {
	return workflow.State{}, nil
}
func (fakeWorkflows) Start(string, string) (workflow.State, error) { return workflow.State{}, nil }
func (f *fakeWorkflows) RecordStage(_, _, stage string) (workflow.State, error) {
	if stage == f.failOn {
		return workflow.State{}, errors.New("disk full")
	}
	f.stages = append(f.stages, stage)
	return workflow.State{}, nil
}
func (fakeWorkflows) Status(string, string) (workflow.Classification, workflow.State, error) {
	return workflow.ClassificationAbsent, workflow.State{}, nil
}

type fakeBinder struct{ binds int }

func (b *fakeBinder) Bind(projapp.BindRequest) (projection.Binding, error) {
	b.binds++
	return projection.Binding{}, nil
}

func newOpen(t *testing.T, chains roles.ChainLog, wf *fakeWorkflows, doc string) (app.Open, *fakeBinder) {
	t.Helper()
	binder := &fakeBinder{}
	return app.Open{
		Sources: fakeSources{doc: doc}, Chains: chains, Workflows: wf, Binder: binder,
		Identity: func(project string) string { return project },
	}, binder
}

// S19 (b): a stage that fails partway says which stages were recorded and which failed, after the steps done.
func TestOpenNamesTheStagesRecordedWhenOneFails(t *testing.T) {
	store, err := filechain.NewStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	wf := &fakeWorkflows{failOn: "classify"}
	open, binder := newOpen(t, store, wf, openDoc)

	_, err = open.Open(app.OpenRequest{Feature: "f", Task: "T1", Dir: "/repo"})
	var step *app.StepError
	if !errors.As(err, &step) || step.Step != app.StepStages {
		t.Fatalf("Open error = %v, want a *StepError of step %q", err, app.StepStages)
	}
	want := "record the five stages failed (done: create, start): " +
		"stage classify failed after recording authorize, explore, resolve-uncertainty: disk full"
	if err.Error() != want {
		t.Errorf("error = %q, want %q", err.Error(), want)
	}
	if binder.binds != 0 {
		t.Errorf("bind was called %d times after a stage failed, want none", binder.binds)
	}

	wf = &fakeWorkflows{failOn: "authorize"}
	open, _ = newOpen(t, filechainOf(t), wf, openDoc)
	_, err = open.Open(app.OpenRequest{Feature: "f", Task: "T1", Dir: "/repo"})
	if err == nil || !strings.Contains(err.Error(), "stage authorize failed after recording none: disk full") {
		t.Errorf("error = %v, want it to say no stage was recorded", err)
	}
}

func filechainOf(t *testing.T) roles.ChainLog {
	t.Helper()
	store, err := filechain.NewStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return store
}

// Open writes no hop: the role chain of the task starts empty, at the builder, and stays so after the open.
func TestOpenLeavesTheRoleChainEmpty(t *testing.T) {
	store := filechainOf(t)
	wf := &fakeWorkflows{}
	open, binder := newOpen(t, store, wf, openDoc)

	opened, err := open.Open(app.OpenRequest{Feature: "f", Task: "T1", Dir: "/repo"})
	if err != nil {
		t.Fatalf("Open() = %v, want nil", err)
	}
	if opened.Chain != "f-t1" || !opened.Bound {
		t.Errorf("Open() = %+v, want chain f-t1, bound", opened)
	}
	records, err := store.LoadChain("p", "f", "f-t1")
	if err != nil || len(records) != 0 {
		t.Fatalf("chain f-t1 after the open: %d records, err=%v, want an empty chain", len(records), err)
	}
	if strings.Join(wf.stages, ",") != strings.Join(app.PreWorkStages, ",") || binder.binds != 1 {
		t.Errorf("stages %v, binds %d, want the five stages and one bind", wf.stages, binder.binds)
	}
}

// A chain that already has records is refused before anything is written.
func TestOpenRefusesAChainThatAlreadyHasRecords(t *testing.T) {
	store := filechainOf(t)
	record := `{
  "version": 1, "project_id": "p", "goal_id": "f", "chain_id": "f-t1", "seq": 1,
  "from_role": "builder", "to_role": "reviewer", "prev_sha256": "` + roles.EmptyChainDigest + `",
  "payload_kind": "diff", "payload_sha256": "` + strings.Repeat("a", 64) + `", "evidence": [],
  "context": {"summary": "s", "decisions": [], "open_questions": []}, "status": "completed"
}`
	if _, err := store.Append([]byte(record)); err != nil {
		t.Fatalf("setup: Append() = %v", err)
	}
	wf := &fakeWorkflows{}
	open, binder := newOpen(t, store, wf, openDoc)

	_, err := open.Open(app.OpenRequest{Feature: "f", Task: "T1", Dir: "/repo"})
	var refused *app.RefusedError
	if !errors.As(err, &refused) || refused.Reason != "role chain f-t1 already has 1 records" {
		t.Fatalf("Open() = %v, want a refusal: role chain f-t1 already has 1 records", err)
	}
	if len(wf.stages) != 0 || binder.binds != 0 {
		t.Errorf("the refused open went on: stages %v, binds %d", wf.stages, binder.binds)
	}
}
