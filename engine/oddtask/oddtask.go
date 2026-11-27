// Package oddtask is the vocabulary of the builder guard: what a prompt cites as the unit to build, what a
// work spec says about that unit, and the pure rule that decides whether the builder may be launched on it.
// A work is planned in docs/playbook/works/<work>/spec.md, whose "## Units" table has one row per unit
// ("| U<n> | ..."); the guard refuses a builder launch whose prompt does not cite a unit of such a table
// (playbook-v5-convergence-27).
//
// The package reads no file and runs no command: the caller hands it the prompt and the text of the
// spec. It is a speed bump against building what nobody defined, not a boundary against forging a citation.
package oddtask

import (
	"fmt"
	"path"
	"regexp"
	"strings"
)

// Reason is why a builder launch is refused, worded to follow "labdrian builder guard: ". The empty
// Reason means the launch is allowed.
type Reason string

// MaxDocumentBytes is the largest work spec the guard reads.
const MaxDocumentBytes = 8 << 20

// Citation is the unit a prompt cites: the path as the prompt wrote it, cleaned, and the unit ids in
// the order they were written.
type Citation struct {
	Path  string
	Units []string
}

// Work is the name of the work the citation names: the directory of its spec.
func (c Citation) Work() string {
	parts := strings.Split(c.Path, "/")
	return parts[len(parts)-2]
}

const specPrefix = "Spec: "

var (
	unitID      = regexp.MustCompile(`^U[0-9]+[a-z0-9]*$`)
	featureName = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*$`)
)

// ParseCitation reads the "Spec:" line of a prompt: exactly one line that, after its leading white
// space and a trailing carriage return are dropped, starts "Spec: " and reads
// "Spec: <path>, <unit>[, <unit>...]". The path, cleaned, ends in docs/playbook/works/<work>/spec.md; a unit
// is U<digits> followed by lowercase letters and digits, and at least one is cited. The Reason is empty when
// the prompt cites units.
func ParseCitation(prompt string) (Citation, Reason) {
	var line string
	found := 0
	for _, l := range strings.Split(prompt, "\n") {
		l = strings.TrimSuffix(strings.TrimLeft(l, " \t\v\f"), "\r")
		if strings.HasPrefix(l, specPrefix) {
			line = strings.TrimPrefix(l, specPrefix)
			found++
		}
	}
	switch {
	case found == 0:
		return Citation{}, ReasonNoCitation
	case found > 1:
		return Citation{}, ReasonManyCitations
	}
	fields := strings.Split(line, ", ")
	cleaned := ""
	if fields[0] != "" {
		cleaned = path.Clean(fields[0])
	}
	if !documentShape(cleaned) {
		return Citation{}, ReasonBadCitation
	}
	c := Citation{Path: cleaned}
	for _, item := range fields[1:] {
		if !unitID.MatchString(item) {
			return Citation{}, ReasonBadCitation
		}
		c.Units = append(c.Units, item)
	}
	if len(c.Units) == 0 {
		return Citation{}, ReasonBadCitation
	}
	return c, ""
}

// documentShape is whether p, cleaned, ends in docs/playbook/works/<work>/spec.md.
func documentShape(p string) bool {
	parts := strings.Split(p, "/")
	n := len(parts)
	if n < 5 {
		return false
	}
	return parts[n-1] == "spec.md" && featureName.MatchString(parts[n-2]) &&
		parts[n-3] == "works" && parts[n-4] == "playbook" && parts[n-5] == "docs"
}

// Document is what the guard keeps of a work spec: the rows of its ## Units table by unit id.
type Document struct {
	units map[string][]string
}

var unitRow = regexp.MustCompile(`^\| (U[0-9]+[a-z0-9]*) \|`)

// ParseDocument reads the text of a work spec. The ## Units section runs from the line "## Units" to the
// next line that starts "## ". A "## " line inside a fenced code block (a quoted Markdown file) is quoted
// text, not a heading. A fence still
// open at the end of the document is taken for a stray line, and the document is read without fences, as
// it was before they counted, so one stray fence never hides the headings after it.
func ParseDocument(text string) Document {
	if d, closed := parseDocument(text, true); closed {
		return d
	}
	d, _ := parseDocument(text, false)
	return d
}

// parseDocument reads text as ParseDocument says, honouring fences when fences is true; closed is false when
// a fence is still open at the end.
func parseDocument(text string, fences bool) (d Document, closed bool) {
	d = Document{units: map[string][]string{}}
	section := ""
	var fence string // the run of ` or ~ that opened the fenced block the line is in, "" outside one
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSuffix(line, "\r")
		if run, info := fenceRun(line); fences && run != "" {
			switch {
			case fence == "":
				fence = run
			case run[0] == fence[0] && len(run) >= len(fence) && strings.TrimSpace(info) == "":
				fence = ""
			}
		} else if fence == "" && strings.HasPrefix(line, "## ") {
			section = line
			continue
		}
		if section == "## Units" {
			if m := unitRow.FindStringSubmatch(line); m != nil {
				d.units[m[1]] = append(d.units[m[1]], line)
			}
		}
	}
	return d, fence == ""
}

// fenceRun reports a fence line: its run of three or more ` or ~ after any indentation (a fence inside a
// list item is indented), and the text after the run (the info string of an opening fence). run is "" when
// the line is not a fence line, which includes a run of backticks followed by text holding a backtick, as
// CommonMark has it: "```x``` text" is inline code.
func fenceRun(line string) (run, info string) {
	trimmed := strings.TrimLeft(line, " \t")
	if !strings.HasPrefix(trimmed, "```") && !strings.HasPrefix(trimmed, "~~~") {
		return "", ""
	}
	n := len(trimmed) - len(strings.TrimLeft(trimmed, trimmed[:1]))
	if trimmed[0] == '`' && strings.Contains(trimmed[n:], "`") {
		return "", ""
	}
	return trimmed[:n], trimmed[n:]
}

// ValidFeature is whether name is a work name as a citation spells it: the directory of
// docs/playbook/works/<name>/spec.md.
func ValidFeature(name string) bool { return featureName.MatchString(name) }

// Decide says whether the builder may be launched on units of the work spec at path, the resolved
// absolute path that its reasons name. Each unit must be exactly one row of the ## Units table. The first
// unit that fails is named. The Reason is empty when every unit passes.
func Decide(path string, doc Document, units []string) Reason {
	for _, unit := range units {
		switch rows := doc.units[unit]; {
		case len(rows) == 0:
			return Reason(fmt.Sprintf("unit %s is not a row of the ## Units table of %s", unit, path))
		case len(rows) > 1:
			return Reason(fmt.Sprintf("unit %s appears more than once in the ## Units table of %s", unit, path))
		}
	}
	return ""
}
