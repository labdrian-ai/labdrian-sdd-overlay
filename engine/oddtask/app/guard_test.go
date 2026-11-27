package app_test

import (
	"errors"
	"testing"

	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/oddtask"
	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/oddtask/app"
)

// fakeDocs answers Read with file or err and remembers what it was asked.
type fakeDocs struct {
	file      oddtask.File
	err       error
	reads     int
	path, cwd string
}

func (f *fakeDocs) Read(path, cwd string) (oddtask.File, error) {
	f.reads++
	f.path, f.cwd = path, cwd
	return f.file, f.err
}

const specPath = "docs/playbook/works/f/spec.md"

const workSpec = "## Units\n\n| # | Unit | Check | State |\n|---|---|---|---|\n| U2 | x | c | Pending |\n| U4 | y | c | Pending |\n"

func TestCheckLaunchAllowsACitedUnitOfTheWork(t *testing.T) {
	docs := &fakeDocs{file: oddtask.File{Path: "/repo/" + specPath, Text: workSpec}}
	if got := app.New(docs).CheckLaunch("Spec: "+specPath+", U2", "/repo"); got != "" {
		t.Fatalf("CheckLaunch = %q, want allowed", got)
	}
	if docs.path != specPath || docs.cwd != "/repo" {
		t.Fatalf("Read(%q, %q), want the cited path and the session cwd", docs.path, docs.cwd)
	}
}

func TestCheckLaunchDeniesAMissingUnitNamingTheResolvedPath(t *testing.T) {
	docs := &fakeDocs{file: oddtask.File{Path: "/repo/" + specPath, Text: workSpec}}
	want := oddtask.Message(oddtask.Reason("unit U9 is not a row of the ## Units table of /repo/" + specPath))
	if got := app.New(docs).CheckLaunch("Spec: "+specPath+", U2, U9", "/repo"); got != want {
		t.Fatalf("CheckLaunch = %q, want %q", got, want)
	}
}

func TestCheckReadsNothingWhenThePromptCitesNoUnit(t *testing.T) {
	cases := map[string]oddtask.Reason{
		"build it": oddtask.ReasonNoCitation,
		"Spec: " + specPath + ", U1\nSpec: " + specPath + ", U2": oddtask.ReasonManyCitations,
		"Spec: " + specPath:        oddtask.ReasonBadCitation,
		"Spec: odd/tasks/f.md, T1": oddtask.ReasonBadCitation,
	}
	for prompt, want := range cases {
		docs := &fakeDocs{}
		if got := app.New(docs).Check(prompt, "/repo"); got != want {
			t.Errorf("Check(%q) = %q, want %q", prompt, got, want)
		}
		if docs.reads != 0 {
			t.Errorf("Check(%q) read %d documents, want none", prompt, docs.reads)
		}
	}
}

func TestCheckDeniesAnUnreadableSpecWithItsCause(t *testing.T) {
	docs := &fakeDocs{err: &oddtask.ReadError{Path: "/repo/" + specPath, Cause: oddtask.CauseNotFound}}
	want := oddtask.Reason("the work spec /repo/" + specPath + " cannot be read (not found)")
	if got := app.New(docs).Check("Spec: "+specPath+", U2", "/repo"); got != want {
		t.Fatalf("Check = %q, want %q", got, want)
	}
}

func TestCheckDeniesAnErrorThatIsNotAReadError(t *testing.T) {
	docs := &fakeDocs{err: errors.New("boom")}
	want := oddtask.Reason("the work spec " + specPath + " cannot be read (boom)")
	if got := app.New(docs).Check("Spec: "+specPath+", U2", "/repo"); got != want {
		t.Fatalf("Check = %q, want %q", got, want)
	}
}
