package workspec

import (
	"fmt"

	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/brand"
)

// guardPrefix and guardAdvice frame every reason into the one message of a denial.
const (
	guardPrefix = brand.Name + " builder guard: "
	guardAdvice = `. The builder never designs: define the work and its units first (/playbook:define), ` +
		`then launch the builder with the line "Spec: docs/playbook/works/<work>/spec.md, U<n>" in its prompt. ` +
		`This guard reads text only, so it is a speed bump, not a security boundary.`
)

// Message is the whole text of a denial: the reason, and what to do.
func Message(r Reason) string { return guardPrefix + string(r) + guardAdvice }

// The reasons that need nothing from the document.
const (
	ReasonNoCitation    Reason = `the prompt cites no unit (it has no line "Spec: docs/playbook/works/<work>/spec.md, U<n>")`
	ReasonManyCitations Reason = `the prompt has more than one "Spec:" line`
	ReasonBadCitation   Reason = `the "Spec:" line does not name a work spec docs/playbook/works/<work>/spec.md and at least one unit U<n>`
	ReasonInternal      Reason = "the guard hit an internal error and could not check this launch"
)

// Why a work spec cannot be read.
const (
	CauseNotFound   = "not found"
	CauseNotRegular = "not a regular file"
	CauseLink       = "a symbolic link"
	CauseTooLarge   = "larger than 8 MiB"
	CauseNoCwd      = "a relative path and no working directory"

	CauseOutsideRepository = "a relative path that leaves the repository"
	CauseNoRepository      = "a relative path and no git repository holds the working directory"
)

// ReadError is a work spec that could not be read, with the absolute path that was tried.
type ReadError struct {
	Path  string
	Cause string
}

func (e *ReadError) Error() string { return string(UnreadableReason(e.Path, e.Cause)) }

// UnreadableReason refuses a launch whose work spec cannot be read.
func UnreadableReason(path, cause string) Reason {
	return Reason(fmt.Sprintf("the work spec %s cannot be read (%s)", path, cause))
}

// TooLargeReason refuses an Agent call over limit bytes, which is not judged.
func TooLargeReason(limit int) Reason {
	return Reason(fmt.Sprintf("the Agent call is larger than %d bytes and could not be checked", limit))
}
