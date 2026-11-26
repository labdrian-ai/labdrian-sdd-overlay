package execrunner

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

// fakeBinary writes an executable shell script called name into a fresh directory, names that
// directory as the PATH of the test, and returns the script's path. The scripts are POSIX shell.
func fakeBinary(t *testing.T, name, script string) string {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("the fake binaries are shell scripts")
	}
	dir := t.TempDir()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte("#!/bin/sh\n"+script+"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir)
	return path
}

func TestLookPathFindsTheProgramOnThePath(t *testing.T) {
	want := fakeBinary(t, "fake-cli", "exit 0")
	got, err := New().LookPath("fake-cli")
	if err != nil {
		t.Fatalf("LookPath: %v", err)
	}
	if got != want {
		t.Errorf("LookPath = %q, want %q", got, want)
	}
}

func TestLookPathReportsAMissingProgram(t *testing.T) {
	if _, err := New().LookPath("fake-cli"); err == nil {
		t.Fatal("LookPath found a program on an empty PATH")
	}
}

func TestRunReturnsTheCombinedOutput(t *testing.T) {
	bin := fakeBinary(t, "fake-cli", `printf 'out\n'; printf 'err\n' >&2`)
	out, err := New().Run(context.Background(), bin)
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if string(out) != "out\nerr\n" {
		t.Errorf("output = %q, want both streams", out)
	}
}

