// Package memoryscope defines a typed MemoryDirective and resolves one or
// more directives into a read-only query plan. It executes nothing: the
// actual memory query or write belongs to a runtime adapter outside this
// package (Phase 7). This package imports no memory store, keeping the
// memory-layer boundary intact.
package memoryscope

import (
	"bytes"
	"fmt"
	"strings"

	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/jsonstrict"
	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/workflowprofile"
)

// DirectiveVersion is the only MemoryDirective wire version this package
// accepts.
const DirectiveVersion = 1

// Scope is how far a memory directive is allowed to read: none reads
// nothing, goal is bounded to one Goal within a project, and project spans
// the whole project. Scopes are ordered none < goal < project.
type Scope string

const (
	ScopeNone    Scope = "none"
	ScopeGoal    Scope = "goal"
	ScopeProject Scope = "project"
)

// scopeOrder gives every known scope its position in the none < goal <
// project order used to detect widening.
var scopeOrder = map[Scope]int{
	ScopeNone:    0,
	ScopeGoal:    1,
	ScopeProject: 2,
}

// Source is one member of the closed set of memory backends a directive may
// read from.
type Source string

const (
	// SourceMemorycard is memorycard, the memory store of the plan (trysm-cleanup, U10). Every plan
	// and every default names it.
	SourceMemorycard Source = "memorycard"
	// SourceLegacyEngram is the name memorycard's source had while the plan was written for Engram
	// (trysm-cleanup-2): a workflow log, a goal record or a handoff written then holds it, and its
	// bytes are hashed (the digest of a profile snapshot, the chain of a log), so it is neither
	// rewritten nor refused. It parses and validates, and Canonical, DefaultFor, CheckNarrows and
	// Resolve read it as SourceMemorycard. Nothing writes it: no default grants it.
	SourceLegacyEngram Source = "engram"
	// SourceLongtermMem was retired with the component of its name (remove-longterm-mem-1) and stays
	// in the closed set so that a workflow log, a goal record or a directive written while it was
	// granted still parses (remove-longterm-mem-5). No profile default grants it, no tool of the
	// memory gate reads it, and the memory instructions carry no line about it.
	SourceLongtermMem      Source = "longterm-mem"
	SourceProceduralSkills Source = "procedural-skills"
)

var knownSources = map[Source]bool{
	SourceMemorycard:       true,
	SourceLegacyEngram:     true,
	SourceLongtermMem:      true,
	SourceProceduralSkills: true,
}

// Canonical is the source a plan names for s: memorycard for the legacy name of it, s otherwise.
func Canonical(s Source) Source {
	if s == SourceLegacyEngram {
		return SourceMemorycard
	}
	return s
}

// CanonicalDirective is a copy of d with every source read as Canonical, for a record written now:
// a directive that lists the former name of memorycard is copied into a new event under the current
// one, and nothing new is written with the former name. It is nil for nil, keeps a nil list of
// sources nil, and never changes d, which may be a stored record.
func CanonicalDirective(d *Directive) *Directive {
	if d == nil {
		return nil
	}
	out := *d
	if d.Sources != nil {
		out.Sources = make([]Source, len(d.Sources))
		for i, s := range d.Sources {
			out.Sources[i] = Canonical(s)
		}
	}
	return &out
}

// Directive is one MemoryDirective v1 record: a declared scope, a
// duplicate-free subset of the closed source set, and a write mode that is
// always "none". Reading memory never grants writing it.
type Directive struct {
	Version int      `json:"version"`
	Scope   Scope    `json:"scope"`
	Sources []Source `json:"sources"`
	Write   string   `json:"write"`
}

var directiveFields = []string{"version", "scope", "sources", "write"}

// ParseDirective strictly parses one MemoryDirective record: valid UTF-8, no
// duplicate keys, no unknown fields (exact case), no trailing data, the
// pinned version, and every field shape via Validate.
func ParseDirective(data []byte) (Directive, error) {
	if err := jsonstrict.CheckUTF8(data); err != nil {
		return Directive{}, fmt.Errorf("parse memory directive: %w", err)
	}
	if err := jsonstrict.CheckNoDuplicateKeys(data); err != nil {
		return Directive{}, fmt.Errorf("parse memory directive: %w", err)
	}
	if err := jsonstrict.CheckKnownFields(data, "memory directive", directiveFields); err != nil {
		return Directive{}, fmt.Errorf("parse memory directive: %w", err)
	}

	var d Directive
	if err := jsonstrict.DecodeStrict(data, "memory directive", &d); err != nil {
		return Directive{}, fmt.Errorf("parse memory directive: %w", err)
	}
	if err := d.Validate(); err != nil {
		return Directive{}, fmt.Errorf("parse memory directive: %w", err)
	}
	return d, nil
}

