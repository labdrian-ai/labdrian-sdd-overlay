package shelltest

// gentle-ai is optional (trysm-launch-6, -30). Nothing the script does needs it but the three verbs that exist
// to mirror it: `capture`, `bootstrap` and `sync-check`. `doctor` and `install-hooks` do not ask for it, and
// `doctor` ends 0 without it. Each test runs the real script twice: once with no gentle-ai on PATH and once
// with a stub that is one, so a gentle-ai installed on the machine that runs the tests changes nothing.

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/overlaytest"
)

// pathWithoutGentleAI is the PATH of the machine with no gentle-ai in it. A directory that holds a gentle-ai
// is not dropped, because it can hold go, git and bash too: it is replaced by a directory of links to what
// it holds but gentle-ai.
func pathWithoutGentleAI(t *testing.T) string {
	t.Helper()
	return pathWithoutProgram(t, os.Getenv("PATH"), "gentle-ai")
}

// pathWithoutProgram is path with program taken out of every directory that holds it.
func pathWithoutProgram(t *testing.T, path, program string) string {
	t.Helper()
	var dirs []string
	for _, dir := range filepath.SplitList(path) {
		if _, err := os.Stat(filepath.Join(dir, program)); err != nil {
			dirs = append(dirs, dir)
			continue
		}
		entries, err := os.ReadDir(dir)
		if err != nil {
			t.Fatalf("read the PATH directory %s: %v", dir, err)
		}
		farm := t.TempDir()
		for _, e := range entries {
			if e.Name() == program {
				continue
			}
			if err := os.Symlink(filepath.Join(dir, e.Name()), filepath.Join(farm, e.Name())); err != nil {
				t.Fatal(err)
			}
		}
		dirs = append(dirs, farm)
	}
	return strings.Join(dirs, string(os.PathListSeparator))
}

// pathWithGentleAI is pathWithoutGentleAI with a stub gentle-ai in front of it.
func pathWithGentleAI(t *testing.T) string {
	t.Helper()
	stub := t.TempDir()
	if err := os.WriteFile(filepath.Join(stub, "gentle-ai"), []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	return stub + string(os.PathListSeparator) + pathWithoutGentleAI(t)
}

// gentleAIEnv is a sandbox home for the script, with PATH as the test says.
func gentleAIEnv(t *testing.T, path string) (env []string, home string) {
	t.Helper()
	home = t.TempDir()
	env = overlaytest.Env(home, "", "PATH="+path, "STATE_DIR="+home+"/state")
	return env, home
}

func requireGo(t *testing.T) {
	t.Helper()
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("go is not on PATH: doctor fails without it, which is not what these tests ask")
	}
}

func TestDoctorEndsZeroWithoutGentleAIAndSaysItIsOptional(t *testing.T) {
	script := overlayScript(t)
	requireGo(t)
	env, _ := gentleAIEnv(t, pathWithoutGentleAI(t))

	got := overlaytest.Run(t, script, env, "", "doctor")

	if got.Exit != 0 {
		t.Fatalf("doctor exit = %d, want 0\nstdout: %s\nstderr: %s", got.Exit, got.Stdout, got.Stderr)
	}
	if !strings.Contains(got.Stdout, "INFO  gentle-ai not on PATH (optional)") {
		t.Errorf("doctor stdout lacks the INFO line for gentle-ai:\n%s", got.Stdout)
	}
	for _, line := range strings.Split(got.Stdout, "\n") {
		// "trysm" is the name of the engine binary, which doctor may warn about for its own reason.
		if strings.HasPrefix(line, "WARN") && strings.Contains(strings.ReplaceAll(line, "trysm", ""), "gentle-ai") {
			t.Errorf("doctor warns about gentle-ai, which is optional: %q", line)
		}
	}
	if strings.Contains(got.Stdout+got.Stderr, "layers onto gentle-ai") {
		t.Errorf("doctor still says trysm layers onto gentle-ai:\n%s%s", got.Stdout, got.Stderr)
	}
}

