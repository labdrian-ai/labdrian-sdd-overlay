package shelltest

// The engine binary is ~/.claude/bin/trysm; it was ~/.claude/bin/gentle-ai-overlay (trysm-launch-32). A
// machine that has the former one gets the new one the first time the script needs the engine, with the old
// path linked to it, because the hooks of its settings.json run the old path until install-hooks writes them
// again.

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/brand"
	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/overlaytest"
)

// machineWithTheFormerEngine is a sandbox home that holds an engine under the former name only.
func machineWithTheFormerEngine(t *testing.T) (env []string, home, former, current string) {
	t.Helper()
	env, home = gentleAIEnv(t, pathWithoutGentleAI(t))
	bin := filepath.Join(home, ".claude", "bin")
	former = filepath.Join(bin, brand.LegacyEngineBinaryName)
	current = filepath.Join(bin, brand.EngineBinaryName)
	if err := os.MkdirAll(bin, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(former, []byte("#!/bin/sh\necho the former engine\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	return env, home, former, current
}

func requireLinkTo(t *testing.T, former, current string) {
	t.Helper()
	target, err := os.Readlink(former)
	if err != nil {
		t.Fatalf("the former path is not a link: %v", err)
	}
	if target != filepath.Base(current) {
		t.Errorf("the former path links to %q, want %q", target, filepath.Base(current))
	}
	info, err := os.Stat(current)
	if err != nil || info.Mode()&0o111 == 0 {
		t.Errorf("the engine at %s is not an executable file: %v", current, err)
	}
}

// The link replaces a binary, so it is made only beside the engine that was just built. A harness that
// sources the script and points ENGINE_BINARY elsewhere changes nothing under the home.
func TestABuildElsewhereLeavesTheEngineUnderTheHomeAlone(t *testing.T) {
	script := overlayScript(t)
	requireGo(t)
	env, _, former, _ := machineWithTheFormerEngine(t)
	elsewhere := t.TempDir()

	for _, name := range []string{brand.EngineBinaryName, "another-name"} {
		built := filepath.Join(elsewhere, name)
		run := exec.Command("bash", "-c", `source "$1"; ENGINE_BINARY="$2"; build_engine_binary`, "_", script, built)
		run.Env = env
		if out, err := run.CombinedOutput(); err != nil {
			t.Fatalf("build to %s: %v\n%s", built, err, out)
		}
		if info, err := os.Lstat(former); err != nil || !info.Mode().IsRegular() {
			t.Fatalf("a build to %s changed the engine under the home: %v, %v", built, info, err)
		}
	}
	if _, err := os.Lstat(filepath.Join(elsewhere, brand.LegacyEngineBinaryName)); !os.IsNotExist(err) {
		t.Errorf("a path of the former name appeared where there was none: %v", err)
	}
}

func TestAForwardBuildsTheEngineOfAMachineThatHasOnlyTheFormerOne(t *testing.T) {
	script := overlayScript(t)
	requireGo(t)
	env, _, former, current := machineWithTheFormerEngine(t)

	got := overlaytest.Run(t, script, env, "", "skills", "lint", "--rules")

	if got.Exit != 0 {
		t.Fatalf("skills lint --rules exit = %d, want 0\nstdout: %s\nstderr: %s", got.Exit, got.Stdout, got.Stderr)
	}
	if strings.Contains(got.Stdout+got.Stderr, "the former engine") {
		t.Errorf("the former engine ran:\n%s%s", got.Stdout, got.Stderr)
	}
	requireLinkTo(t, former, current)
}

func TestInstallHooksMovesTheHooksOfTheFormerEngineToTheNewOne(t *testing.T) {
	script := overlayScript(t)
	requireGo(t)
	env, home, former, current := machineWithTheFormerEngine(t)
	settings := filepath.Join(home, ".claude", "settings.json")
	before := `{"hooks":{"Stop":[{"hooks":[{"type":"command","command":"` + former + ` review stop-hook || true"}]}]}}`
	if err := os.WriteFile(settings, []byte(before), 0o600); err != nil {
		t.Fatal(err)
	}

	got := overlaytest.Run(t, script, env, "", "install-hooks")

	if got.Exit != 0 {
		t.Fatalf("install-hooks exit = %d, want 0\nstdout: %s\nstderr: %s", got.Exit, got.Stdout, got.Stderr)
	}
	requireLinkTo(t, former, current)
	after, err := os.ReadFile(settings)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(after), former) {
		t.Errorf("a hook still runs the former path:\n%s", after)
	}
	if n := strings.Count(string(after), current+" review stop-hook"); n != 1 {
		t.Errorf("the review stop-hook runs the new path %d times, want 1:\n%s", n, after)
	}
}

// withoutGo is env on a machine whose PATH holds no go.
func withoutGo(t *testing.T, env []string) []string {
	t.Helper()
	return append(env, "PATH="+pathWithoutProgram(t, pathWithoutGentleAI(t), "go"))
}

// Where the new engine cannot be built, a machine from before the rename keeps working with the one it has,
// as it did before: a forward, a reading of the hooks, and their removal.
func TestWithoutGoTheFormerEngineStillServes(t *testing.T) {
	script := overlayScript(t)
	for _, args := range [][]string{{"skills", "list"}, {"status-hooks"}, {"uninstall-hooks"}} {
		t.Run(args[0], func(t *testing.T) {
			env, _, former, current := machineWithTheFormerEngine(t)
			env = withoutGo(t, env)

			got := overlaytest.Run(t, script, env, "", args...)

			if got.Exit != 0 || !strings.Contains(got.Stdout, "the former engine") {
				t.Fatalf("%v: exit = %d, want 0 with the former engine run\nstdout: %s\nstderr: %s", args, got.Exit, got.Stdout, got.Stderr)
			}
			if !strings.Contains(got.Stderr, former) {
				t.Errorf("stderr does not say which engine ran:\n%s", got.Stderr)
			}
			if _, err := os.Lstat(current); !os.IsNotExist(err) {
				t.Errorf("something appeared at %s: %v", current, err)
			}
		})
	}
}

// The first build on such a machine says that the hooks still name the former path; later ones do not.
func TestTheLinkOverTheFormerEngineIsAnnouncedOnce(t *testing.T) {
	script := overlayScript(t)
	requireGo(t)
	env, _, former, current := machineWithTheFormerEngine(t)

	first := overlaytest.Run(t, script, env, "", "skills", "lint", "--rules")
	if first.Exit != 0 || !strings.Contains(first.Stderr, "install-hooks") {
		t.Fatalf("first run: exit = %d, stderr does not name install-hooks:\n%s", first.Exit, first.Stderr)
	}
	requireLinkTo(t, former, current)

	if err := os.Remove(current); err != nil {
		t.Fatal(err)
	}
	second := overlaytest.Run(t, script, env, "", "install-hooks")
	if second.Exit != 0 || strings.Contains(second.Stderr, "now a link") {
		t.Errorf("second build: exit = %d, announced again:\n%s", second.Exit, second.Stderr)
	}
}

// With the new engine built and the settings not yet rewritten, the report below finds no hook: say why.
func TestStatusHooksSaysThatTheSettingsStillNameTheFormerPath(t *testing.T) {
	script := overlayScript(t)
	env, home, former, current := machineWithTheFormerEngine(t)
	if err := os.WriteFile(current, []byte("#!/bin/sh\necho report\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	settings := filepath.Join(home, ".claude", "settings.json")
	if err := os.WriteFile(settings, []byte(`{"hooks":{"Stop":[{"hooks":[{"type":"command","command":"`+former+` review stop-hook"}]}]}}`), 0o600); err != nil {
		t.Fatal(err)
	}

	got := overlaytest.Run(t, script, env, "", "status-hooks")

	if !strings.Contains(got.Stderr, "former path") || !strings.Contains(got.Stderr, "install-hooks") {
		t.Errorf("no remedy on stderr:\n%s", got.Stderr)
	}
	if err := os.WriteFile(settings, []byte(`{"hooks":{}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := overlaytest.Run(t, script, env, "", "status-hooks"); strings.Contains(got.Stderr, "former path") {
		t.Errorf("warned with nothing to move:\n%s", got.Stderr)
	}
}