// ParseDirectiveMember strictly parses the optional MemoryDirective member named member of the
// JSON object data, with ParseDirective, so the directive's nested keys get the same exact-case
// unknown-field and duplicate-key checks as a directive on its own. An absent or null member is no
// directive: it returns nil and no error, and whether the record may omit it is the record's own
// rule. A refusal of the directive is prefixed with the member's name ("<member>: parse memory
// directive: ..."); data that is not a JSON object is refused with the unmarshal error, unwrapped.
// Every record that nests a directive (the Goal v3, the workflow log) reads
// it through this one function.
func ParseDirectiveMember(data []byte, member string) (*Directive, error) {
	fields, err := jsonstrict.DecodeObject(data)
	if err != nil {
		return nil, err
	}
	raw, ok := fields[member]
	if !ok || bytes.Equal(bytes.TrimSpace(raw), []byte("null")) {
		return nil, nil
	}
	d, err := ParseDirective(raw)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", member, err)
	}
	return &d, nil
}

// Validate checks every field shape of d. It is first-error-wins.
func (d Directive) Validate() error {
	if d.Version != DirectiveVersion {
		return fmt.Errorf("version must be %d, got %d", DirectiveVersion, d.Version)
	}
	if _, ok := scopeOrder[d.Scope]; !ok {
		return fmt.Errorf("scope must be %q, %q, or %q, got %q", ScopeNone, ScopeGoal, ScopeProject, d.Scope)
	}
	if d.Sources == nil {
		return fmt.Errorf("sources must be a non-null array")
	}
	seen := make(map[Source]bool, len(d.Sources))
	for _, s := range d.Sources {
		if !knownSources[s] {
			return fmt.Errorf("unknown source %q", s)
		}
		if seen[Canonical(s)] {
			return fmt.Errorf("duplicate source %q", s)
		}
		seen[Canonical(s)] = true
	}
	if d.Scope == ScopeNone && len(d.Sources) != 0 {
		return fmt.Errorf("scope %q requires empty sources, got %v", ScopeNone, d.Sources)
	}
	if d.Write != "none" {
		return fmt.Errorf(`write must be exactly "none", got %q`, d.Write)
	}
	return nil
}

// DefaultFor returns the default memory directive of a workflow profile:
// the CEILING of what a request under that profile can read. Goal and
// handoff directives may only narrow it (Resolve refuses any widening), so
// a source or scope left out of every default is unreachable from any
// request; each default therefore grants the widest read its profile's
// memory_policy prose allows, and requests narrow from there. Write is
// always "none": these policies govern what is recorded, which is a write
// concern outside this package.
//
// The ceiling is the profile's own typed MemoryDefault (declared beside the
// prose it stands for, in workflowprofile), read from the profile it is
// given and never looked up by the profile's name. A profile whose memory
// default is not a valid directive is refused, naming the profile.
func DefaultFor(profile workflowprofile.WorkflowProfile) (Directive, error) {
	declared := profile.MemoryDefault
	d := Directive{Version: DirectiveVersion, Scope: Scope(declared.Scope), Write: "none"}
	if declared.Sources != nil {
		d.Sources = make([]Source, len(declared.Sources))
		for i, source := range declared.Sources {
			d.Sources[i] = Canonical(Source(source))
		}
	}
	if err := d.Validate(); err != nil {
		return Directive{}, fmt.Errorf("memory default of workflow profile %q: %w", profile.Name, err)
	}
	return d, nil
}

// Filters narrows a Plan's read to one project and, for scope goal, one
// Goal within it.
type Filters struct {
	ProjectID string `json:"project_id,omitempty"`
	GoalID    string `json:"goal_id,omitempty"`
}

// planAuthority states that a Plan grants no execution: it is a read-only
// description of what a runtime adapter would be allowed to query, not a
// query itself.
const planAuthority = "this plan executes no query and grants no memory write; executing it is a runtime adapter's responsibility outside this package (Phase 7)"

// Plan is the effective, executable-nothing description of what memory a
// caller may read: scope, sources, identifying filters, a write mode that
// is always "none", a no-authority statement, and every non-blank supplied
// identifier the effective scope did not use.
type Plan struct {
	Scope          Scope    `json:"scope"`
	Sources        []Source `json:"sources"`
	Filters        Filters  `json:"filters"`
	Write          string   `json:"write"`
	Authority      string   `json:"authority"`
	OmittedFilters []string `json:"omitted_filters"`
}

// Resolve narrows base by narrowers, applied in order, into one query Plan.
// Each narrower must not exceed the running scope (none < goal < project)
// and must use a subset of the running sources; either violation, like an
// invalid narrower, refuses with a NarrowerError that names it. The effective
// directive is the most narrowed one: base if there are no narrowers,
// otherwise the last narrower applied.
// projectID and goalID come from the caller (typically a strictly parsed
// Goal v2); they populate Plan.Filters and are validated against the
// effective scope: project_id is required for scope goal and project,
// goal_id is only accepted for scope goal, and neither is accepted for
// scope none.
func Resolve(base Directive, projectID, goalID string, narrowers ...Directive) (Plan, error) {
	if err := base.Validate(); err != nil {
		return Plan{}, fmt.Errorf("base directive: %w", err)
	}
	running := base
	for i, narrower := range narrowers {
		if err := narrower.Validate(); err != nil {
			return Plan{}, &NarrowerError{Index: i, Err: err}
		}
		if err := CheckNarrows(running, narrower); err != nil {
			return Plan{}, &NarrowerError{Index: i, Widens: true, Err: err}
		}
		running = narrower
	}
	return newPlan(running, projectID, goalID)
}

