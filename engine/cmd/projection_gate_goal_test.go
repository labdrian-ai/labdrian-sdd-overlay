package main

import (
	"strings"
	"testing"
)

// The goal of a read. The gate checked a goal (C23 M5 decision 3) for the longterm-mem query alone,
// which remove-longterm-mem-5 retired. Under scope goal it now holds a read of Engram to the plan's
// project, as under any scope, and checks no goal: no tool of a plan names one.

// runningUnderGoal creates a running odd workflow whose Goal (version 3) narrows its plan to scope
// goal over engram, goal goal-1 of project, and binds the repository to it.
func (e hookEnv) runningUnderGoal(t *testing.T, project, wf string) {
	t.Helper()
	e.runningNarrowedBy(t, project, wf, directiveJSONOf("goal", "engram"))
}

// runningNarrowedBy creates a running odd workflow whose Goal (version 3) carries the memory directive
// given as JSON, and binds the repository to it.
func (e hookEnv) runningNarrowedBy(t *testing.T, project, wf, directive string) {
	t.Helper()
	goal := writeMemoryTestFile(t, e.dir, project+"-"+wf+"-goal.json", memoryTestGoalV3JSON(project, "goal-1", directive))
	phase6MustExitZeroWith(t, e.deps, "create", []string{"create", "--project", project, "--workflow", wf, "--goal", goal, "--profile", "odd"}, e.dir)
	e.step(t, project, wf, "start")
	mustBindOK(t, e.repo, project, wf)
}

// queryArgsWithGoal is queryArgs with a goal argument, none when goal is nil.
func queryArgsWithGoal(project, goal any) map[string]any {
	in := queryArgs(project)
	if goal != nil {
		in["goal"] = goal
	}
	return in
}

// TestPreToolUseChecksNoGoalOfAMemorycardSearchUnderScopeGoal: a search of the plan's project passes
// whatever goal it names, or none, and a search of another project is denied for its project alone.
func TestPreToolUseChecksNoGoalOfAMemorycardSearchUnderScopeGoal(t *testing.T) {
	for _, tool := range queryTools {
		t.Run(tool, func(t *testing.T) {
			e := newHookEnv(t)
			e.runningUnderGoal(t, "proj-1", "wf-1")
			for _, goal := range []any{"goal-1", "goal-2", nil, 7} {
				assertSilent(t, "the plan's project", e.gate(t, e.repo, tool, queryArgsWithGoal("proj-1", goal)))
			}
			reason := decodeDeny(t, e.gate(t, e.repo, tool, queryArgsWithGoal("proj-2", "goal-1")))
			for _, want := range []string{`"proj-2"`, `"proj-1"`, "trysm workflow unbind"} {
				if !strings.Contains(reason, want) {
					t.Errorf("reason %q does not contain %q", reason, want)
				}
			}
			if strings.Contains(reason, "goal") {
				t.Errorf("reason %q speaks of a goal, want the project denial alone", reason)
			}
		})
	}
}

// TestPreToolUseNeverChecksTheGoalOfASearchUnderScopeProject: odd is scope project, so the goal
// argument passes unchecked.
func TestPreToolUseNeverChecksTheGoalOfASearchUnderScopeProject(t *testing.T) {
	e := newHookEnv(t)
	e.running(t, "proj-1", "wf-1", "odd")
	for _, goal := range []any{nil, "goal-2", "goal-1", 7} {
		assertSilent(t, "scope project", e.gate(t, e.repo, "mcp__memorycard__mem_search", queryArgsWithGoal("proj-1", goal)))
	}
}
