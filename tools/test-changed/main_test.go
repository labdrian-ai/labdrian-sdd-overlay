package main

import (
	"bytes"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

type fakeEnv struct {
	changed []string
	err     error
	failing map[string]bool
	ran     [][]string
}

func (f *fakeEnv) TopLevel(string) (string, error)          { return "/repo", nil }
func (f *fakeEnv) Changed(string, string) ([]string, error) { return f.changed, f.err }
func (f *fakeEnv) Modules(string) ([]Module, error)         { return testModules, nil }
func (f *fakeEnv) Graph(_, m string) (Graph, error)         { return testGraphs[m], nil }
func (f *fakeEnv) Test(_, m string, pkgs []string, _ io.Writer) error {
	f.ran = append(f.ran, append([]string{m}, pkgs...))
	if f.failing[m] {
		return errors.New("exit 1")
	}
	return nil
}

func runWith(e *fakeEnv, args ...string) (int, string, string) {
	var out, errb bytes.Buffer
	code := run(args, &out, &errb, e)
	return code, out.String(), errb.String()
}

func TestRunsOnlySelectedPackages(t *testing.T) {
	e := &fakeEnv{changed: []string{"a/base/base.go"}}
	code, out, _ := runWith(e, "-root", "/repo")
	if code != 0 {
		t.Fatalf("code %d, out %s", code, out)
	}
	want := [][]string{{"a", ".", "./base", "./lib"}, {"b", "./..."}}
	if !reflect.DeepEqual(e.ran, want) {
		t.Fatalf("ran %v, want %v", e.ran, want)
	}
}

func TestAllRunsEveryModule(t *testing.T) {
	e := &fakeEnv{}
	runWith(e, "-root", "/repo", "-all")
	if len(e.ran) != 3 || e.ran[0][1] != "./..." {
		t.Fatalf("ran %v, want 3 modules with ./...", e.ran)
	}
}

func TestPlanStopsBeforeRunning(t *testing.T) {
	e := &fakeEnv{changed: []string{"c/README.md"}}
	_, out, _ := runWith(e, "-root", "/repo", "-plan")
	if len(e.ran) != 0 || !strings.Contains(out, "run  c: all") {
		t.Fatalf("ran %v, out %q", e.ran, out)
	}
}

func TestFailureExitsOneAndKeepsGoing(t *testing.T) {
	e := &fakeEnv{changed: []string{"a/other/x.go", "c/README.md"}, failing: map[string]bool{"a": true}}
	code, out, _ := runWith(e, "-root", "/repo")
	if code != 1 || len(e.ran) < 3 || !strings.Contains(out, "FAIL a") {
		t.Fatalf("code %d ran %v out %s", code, e.ran, out)
	}
}

func TestNoChangesSaysHowToRunMore(t *testing.T) {
	code, out, _ := runWith(&fakeEnv{}, "-root", "/repo")
	if code != 0 || !strings.Contains(out, "-all") {
		t.Fatalf("code %d out %q", code, out)
	}
}

func TestErrorsNameTheRecovery(t *testing.T) {
	code, _, errs := runWith(&fakeEnv{err: errors.New("bad ref")}, "-root", "/repo", "-base", "nope")
	if code != 2 || !strings.Contains(errs, "git rev-parse nope") || !strings.Contains(errs, "-all") {
		t.Fatalf("code %d err %q", code, errs)
	}
	code, _, errs = runWith(&fakeEnv{}, "-bogus")
	if code != 2 || !strings.Contains(errs, "usage:") {
		t.Fatalf("code %d err %q", code, errs)
	}
}

// The real environment, over a temporary repository with two modules.
func TestSystemEnvOverAGitRepository(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	root := t.TempDir()
	write := func(rel, body string) {
		p := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("lib/go.mod", "module example.com/lib\n\ngo 1.21\n")
	write("lib/lib.go", "package lib\n\nfunc F() int { return 1 }\n")
	write("app/go.mod", "module example.com/app\n\ngo 1.21\n\nrequire example.com/lib v0.0.0\n\nreplace example.com/lib => ../lib\n")
	write("app/main.go", "package main\n\nimport \"example.com/lib\"\n\nfunc main() { _ = lib.F() }\n")
	write("app/main_test.go", "package main\n\nimport \"testing\"\n\nfunc TestX(t *testing.T) {}\n")
	git := func(args ...string) {
		cmd := exec.Command("git", append([]string{"-C", root, "-c", "user.email=t@t", "-c", "user.name=t"}, args...)...)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
	}
	git("init", "-q")
	git("add", ".")
	git("commit", "-qm", "init")
	write("lib/lib.go", "package lib\n\nfunc F() int { return 2 }\n")

	var out, errb bytes.Buffer
	code := run([]string{"-root", root, "-plan"}, &out, &errb, systemEnv{})
	if code != 0 {
		t.Fatalf("code %d err %s", code, errb.String())
	}
	if !strings.Contains(out.String(), "run  lib: .") || !strings.Contains(out.String(), "run  app: all (depends on lib)") {
		t.Fatalf("plan:\n%s", out.String())
	}
	out.Reset()
	if code := run([]string{"-root", root}, &out, &errb, systemEnv{}); code != 0 {
		t.Fatalf("real run code %d\n%s%s", code, out.String(), errb.String())
	}
	if !strings.Contains(out.String(), "ok   app") {
		t.Fatalf("out:\n%s", out.String())
	}
}
