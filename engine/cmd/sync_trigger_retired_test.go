package main

// The SessionEnd sync trigger is gone (remove-longterm-mem-16): its verb, its usage text, the entry
// install-hooks wrote for it and the words that said so. What stays is the way out for an install that
// holds the entry: install-hooks and uninstall-hooks take it out, status-hooks reports it, and the
// migration verb (retire_longterm_mem_test.go) removes it too.

import (
	"strings"
	"testing"

	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/overlaytest"
)

func TestSyncTriggerIsNoSubcommandAnyMore(t *testing.T) {
	p := newCapturedProcess()
	d := testDeps()
	d.getenv = environmentOf(map[string]string{"HOME": t.TempDir()})

	run(p.process, d, []string{"sync-trigger", "--event", "session-end", "--cwd", "/project"})

	if !strings.HasPrefix(p.err.String(), "error: unknown subcommand \"sync-trigger\"\n") {
		t.Errorf("stderr began %q, want the unknown subcommand error", firstLines(p.err.String(), 2))
	}
	if !equalInts(p.exits, []int{1}) {
		t.Errorf("exit calls = %v, want [1]", p.exits)
	}
}

func TestTheUsageNamesNoSyncTrigger(t *testing.T) {
	usage := captureUsage(t)
	for _, stale := range []string{"engine sync-trigger", "sync-trigger.log", "--event session-end|archive", "detaches a bounded"} {
		if strings.Contains(usage, stale) {
			t.Errorf("the usage still says %q", stale)
		}
	}
	// The migration names the command it takes out of settings.json, and is the one place that does.
	if n := strings.Count(usage, "sync-trigger"); n != 1 {
		t.Errorf("the usage names sync-trigger %d times, want once: in the migration's description", n)
	}
}

// install-hooks writes no SessionEnd entry and says what it does with the one an older version wrote,
// in the reference and in the summaries of the wrapper.
func TestTheDocsOfTheHooksSayThereIsNoSessionEndSync(t *testing.T) {
	reference := readRepositoryFile(t, "docs/reference.md")
	install := docSection(t, reference, "overlay install-hooks\n", "overlay migrate-to-plugin\n")
	for _, stale := range []string{"a SessionEnd entry that fires", "non-blocking", "keeps the SessionEnd"} {
		if strings.Contains(install, stale) {
			t.Errorf("the reference of install-hooks still says %q", stale)
		}
	}
	for _, want := range []string{
		"writes no SessionEnd entry",
		"removes the SessionEnd entry that an older version wrote to run sync-trigger",
		"no other SessionEnd entry is touched",
	} {
		if !strings.Contains(install, want) {
			t.Errorf("the reference of install-hooks does not say %q", want)
		}
	}
	uninstall := docSection(t, reference, "overlay uninstall-hooks\n", "overlay status-hooks\n")
	if !strings.Contains(uninstall, "SessionEnd entry that an older version wrote to run sync-trigger") {
		t.Errorf("the reference of uninstall-hooks does not say it removes the older SessionEnd entry:\n%s", uninstall)
	}
	status := docSection(t, reference, "overlay status-hooks\n", "overlay doctor [--fix]\n")
	if !strings.Contains(status, "reports the SessionEnd entry that an older version wrote to run sync-trigger") {
		t.Errorf("the reference of status-hooks does not say it reports the older SessionEnd entry:\n%s", status)
	}

	script := overlaytest.ScriptText(t)
	for name, text := range map[string]string{
		"install-hooks summary":   docSection(t, script, `echo "install-hooks complete."`, "Run '$BRAND_NAME doctor'"),
		"uninstall-hooks summary": docSection(t, script, `echo "uninstall-hooks complete."`, "Run '$BRAND_NAME doctor'"),
	} {
		for _, stale := range []string{"SessionEnd", "longterm-mem sync", "the sync,"} {
			if strings.Contains(text, stale) {
				t.Errorf("the %s of the wrapper still says %q", name, stale)
			}
		}
	}
}
