package projection_test

// Tests for the memory gate of C23 M4 (docs/architecture/adr-c23-m4-memory-gate.md): the plan's
// sources are enforced for every gated read (decision 1), writes are never gated (decision 2), a
// memorycard read that names a project must name the workflow's (decision 3), and a memorycard read
// by id passes when the plan includes memorycard (decision 4). No Engram tool is a memory read since
// S15 of phase 9.

import (
	"fmt"
	"strings"
	"testing"

	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/memoryscope"
	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/projection"
	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/workflow"
	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/workflowprofile"
)

const (
	searchTool          = "mcp__plugin_memorycard_memorycard__mem_search"
	bareSearchTool      = "mcp__memorycard__mem_search"
	contextTool         = "mcp__plugin_memorycard_memorycard__mem_context"
	observationTool     = "mcp__plugin_memorycard_memorycard__mem_get"
	memoryIdentity      = "github.com/acme/proj-1"
	memoryNameOfProject = "proj-1"
)

var (
	// memoryProjectReads name a project; memoryIDReads look a memory up by its id.
	memoryProjectReads = []string{searchTool, bareSearchTool, contextTool, "mcp__memorycard__mem_context"}
	memoryIDReads      = []string{observationTool, "mcp__memorycard__mem_get"}
	// engramTools are the tools of Engram, reads and writes: none is a memory read the gate checks (S15
	// of phase 9), so the gate has no opinion about any of them.
	engramTools = []string{
		"mcp__engram__mem_search", "mcp__engram__mem_context", "mcp__engram__mem_get_observation", "mcp__engram__mem_timeline",
		"mcp__plugin_engram_engram__mem_search", "mcp__plugin_engram_engram__mem_context",
		"mcp__plugin_engram_engram__mem_get_observation", "mcp__plugin_engram_engram__mem_timeline",
		"mcp__my-plugin_engram__mem_search", "mcp__engram__mem_save", "mcp__plugin_engram_engram__mem_save",
	}
	// memoryWrites are never gated, whatever the plan says.
	memoryWrites = []string{
		"mcp__plugin_engram_engram__mem_save", "mcp__plugin_engram_engram__mem_update", "mcp__plugin_engram_engram__mem_session_summary",
		"mcp__plugin_engram_engram__mem_save_prompt", "mcp__plugin_engram_engram__mem_judge", "mcp__engram__mem_save",
		"mcp__memorycard__mem_save", "mcp__memorycard__mem_update", "mcp__memorycard__mem_session",
	}
)

// memoryWorkflow is a running workflow of profile whose recorded identity is memoryIdentity, so
// memorycard names its project memoryNameOfProject.
func memoryWorkflow(profile string) *workflow.Loaded {
	w := loadedWorkflow(profile, workflow.StatusRunning)
	w.State.ProjectIdentity = memoryIdentity
	return w
}

// memoryRead is a read that names project, and asks for every project when all is true.
func memoryRead(project string, all bool) projection.QueryArguments {
	return projection.QueryArguments{Named: true, Project: project, AllProjects: all}
}

func warned(t *testing.T, label string, got projection.GateResult, wantIn ...string) {
	t.Helper()
	if got.Deny || got.Reason != "" || got.Warning == "" || strings.ContainsAny(got.Warning, "\n\r") || !strings.HasPrefix(got.Warning, "trysm:") {
		t.Fatalf("%s: Gate() = %+v, want an allow with a one-line warning", label, got)
	}
	for _, want := range wantIn {
		if !strings.Contains(got.Warning, want) {
			t.Errorf("%s: warning %q does not contain %q", label, got.Warning, want)
		}
	}
}

// --- which tools are memory reads ----------------------------------------------