// NarrowerError is Resolve's refusal of one narrower: the one at Index of the narrowers it was
// given, which is not a valid directive (Err is its Validate error) or, when Widens, widens the
// running directive (Err is CheckNarrows's). Its text names the narrower by its position,
// "narrower[i]: <invalid>" or "narrower[i] <widens>"; a caller that knows what each narrower came
// from names it instead from Index, Widens and Err.
type NarrowerError struct {
	Index  int
	Widens bool
	Err    error
}

func (e *NarrowerError) Error() string {
	if e.Widens {
		return fmt.Sprintf("narrower[%d] %v", e.Index, e.Err)
	}
	return fmt.Sprintf("narrower[%d]: %v", e.Index, e.Err)
}

// Unwrap returns Err.
func (e *NarrowerError) Unwrap() error { return e.Err }

// CheckNarrows reports whether narrower only narrows running: its scope does not exceed running's
// (none < goal < project) and every one of its sources is one of running's. The refusal says what
// widens, as "widens scope from <running> to <narrower>" or "adds source <source> not present in
// the current scope", with no subject, so the caller names the directive (Resolve names it by its
// position, "narrower[i]", in a NarrowerError). Both directives are assumed valid; it checks
// nothing else.
func CheckNarrows(running, narrower Directive) error {
	if scopeOrder[narrower.Scope] > scopeOrder[running.Scope] {
		return fmt.Errorf("widens scope from %s to %s", running.Scope, narrower.Scope)
	}
	runningSources := toSourceSet(running.Sources)
	for _, s := range narrower.Sources {
		if !runningSources[Canonical(s)] {
			return fmt.Errorf("adds source %s not present in the current scope", s)
		}
	}
	return nil
}

// newPlan builds a Plan's Filters from the caller-supplied projectID and
// goalID for the effective, already-narrowed scope. A scope that does not
// use an identifier does not refuse it: the caller (typically the CLI)
// resolves projectID/goalID once from an optional Goal file before narrowing
// completes, and cannot know the final effective scope in advance. Instead,
// every non-blank supplied identifier the effective scope does not use is
// named in the returned Plan's OmittedFilters (fixed order: project_id, then
// goal_id), so nothing a caller supplied disappears from the plan silently.
// Only a genuinely missing required identifier refuses.
func newPlan(effective Directive, projectID, goalID string) (Plan, error) {
	var filters Filters
	var omitted []string
	switch effective.Scope {
	case ScopeNone:
		// Neither identifier is used at scope none; any non-blank supplied
		// projectID or goalID is not carried into Filters but is named in
		// OmittedFilters instead.
		if strings.TrimSpace(projectID) != "" {
			omitted = append(omitted, "project_id")
		}
		if strings.TrimSpace(goalID) != "" {
			omitted = append(omitted, "goal_id")
		}
	case ScopeGoal:
		if strings.TrimSpace(projectID) == "" {
			return Plan{}, fmt.Errorf("project_id is required for scope %q", ScopeGoal)
		}
		if strings.TrimSpace(goalID) == "" {
			return Plan{}, fmt.Errorf("goal_id is required for scope %q", ScopeGoal)
		}
		filters.ProjectID = projectID
		filters.GoalID = goalID
	case ScopeProject:
		if strings.TrimSpace(projectID) == "" {
			return Plan{}, fmt.Errorf("project_id is required for scope %q", ScopeProject)
		}
		filters.ProjectID = projectID
		// goal_id is not used at scope project; a non-blank supplied one is
		// named in OmittedFilters instead of being silently dropped.
		if strings.TrimSpace(goalID) != "" {
			omitted = append(omitted, "goal_id")
		}
	default:
		return Plan{}, fmt.Errorf("unknown scope %q", effective.Scope)
	}
	// Always non-nil, even when empty, so a Plan's sources serialize as []
	// rather than null: this package's own Directive.Validate refuses a
	// null sources array, and the Plan should hold itself to the same
	// standard.
	sources := make([]Source, 0, len(effective.Sources))
	for _, s := range effective.Sources {
		sources = append(sources, Canonical(s))
	}
	omittedFilters := make([]string, 0, len(omitted))
	omittedFilters = append(omittedFilters, omitted...)
	return Plan{
		Scope:          effective.Scope,
		Sources:        sources,
		Filters:        filters,
		Write:          "none",
		Authority:      planAuthority,
		OmittedFilters: omittedFilters,
	}, nil
}

func toSourceSet(sources []Source) map[Source]bool {
	set := make(map[Source]bool, len(sources))
	for _, s := range sources {
		set[Canonical(s)] = true
	}
	return set
}
