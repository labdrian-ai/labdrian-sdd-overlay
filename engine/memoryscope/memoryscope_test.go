package memoryscope

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/workflowprofile"
)

func TestParseDirectiveAcceptsValidRecords(t *testing.T) {
	tests := []struct {
		name        string
		json        string
		wantScope   Scope
		wantSources []Source
		wantWrite   string
	}{
		{
			name:        "scope none with empty sources",
			json:        `{"version":1,"scope":"none","sources":[],"write":"none"}`,
			wantScope:   ScopeNone,
			wantSources: []Source{},
			wantWrite:   "none",
		},
		{
			name:        "scope goal with one source",
			json:        `{"version":1,"scope":"goal","sources":["engram"],"write":"none"}`,
			wantScope:   ScopeGoal,
			wantSources: []Source{SourceLegacyEngram},
			wantWrite:   "none",
		},
		{
			name:        "scope project with every source that parses, the retired longterm-mem among them (remove-longterm-mem-5)",
			json:        `{"version":1,"scope":"project","sources":["engram","longterm-mem","procedural-skills"],"write":"none"}`,
			wantScope:   ScopeProject,
			wantSources: []Source{SourceLegacyEngram, SourceLongtermMem, SourceProceduralSkills},
			wantWrite:   "none",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d, err := ParseDirective([]byte(tt.json))
			if err != nil {
				t.Fatalf("ParseDirective(%q) error = %v, want nil", tt.json, err)
			}
			if d.Version != DirectiveVersion {
				t.Errorf("Version = %d, want %d", d.Version, DirectiveVersion)
			}
			if d.Scope != tt.wantScope {
				t.Errorf("Scope = %q, want %q", d.Scope, tt.wantScope)
			}
			if len(d.Sources) != len(tt.wantSources) {
				t.Fatalf("Sources = %v, want %v", d.Sources, tt.wantSources)
			}
			for i, s := range tt.wantSources {
				if d.Sources[i] != s {
					t.Errorf("Sources[%d] = %q, want %q", i, d.Sources[i], s)
				}
			}
			if d.Write != tt.wantWrite {
				t.Errorf("Write = %q, want %q", d.Write, tt.wantWrite)
			}
		})
	}
}

func TestParseDirectiveRejectsInvalidRecords(t *testing.T) {
	tests := []struct {
		name    string
		json    string
		wantErr string
	}{
		{
			name:    "unknown top-level field",
			json:    `{"version":1,"scope":"none","sources":[],"write":"none","extra":true}`,
			wantErr: "unknown",
		},
		{
			name:    "case-variant field",
			json:    `{"Version":1,"scope":"none","sources":[],"write":"none"}`,
			wantErr: "unknown",
		},
		{
			name:    "duplicate key",
			json:    `{"version":1,"version":1,"scope":"none","sources":[],"write":"none"}`,
			wantErr: "duplicate",
		},
		{
			name:    "trailing data",
			json:    `{"version":1,"scope":"none","sources":[],"write":"none"}{}`,
			wantErr: "trailing data",
		},
		{
			name:    "invalid utf8",
			json:    "{\"version\":1,\"scope\":\"none\",\"sources\":[],\"write\":\"none\xff\"}",
			wantErr: "UTF-8",
		},
		{
			name:    "wrong version",
			json:    `{"version":2,"scope":"none","sources":[],"write":"none"}`,
			wantErr: "version",
		},
		{
			name:    "unknown scope",
			json:    `{"version":1,"scope":"team","sources":[],"write":"none"}`,
			wantErr: "scope",
		},
		{
			name:    "null sources",
			json:    `{"version":1,"scope":"none","sources":null,"write":"none"}`,
			wantErr: "non-null",
		},
		{
			name:    "unknown source",
			json:    `{"version":1,"scope":"goal","sources":["unknown-source"],"write":"none"}`,
			wantErr: "source",
		},
		{
			name:    "duplicate source",
			json:    `{"version":1,"scope":"goal","sources":["engram","engram"],"write":"none"}`,
			wantErr: "duplicate source",
		},
		{
			name:    "scope none with non-empty sources",
			json:    `{"version":1,"scope":"none","sources":["engram"],"write":"none"}`,
			wantErr: "empty sources",
		},
		{
			name:    "write not none",
			json:    `{"version":1,"scope":"goal","sources":["engram"],"write":"all"}`,
			wantErr: "write",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := ParseDirective([]byte(tt.json))
			if err == nil {
				t.Fatalf("ParseDirective(%q) error = nil, want error containing %q", tt.json, tt.wantErr)
			}
			if !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("ParseDirective(%q) error = %q, want it to contain %q", tt.json, err.Error(), tt.wantErr)
			}
		})
	}
}

