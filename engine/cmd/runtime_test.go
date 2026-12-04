package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunRuntimeCore_ClaudeUpdateAndUninstallPreserveLegacyBehavior(t *testing.T) {
	overlayRoot := writeOwnerRulesOverlayFixture(t)
	configRoot := t.TempDir()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("LABDRIAN_OVERLAY_DIR", overlayRoot)

	var installOut, installErr bytes.Buffer
	installExitCode := -1
	runRuntimeCore(testDeps(),
		[]string{"install", "--target", "claude", "--config-root", configRoot},
		&installOut,
		&installErr,
		func(code int) { installExitCode = code },
	)
	if installExitCode != 0 {
		t.Fatalf("runtime install --target claude should succeed, got %d\nstdout=%q\nstderr=%q", installExitCode, installOut.String(), installErr.String())
	}

	var updateOut, updateErr bytes.Buffer
	updateExitCode := -1
	runRuntimeCore(testDeps(),
		[]string{"update", "--target", "claude", "--config-root", configRoot},
		&updateOut,
		&updateErr,
		func(code int) { updateExitCode = code },
	)
	if updateExitCode != 0 {
		t.Fatalf("runtime update --target claude should succeed, got %d\nstdout=%q\nstderr=%q", updateExitCode, updateOut.String(), updateErr.String())
	}
	if errBuf := updateErr.String(); errBuf != "" {
		t.Fatalf("runtime update --target claude should not emit stderr, got %q", errBuf)
	}
	if !strings.Contains(updateOut.String(), "[claude] update") {
		t.Fatalf("runtime update --target claude output should include claude update result, got %q", updateOut.String())
	}

	var uninstallOut, uninstallErr bytes.Buffer
	uninstallExitCode := -1
	if err := os.WriteFile(filepath.Join(configRoot, "settings.json"), []byte(`{"other":true}`), 0o644); err != nil {
		t.Fatalf("write pre-existing claude settings fixture: %v", err)
	}
	runRuntimeCore(testDeps(),
		[]string{"uninstall", "--target", "claude", "--config-root", configRoot},
		&uninstallOut,
		&uninstallErr,
		func(code int) { uninstallExitCode = code },
	)
	if uninstallExitCode != 0 {
		t.Fatalf("runtime uninstall --target claude should succeed, got %d\nstdout=%q\nstderr=%q", uninstallExitCode, uninstallOut.String(), uninstallErr.String())
	}
	raw, err := os.ReadFile(filepath.Join(configRoot, "settings.json"))
	if err != nil {
		t.Fatalf("expected claude settings to persist after uninstall uninstall: %v", err)
	}
	if !strings.Contains(string(raw), "\"other\"") {
		t.Fatalf("expected unrelated claude settings key to remain after uninstall, got %q", string(raw))
	}
}

func TestRunRuntimeCore_RejectsUnknownRuntimeFlags(t *testing.T) {
	overlayRoot := writeOwnerRulesOverlayFixture(t)
	userHome := t.TempDir()
	t.Setenv("HOME", userHome)
	t.Setenv("LABDRIAN_OVERLAY_DIR", overlayRoot)

	var outBuf, errBuf bytes.Buffer
	exitCode := -1

	runRuntimeCore(testDeps(),
		[]string{"status", "--config-rooot", "/tmp/ignored-root"},
		&outBuf,
		&errBuf,
		func(code int) { exitCode = code },
	)

	if exitCode != 1 {
		t.Fatalf("runtime status with typo flag should exit 1, got %d\nstdout=%q\nstderr=%q", exitCode, outBuf.String(), errBuf.String())
	}
	if !strings.Contains(errBuf.String(), "unknown flag") {
		t.Fatalf("runtime status typo should report unknown flag, got %q", errBuf.String())
	}

}

func TestRunRuntimeCore_ReportsTheClaudeTargetAsLifecycleResult(t *testing.T) {
	overlayRoot := writeOwnerRulesOverlayFixture(t)
	configRoot := t.TempDir()
	t.Setenv("LABDRIAN_OVERLAY_DIR", overlayRoot)
	home := t.TempDir()
	t.Setenv("HOME", home)

	var outBuf, errBuf bytes.Buffer
	exitCode := -1

	runRuntimeCore(testDeps(),
		[]string{"status", "--target", "claude", "--config-root", configRoot},
		&outBuf,
		&errBuf,
		func(code int) { exitCode = code },
	)

	if exitCode != 1 {
		t.Fatalf("runtime status with unsupported target should exit 1, got %d\nstdout=%q\nstderr=%q", exitCode, outBuf.String(), errBuf.String())
	}
	if errBuf.Len() != 0 {
		t.Fatalf("runtime status with unsupported target should not print argument errors, got %q", errBuf.String())
	}
	if !strings.Contains(outBuf.String(), "[claude] status: unsupported") {
		t.Fatalf("runtime status should report unsupported Claude lifecycle, got %q", outBuf.String())
	}
}