// TestGateRecognizesTheMemoryReadsByTheirNamesAndNothingLooser: the memorycard reads are recognized
// strictly (a plugin prefix is allowed, a lookalike server name is not), and a write never is. No
// Engram tool is one (S15 of phase 9). Under scope none every recognized read is denied.
func TestGateRecognizesTheMemoryReadsByTheirNamesAndNothingLooser(t *testing.T) {
	for _, tool := range []struct {
		name string
		read bool
	}{
		{"mcp__engram__mem_search", false},
		{"mcp__engram__mem_context", false},
		{"mcp__engram__mem_get_observation", false},
		{"mcp__engram__mem_timeline", false},
		{"mcp__plugin_engram_engram__mem_search", false},
		{"mcp__plugin_engram_engram__mem_context", false},
		{"mcp__plugin_engram_engram__mem_get_observation", false},
		{"mcp__plugin_engram_engram__mem_timeline", false},
		{"mcp__my-plugin_engram__mem_search", false},
		{"mcp__memorycard__mem_get", true},
		{"mcp__plugin_x_memorycard__mem_get", true},
		{"mcp__a-b_c_memorycard__mem_get", true},
		{"mcp__engramx__mem_search", false},
		{"mcp__xengram__mem_search", false},
		{"mcp__plugin_xengram__mem_search", false},
		{"mcp__plugin_engram_engramx__mem_search", false},
		{"mcp__a__engram__mem_search", false},
		{"mcp__engram__mem_searchx", false},
		{"mcp__engram__mem_search_all", false},
		{"mcp__engram__mem_save", false},
		{"mcp__engram__mem_update", false},
		{"mcp__engram__mem_session_summary", false},
		{"mcp__engram__mem_current_project", false},
		{"mcp__engram__Mem_search", false},
		{"engram__mem_search", false},
		{"mcp_engram__mem_search", false},
		{"mcp__engram__mem_search ", false},
		{"mcp__engram__mem_search\n", false},
		{"mcp__memorycardx__mem_get", false},
		{"mcp__xmemorycard__mem_get", false},
		{"mcp__memorycard__mem_getx", false},
		{"mcp__memorycard__Mem_get", false},
		{"mcp__a__memorycard__mem_get", false},
		{"mcp__memorycard__mem_save", false},
		{"mcp__plugin_x_memorycard__mem_save", false},
	} {
		t.Run(fmt.Sprintf("%q", tool.name), func(t *testing.T) {
			if got := projection.GateRelevant(editTools, tool.name); got != tool.read {
				t.Errorf("GateRelevant = %v, want %v", got, tool.read)
			}
			got := gate(loadedWorkflow("standalone-minimal", workflow.StatusRunning), tool.name, named("proj-1"))
			if tool.read {
				denied(t, tool.name, got, "standalone-minimal", "permits no project", "trysm workflow unbind")
			} else {
				allowed(t, tool.name, got)
			}
		})
	}
}

// retiredLongtermTools are the tools of the longterm-mem server, in the forms the gate used to
// recognize (a bare server name and a plugin prefix): its query and get were memory reads of source
// longterm-mem until remove-longterm-mem-5 retired the source, and its promote never was.
var retiredLongtermTools = []string{
	"mcp__longterm-mem__query", "mcp__plugin_x_longterm-mem__query", "mcp__plugin_labdrian_longterm-mem__query",
	"mcp__longterm-mem__get", "mcp__plugin_x_longterm-mem__get",
	"mcp__longterm-mem__promote", "mcp__plugin_x_longterm-mem__promote",
}

