package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type startRun struct {
	stdout, stderr string
	exits          []int
}

// startIn runs a command line as the program does, in a home of its own.
func startIn(t *testing.T, home string, args ...string) startRun {
	t.Helper()
	var stdout, stderr bytes.Buffer
	var got startRun
	d := productionDeps()
	d.userHomeDir = func() (string, error) { return home, nil }
	d.getenv = func(name string) string {
		if name == "HOME" {
			return home
		}
		return ""
	}
	start(process{stdin: strings.NewReader(""), stdout: &stdout, stderr: &stderr, exit: func(c int) { got.exits = append(got.exits, c) }}, d, args)
	got.stdout, got.stderr = stdout.String(), stderr.String()
	return got
}

func anOldInstallation(t *testing.T) (home string) {
	t.Helper()
	home = t.TempDir()
	for path, body := range map[string]string{
		".labdrian-overlay/state.json":              "data",
		".local/state/labdrian/workflows/p/w.jsonl": "log",
	} {
		full := filepath.Join(home, filepath.FromSlash(path))
		if err := os.MkdirAll(filepath.Dir(full), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return home
}

func assertMoved(t *testing.T, home string) {
	t.Helper()
	for path, body := range map[string]string{".trysm/state.json": "data", ".local/state/trysm/workflows/p/w.jsonl": "log"} {
		if got, err := os.ReadFile(filepath.Join(home, filepath.FromSlash(path))); err != nil || string(got) != body {
			t.Errorf("%s = %q, %v, want %q", path, got, err, body)
		}
	}
	for path, target := range map[string]string{".labdrian-overlay": ".trysm", ".local/state/labdrian": "trysm"} {
		if got, err := os.Readlink(filepath.Join(home, filepath.FromSlash(path))); err != nil || got != target {
			t.Errorf("%s links to %q (%v), want %q", path, got, err, target)
		}
	}
}

func TestMigrateHomeMovesAnInstallationOnceAndSaysSo(t *testing.T) {
	home := anOldInstallation(t)

	first := startIn(t, home, "migrate-home")
	second := startIn(t, home, "migrate-home")

	assertMoved(t, home)
	if len(first.exits) != 0 || strings.Count(first.stderr, "trysm: moved ") != 2 || first.stdout != "" {
		t.Errorf("migrate-home = %+v, want two moves said on stderr and no exit code", first)
	}
	if second.stderr != "" || second.stdout != "" || len(second.exits) != 0 {
		t.Errorf("migrate-home again = %+v, want silence", second)
	}
}

func TestEverySubcommandMovesAnOldInstallationBeforeItRuns(t *testing.T) {
	home := anOldInstallation(t)

	got := startIn(t, home, "runtime", "capabilities")

	assertMoved(t, home)
	if !strings.HasPrefix(got.stdout, "{") || strings.Count(got.stderr, "trysm: moved ") != 2 {
		t.Errorf("runtime capabilities = %+v, want its report on stdout and the two moves on stderr", got)
	}
}

func TestAskingForTheUsageMovesNothing(t *testing.T) {
	for _, args := range [][]string{{}, {"--help"}, {"-h"}} {
		home := anOldInstallation(t)

		got := startIn(t, home, args...)

		if strings.Contains(got.stderr, "trysm: moved ") || len(got.exits) != 1 || got.exits[0] != 1 {
			t.Errorf("%v = %+v, want the usage and nothing moved", args, got)
		}
		if info, err := os.Lstat(filepath.Join(home, ".labdrian-overlay")); err != nil || !info.IsDir() {
			t.Errorf("%v moved the installation (%v)", args, err)
		}
	}
}

func TestMigrateHomeWarnsAboutTwoDirectoriesAndLeavesThem(t *testing.T) {
	home := anOldInstallation(t)
	if err := os.MkdirAll(filepath.Join(home, ".trysm"), 0o700); err != nil {
		t.Fatal(err)
	}

	got := startIn(t, home, "migrate-home")

	if len(got.exits) != 0 || !strings.Contains(got.stderr, "both the old and the new directory exist") {
		t.Errorf("migrate-home = %+v, want a warning and no exit code", got)
	}
	if data, err := os.ReadFile(filepath.Join(home, ".labdrian-overlay", "state.json")); err != nil || string(data) != "data" {
		t.Errorf("the old directory was touched: %q, %v", data, err)
	}
}

func TestMigrateHomeFailsOnAMoveThatFailsAndAHookStillRuns(t *testing.T) {
	if os.Getuid() == 0 {
		t.Skip("a read-only directory stops nothing for root")
	}
	home := anOldInstallation(t)
	state := filepath.Join(home, ".local", "state")
	if err := os.Chmod(state, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(state, 0o700) })

	verb := startIn(t, home, "migrate-home")
	other := startIn(t, home, "runtime", "capabilities")

	if len(verb.exits) != 1 || verb.exits[0] != 1 || !strings.Contains(verb.stderr, "could not be moved") {
		t.Errorf("migrate-home = %+v, want exit 1 naming the move", verb)
	}
	if len(other.exits) != 1 || other.exits[0] != 0 || !strings.HasPrefix(other.stdout, "{") {
		t.Errorf("runtime capabilities = %+v, want it to run all the same", other)
	}
}

func TestMigrateHomeTakesNoArgument(t *testing.T) {
	home := anOldInstallation(t)

	got := startIn(t, home, "migrate-home", "--force")

	if len(got.exits) != 1 || got.exits[0] != 1 {
		t.Errorf("migrate-home --force = %+v, want exit 1", got)
	}
	if info, err := os.Lstat(filepath.Join(home, ".labdrian-overlay")); err != nil || !info.IsDir() {
		t.Errorf("an argument it does not take still moved the installation (%v)", err)
	}
}