// retiredSources are the members of the closed set that no profile default grants any more, and
// that still parse, so a record written while they were granted still loads
// (remove-longterm-mem-5).
var retiredSources = map[Source]bool{SourceLongtermMem: true, SourceLegacyEngram: true}

// Narrowers can only narrow, so a source or scope absent from every
// profile default is unreachable from any request. Every member of the
// closed set must be granted by at least one default, but the retired
// ones, which no default may grant.
func TestEverySourceAndScopeIsReachableFromSomeDefault(t *testing.T) {
	reachedSources := map[Source]bool{}
	reachedScopes := map[Scope]bool{}
	for _, name := range builtinProfileNames {
		d, err := DefaultFor(builtinProfile(t, name))
		if err != nil {
			t.Fatalf("DefaultFor(%q) error = %v, want nil", name, err)
		}
		reachedScopes[d.Scope] = true
		for _, s := range d.Sources {
			reachedSources[s] = true
		}
	}
	for s := range knownSources {
		switch {
		case retiredSources[s] && reachedSources[s]:
			t.Errorf("source %q is retired, and a profile default still grants it", s)
		case !retiredSources[s] && !reachedSources[s]:
			t.Errorf("source %q is not granted by any profile default, so no request can reach it", s)
		}
	}
	for _, sc := range []Scope{ScopeNone, ScopeGoal, ScopeProject} {
		if !reachedScopes[sc] {
			t.Errorf("scope %q is not granted by any profile default, so no request can reach it", sc)
		}
	}
}

var builtinProfileNames = []string{"odd", "sdd", "standalone-minimal", "maintenance", "incident-recovery"}

func builtinProfile(t *testing.T, name string) workflowprofile.WorkflowProfile {
	t.Helper()
	profile, err := workflowprofile.Resolve(name)
	if err != nil {
		t.Fatalf("workflowprofile.Resolve(%q) error = %v, want nil", name, err)
	}
	return profile
}

func TestDefaultForKnownProfiles(t *testing.T) {
	tests := []struct {
		profile     string
		wantScope   Scope
		wantSources []Source
	}{
		{"odd", ScopeProject, []Source{SourceMemorycard, SourceProceduralSkills}},
		{"sdd", ScopeProject, []Source{SourceMemorycard}},
		{"standalone-minimal", ScopeNone, nil},
		{"maintenance", ScopeProject, []Source{SourceMemorycard, SourceProceduralSkills}},
		{"incident-recovery", ScopeGoal, []Source{SourceMemorycard, SourceProceduralSkills}},
	}
	for _, tt := range tests {
		t.Run(tt.profile, func(t *testing.T) {
			d, err := DefaultFor(builtinProfile(t, tt.profile))
			if err != nil {
				t.Fatalf("DefaultFor(%q) error = %v, want nil", tt.profile, err)
			}
			if d.Scope != tt.wantScope {
				t.Errorf("DefaultFor(%q).Scope = %q, want %q", tt.profile, d.Scope, tt.wantScope)
			}
			if len(d.Sources) != len(tt.wantSources) {
				t.Fatalf("DefaultFor(%q).Sources = %v, want %v", tt.profile, d.Sources, tt.wantSources)
			}
			for i, s := range tt.wantSources {
				if d.Sources[i] != s {
					t.Errorf("DefaultFor(%q).Sources[%d] = %q, want %q", tt.profile, i, d.Sources[i], s)
				}
			}
			if err := d.Validate(); err != nil {
				t.Errorf("DefaultFor(%q) produced an invalid directive: %v", tt.profile, err)
			}
		})
	}
}