// TestNoToolOfLongtermMemIsAMemoryRead (remove-longterm-mem-5): a call of the longterm-mem server is not
// a memory read: the gate has no opinion about it (GateRelevant is false and it never reads its
// arguments), and it is a plain allow in every profile of the catalog and every open status, under
// scope none, for a workflow that cannot be followed, and for a workflow whose recorded profile
// snapshot still lists the source longterm-mem (a log written before the source was retired).
func TestNoToolOfLongtermMemIsAMemoryRead(t *testing.T) {
	legacy := withSnapshot(loadedWorkflow("", workflow.StatusRunning), snapshotProfile())
	legacy.State.ProjectIdentity = memoryIdentity
	legacy.State.ProfileSnapshot.MemoryDefault.Sources = []workflowprofile.MemorySource{workflowprofile.MemorySourceMemorycard, workflowprofile.MemorySourceLongtermMem}
	if got := project(ownedBinding(), legacy).Context; !hasLine(got, planPrefix+"scope=goal sources=memorycard,longterm-mem project_id="+memoryIdentity+" goal_id=goal-1 write=none") {
		t.Fatalf("test bug: the legacy snapshot does not give a plan that lists longterm-mem:\n%s", got)
	}
	for _, tool := range retiredLongtermTools {
		t.Run(tool, func(t *testing.T) {
			if projection.GateRelevant(editTools, tool) || projection.GateRelevantCall(editTools, projection.ToolCall{Name: tool}) {
				t.Errorf("GateRelevant(%q) = true, want false: the gate has no tool of longterm-mem", tool)
			}
			for _, profile := range []string{"standalone-minimal", "sdd", "odd", "maintenance", "incident-recovery"} {
				for _, status := range openStatuses {
					w := memoryWorkflow(profile)
					w.State.Status = status
					allowed(t, profile+"/"+string(status), gate(w, tool, memoryRead("other", true)))
				}
			}
			allowed(t, "a workflow whose snapshot lists longterm-mem", gate(legacy, tool, memoryRead("other", true)))
			allowed(t, "a legacy workflow, no arguments", gate(legacy, tool, unnamed))
			reads := 0
			got := projection.Gate(projection.GateInput{
				Binding: ownedBinding(), Workflow: legacy, EditTools: editTools, MemoryProjectName: lastSegment,
				Call: projection.ToolCall{Name: tool, ReadQuery: func() projection.QueryArguments { reads++; return memoryRead("other", true) }},
			})
			allowed(t, "arguments", got)
			if reads != 0 {
				t.Errorf("the arguments of a longterm-mem call were read %d times, want 0", reads)
			}
		})
	}
}

// --- decision 1: the sources are enforced -------------------------------------

// TestGateDeniesAReadOfASourceThePlanExcludes: sdd's plan holds memorycard, so the memorycard reads
// of the right project pass, and a plan narrowed to procedural-skills denies every memorycard read,
// by id too, naming the source and the profile and advising unbind.
func TestGateDeniesAReadOfASourceThePlanExcludes(t *testing.T) {
	for _, profile := range []string{"sdd", "incident-recovery"} {
		w := memoryWorkflow(profile)
		for _, tool := range memoryProjectReads {
			allowed(t, profile+"/"+tool, gate(w, tool, memoryRead(memoryNameOfProject, false)))
		}
		for _, tool := range memoryIDReads {
			allowed(t, profile+"/"+tool, gate(w, tool, unnamed))
		}
	}

	onlyProcedural := narrowedWorkflow(narrowerDirective(memoryscope.ScopeProject, memoryscope.SourceProceduralSkills), nil, nil)
	onlyProcedural.State.ProjectIdentity = memoryIdentity
	for _, tool := range append(append([]string{}, memoryProjectReads...), memoryIDReads...) {
		denied(t, "narrowed/"+tool, gate(onlyProcedural, tool, memoryRead(memoryNameOfProject, false)),
			`does not include source "memorycard"`, `profile "odd"`, "memorycard read", "workflow wf-1 of project proj-1", "trysm workflow unbind")
	}
}

// TestGateDeniesEveryMemoryReadWhenThePlanHasNoProject: scope none has no sources, so each gated
// read is denied with the scope none wording the query always had.
func TestGateDeniesEveryMemoryReadWhenThePlanHasNoProject(t *testing.T) {
	w := loadedWorkflow("standalone-minimal", workflow.StatusRunning)
	for _, tool := range append(append([]string{}, memoryProjectReads...), memoryIDReads...) {
		denied(t, tool, gate(w, tool, memoryRead("proj-1", false)), "standalone-minimal", "permits no project", "(scope none)", "trysm workflow unbind")
	}
	denied(t, "memorycard wording of a search", gate(w, searchTool, unnamed), "every memorycard read is denied")
	denied(t, "memorycard wording", gate(w, "mcp__memorycard__mem_get", unnamed), "every memorycard read is denied", "to read it.")
}

