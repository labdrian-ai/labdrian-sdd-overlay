package projection_test

// The degradation lines of C23 M8 (docs/architecture/adr-c23-m8-session-availability.md): the
// instructions block says, for each source of the plan that the session-time probe found unavailable,
// not to read it and why. It is information only: the plan and the gate are not changed by a probe.

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/memoryscope"
	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/projection"
	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/workflow"
	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/workflowprofile"
)

const (
	projectSourcesLine = "- Read memory only from: engram, procedural-skills. A read from any other source is denied."
	// projectNameLine is the line that names the Engram project of the workflows of these tests (the
	// last segment of the identity github.com/acme/proj-1).
	projectNameLine = `- Engram and memorycard reads (mem_search, mem_context) name project "proj-1".`
)

// probeAnswering is a probe that answers with av, and records the sources it was asked about.
func probeAnswering(asked *[]memoryscope.Source, av ...projection.SourceAvailability) projection.SourceProber {
	return func(sources []memoryscope.Source) []projection.SourceAvailability {
		*asked = append(*asked, sources...)
		return av
	}
}

func blockWith(w *workflow.Loaded, probe projection.SourceProber) string {
	return projection.InstructionsBlock(validBinding(), w.State, lastSegment, probe)
}

func lines(block string) []string { return strings.Split(block, "\n") }

// An unavailable source of the plan gets one line right after the sources line, with the reason;
// an available one gets none.
func TestAnUnavailableSourceOfThePlanGetsOneDegradationLine(t *testing.T) {
	w := withIdentity(loadedWorkflow("odd", workflow.StatusRunning), "github.com/acme/proj-1")
	var asked []memoryscope.Source
	probe := probeAnswering(&asked,
		projection.SourceAvailability{Source: memoryscope.SourceEngram, Available: true},
		projection.SourceAvailability{Source: memoryscope.SourceProceduralSkills, Available: false, Detail: "no procedural skills lock: none installed"},
	)
	got := lines(blockWith(w, probe))
	want := []string{
		"trysm memory instructions (workflow wf-1, scope project):",
		projectSourcesLine,
		"- Do not read procedural-skills: it is unavailable in this session (no procedural skills lock: none installed).",
		instructionsMemorycard,
		projectNameLine,
		instructionsWrites,
		instructionsProcedural,
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("InstructionsBlock() lines =\n%q\nwant\n%q", got, want)
	}
	wantAsked := []memoryscope.Source{memoryscope.SourceEngram, memoryscope.SourceProceduralSkills}
	if !reflect.DeepEqual(asked, wantAsked) {
		t.Errorf("the probe was asked about %v, want the sources of the plan %v", asked, wantAsked)
	}

	// Two sources down: one line for each, in the order of the plan.
	asked = nil
	both := probeAnswering(&asked,
		projection.SourceAvailability{Source: memoryscope.SourceEngram, Available: false, Detail: "the memorycard program failed: exit status 1"},
		projection.SourceAvailability{Source: memoryscope.SourceProceduralSkills, Available: false, Detail: "no procedural skills lock: none installed"},
	)
	wantBoth := []string{
		"trysm memory instructions (workflow wf-1, scope project):",
		projectSourcesLine,
		"- Do not call the memorycard tools: memorycard is unavailable in this session (the memorycard program failed: exit status 1), though the plan allows its reads and does not limit its writes.",
		"- Do not read procedural-skills: it is unavailable in this session (no procedural skills lock: none installed).",
		instructionsMemorycard,
		projectNameLine,
		instructionsWrites,
		instructionsProcedural,
	}
	if got := lines(blockWith(w, both)); !reflect.DeepEqual(got, wantBoth) {
		t.Errorf("InstructionsBlock() lines with two sources down =\n%q\nwant\n%q", got, wantBoth)
	}
}

// A plan that still lists the retired source longterm-mem (a log written before it was retired,
// remove-longterm-mem-5) gets the line any source gets that the probe says is unavailable: the block
// has no text of its own for the source.
func TestARetiredSourceOfARecordedPlanGetsTheGenericDegradationLine(t *testing.T) {
	w := withSnapshot(loadedWorkflow("", workflow.StatusRunning), snapshotProfile())
	w.State.ProfileSnapshot.MemoryDefault.Sources = []workflowprofile.MemorySource{workflowprofile.MemorySourceEngram, workflowprofile.MemorySourceLongtermMem}
	var asked []memoryscope.Source
	probe := probeAnswering(&asked,
		projection.SourceAvailability{Source: memoryscope.SourceEngram, Available: true},
		projection.SourceAvailability{Source: memoryscope.SourceLongtermMem, Available: false, Detail: "no availability check exists for this source"},
	)
	if got := lines(blockWith(w, probe)); !slices.Contains(got, "- Do not read longterm-mem: it is unavailable in this session (no availability check exists for this source).") {
		t.Errorf("the block of a plan that lists the retired source lost its generic line: %q", got)
	}
	if want := []memoryscope.Source{memoryscope.SourceEngram, memoryscope.SourceLongtermMem}; !reflect.DeepEqual(asked, want) {
		t.Errorf("the probe was asked about %v, want the sources of the plan %v", asked, want)
	}
}