// The default is the typed data of the profile it is given, not what the catalog holds under the
// profile's name: a profile that is called "odd" and declares a narrower memory default gets that
// narrower directive. (That every non-Engram source a built-in default grants is named by the
// profile's memory_policy prose is checked where the profiles are declared, in workflowprofile.)
func TestDefaultForReadsTheProfilesOwnTypedData(t *testing.T) {
	profile := builtinProfile(t, "odd")
	profile.MemoryDefault = workflowprofile.MemoryDefault{Scope: workflowprofile.MemoryScopeGoal, Sources: []workflowprofile.MemorySource{workflowprofile.MemorySourceProceduralSkills}}

	d, err := DefaultFor(profile)

	if err != nil {
		t.Fatalf("DefaultFor error = %v, want nil", err)
	}
	if d.Scope != ScopeGoal || len(d.Sources) != 1 || d.Sources[0] != SourceProceduralSkills {
		t.Errorf("DefaultFor = %+v, want scope goal and only procedural-skills, as the profile declares", d)
	}
}

// A profile that declares no memory default, or one the directive rules refuse, has no default: it
// is refused with the profile named, and nothing is granted in its place.
func TestDefaultForRefusesAProfileWhoseMemoryDefaultIsNotADirective(t *testing.T) {
	for _, tc := range []struct {
		name    string
		def     workflowprofile.MemoryDefault
		wantErr string
	}{
		{"none declared", workflowprofile.MemoryDefault{}, "scope"},
		{"an unknown scope", workflowprofile.MemoryDefault{Scope: "team", Sources: []workflowprofile.MemorySource{}}, "scope"},
		{"an unknown source", workflowprofile.MemoryDefault{Scope: workflowprofile.MemoryScopeGoal, Sources: []workflowprofile.MemorySource{"notes"}}, "unknown source"},
		{"a duplicate source", workflowprofile.MemoryDefault{Scope: workflowprofile.MemoryScopeGoal, Sources: []workflowprofile.MemorySource{"engram", "engram"}}, "duplicate source"},
		{"sources at scope none", workflowprofile.MemoryDefault{Scope: workflowprofile.MemoryScopeNone, Sources: []workflowprofile.MemorySource{"engram"}}, "empty sources"},
		{"sources not declared", workflowprofile.MemoryDefault{Scope: workflowprofile.MemoryScopeGoal}, "non-null"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := DefaultFor(workflowprofile.WorkflowProfile{Name: "custom-profile", MemoryDefault: tc.def})
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) || !strings.Contains(err.Error(), "custom-profile") {
				t.Errorf("DefaultFor error = %v, want one naming custom-profile and containing %q", err, tc.wantErr)
			}
		})
	}
}

// The directive is the caller's own: changing its sources changes nothing in the profile it came from.
func TestTheDefaultIsDetachedFromTheProfile(t *testing.T) {
	profile := builtinProfile(t, "odd")
	d, err := DefaultFor(profile)
	if err != nil {
		t.Fatal(err)
	}
	d.Sources[0] = SourceProceduralSkills
	if profile.MemoryDefault.Sources[0] != workflowprofile.MemorySourceMemorycard {
		t.Errorf("the profile's sources became %v through the directive", profile.MemoryDefault.Sources)
	}
}

func TestResolveDoesNotListWhitespaceOnlyIdentifiersAsOmitted(t *testing.T) {
	none := Directive{Version: DirectiveVersion, Scope: ScopeNone, Sources: []Source{}, Write: "none"}
	plan, err := Resolve(none, "  ", "\t")
	if err != nil {
		t.Fatalf("Resolve error = %v, want nil", err)
	}
	if len(plan.OmittedFilters) != 0 {
		t.Errorf("plan.OmittedFilters = %v, want none for whitespace-only identifiers", plan.OmittedFilters)
	}
	project := Directive{Version: DirectiveVersion, Scope: ScopeProject, Sources: []Source{SourceMemorycard}, Write: "none"}
	plan, err = Resolve(project, "proj-1", " ")
	if err != nil {
		t.Fatalf("Resolve error = %v, want nil", err)
	}
	if len(plan.OmittedFilters) != 0 {
		t.Errorf("plan.OmittedFilters = %v, want none for a whitespace-only goal_id", plan.OmittedFilters)
	}
}

