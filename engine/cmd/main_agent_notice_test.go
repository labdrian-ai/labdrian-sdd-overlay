package main

import (
	"os"
	"path/filepath"
	"testing"
)

const mainAgentHookCommand = "/test/.claude/bin/gentle-ai-overlay"

func mergeMainAgent(t *testing.T, before string) (*capturedProcess, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "settings.json")
	if before != "" {
		if err := os.WriteFile(path, []byte(before), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	p := newCapturedProcess()
	runMergeSettings(p.process, []string{"--settings", path, "--hook-command", mainAgentHookCommand})
	return p, path
}

func TestMergeSettingsSaysNothingExtraWhenTheForemanIsSet(t *testing.T) {
	for _, before := range []string{"", `{"agent":"foreman"}`, `{"model":"opus"}`} {
		p, _ := mergeMainAgent(t, before)
		if p.err.String() != "" {
			t.Errorf("before %q: stderr = %q, want nothing", before, p.err.String())
		}
	}
}