// TestGateLetsAReadByIDThroughWhenThePlanIncludesItsSource: memorycard mem_get names no project; it
// passes whatever it carries and its arguments are never read (decision 4).
func TestGateLetsAReadByIDThroughWhenThePlanIncludesItsSource(t *testing.T) {
	w := memoryWorkflow("odd")
	for _, tool := range append([]string{"mcp__memorycard__mem_get", "mcp__plugin_x_memorycard__mem_get"}, memoryIDReads...) {
		reads := 0
		got := projection.Gate(projection.GateInput{
			Binding: ownedBinding(), Workflow: w, EditTools: editTools, MemoryProjectName: lastSegment,
			Call: projection.ToolCall{Name: tool, ReadQuery: func() projection.QueryArguments { reads++; return memoryRead("other", true) }},
		})
		allowed(t, tool, got)
		if reads != 0 {
			t.Errorf("%s: the arguments were read %d times, want 0", tool, reads)
		}
	}
}

// --- decision 2: writes are never gated -----------------------------------------

func TestGateNeverTouchesAMemoryWrite(t *testing.T) {
	for _, profile := range []string{"standalone-minimal", "sdd", "odd", "incident-recovery"} {
		for _, status := range openStatuses {
			w := loadedWorkflow(profile, status)
			for _, tool := range memoryWrites {
				if projection.GateRelevant(editTools, tool) {
					t.Errorf("GateRelevant(%q) = true, want false: a write is never gated", tool)
				}
				allowed(t, profile+"/"+string(status)+"/"+tool, gate(w, tool, memoryRead("other", true)))
			}
		}
	}
}

// --- decision 3: the project check ----------------------------------------------

// TestGateComparesTheProjectOfAMemoryReadWithTheMemoryProjectNameOfTheIdentity: mem_search and
// mem_context must name the project memorycard knows the workflow's identity by; another one, none,
// or every project is denied.
func TestGateComparesTheProjectOfAMemoryReadWithTheMemoryProjectNameOfTheIdentity(t *testing.T) {
	w := memoryWorkflow("odd")
	for _, tool := range memoryProjectReads {
		t.Run(tool, func(t *testing.T) {
			allowed(t, "the memorycard name", gate(w, tool, memoryRead(memoryNameOfProject, false)))
			denied(t, "the identity itself", gate(w, tool, memoryRead(memoryIdentity, false)),
				`asks for project "github.com/acme/proj-1"`, `permits only project "proj-1"`, `Name project "proj-1"`, "trysm workflow unbind")
			denied(t, "another project", gate(w, tool, memoryRead("other", false)), `"other"`, `"proj-1"`, "memorycard read")
			denied(t, "a case difference", gate(w, tool, memoryRead("PROJ-1", false)), `"PROJ-1"`)
			denied(t, "no project", gate(w, tool, memoryRead("", false)),
				"names no project", "missing, not a string, or empty", `"proj-1"`, "trysm workflow unbind")
			denied(t, "every project", gate(w, tool, memoryRead(memoryNameOfProject, true)),
				"every project", "all_projects", `"proj-1"`, "trysm workflow unbind")
			denied(t, "every project and none named", gate(w, tool, memoryRead("", true)), "all_projects")
			warned(t, "arguments that are not named", gate(w, tool, unnamed), "memorycard read", "not a JSON object", "not checked")
		})
	}
}

// TestTheProjectCheckUsesTheCallersNamingRule: the gate has no rule of its own for how memorycard
// names a project; it asks the one the caller gives, and with none it checks nothing and says so.
func TestTheProjectCheckUsesTheCallersNamingRule(t *testing.T) {
	w := memoryWorkflow("odd")
	with := func(name func(string) string, args projection.QueryArguments) projection.GateResult {
		return projection.Gate(projection.GateInput{Binding: ownedBinding(), Workflow: w, EditTools: editTools, MemoryProjectName: name,
			Call: projection.ToolCall{Name: searchTool, ReadQuery: reading(args)}})
	}
	marked := func(identity string) string { return "marked:" + identity }
	allowed(t, "the name the rule gives", with(marked, memoryRead("marked:"+memoryIdentity, false)))
	denied(t, "another name", with(marked, memoryRead(memoryNameOfProject, false)), `"marked:github.com/acme/proj-1"`)
	warned(t, "no rule", with(nil, memoryRead("other", false)), "memorycard read", "not checked")
}