// The arguments reach the program one by one and as they are: nothing is interpreted by a shell.
func TestRunPassesTheArgumentsUninterpreted(t *testing.T) {
	bin := fakeBinary(t, "fake-cli", `for a in "$@"; do printf '[%s]' "$a"; done`)
	hostile := `dir; $(touch injected); ` + "`id`" + ` \`
	out, err := New().Run(context.Background(), bin, "install", hostile)
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if want := "[install][" + hostile + "]"; string(out) != want {
		t.Errorf("the program saw %q, want %q", out, want)
	}
}

// A failing program is an error that still carries what it printed, so the adapter can tell the
// person why.
func TestRunKeepsTheOutputOfAFailingProgram(t *testing.T) {
	bin := fakeBinary(t, "fake-cli", `printf 'no such package\n'; exit 3`)
	out, err := New().Run(context.Background(), bin, "install", "x")
	if err == nil {
		t.Fatal("Run reported success for a program that exited 3")
	}
	if strings.TrimSpace(string(out)) != "no such package" {
		t.Errorf("output = %q, want what the program printed", out)
	}
	if !strings.Contains(err.Error(), "exit status 3") {
		t.Errorf("error = %q, want it to name the exit status", err)
	}
}

func TestRunReportsAProgramThatCannotStart(t *testing.T) {
	if _, err := New().Run(context.Background(), filepath.Join(t.TempDir(), "nothing-here")); err == nil {
		t.Fatal("Run reported success for a program that does not exist")
	}
}

// The deadline stops a program that never ends, and the error says it was the deadline.
func TestRunStopsAProgramAtItsDeadline(t *testing.T) {
	bin := fakeBinary(t, "fake-cli", `exec /bin/sleep 30`)
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()

	started := time.Now()
	_, err := New().Run(ctx, bin, "install", "x")
	if err == nil {
		t.Fatal("Run reported success for a program stopped at its deadline")
	}
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("error = %v, want it to be the deadline", err)
	}
	if elapsed := time.Since(started); elapsed > 10*time.Second {
		t.Errorf("Run took %v to give up on a 200ms deadline", elapsed)
	}
}

// A deadline that has passed before the program starts starts nothing.
func TestRunStartsNothingAfterTheDeadline(t *testing.T) {
	marker := filepath.Join(t.TempDir(), "ran")
	bin := fakeBinary(t, "fake-cli", `: > '`+marker+`'`)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, err := New().Run(ctx, bin); err == nil {
		t.Fatal("Run reported success on a cancelled context")
	}
	if _, err := os.Stat(marker); err == nil {
		t.Error("the program ran although its context was already over")
	}
}

// A grandchild that keeps the output pipes open must not hold Run past its grace period: the
// shell below is stopped at 200ms, but the sleep it started still holds the pipes for thirty
// seconds, and Run gives up on them after KillGrace instead of waiting for it. The bound is the
// grace period plus a margin for a loaded machine, far under the sleep, so a Run that waited for
// the pipes (no WaitDelay) is caught, and one that waited past the grace is too. The sleep is
// stopped when the test ends, so no process outlives it.
func TestRunDoesNotWaitForAGrandchildHoldingThePipes(t *testing.T) {
	bin := fakeBinary(t, "fake-cli", lingeringGrandchild(t))
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()

	started := time.Now()
	_, err := New().Run(ctx, bin)
	if err == nil {
		t.Fatal("Run reported success for a program stopped at its deadline")
	}
	if elapsed, bound := time.Since(started), KillGrace+5*time.Second; elapsed > bound {
		t.Errorf("Run took %v, want it back within %v: it waited for the grandchild that kept the pipes open", elapsed, bound)
	}
}

func TestOutputReturnsTheTwoStreamsApart(t *testing.T) {
	bin := fakeBinary(t, "git", `printf 'out'; printf 'err' >&2`)
	stdout, stderr, err := New().Output(context.Background(), nil, bin)
	if err != nil {
		t.Fatalf("Output: %v", err)
	}
	if string(stdout) != "out" || string(stderr) != "err" {
		t.Errorf("stdout=%q stderr=%q, want them apart: out and err", stdout, stderr)
	}
}

func TestOutputKeepsWhatAFailingProgramPrinted(t *testing.T) {
	bin := fakeBinary(t, "git", `printf 'partial'; printf 'why' >&2; exit 3`)
	stdout, stderr, err := New().Output(context.Background(), nil, bin)
	var exit *exec.ExitError
	if !errors.As(err, &exit) || exit.ExitCode() != 3 {
		t.Fatalf("err = %v, want an *exec.ExitError with code 3", err)
	}
	if string(stdout) != "partial" || string(stderr) != "why" {
		t.Errorf("stdout=%q stderr=%q, want what the program printed before it failed", stdout, stderr)
	}
}

// The environment given is the whole environment of the program: nothing of the process leaks
// into it, which is what lets a caller decide which variables a program sees.
func TestOutputGivesTheProgramExactlyTheEnvironmentItIsHanded(t *testing.T) {
	bin := fakeBinary(t, "git", `printf '%s|%s|%s' "${ASKED-unset}" "${LEAK-unset}" "${HOME-unset}"`)
	t.Setenv("LEAK", "from the process")
	t.Setenv("HOME", "/leaked-home")

	stdout, _, err := New().Output(context.Background(), []string{"ASKED=yes"}, bin)
	if err != nil {
		t.Fatalf("Output: %v", err)
	}
	if string(stdout) != "yes|unset|unset" {
		t.Errorf("the program saw %q, want only the variable it was handed", stdout)
	}
}

// With no environment given, the program gets the one of the process, as exec.Command does.
func TestOutputWithoutAnEnvironmentInheritsTheProcessOne(t *testing.T) {
	bin := fakeBinary(t, "git", `printf '%s' "${INHERITED-unset}"`)
	t.Setenv("INHERITED", "yes")

	stdout, _, err := New().Output(context.Background(), nil, bin)
	if err != nil {
		t.Fatalf("Output: %v", err)
	}
	if string(stdout) != "yes" {
		t.Errorf("the program saw %q, want the environment of the process", stdout)
	}
}

func TestOutputStopsAtTheDeadlineAndSaysWhy(t *testing.T) {
	bin := fakeBinary(t, "git", `exec /bin/sleep 30`)
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	started := time.Now()
	_, _, err := New().Output(ctx, nil, bin)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("err = %v, want it to wrap context.DeadlineExceeded", err)
	}
	if elapsed := time.Since(started); elapsed > KillGrace+5*time.Second {
		t.Errorf("Output took %v: it did not stop the program at its deadline", elapsed)
	}
}

// Output gives up on a grandchild that holds the pipes after the deadline, like Run.
func TestOutputDoesNotWaitForAGrandchildHoldingThePipes(t *testing.T) {
	bin := fakeBinary(t, "git", lingeringGrandchild(t))
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()

	started := time.Now()
	if _, _, err := New().Output(ctx, nil, bin); err == nil {
		t.Fatal("Output reported success for a program stopped at its deadline")
	}
	if elapsed, bound := time.Since(started), KillGrace+5*time.Second; elapsed > bound {
		t.Errorf("Output took %v, want it back within %v", elapsed, bound)
	}
}

// ---- a bound on what Output holds in memory ----

func TestOutputStopsAProgramThatPrintsMoreThanTheBound(t *testing.T) {
	bin := fakeBinary(t, "git", `i=0; while [ $i -lt 2000 ]; do printf '0123456789'; i=$((i+1)); done`)

	// 1005 is not a multiple of the ten bytes a write carries, so an exact cut falls inside one.
	stdout, _, err := New().WithMaxOutput(1005).Output(context.Background(), nil, bin)
	if !errors.Is(err, ErrOutputTooLarge) {
		t.Fatalf("err = %v, want ErrOutputTooLarge", err)
	}
	want := strings.Repeat("0123456789", 101)[:1005]
	if string(stdout) != want {
		t.Errorf("held %d bytes, want exactly the first 1005 of the output", len(stdout))
	}
}

func TestOutputBoundsStandardErrorToo(t *testing.T) {
	bin := fakeBinary(t, "git", `i=0; while [ $i -lt 2000 ]; do printf 'xxxxxxxxxx' >&2; i=$((i+1)); done`)
	_, stderr, err := New().WithMaxOutput(1005).Output(context.Background(), nil, bin)
	if !errors.Is(err, ErrOutputTooLarge) || string(stderr) != strings.Repeat("x", 1005) {
		t.Fatalf("err = %v, held %d bytes of stderr, want ErrOutputTooLarge and exactly 1005", err, len(stderr))
	}
}

func TestOutputUnderTheBoundAndWithoutOneIsUnchanged(t *testing.T) {
	bin := fakeBinary(t, "git", `printf 'twelve bytes'`)
	for name, runner := range map[string]Runner{"under": New().WithMaxOutput(12), "none": New()} {
		stdout, _, err := runner.Output(context.Background(), nil, bin)
		if err != nil || string(stdout) != "twelve bytes" {
			t.Errorf("%s: stdout=%q err=%v, want the output whole", name, stdout, err)
		}
	}
}

// A program that goes on after its output is refused is stopped, not waited for.
func TestOutputStopsAProgramThatKeepsRunningAfterTheBound(t *testing.T) {
	bin := fakeBinary(t, "git", `trap '' PIPE
i=0; while [ $i -lt 600 ]; do printf xxxxxxxxxx; i=$((i+1)); done
exec /bin/sleep 30`)
	started := time.Now()
	_, _, err := New().WithMaxOutput(1000).Output(context.Background(), nil, bin)
	if !errors.Is(err, ErrOutputTooLarge) {
		t.Fatalf("err = %v, want ErrOutputTooLarge", err)
	}
	if elapsed, bound := time.Since(started), KillGrace+5*time.Second; elapsed > bound {
		t.Errorf("Output took %v, want it back within %v: the program was waited for", elapsed, bound)
	}
}

func TestMaxOutputReportsTheBound(t *testing.T) {
	if got := New().MaxOutput(); got != 0 {
		t.Errorf("New().MaxOutput() = %d, want 0 (none)", got)
	}
	if got := New().WithMaxOutput(42).MaxOutput(); got != 42 {
		t.Errorf("MaxOutput() = %d, want 42", got)
	}
}

// OutputStdin hands the program exactly the bytes given, whatever they hold, and nothing more.
func TestOutputStdinHandsTheProgramExactlyTheInputItIsGiven(t *testing.T) {
	bin := fakeBinary(t, "git", `/bin/cat; printf 'err' >&2`)
	input := []byte("a line\n\x00binary\r\nno final break")

	stdout, stderr, err := New().OutputStdin(context.Background(), nil, input, bin)

	if err != nil {
		t.Fatalf("OutputStdin: %v", err)
	}
	if string(stdout) != string(input) || string(stderr) != "err" {
		t.Errorf("stdout=%q stderr=%q, want the input back on standard output and err on standard error", stdout, stderr)
	}
}

// OutputStdinIn is OutputStdin in a directory: the program starts there and reads exactly its input.
func TestOutputStdinInStartsTheProgramInTheDirectory(t *testing.T) {
	bin := fakeBinary(t, "git", `pwd; /bin/cat`)
	dir := t.TempDir()

	stdout, _, err := New().OutputStdinIn(context.Background(), dir, nil, []byte("input"), bin)

	want, _ := filepath.EvalSymlinks(dir)
	if err != nil || string(stdout) != want+"\ninput" {
		t.Errorf("OutputStdinIn = %q, %v, want %q, nil", stdout, err, want+"\ninput")
	}
}

// A nil input is an empty one: the program reads the end of its input at once and the call returns.
func TestOutputStdinWithANilInputGivesAnEmptyOne(t *testing.T) {
	bin := fakeBinary(t, "git", `/bin/cat; printf 'done'`)

	stdout, _, err := New().OutputStdin(context.Background(), nil, nil, bin)

	if err != nil || string(stdout) != "done" {
		t.Errorf("OutputStdin = %q, %v, want %q, nil", stdout, err, "done")
	}
}

// The environment, the deadline and the bound are those of Output.
func TestOutputStdinKeepsTheEnvironmentTheDeadlineAndTheBoundOfOutput(t *testing.T) {
	t.Run("environment", func(t *testing.T) {
		bin := fakeBinary(t, "git", `printf '%s|%s' "${ASKED-unset}" "${LEAK-unset}"`)
		t.Setenv("LEAK", "from the process")
		stdout, _, err := New().OutputStdin(context.Background(), []string{"ASKED=yes"}, []byte("x"), bin)
		if err != nil || string(stdout) != "yes|unset" {
			t.Errorf("the program saw %q, %v, want only the variable it was handed", stdout, err)
		}
	})
	t.Run("deadline", func(t *testing.T) {
		bin := fakeBinary(t, "git", `exec /bin/sleep 30`)
		ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
		defer cancel()
		_, _, err := New().OutputStdin(ctx, nil, []byte("x"), bin)
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Errorf("err = %v, want it to wrap context.DeadlineExceeded", err)
		}
	})
	t.Run("bound", func(t *testing.T) {
		bin := fakeBinary(t, "git", `/bin/cat`)
		stdout, _, err := New().WithMaxOutput(5).OutputStdin(context.Background(), nil, []byte("0123456789"), bin)
		if !errors.Is(err, ErrOutputTooLarge) || string(stdout) != "01234" {
			t.Errorf("OutputStdin = %q, %v, want exactly 5 bytes and ErrOutputTooLarge", stdout, err)
		}
	})
}
