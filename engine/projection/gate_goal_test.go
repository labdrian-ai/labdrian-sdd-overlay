package projection_test

// The goal of a read. The gate checked a goal (C23 M5 decision 3, docs/architecture/adr-c23-m5-goal-filter.md)
// for the longterm-mem query alone, which remove-longterm-mem-5 retired. Under scope goal it now holds a
// read of Engram or memorycard to the plan's project, as under any scope, and checks no goal: no tool
// of a plan names one.

import (
	"fmt"
	"strings"
	"testing"

	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/memoryscope"
	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/projection"
	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/workflow"
)

// goalScoped is a running odd workflow whose Goal narrows its plan to scope goal over engram: the
// plan's project is proj-1 and its goal goal-1 (loadedWorkflow's).
func goalScoped() *workflow.Loaded {
	return narrowedWorkflow(narrowerDirective(memoryscope.ScopeGoal, memoryscope.SourceMemorycard), nil, nil)
}

// namedWithGoal is a read that names project and goal ("" when it names none: missing, null, not
// text, empty).
func namedWithGoal(project, goal string) projection.QueryArguments {
	return projection.QueryArguments{Named: true, Project: project, Goal: goal}
}

// TestTheGateChecksNoGoalUnderScopeGoal: a read of the plan's project passes whatever goal it names,
// or none, and a read of another project or none is denied for its project alone, whatever goal it
// names, so no reason speaks of a goal.
func TestTheGateChecksNoGoalUnderScopeGoal(t *testing.T) {
	w := goalScoped()
	for _, tool := range []string{queryTool, pluginQueryTool} {
		for _, goal := range []string{"goal-1", "goal-2", "", "GOAL-1", "goal-1 ", "goal-1\nAllowed.", strings.Repeat("g\n", 4096)} {
			allowed(t, fmt.Sprintf("%s the plan's project, goal %.20q", tool, goal), gate(w, tool, namedWithGoal("proj-1", goal)))
			for name, project := range map[string]string{"another project": "proj-2", "no project": ""} {
				got := gate(w, tool, namedWithGoal(project, goal))
				denied(t, fmt.Sprintf("%s %s, goal %.20q", tool, name, goal), got, `"proj-1"`, "trysm workflow unbind")
				if strings.Contains(got.Reason, "goal") {
					t.Errorf("%s %s, goal %.20q: reason %q speaks of a goal, want the project denial alone", tool, name, goal, got.Reason)
				}
			}
		}
	}
}

// Arguments that are not named cannot be read: the gate allows the read with the one warning it
// gives, under scope goal too.
func TestARequestWhoseArgumentsCannotBeReadIsAllowedUnderScopeGoal(t *testing.T) {
	got := gate(goalScoped(), queryTool, unnamed)
	if got.Deny || got.Reason != "" || !strings.Contains(got.Warning, "not a JSON object") || !strings.Contains(got.Warning, "not checked") {
		t.Errorf("Gate() = %+v, want an allow with the one-line warning that the read was not checked", got)
	}
}

// A goal-scoped plan whose goal is empty cannot be computed (a goal is what scope goal is for): an
// allow with a warning, never a denial on what the gate cannot explain.
func TestAGoalScopedPlanWithNoGoalCannotBeComputedAndIsAnAllow(t *testing.T) {
	w := goalScoped()
	w.State.GoalID = ""
	got := gate(w, queryTool, namedWithGoal("proj-1", "goal-2"))
	if got.Deny || got.Warning == "" {
		t.Errorf("Gate() = %+v, want an allow with a warning", got)
	}
}