func TestResolveAppliesNarrowersInOrder(t *testing.T) {
	base := Directive{Version: DirectiveVersion, Scope: ScopeProject, Sources: []Source{SourceMemorycard, SourceLongtermMem, SourceProceduralSkills}, Write: "none"}
	goalNarrower := Directive{Version: DirectiveVersion, Scope: ScopeGoal, Sources: []Source{SourceMemorycard, SourceLongtermMem}, Write: "none"}
	handoffNarrower := Directive{Version: DirectiveVersion, Scope: ScopeGoal, Sources: []Source{SourceMemorycard}, Write: "none"}

	plan, err := Resolve(base, "proj-1", "goal-1", goalNarrower, handoffNarrower)
	if err != nil {
		t.Fatalf("Resolve error = %v, want nil", err)
	}
	if plan.Scope != ScopeGoal {
		t.Errorf("plan.Scope = %q, want %q", plan.Scope, ScopeGoal)
	}
	if len(plan.Sources) != 1 || plan.Sources[0] != SourceMemorycard {
		t.Errorf("plan.Sources = %v, want [memorycard]", plan.Sources)
	}
	if plan.Filters.ProjectID != "proj-1" || plan.Filters.GoalID != "goal-1" {
		t.Errorf("plan.Filters = %+v, want project_id=proj-1 goal_id=goal-1", plan.Filters)
	}
	if plan.Write != "none" {
		t.Errorf("plan.Write = %q, want none", plan.Write)
	}
	if strings.TrimSpace(plan.Authority) == "" {
		t.Error("plan.Authority must not be blank")
	}
}

func TestResolveWithNoNarrowersUsesBase(t *testing.T) {
	base := Directive{Version: DirectiveVersion, Scope: ScopeGoal, Sources: []Source{SourceMemorycard}, Write: "none"}
	plan, err := Resolve(base, "proj-1", "goal-1")
	if err != nil {
		t.Fatalf("Resolve error = %v, want nil", err)
	}
	if plan.Scope != ScopeGoal || len(plan.Sources) != 1 || plan.Sources[0] != SourceMemorycard {
		t.Errorf("plan = %+v, want the base directive unchanged", plan)
	}
}

func TestResolvePlanSourcesIsNonNilEvenWhenEmpty(t *testing.T) {
	noneScope := Directive{Version: DirectiveVersion, Scope: ScopeNone, Sources: []Source{}, Write: "none"}
	plan, err := Resolve(noneScope, "", "")
	if err != nil {
		t.Fatalf("Resolve error = %v, want nil", err)
	}
	if plan.Sources == nil {
		t.Error("plan.Sources must be a non-nil empty slice so it serializes as [] instead of null")
	}
	data, err := json.Marshal(plan)
	if err != nil {
		t.Fatalf("json.Marshal error = %v, want nil", err)
	}
	if strings.Contains(string(data), `"sources":null`) {
		t.Errorf("plan JSON = %s, want sources to serialize as []", data)
	}
}

func TestResolveRefusesWideningScope(t *testing.T) {
	base := Directive{Version: DirectiveVersion, Scope: ScopeGoal, Sources: []Source{SourceMemorycard}, Write: "none"}
	widerNarrower := Directive{Version: DirectiveVersion, Scope: ScopeProject, Sources: []Source{SourceMemorycard}, Write: "none"}

	_, err := Resolve(base, "proj-1", "goal-1", widerNarrower)
	if err == nil {
		t.Fatal("Resolve error = nil, want a widening refusal")
	}
	if !strings.Contains(err.Error(), "widens scope from goal to project") {
		t.Errorf("Resolve error = %q, want it to name the widening", err.Error())
	}
}

