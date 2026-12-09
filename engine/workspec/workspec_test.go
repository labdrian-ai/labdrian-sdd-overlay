package workspec_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/workspec"
)

func TestParseCitationReadsTheSpecLine(t *testing.T) {
	cases := map[string]struct {
		prompt string
		want   workspec.Citation
	}{
		"the form of a work": {
			"Spec: docs/playbook/works/own-rdd/spec.md, U2",
			workspec.Citation{Path: "docs/playbook/works/own-rdd/spec.md", Units: []string{"U2"}},
		},
		"an absolute path and several units": {
			"Do it.\nSpec: /home/u/repo/docs/playbook/works/f/spec.md, U11a, U11b\nMore text.",
			workspec.Citation{Path: "/home/u/repo/docs/playbook/works/f/spec.md", Units: []string{"U11a", "U11b"}},
		},
		"leading white space and a trailing carriage return": {
			"\t  Spec: docs/playbook/works/a.b_c-1/spec.md, U7\r\nrest",
			workspec.Citation{Path: "docs/playbook/works/a.b_c-1/spec.md", Units: []string{"U7"}},
		},
		"a unit id with letters and digits after the number": {
			"Spec: docs/playbook/works/f/spec.md, U3c1a, U3c2, U7",
			workspec.Citation{Path: "docs/playbook/works/f/spec.md", Units: []string{"U3c1a", "U3c2", "U7"}},
		},
		"a path that is cleaned": {
			"Spec: /r/docs/x/../playbook/works/./f/spec.md, U1",
			workspec.Citation{Path: "/r/docs/playbook/works/f/spec.md", Units: []string{"U1"}},
		},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			got, reason := workspec.ParseCitation(c.prompt)
			if reason != "" {
				t.Fatalf("reason = %q, want none", reason)
			}
			if !reflect.DeepEqual(got, c.want) {
				t.Fatalf("citation = %+v, want %+v", got, c.want)
			}
		})
	}
}

func TestParseCitationRefusesWhatIsNotOneCitation(t *testing.T) {
	const none = `the prompt cites no unit (it has no line "Spec: docs/playbook/works/<work>/spec.md, U<n>")`
	const many = `the prompt has more than one "Spec:" line`
	const bad = `the "Spec:" line does not name a work spec docs/playbook/works/<work>/spec.md and at least one unit U<n>`
	const w = "docs/playbook/works/f/spec.md"
	cases := map[string]struct {
		prompt string
		want   workspec.Reason
	}{
		"an empty prompt":                        {"", none},
		"no Spec line":                           {"Implement U2 of " + w, none},
		"a Spec word that does not start a line": {"see Spec: " + w + ", U1", none},
		"no space after the colon":               {"Spec:" + w + ", U1", none},
		"two Spec lines":                         {"Spec: " + w + ", U1\nSpec: " + w + ", U2", many},
		"no item":                                {"Spec: " + w, bad},
		"an item that is not a unit":             {"Spec: " + w + ", U1, fix", bad},
		"a task of the old documents":            {"Spec: " + w + ", T1", bad},
		"a unit in capitals":                     {"Spec: " + w + ", U1A", bad},
		"a hyphen after the digits":              {"Spec: " + w + ", U6-b", bad},
		"a lower case u":                         {"Spec: " + w + ", u6", bad},
		"a bare U":                               {"Spec: " + w + ", U", bad},
		"letters before the digits":              {"Spec: " + w + ", Ub1", bad},
		"an empty item":                          {"Spec: " + w + ", U1, ", bad},
		"an ODD document":                        {"Spec: odd/tasks/f.md, U1", bad},
		"a decisions file":                       {"Spec: docs/playbook/works/f/decisions.md, U1", bad},
		"a spec outside works":                   {"Spec: docs/playbook/f/spec.md, U1", bad},
		"a path of two parts":                    {"Spec: f/spec.md, U1", bad},
		"a path that is only a name":             {"Spec: spec.md, U1", bad},
		"a work with a dot name":                 {"Spec: docs/playbook/works/.f/spec.md, U1", bad},
		"a spec in a subdirectory":               {"Spec: docs/playbook/works/f/sub/spec.md, U1", bad},
		"a path that cleans out of the shape":    {"Spec: docs/playbook/works/x/../spec.md, U1", bad},
		"an empty path":                          {"Spec: , U1", bad},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			if _, got := workspec.ParseCitation(c.prompt); got != c.want {
				t.Fatalf("reason = %q, want %q", got, c.want)
			}
		})
	}
}

