// Package app is the application layer of the workflow: the use cases that compose the stores and the
// lifecycle of the workflow domain without writing their rules again.
//
// Open (own-rdd S19 b) opens the workflow of one task of a feature: it creates the workflow of the task over
// a role chain that starts empty, at the builder, starts it, records the five stages that come before the
// work, and binds the repository to it. Each step is the operation its own store or lifecycle already has
// (workflow.Lifecycle's Create, Start and RecordStage, projection/app's Bind); the stores have no
// transaction across them, so a step that fails after an earlier one wrote leaves what was written and says
// so.
package app

import (
	"fmt"
	"strings"

	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/goal"
	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/oddtask"
	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/projection"
	projapp "github.com/labdrian-ai/labdrian-sdd-overlay/engine/projection/app"
	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/roles"
	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/workflow"
)

// Profile is the workflow profile every task's workflow follows.
const Profile = "odd"

// PreWorkStages are the stages recorded, in order, before the work of a task starts: the profile's
// stages that the definition of the task already did.
var PreWorkStages = []string{"authorize", "explore", "resolve-uncertainty", "classify", "track-if-substantial"}

// The steps of Open, as an error names them.
const (
	StepCreate = "create"
	StepStart  = "start"
	StepStages = "record the five stages"
	StepBind   = "bind"
)

// Sources reads the two files Open starts from, in the repository of the session.
type Sources interface {
	// Goal returns the goal file at override, or the feature's default one when override is empty.
	Goal(feature, override string) ([]byte, error)
	// Document returns the bytes of the feature document odd/tasks/<feature>.md as they are on disk.
	Document(feature string) ([]byte, error)
}

// Workflows is the part of workflow.Lifecycle that Open uses.
type Workflows interface {
	Create(projectID, workflowID, projectIdentity string, g goal.Goal, profileName, roleChainID string) (workflow.State, error)
	Start(projectID, workflowID string) (workflow.State, error)
	RecordStage(projectID, workflowID, stage string) (workflow.State, error)
	Status(projectID, workflowID string) (workflow.Classification, workflow.State, error)
}

// Binder is the part of projection/app's BindWorkflow that Open uses.
type Binder interface {
	Bind(req projapp.BindRequest) (projection.Binding, error)
}

// Open is the use case 'workflow open'.
type Open struct {
	Sources   Sources
	Chains    roles.ChainLog
	Workflows Workflows
	Binder    Binder
	// Identity is the shared identity of the project that Create records for the workflow.
	Identity func(project string) string
}

// OpenRequest asks Open to open the workflow of Task of Feature, binding the repository that holds Dir.
type OpenRequest struct {
	Feature, Task, GoalPath, Dir string
}

// Opened says what Open opened.
type Opened struct {
	Workflow string `json:"workflow"`
	Chain    string `json:"chain"`
	Goal     string `json:"goal"`
	Project  string `json:"project"`
	Status   string `json:"status"`
	Bound    bool   `json:"bound"`
}

// RefusedError is a refusal made before anything was written.
type RefusedError struct{ Reason string }

func (e *RefusedError) Error() string { return e.Reason }

// StepError is the failure of one step after the steps in Done wrote.
type StepError struct {
	Done []string
	Step string
	Err  error
}

func (e *StepError) Error() string {
	done := "none"
	if len(e.Done) > 0 {
		done = strings.Join(e.Done, ", ")
	}
	return fmt.Sprintf("%s failed (done: %s): %v", e.Step, done, e.Err)
}

func (e *StepError) Unwrap() error { return e.Err }

func refuse(format string, args ...any) error {
	return &RefusedError{Reason: fmt.Sprintf(format, args...)}
}

// Open opens the workflow of the task. It refuses, before writing anything, a goal that is missing,
// invalid or of another goal id, a task that is not marked as designed, a chain that already
// has records and a workflow that already exists.
func (o Open) Open(req OpenRequest) (Opened, error) {
	if !oddtask.ValidFeature(req.Feature) {
		return Opened{}, refuse("feature %q is not a feature name", req.Feature)
	}
	if !oddtask.ValidTask(req.Task) {
		return Opened{}, refuse("task %q is not a task id", req.Task)
	}
	g, err := o.readGoal(req)
	if err != nil {
		return Opened{}, err
	}
	docBytes, err := o.Sources.Document(req.Feature)
	if err != nil {
		return Opened{}, refuse("read feature document: %v", err)
	}
	docPath := "odd/tasks/" + req.Feature + ".md"
	_, reason := oddtask.ShapedBy(docPath, oddtask.ParseDocument(string(docBytes)), req.Task)
	if reason != "" {
		return Opened{}, refuse("%s", reason)
	}

	name := req.Feature + "-" + strings.ToLower(req.Task)
	project := g.ProjectID
	if err := o.checkFree(project, req.Feature, name); err != nil {
		return Opened{}, err
	}

	var done []string
	step := func(name string, err error) error {
		if err != nil {
			return &StepError{Done: done, Step: name, Err: err}
		}
		done = append(done, name)
		return nil
	}
	state, err := o.Workflows.Create(project, name, o.Identity(project), g, Profile, name)
	if err := step(StepCreate, err); err != nil {
		return Opened{}, err
	}
	state, err = o.Workflows.Start(project, name)
	if err := step(StepStart, err); err != nil {
		return Opened{}, err
	}
	for i, stage := range PreWorkStages {
		if state, err = o.Workflows.RecordStage(project, name, stage); err != nil {
			recorded := "none"
			if i > 0 {
				recorded = strings.Join(PreWorkStages[:i], ", ")
			}
			err = fmt.Errorf("stage %s failed after recording %s: %w", stage, recorded, err)
			break
		}
	}
	if err := step(StepStages, err); err != nil {
		return Opened{}, err
	}
	_, err = o.Binder.Bind(projapp.BindRequest{Dir: req.Dir, ProjectID: project, WorkflowID: name})
	if err := step(StepBind, err); err != nil {
		return Opened{}, err
	}
	return Opened{Workflow: name, Chain: name, Goal: req.Feature, Project: project, Status: string(state.Status), Bound: true}, nil
}

// readGoal reads the goal file and holds it to the feature: its goal id is the feature's name.
func (o Open) readGoal(req OpenRequest) (goal.Goal, error) {
	data, err := o.Sources.Goal(req.Feature, req.GoalPath)
	if err != nil {
		return goal.Goal{}, refuse("read goal: %v", err)
	}
	g, err := goal.Parse(data)
	if err != nil {
		return goal.Goal{}, refuse("parse goal: %v", err)
	}
	if g.GoalID != req.Feature {
		return goal.Goal{}, refuse("the goal file declares goal_id %q, want %q (the feature)", g.GoalID, req.Feature)
	}
	return g, nil
}

// checkFree refuses a chain that already has records and a workflow that already exists.
func (o Open) checkFree(project, feature, name string) error {
	records, err := o.Chains.LoadChain(project, feature, name)
	if err != nil {
		return refuse("read role chain %s: %v", name, err)
	}
	if len(records) > 0 {
		return refuse("role chain %s already has %d records", name, len(records))
	}
	classification, _, err := o.Workflows.Status(project, name)
	if err != nil {
		return refuse("read workflow %s: %v", name, err)
	}
	if classification != workflow.ClassificationAbsent {
		return refuse("workflow %s of project %s already exists (%s)", name, project, classification)
	}
	return nil
}