func TestResolveRefusesAddingSource(t *testing.T) {
	base := Directive{Version: DirectiveVersion, Scope: ScopeGoal, Sources: []Source{SourceMemorycard}, Write: "none"}
	extraSourceNarrower := Directive{Version: DirectiveVersion, Scope: ScopeGoal, Sources: []Source{SourceMemorycard, SourceLongtermMem}, Write: "none"}

	_, err := Resolve(base, "proj-1", "goal-1", extraSourceNarrower)
	if err == nil {
		t.Fatal("Resolve error = nil, want a source-widening refusal")
	}
	if !strings.Contains(err.Error(), "adds source longterm-mem") {
		t.Errorf("Resolve error = %q, want it to name the added source", err.Error())
	}
}

func TestResolveRejectsInvalidBaseOrNarrower(t *testing.T) {
	validBase := Directive{Version: DirectiveVersion, Scope: ScopeGoal, Sources: []Source{SourceMemorycard}, Write: "none"}
	invalid := Directive{Version: 99, Scope: ScopeGoal, Sources: []Source{SourceMemorycard}, Write: "none"}

	if _, err := Resolve(invalid, "proj-1", "goal-1"); err == nil {
		t.Fatal("Resolve with invalid base error = nil, want an error")
	}
	if _, err := Resolve(validBase, "proj-1", "goal-1", invalid); err == nil {
		t.Fatal("Resolve with invalid narrower error = nil, want an error")
	}
}

// A goal-scoped plan without a goal_id would advertise single-goal reads
// while its filters cover the whole project, so a blank goal_id is refused.
func TestResolveRequiresGoalIDForGoalScope(t *testing.T) {
	goalScope := Directive{Version: DirectiveVersion, Scope: ScopeGoal, Sources: []Source{SourceMemorycard}, Write: "none"}
	for _, goalID := range []string{"", "   "} {
		if plan, err := Resolve(goalScope, "proj-1", goalID); err == nil {
			t.Errorf("Resolve(scope goal, goal_id %q) = %+v, nil; want an error", goalID, plan)
		}
	}
	projectScope := Directive{Version: DirectiveVersion, Scope: ScopeProject, Sources: []Source{SourceMemorycard}, Write: "none"}
	narrowToGoal := Directive{Version: DirectiveVersion, Scope: ScopeGoal, Sources: []Source{SourceMemorycard}, Write: "none"}
	if plan, err := Resolve(projectScope, "proj-1", "", narrowToGoal); err == nil {
		t.Errorf("Resolve narrowed to scope goal with blank goal_id = %+v, nil; want an error", plan)
	}
}

func TestResolveRequiresProjectIDForGoalAndProjectScope(t *testing.T) {
	goalScope := Directive{Version: DirectiveVersion, Scope: ScopeGoal, Sources: []Source{SourceMemorycard}, Write: "none"}
	if _, err := Resolve(goalScope, "", "goal-1"); err == nil {
		t.Fatal("Resolve with blank project_id and scope goal error = nil, want an error")
	}
	projectScope := Directive{Version: DirectiveVersion, Scope: ScopeProject, Sources: []Source{SourceMemorycard}, Write: "none"}
	if _, err := Resolve(projectScope, "", ""); err == nil {
		t.Fatal("Resolve with blank project_id and scope project error = nil, want an error")
	}
}

func TestResolveOmitsGoalIDForProjectScope(t *testing.T) {
	projectScope := Directive{Version: DirectiveVersion, Scope: ScopeProject, Sources: []Source{SourceMemorycard}, Write: "none"}
	plan, err := Resolve(projectScope, "proj-1", "goal-1")
	if err != nil {
		t.Fatalf("Resolve error = %v, want nil", err)
	}
	if plan.Filters.ProjectID != "proj-1" {
		t.Errorf("plan.Filters.ProjectID = %q, want proj-1", plan.Filters.ProjectID)
	}
	if plan.Filters.GoalID != "" {
		t.Errorf("plan.Filters.GoalID = %q, want empty: goal_id is only for scope goal", plan.Filters.GoalID)
	}
}