// The probe of source engram asks memorycard, whose reads are of source engram, so when it is
// unavailable the block names the memorycard tools and says the plan still allows its reads: the gate
// reads no probe. A source other than engram keeps its own line.
func TestAnUnavailableEngramSourceNamesTheMemorycardTools(t *testing.T) {
	w := withIdentity(loadedWorkflow("odd", workflow.StatusRunning), "github.com/acme/proj-1")
	for name, tt := range map[string]struct{ detail, line string }{
		"with a detail": {"the memorycard program failed: exit status 1", "- Do not call the memorycard tools: memorycard is unavailable in this session (the memorycard program failed: exit status 1), though the plan allows its reads and does not limit its writes."},
		"no detail":     {"", "- Do not call the memorycard tools: memorycard is unavailable in this session, though the plan allows its reads and does not limit its writes."},
	} {
		var asked []memoryscope.Source
		probe := probeAnswering(&asked,
			projection.SourceAvailability{Source: memoryscope.SourceEngram, Available: false, Detail: tt.detail},
			projection.SourceAvailability{Source: memoryscope.SourceProceduralSkills, Available: true},
		)
		got := lines(blockWith(w, probe))
		want := []string{
			"trysm memory instructions (workflow wf-1, scope project):",
			projectSourcesLine,
			tt.line,
			instructionsMemorycard,
			projectNameLine,
			instructionsWrites,
			instructionsProcedural,
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s: InstructionsBlock() lines =\n%q\nwant\n%q", name, got, want)
		}
		for _, line := range got {
			if strings.HasPrefix(line, "- Do not read ") || (strings.HasPrefix(line, "- Do not call the ") && !strings.HasPrefix(line, "- Do not call the memorycard tools")) {
				t.Errorf("%s: the block says not to read a source or names tools other than memorycard's, though only the engram source is down: %q", name, line)
			}
		}
	}
}

// An engram source with no store yet (memorycard creates it when it first opens it) gets a line that
// names memorycard and forbids no tool: the write that creates the store is never banned. The mark
// changes nothing for any other source.
func TestAnEngramSourceWithNoStoreYetForbidsNoTool(t *testing.T) {
	w := withIdentity(loadedWorkflow("odd", workflow.StatusRunning), "github.com/acme/proj-1")
	for name, tt := range map[string]struct{ detail, line string }{
		"with a detail": {"the memorycard store /h/.memorycard/memory.db does not exist", "- memorycard has no store yet (the memorycard store /h/.memorycard/memory.db does not exist): memorycard creates it when it first opens it, so its reads find nothing until a record is saved."},
		"no detail":     {"", "- memorycard has no store yet: memorycard creates it when it first opens it, so its reads find nothing until a record is saved."},
	} {
		var asked []memoryscope.Source
		probe := probeAnswering(&asked,
			projection.SourceAvailability{Source: memoryscope.SourceEngram, Available: false, Uncreated: true, Detail: tt.detail},
			projection.SourceAvailability{Source: memoryscope.SourceProceduralSkills, Available: true},
		)
		got := lines(blockWith(w, probe))
		want := []string{
			"trysm memory instructions (workflow wf-1, scope project):",
			projectSourcesLine,
			tt.line,
			instructionsMemorycard,
			projectNameLine,
			instructionsWrites,
			instructionsProcedural,
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s: InstructionsBlock() lines =\n%q\nwant\n%q", name, got, want)
		}
		for _, line := range got {
			if strings.HasPrefix(line, "- Do not") {
				t.Errorf("%s: the block with no store yet forbids something: %q", name, line)
			}
		}
		if !slices.Contains(got, instructionsWrites) {
			t.Errorf("%s: the block lost the line that says writes are not limited", name)
		}
	}

	var asked []memoryscope.Source
	other := probeAnswering(&asked,
		projection.SourceAvailability{Source: memoryscope.SourceProceduralSkills, Available: false, Uncreated: true, Detail: "no procedural skills lock: none installed"},
	)
	if got := lines(blockWith(w, other)); !slices.Contains(got, "- Do not read procedural-skills: it is unavailable in this session (no procedural skills lock: none installed).") {
		t.Errorf("an unavailable procedural-skills marked Uncreated lost its generic line: %q", got)
	}
}