func TestDoctorPassesGentleAIWhenItIsOnPath(t *testing.T) {
	script := overlayScript(t)
	requireGo(t)
	env, _ := gentleAIEnv(t, pathWithGentleAI(t))

	got := overlaytest.Run(t, script, env, "", "doctor")

	if got.Exit != 0 {
		t.Fatalf("doctor exit = %d, want 0\nstdout: %s\nstderr: %s", got.Exit, got.Stdout, got.Stderr)
	}
	if !strings.Contains(got.Stdout, "PASS  gentle-ai on PATH") {
		t.Errorf("doctor stdout lacks PASS for gentle-ai:\n%s", got.Stdout)
	}
}

func TestMirrorVerbsStopWithoutGentleAIAndSayWhy(t *testing.T) {
	script := overlayScript(t)
	for _, verb := range []string{"capture", "bootstrap"} {
		t.Run(verb, func(t *testing.T) {
			env, home := gentleAIEnv(t, pathWithoutGentleAI(t))
			overlay := filepath.Join(home, "overlay")
			env = append(env, "OVERLAY_DIR="+overlay)

			got := overlaytest.Run(t, script, env, "", verb)

			if got.Exit != 1 {
				t.Fatalf("%s exit = %d, want 1\nstdout: %s\nstderr: %s", verb, got.Exit, got.Stdout, got.Stderr)
			}
			want := verb + " mirrors what gentle-ai deploys, and gentle-ai is not on PATH"
			if !strings.Contains(got.Stderr, want) {
				t.Errorf("%s stderr = %q, want it to contain %q", verb, got.Stderr, want)
			}
			if got.Stdout != "" {
				t.Errorf("%s wrote on stdout before it stopped: %q", verb, got.Stdout)
			}
			if _, err := os.Stat(overlay); !os.IsNotExist(err) {
				t.Errorf("%s made %s before it stopped (stat: %v)", verb, overlay, err)
			}
		})
	}
}

// With a gentle-ai on PATH the two verbs get past the check: `capture --target all` is then refused for
// its own reason, which no check on gentle-ai comes before.
func TestCaptureGoesPastTheGentleAICheckWhenItIsOnPath(t *testing.T) {
	script := overlayScript(t)
	home := t.TempDir()
	_, env := overlaytest.NewOverlay(t, home, map[string]string{"overlay.manifest": ""})
	env = append(env, "PATH="+pathWithGentleAI(t), "STATE_DIR="+home+"/state")

	got := overlaytest.Run(t, script, env, "", "capture", "--target", "all")

	if got.Exit != 1 || !strings.Contains(got.Stderr, "capture does not support --target all") {
		t.Fatalf("capture --target all = exit %d, stderr %q; want its own refusal", got.Exit, got.Stderr)
	}
	if strings.Contains(got.Stderr, "gentle-ai is not on PATH") {
		t.Errorf("capture stopped on gentle-ai with one on PATH: %q", got.Stderr)
	}
}

func TestSyncCheckDoesNotApplyWithoutGentleAIAndEndsZero(t *testing.T) {
	script := overlayScript(t)
	home := t.TempDir()
	_, env := overlaytest.NewOverlay(t, home, map[string]string{"overlay.manifest": ""})
	env = append(env, "PATH="+pathWithoutGentleAI(t), "STATE_DIR="+home+"/state")

	got := overlaytest.Run(t, script, env, "", "sync-check")

	if got.Exit != 0 {
		t.Fatalf("sync-check exit = %d, want 0\nstdout: %s\nstderr: %s", got.Exit, got.Stdout, got.Stderr)
	}
	if !strings.Contains(got.Stdout, "sync-check: does not apply: gentle-ai is not on PATH") {
		t.Errorf("sync-check stdout = %q, want it to say it does not apply", got.Stdout)
	}
	if strings.Contains(got.Stdout, "VERDICT:") {
		t.Errorf("sync-check printed a verdict with no gentle-ai to compare with:\n%s", got.Stdout)
	}
	if got.Stderr != "" {
		t.Errorf("sync-check wrote on stderr: %q", got.Stderr)
	}
}

func TestSyncCheckStillRefusesAnUnknownOptionWithoutGentleAI(t *testing.T) {
	script := overlayScript(t)
	home := t.TempDir()
	_, env := overlaytest.NewOverlay(t, home, map[string]string{"overlay.manifest": ""})
	env = append(env, "PATH="+pathWithoutGentleAI(t), "STATE_DIR="+home+"/state")

	got := overlaytest.Run(t, script, env, "", "sync-check", "--bogus")

	if got.Exit != 1 || !strings.Contains(got.Stderr, "Unknown option: --bogus") {
		t.Fatalf("sync-check --bogus = exit %d, stderr %q; want the unknown-option error", got.Exit, got.Stderr)
	}
}