func TestRunRuntimeCore_ClaudeDefaultsToHOMEWhenConfigRootNotProvided(t *testing.T) {
	overlayRoot := writeOwnerRulesOverlayFixture(t)
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("LABDRIAN_OVERLAY_DIR", overlayRoot)

	var outBuf, errBuf bytes.Buffer
	exitCode := -1

	runRuntimeCore(testDeps(),
		[]string{"install", "--target", "claude"},
		&outBuf,
		&errBuf,
		func(code int) { exitCode = code },
	)

	if exitCode != 0 {
		t.Fatalf("runtime install --target claude should succeed with default root, got %d\nstdout=%q\nstderr=%q", exitCode, outBuf.String(), errBuf.String())
	}
	if _, err := os.Stat(filepath.Join(home, ".claude", "settings.json")); err != nil {
		t.Fatalf("expected Claude settings in default HOME root, got %v", err)
	}
}

// The environment the adapters depend on is the deps': the HOME of the process, which is another
// directory here, is not looked at.
func TestRunRuntimeCore_ClaudeHomeIsTheHomeOfTheDeps(t *testing.T) {
	overlayRoot := writeOwnerRulesOverlayFixture(t)
	processHome, depsHome := t.TempDir(), t.TempDir()
	t.Setenv("HOME", processHome)
	d := testDeps()
	d.getenv = environmentOf(map[string]string{"HOME": depsHome, "LABDRIAN_OVERLAY_DIR": overlayRoot})

	var outBuf, errBuf bytes.Buffer
	exitCode := -1
	runRuntimeCore(d, []string{"install", "--target", "claude"}, &outBuf, &errBuf, func(code int) { exitCode = code })

	if exitCode != 0 {
		t.Fatalf("runtime install --target claude exited %d\nstdout=%q\nstderr=%q", exitCode, outBuf.String(), errBuf.String())
	}
	if _, err := os.Stat(filepath.Join(depsHome, ".claude", "settings.json")); err != nil {
		t.Errorf("expected Claude settings under the home of the deps: %v", err)
	}
	if _, err := os.Stat(filepath.Join(processHome, ".claude", "settings.json")); !os.IsNotExist(err) {
		t.Errorf("Claude settings under the home of the process, stat = %v", err)
	}
}

func TestRunRuntimeCore_ClaudeExplicitConfigRootIsolatedFromHOME(t *testing.T) {
	overlayRoot := writeOwnerRulesOverlayFixture(t)
	home := t.TempDir()
	explicitRoot := filepath.Join(t.TempDir(), "explicit")
	t.Setenv("HOME", home)
	t.Setenv("LABDRIAN_OVERLAY_DIR", overlayRoot)

	var outBuf, errBuf bytes.Buffer
	exitCode := -1

	runRuntimeCore(testDeps(),
		[]string{"install", "--target", "claude", "--config-root", explicitRoot},
		&outBuf,
		&errBuf,
		func(code int) { exitCode = code },
	)

	if exitCode != 0 {
		t.Fatalf("runtime install --target claude with explicit root should succeed, got %d\nstdout=%q\nstderr=%q", exitCode, outBuf.String(), errBuf.String())
	}
	if _, err := os.Stat(filepath.Join(explicitRoot, "settings.json")); err != nil {
		t.Fatalf("expected Claude settings in explicit root %q: %v", filepath.Join(explicitRoot, "settings.json"), err)
	}
	if _, err := os.Stat(filepath.Join(home, ".claude", "settings.json")); !os.IsNotExist(err) {
		t.Fatalf("explicit root should avoid default HOME root settings, got stat=%v", err)
	}
}

func writeOwnerRulesOverlayFixture(t *testing.T) string {
	t.Helper()
	overlayRoot := t.TempDir()
	// The Claude adapter reads the owner rules of the checkout.
	if err := os.MkdirAll(filepath.Join(overlayRoot, "instructions"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(overlayRoot, "instructions", "owner-rules.md"), []byte("## Rules\n\n- a rule\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	return overlayRoot
}

// writeTestFile writes content to path, making the directory above it.
func writeTestFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatalf("mkdir %s: %v", filepath.Dir(path), err)
	}
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}