// spec builds a work spec with the given rows of its Units table.
func spec(rows ...string) string {
	return "# Work\n\n## What and why\n\ntext\n\n## Units\n\n| # | Unit | Check | State |\n|---|---|---|---|\n" +
		strings.Join(rows, "\n") + "\n\n## Done when\n\nall.\n"
}

func TestDecideAllowsAUnitOfTheUnitsTable(t *testing.T) {
	d := workspec.ParseDocument(spec(
		"| U1 | one | check | Done |",
		"| U7a | two | check | Pending |",
		"| U3c1a | three | check | Pending |",
	))
	for _, units := range [][]string{{"U1"}, {"U7a"}, {"U3c1a", "U1"}} {
		if got := workspec.Decide("/r/docs/playbook/works/f/spec.md", d, units); got != "" {
			t.Errorf("Decide(%v) = %q, want allowed", units, got)
		}
	}
}

func TestDecideNamesTheFirstUnitThatFails(t *testing.T) {
	const p = "/r/docs/playbook/works/f/spec.md"
	d := workspec.ParseDocument(spec(
		"| U1 | one | check | Pending |",
		"| U2 | dup | check | Pending |",
		"| U2 | dup | check | Done |",
	))
	cases := []struct {
		units []string
		want  workspec.Reason
	}{
		{[]string{"U1", "U9", "U2"}, "unit U9 is not a row of the ## Units table of " + p},
		{[]string{"U2"}, "unit U2 appears more than once in the ## Units table of " + p},
		{[]string{"U3"}, "unit U3 is not a row of the ## Units table of " + p},
	}
	for _, c := range cases {
		if got := workspec.Decide(p, d, c.units); got != c.want {
			t.Errorf("Decide(%v) = %q, want %q", c.units, got, c.want)
		}
	}
}

// A row quoted inside a fenced code block is no row of the table.
func TestDecideDoesNotReadARowQuotedInAFence(t *testing.T) {
	const p = "/r/docs/playbook/works/f/spec.md"
	d := workspec.ParseDocument("## Units\n\n| U1 | real |\n```md\n| U9 | example |\n```\n")
	if got := workspec.Decide(p, d, []string{"U9"}); got == "" {
		t.Error("Decide(U9) allowed a row quoted in a fence")
	}
	if got := workspec.Decide(p, d, []string{"U1"}); got != "" {
		t.Errorf("Decide(U1) = %q, want allowed", got)
	}
}

func TestDecideLooksOnlyInTheUnitsSection(t *testing.T) {
	const p = "/r/docs/playbook/works/f/spec.md"
	text := "# F\n\n## Notes\n\n| U1 | in notes |\n\n## Units\n\n| # | Unit |\n|---|---|\n| U2 | real |\n\n### Sub\n\n| U3 | under a subheading |\n\n" +
		"## Done when\n\n| U4 | after |\n"
	d := workspec.ParseDocument(text)
	cases := []struct {
		unit string
		want workspec.Reason
	}{
		{"U1", "unit U1 is not a row of the ## Units table of " + p},
		{"U4", "unit U4 is not a row of the ## Units table of " + p},
		// "### " does not start "## ", so a row under a subheading is still in the section.
		{"U3", ""},
		{"U2", ""},
	}
	for _, c := range cases {
		if got := workspec.Decide(p, d, []string{c.unit}); got != c.want {
			t.Errorf("Decide(%s) = %q, want %q", c.unit, got, c.want)
		}
	}
}