func TestResolveOmitsFiltersForNoneScopeEvenWhenSupplied(t *testing.T) {
	noneScope := Directive{Version: DirectiveVersion, Scope: ScopeNone, Sources: []Source{}, Write: "none"}
	plan, err := Resolve(noneScope, "proj-1", "goal-1")
	if err != nil {
		t.Fatalf("Resolve(none, proj-1, goal-1) error = %v, want nil: a caller-supplied identifier for an unused scope is not an error", err)
	}
	if plan.Filters.ProjectID != "" || plan.Filters.GoalID != "" {
		t.Errorf("plan.Filters = %+v, want empty for scope none", plan.Filters)
	}

	plan, err = Resolve(noneScope, "", "")
	if err != nil {
		t.Fatalf("Resolve(none, \"\", \"\") error = %v, want nil", err)
	}
	if plan.Filters.ProjectID != "" || plan.Filters.GoalID != "" {
		t.Errorf("plan.Filters = %+v, want empty", plan.Filters)
	}
}

// A supplied identifier the effective scope does not use is never silently
// dropped: it is named in OmittedFilters, in the fixed order project_id then
// goal_id, so a caller pointing --goal at the wrong record for the effective
// scope gets a diagnostic instead of a plan that quietly differs from what
// they expected.
func TestResolveOmittedFiltersNamesEveryUnusedSuppliedIdentifier(t *testing.T) {
	noneScope := Directive{Version: DirectiveVersion, Scope: ScopeNone, Sources: []Source{}, Write: "none"}
	plan, err := Resolve(noneScope, "proj-1", "goal-1")
	if err != nil {
		t.Fatalf("Resolve error = %v, want nil", err)
	}
	if len(plan.OmittedFilters) != 2 || plan.OmittedFilters[0] != "project_id" || plan.OmittedFilters[1] != "goal_id" {
		t.Errorf("plan.OmittedFilters = %v, want [project_id goal_id]", plan.OmittedFilters)
	}

	plan, err = Resolve(noneScope, "", "")
	if err != nil {
		t.Fatalf("Resolve error = %v, want nil", err)
	}
	if len(plan.OmittedFilters) != 0 {
		t.Errorf("plan.OmittedFilters = %v, want empty: no blank identifier is listed", plan.OmittedFilters)
	}

	projectScope := Directive{Version: DirectiveVersion, Scope: ScopeProject, Sources: []Source{SourceMemorycard}, Write: "none"}
	plan, err = Resolve(projectScope, "proj-1", "goal-1")
	if err != nil {
		t.Fatalf("Resolve error = %v, want nil", err)
	}
	if len(plan.OmittedFilters) != 1 || plan.OmittedFilters[0] != "goal_id" {
		t.Errorf("plan.OmittedFilters = %v, want [goal_id]: project_id is used at scope project", plan.OmittedFilters)
	}

	plan, err = Resolve(projectScope, "proj-1", "")
	if err != nil {
		t.Fatalf("Resolve error = %v, want nil", err)
	}
	if len(plan.OmittedFilters) != 0 {
		t.Errorf("plan.OmittedFilters = %v, want empty: a blank goal_id is not listed", plan.OmittedFilters)
	}

	goalScope := Directive{Version: DirectiveVersion, Scope: ScopeGoal, Sources: []Source{SourceMemorycard}, Write: "none"}
	plan, err = Resolve(goalScope, "proj-1", "goal-1")
	if err != nil {
		t.Fatalf("Resolve error = %v, want nil", err)
	}
	if len(plan.OmittedFilters) != 0 {
		t.Errorf("plan.OmittedFilters = %v, want empty: both identifiers are used at scope goal", plan.OmittedFilters)
	}
}

// OmittedFilters must serialize as [] rather than null when empty, matching
// Sources's own non-nil-when-empty discipline.
func TestResolveOmittedFiltersSerializesAsEmptyArrayNotNull(t *testing.T) {
	goalScope := Directive{Version: DirectiveVersion, Scope: ScopeGoal, Sources: []Source{SourceMemorycard}, Write: "none"}
	plan, err := Resolve(goalScope, "proj-1", "goal-1")
	if err != nil {
		t.Fatalf("Resolve error = %v, want nil", err)
	}
	if plan.OmittedFilters == nil {
		t.Error("plan.OmittedFilters must be a non-nil empty slice so it serializes as [] instead of null")
	}
	data, err := json.Marshal(plan)
	if err != nil {
		t.Fatalf("json.Marshal error = %v, want nil", err)
	}
	if strings.Contains(string(data), `"omitted_filters":null`) {
		t.Errorf("plan JSON = %s, want omitted_filters to serialize as []", data)
	}
}