// An argument that sync-check would refuse is refused with no gentle-ai too: not applying is for a valid call.
func TestSyncCheckStillRefusesAnUnknownTargetWithoutGentleAI(t *testing.T) {
	script := overlayScript(t)
	home := t.TempDir()
	_, env := overlaytest.NewOverlay(t, home, map[string]string{"overlay.manifest": ""})
	env = append(env, "PATH="+pathWithoutGentleAI(t), "STATE_DIR="+home+"/state")

	got := overlaytest.Run(t, script, env, "", "sync-check", "--target", "bogus")

	if got.Exit != 1 || !strings.Contains(got.Stderr, "Unknown target: bogus") {
		t.Fatalf("sync-check --target bogus = exit %d, stderr %q, stdout %q; want the unknown-target error", got.Exit, got.Stderr, got.Stdout)
	}
	if strings.Contains(got.Stdout, "does not apply") {
		t.Errorf("sync-check said it does not apply to a target that does not exist: %q", got.Stdout)
	}
}

// A valid target is not refused with no gentle-ai: the check of the target runs first and must pass what
// the report takes.
func TestSyncCheckDoesNotApplyToEachValidTargetWithoutGentleAI(t *testing.T) {
	script := overlayScript(t)
	for _, args := range [][]string{{"--target", "claude"}, {"--target", "all"}} {
		t.Run(args[1], func(t *testing.T) {
			home := t.TempDir()
			_, env := overlaytest.NewOverlay(t, home, map[string]string{"overlay.manifest": ""})
			env = append(env, "PATH="+pathWithoutGentleAI(t), "STATE_DIR="+home+"/state")

			got := overlaytest.Run(t, script, env, "", append([]string{"sync-check"}, args...)...)

			if got.Exit != 0 || got.Stderr != "" || !strings.Contains(got.Stdout, "does not apply") {
				t.Fatalf("sync-check %v = exit %d, stderr %q, stdout %q; want exit 0, no stderr and the does-not-apply line", args, got.Exit, got.Stderr, got.Stdout)
			}
		})
	}
}

func TestSyncCheckReportsWhenGentleAIIsOnPath(t *testing.T) {
	script := overlayScript(t)
	home := t.TempDir()
	_, env := overlaytest.NewOverlay(t, home, map[string]string{"overlay.manifest": ""})
	env = append(env, "PATH="+pathWithGentleAI(t), "STATE_DIR="+home+"/state")

	got := overlaytest.Run(t, script, env, "", "sync-check", "--target", "claude")

	if got.Exit != 0 {
		t.Fatalf("sync-check exit = %d, want 0\nstdout: %s\nstderr: %s", got.Exit, got.Stdout, got.Stderr)
	}
	if !strings.Contains(got.Stdout, "=== sync-check: claude") || strings.Contains(got.Stdout, "does not apply") {
		t.Errorf("sync-check with gentle-ai on PATH should report the target, got:\n%s", got.Stdout)
	}
}

// install-hooks never warns about gentle-ai. It is pointed at an overlay with no engine source, so it dies at
// that check, after the place where it used to warn and before it builds anything.
func TestInstallHooksSaysNothingAboutGentleAI(t *testing.T) {
	script := overlayScript(t)
	env, _ := gentleAIEnv(t, pathWithoutGentleAI(t))
	env = append(env, "OVERLAY_DIR="+t.TempDir()+"/missing")

	got := overlaytest.Run(t, script, env, "", "install-hooks")

	if got.Exit == 0 {
		t.Fatalf("install-hooks with no engine source ended 0; the test has to stop it before it builds\nstdout: %s", got.Stdout)
	}
	if strings.Contains(got.Stdout+got.Stderr, "gentle-ai") {
		t.Errorf("install-hooks mentions gentle-ai without it on PATH:\nstdout: %s\nstderr: %s", got.Stdout, got.Stderr)
	}
}
