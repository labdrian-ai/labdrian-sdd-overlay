// Package app is the use case of the builder guard: given the prompt of a builder launch and the working
// directory of the session, it joins the citation of the prompt, the work spec it names and the decision of
// engine/workspec.
package app

import (
	"errors"
	"fmt"

	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/workspec"
)

// Documents is the port to the work specs of a repository.
type Documents interface {
	// Read returns the work spec at path; a relative path is resolved against the root of the git worktree
	// that holds cwd. It fails with an *workspec.ReadError when the spec cannot be read.
	Read(path, cwd string) (workspec.File, error)
}

// Guard is the builder guard over a Documents port.
type Guard struct {
	docs Documents
}

// New is the Guard that reads work specs from docs.
func New(docs Documents) Guard { return Guard{docs: docs} }

// CheckLaunch is the whole decision about a builder launch with prompt in a session at cwd. It returns the
// message of the denial, or "" when the launch may go on.
func (g Guard) CheckLaunch(prompt, cwd string) string {
	if reason := g.Check(prompt, cwd); reason != "" {
		return workspec.Message(reason)
	}
	return ""
}

// Check says whether a builder may be launched with prompt in a session at cwd. The Reason is empty when it
// may; otherwise it is why not. A prompt that cites no unit is refused before any spec is read.
func (g Guard) Check(prompt, cwd string) workspec.Reason {
	citation, reason := workspec.ParseCitation(prompt)
	if reason != "" {
		return reason
	}
	file, err := g.docs.Read(citation.Path, cwd)
	if err != nil {
		var unreadable *workspec.ReadError
		if errors.As(err, &unreadable) {
			return workspec.UnreadableReason(unreadable.Path, unreadable.Cause)
		}
		return workspec.UnreadableReason(citation.Path, fmt.Sprint(err))
	}
	return workspec.Decide(file.Path, workspec.ParseDocument(file.Text), citation.Units)
}