// TestGateAllowsTheMemoryReadOfAWorkflowThatRecordedNoIdentity: a workflow created before M2 does
// not say which project the store knows it by.
func TestGateAllowsTheMemoryReadOfAWorkflowThatRecordedNoIdentity(t *testing.T) {
	w := loadedWorkflow("odd", workflow.StatusRunning)
	w.State.ProjectIdentity = ""
	for _, tool := range memoryProjectReads {
		for _, args := range []projection.QueryArguments{memoryRead("other", false), memoryRead("", true), unnamed} {
			warned(t, tool, gate(w, tool, args), "records no project identity", "memorycard read", "not checked")
		}
	}
	for _, tool := range memoryIDReads {
		allowed(t, tool, gate(w, tool, unnamed))
	}
}

// TestGateWarnsOnceForAMemoryReadWhenThePlanCannotBeComputed: an unknown is an allow.
func TestGateWarnsOnceForAMemoryReadWhenThePlanCannotBeComputed(t *testing.T) {
	w := loadedWorkflow("no-such-profile", workflow.StatusRunning)
	for _, tool := range append(append([]string{"mcp__memorycard__mem_get"}, memoryProjectReads...), memoryIDReads...) {
		warned(t, tool, gate(w, tool, memoryRead("other", true)), "no-such-profile", "not checked")
	}
}

// TestTheMemoryReadsAreGatedInEveryOpenStatusAndOnlyThen: like the query, while paused too.
func TestTheMemoryReadsAreGatedInEveryOpenStatusAndOnlyThen(t *testing.T) {
	for _, status := range openStatuses {
		w := loadedWorkflow("sdd", status)
		w.State.ProjectIdentity = memoryIdentity
		onlyProcedural := narrowedWorkflow(narrowerDirective(memoryscope.ScopeProject, memoryscope.SourceProceduralSkills), nil, nil)
		onlyProcedural.State.Status = status
		denied(t, string(status)+"/get", gate(onlyProcedural, observationTool, unnamed), `"memorycard"`)
		denied(t, string(status)+"/search", gate(w, searchTool, memoryRead("other", false)), `"other"`)
	}
	closed := loadedWorkflow("sdd", workflow.StatusClosed)
	closedProcedural := narrowedWorkflow(narrowerDirective(memoryscope.ScopeProject, memoryscope.SourceProceduralSkills), nil, nil)
	closedProcedural.State.Status = workflow.StatusClosed
	allowed(t, "closed/get", gate(closedProcedural, observationTool, unnamed))
	allowed(t, "closed/search", gate(closed, searchTool, memoryRead("other", false)))
}

// TestGateChecksNoEngramTool (S15 of phase 9): an Engram tool, a read or a write, is no memory read,
// so the gate has no opinion about it whatever the plan says: under scope none, under a plan that
// excludes the source, and for any project it names, and its arguments are never read.
func TestGateChecksNoEngramTool(t *testing.T) {
	onlyProcedural := narrowedWorkflow(narrowerDirective(memoryscope.ScopeProject, memoryscope.SourceProceduralSkills), nil, nil)
	onlyProcedural.State.ProjectIdentity = memoryIdentity
	for label, w := range map[string]*workflow.Loaded{
		"scope none":         loadedWorkflow("standalone-minimal", workflow.StatusRunning),
		"plan with a source": memoryWorkflow("sdd"),
		"narrowed plan":      onlyProcedural,
	} {
		for _, tool := range engramTools {
			if projection.GateRelevant(editTools, tool) {
				t.Errorf("GateRelevant(%q) = true, want false: no Engram tool is gated", tool)
			}
			reads := 0
			got := projection.Gate(projection.GateInput{
				Binding: ownedBinding(), Workflow: w, EditTools: editTools, MemoryProjectName: lastSegment,
				Call: projection.ToolCall{Name: tool, ReadQuery: func() projection.QueryArguments { reads++; return memoryRead("other", true) }},
			})
			allowed(t, label+"/"+tool, got)
			if reads != 0 {
				t.Errorf("%s/%s: the arguments were read %d times, want 0", label, tool, reads)
			}
		}
	}
}