// With every source available, or with no probe at all, the block is the one it was before M8.
func TestTheBlockIsUnchangedWhenEverySourceIsAvailableOrThereIsNoProbe(t *testing.T) {
	w := withIdentity(loadedWorkflow("odd", workflow.StatusRunning), "github.com/acme/proj-1")
	plain := blockWith(w, nil)
	var asked []memoryscope.Source
	allUp := probeAnswering(&asked,
		projection.SourceAvailability{Source: memoryscope.SourceEngram, Available: true},
		projection.SourceAvailability{Source: memoryscope.SourceProceduralSkills, Available: true},
	)
	if got := blockWith(w, allUp); got != plain {
		t.Errorf("a block with every source available =\n%s\nwant the block without a probe\n%s", got, plain)
	}
	if strings.Contains(plain, "Do not read") {
		t.Errorf("a block with no probe says not to read a source:\n%s", plain)
	}
}

// A source the plan does not include is never reported, even if the probe answers for it, and a
// source the probe says nothing about is not reported either.
func TestOnlyTheSourcesOfThePlanAreReported(t *testing.T) {
	eng := memoryscope.SourceEngram
	w := withIdentity(narrowedWorkflow(narrowerDirective(memoryscope.ScopeProject, eng), nil, nil), "github.com/acme/proj-1")
	var asked []memoryscope.Source
	probe := probeAnswering(&asked,
		projection.SourceAvailability{Source: memoryscope.SourceProceduralSkills, Available: false, Detail: "not in the plan"},
	)
	got := blockWith(w, probe)
	if strings.Contains(got, "Do not read") {
		t.Errorf("the block reports a source the plan excludes, or one the probe did not answer for:\n%s", got)
	}
	if want := []memoryscope.Source{eng}; !reflect.DeepEqual(asked, want) {
		t.Errorf("the probe was asked about %v, want only %v", asked, want)
	}
}

// Under scope none there is nothing to read, so nothing is probed and nothing is reported.
func TestUnderScopeNoneNothingIsProbed(t *testing.T) {
	w := withIdentity(narrowedWorkflow(narrowerDirective(memoryscope.ScopeNone), nil, nil), "github.com/acme/proj-1")
	called := false
	probe := func([]memoryscope.Source) []projection.SourceAvailability {
		called = true
		return nil
	}
	got := blockWith(w, probe)
	if called {
		t.Error("the probe ran under scope none")
	}
	if got != blockWith(w, nil) {
		t.Errorf("a block under scope none changed with a probe:\n%s", got)
	}
}

// A reason from outside is one line, bounded, with no control characters.
func TestADegradationReasonIsSanitizedAndBounded(t *testing.T) {
	w := withIdentity(loadedWorkflow("odd", workflow.StatusRunning), "github.com/acme/proj-1")
	for prefix, uncreated := range map[string]bool{"- Do not call the memorycard tools": false, "- memorycard has no store yet": true} {
		var asked []memoryscope.Source
		probe := probeAnswering(&asked, projection.SourceAvailability{
			Source:    memoryscope.SourceEngram,
			Available: false,
			Uncreated: uncreated,
			Detail:    "line one\nline two\x1b[31m" + strings.Repeat("x", 4000),
		})
		found := false
		for _, line := range lines(blockWith(w, probe)) {
			if strings.HasPrefix(line, prefix) {
				found = true
				if strings.ContainsAny(line, "\x1b\r") || len([]rune(line)) > 600 {
					t.Errorf("the degradation line is not one bounded line: %q", line)
				}
			}
		}
		if !found {
			t.Errorf("the unavailable source has no line starting %q", prefix)
		}
	}
}

// A probe that panics costs the lines, never the block.
func TestAProbeThatPanicsCostsTheLinesNotTheBlock(t *testing.T) {
	w := withIdentity(loadedWorkflow("odd", workflow.StatusRunning), "github.com/acme/proj-1")
	probe := func([]memoryscope.Source) []projection.SourceAvailability { panic("probe failed") }
	if got, want := blockWith(w, probe), blockWith(w, nil); got != want {
		t.Errorf("a panicking probe changed the block:\n%s\nwant\n%s", got, want)
	}
}