// The Plan wire shape is the external contract toward the Phase 7 runtime
// adapter: assert it directly on the serialized JSON, not just via Go struct
// field comparisons.
func TestPlanJSONWireShape(t *testing.T) {
	tests := []struct {
		name     string
		base     Directive
		project  string
		goal     string
		wantJSON string
	}{
		{
			name:    "scope none",
			base:    Directive{Version: DirectiveVersion, Scope: ScopeNone, Sources: []Source{}, Write: "none"},
			project: "",
			goal:    "",
			wantJSON: `{
  "scope": "none",
  "sources": [],
  "filters": {},
  "write": "none",
  "authority": "this plan executes no query and grants no memory write; executing it is a runtime adapter's responsibility outside this package (Phase 7)",
  "omitted_filters": []
}`,
		},
		{
			name:    "scope goal",
			base:    Directive{Version: DirectiveVersion, Scope: ScopeGoal, Sources: []Source{SourceMemorycard}, Write: "none"},
			project: "proj-1",
			goal:    "goal-1",
			wantJSON: `{
  "scope": "goal",
  "sources": [
    "memorycard"
  ],
  "filters": {
    "project_id": "proj-1",
    "goal_id": "goal-1"
  },
  "write": "none",
  "authority": "this plan executes no query and grants no memory write; executing it is a runtime adapter's responsibility outside this package (Phase 7)",
  "omitted_filters": []
}`,
		},
		{
			name:    "scope project",
			base:    Directive{Version: DirectiveVersion, Scope: ScopeProject, Sources: []Source{SourceMemorycard, SourceLongtermMem}, Write: "none"},
			project: "proj-1",
			goal:    "goal-1",
			wantJSON: `{
  "scope": "project",
  "sources": [
    "memorycard",
    "longterm-mem"
  ],
  "filters": {
    "project_id": "proj-1"
  },
  "write": "none",
  "authority": "this plan executes no query and grants no memory write; executing it is a runtime adapter's responsibility outside this package (Phase 7)",
  "omitted_filters": [
    "goal_id"
  ]
}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			plan, err := Resolve(tt.base, tt.project, tt.goal)
			if err != nil {
				t.Fatalf("Resolve error = %v, want nil", err)
			}
			data, err := json.MarshalIndent(plan, "", "  ")
			if err != nil {
				t.Fatalf("json.MarshalIndent error = %v, want nil", err)
			}
			if string(data) != tt.wantJSON {
				t.Errorf("plan JSON = %s, want %s", data, tt.wantJSON)
			}
		})
	}
}

// TestAStoredEngramSourceIsReadAsMemorycard: a directive written while the plan named Engram
// (trysm-cleanup U10) parses with the value it was written with, because the bytes of a log are
// hashed, and every reading that builds a plan takes it as memorycard: the ceiling, the check that
// a narrower narrows, and the plan itself. Nothing is rewritten and nothing new is written with it.
func TestAStoredEngramSourceIsReadAsMemorycard(t *testing.T) {
	stored, err := ParseDirective([]byte(`{"version":1,"scope":"project","sources":["engram","procedural-skills"],"write":"none"}`))
	if err != nil {
		t.Fatalf("ParseDirective(stored) error = %v, want nil", err)
	}
	if stored.Sources[0] != SourceLegacyEngram {
		t.Fatalf("parsed source = %q, want the value as written, %q", stored.Sources[0], SourceLegacyEngram)
	}
	current := Directive{Version: DirectiveVersion, Scope: ScopeGoal, Sources: []Source{SourceMemorycard}, Write: "none"}

	for name, c := range map[string]struct{ base, narrower Directive }{
		"a stored ceiling and a current narrower": {stored, current},
		"a current ceiling and a stored narrower": {current, Directive{Version: DirectiveVersion, Scope: ScopeGoal, Sources: []Source{SourceLegacyEngram}, Write: "none"}},
	} {
		plan, err := Resolve(c.base, "proj-1", "goal-1", c.narrower)
		if err != nil {
			t.Fatalf("%s: Resolve error = %v, want nil", name, err)
		}
		if !reflect.DeepEqual(plan.Sources, []Source{SourceMemorycard}) {
			t.Errorf("%s: plan.Sources = %v, want [memorycard]", name, plan.Sources)
		}
	}
	plan, err := Resolve(stored, "proj-1", "")
	if err != nil {
		t.Fatalf("Resolve(stored) error = %v, want nil", err)
	}
	if !reflect.DeepEqual(plan.Sources, []Source{SourceMemorycard, SourceProceduralSkills}) {
		t.Errorf("plan.Sources = %v, want [memorycard procedural-skills]", plan.Sources)
	}
	if stored.Sources[0] != SourceLegacyEngram {
		t.Errorf("Resolve changed the stored directive: Sources[0] = %q", stored.Sources[0])
	}
}

// TestTheTwoNamesOfMemorycardAreOneSource: a directive that lists the stored name and the current
// one lists the source twice, and the narrowing that adds the other name adds nothing.
func TestTheTwoNamesOfMemorycardAreOneSource(t *testing.T) {
	both := Directive{Version: DirectiveVersion, Scope: ScopeProject, Sources: []Source{SourceLegacyEngram, SourceMemorycard}, Write: "none"}
	if err := both.Validate(); err == nil || !strings.Contains(err.Error(), "duplicate source") {
		t.Errorf("Validate(both names) = %v, want a duplicate source", err)
	}
	stored := Directive{Version: DirectiveVersion, Scope: ScopeProject, Sources: []Source{SourceLegacyEngram}, Write: "none"}
	current := Directive{Version: DirectiveVersion, Scope: ScopeProject, Sources: []Source{SourceMemorycard}, Write: "none"}
	if err := CheckNarrows(stored, current); err != nil {
		t.Errorf("CheckNarrows(stored, current) = %v, want nil", err)
	}
	if err := CheckNarrows(current, stored); err != nil {
		t.Errorf("CheckNarrows(current, stored) = %v, want nil", err)
	}
}

// TestNoProfileGrantsTheStoredEngramName: the catalog names memorycard, so a workflow created now
// records the current name and the stored one is only ever read.
func TestNoProfileGrantsTheStoredEngramName(t *testing.T) {
	for _, name := range builtinProfileNames {
		profile := builtinProfile(t, name)
		for _, source := range profile.MemoryDefault.Sources {
			if source == workflowprofile.MemorySourceLegacyEngram {
				t.Errorf("profile %q grants the stored name %q", name, source)
			}
		}
	}
}

// CanonicalDirective is what a new record holds in place of a directive that was stored: the former
// name of memorycard written as the current one, nothing else changed, and the original untouched.
func TestCanonicalDirectiveWritesTheCurrentNameAndLeavesTheStoredDirectiveAlone(t *testing.T) {
	if got := CanonicalDirective(nil); got != nil {
		t.Errorf("CanonicalDirective(nil) = %+v, want nil", got)
	}
	stored := &Directive{Version: DirectiveVersion, Scope: ScopeProject, Sources: []Source{SourceLegacyEngram, SourceLongtermMem, SourceProceduralSkills}, Write: "none"}
	got := CanonicalDirective(stored)
	want := &Directive{Version: DirectiveVersion, Scope: ScopeProject, Sources: []Source{SourceMemorycard, SourceLongtermMem, SourceProceduralSkills}, Write: "none"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("CanonicalDirective(stored) = %+v, want %+v", got, want)
	}
	if stored.Sources[0] != SourceLegacyEngram {
		t.Errorf("CanonicalDirective changed the stored directive: Sources[0] = %q", stored.Sources[0])
	}
	empty := &Directive{Version: DirectiveVersion, Scope: ScopeNone, Sources: []Source{}, Write: "none"}
	if got := CanonicalDirective(empty); got.Sources == nil || len(got.Sources) != 0 {
		t.Errorf("CanonicalDirective(empty).Sources = %#v, want an empty list that is not nil", got.Sources)
	}
	if got := CanonicalDirective(&Directive{Version: DirectiveVersion}); got.Sources != nil {
		t.Errorf("CanonicalDirective of a nil list of sources = %#v, want nil", got.Sources)
	}
}