// A "## " line inside a fenced code block is quoted text, not a heading, so it does not end the Units section.
func TestParseDocumentKeepsTheSectionOpenAcrossAHeadingQuotedInAFence(t *testing.T) {
	const p = "/r/docs/playbook/works/f/spec.md"
	for _, fence := range []struct{ open, close string }{{"```", "```"}, {"````markdown", "````"}, {"~~~", "~~~~"}, {"    ```", "    ```"}} {
		text := "## Units\n\n| U1 | one |\n" + fence.open + "\n## Quoted\n```js\n## Language\n" + fence.close + "\n| U2 | after the fence |\n"
		d := workspec.ParseDocument(text)
		if got := workspec.Decide(p, d, []string{"U2"}); got != "" {
			t.Errorf("fence %q: Decide(U2) = %q, want allowed", fence.open, got)
		}
	}
}

// A fence left open to the end of the document, or a line that only starts like one, does not hide the rows after it.
func TestParseDocumentIgnoresAFenceThatNeverCloses(t *testing.T) {
	const p = "/r/docs/playbook/works/f/spec.md"
	for _, stray := range []string{"```go", "```x``` text", "~~~"} {
		text := "## Units\n\n| U1 | one |\n" + stray + "\n| U2 | two |\n"
		if got := workspec.Decide(p, workspec.ParseDocument(text), []string{"U2"}); got != "" {
			t.Errorf("stray %q: Decide(U2) = %q, want allowed", stray, got)
		}
	}
}

func TestDecideMatchesAUnitByItsWholeId(t *testing.T) {
	const p = "/r/docs/playbook/works/f/spec.md"
	only7a := workspec.ParseDocument(spec("| U7a | x | c | Pending |"))
	cases := []struct {
		name string
		unit string
		want workspec.Reason
	}{
		{"U7a is found by its id", "U7a", ""},
		{"U7 does not find the row U7a", "U7", "unit U7 is not a row of the ## Units table of " + p},
	}
	for _, c := range cases {
		if got := workspec.Decide(p, only7a, []string{c.unit}); got != c.want {
			t.Errorf("%s: Decide(%s) = %q, want %q", c.name, c.unit, got, c.want)
		}
	}
}

func TestMessageIsTheWholeDenial(t *testing.T) {
	want := `trysm builder guard: why. The builder never designs: define the work and its units first (/playbook:define), then launch the builder with the line "Spec: docs/playbook/works/<work>/spec.md, U<n>" in its prompt. This guard reads text only, so it is a speed bump, not a security boundary.`
	if got := workspec.Message("why"); got != want {
		t.Fatalf("Message = %q, want %q", got, want)
	}
}

func TestReasonsWordedByTheSpec(t *testing.T) {
	cases := map[string]struct{ got, want string }{
		"no citation":   {string(workspec.ReasonNoCitation), `the prompt cites no unit (it has no line "Spec: docs/playbook/works/<work>/spec.md, U<n>")`},
		"many":          {string(workspec.ReasonManyCitations), `the prompt has more than one "Spec:" line`},
		"bad":           {string(workspec.ReasonBadCitation), `the "Spec:" line does not name a work spec docs/playbook/works/<work>/spec.md and at least one unit U<n>`},
		"internal":      {string(workspec.ReasonInternal), "the guard hit an internal error and could not check this launch"},
		"too large":     {string(workspec.TooLargeReason(4194304)), "the Agent call is larger than 4194304 bytes and could not be checked"},
		"unreadable":    {string(workspec.UnreadableReason("/r/docs/playbook/works/f/spec.md", workspec.CauseNotFound)), "the work spec /r/docs/playbook/works/f/spec.md cannot be read (not found)"},
		"read error":    {(&workspec.ReadError{Path: "/p", Cause: workspec.CauseLink}).Error(), "the work spec /p cannot be read (" + workspec.CauseLink + ")"},
		"cause link":    {workspec.CauseLink, "a symbolic link"},
		"cause regular": {workspec.CauseNotRegular, "not a regular file"},
		"cause large":   {workspec.CauseTooLarge, "larger than 8 MiB"},
		"cause no cwd":  {workspec.CauseNoCwd, "a relative path and no working directory"},
		"cause missing": {workspec.CauseNotFound, "not found"},
		"cause outside": {workspec.CauseOutsideRepository, "a relative path that leaves the repository"},
		"cause no repo": {workspec.CauseNoRepository, "a relative path and no git repository holds the working directory"},
	}
	for name, c := range cases {
		if c.got != c.want {
			t.Errorf("%s: got %q, want %q", name, c.got, c.want)
		}
	}
}
