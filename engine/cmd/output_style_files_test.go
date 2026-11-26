package main

import (
	"testing"
)

// The "outputStyle" key through the public commands (T27, L57's ownership rules), as main_agent_*_test.go
// does for "agent": what merge-settings and uninstall-hooks leave in the file, and what they say.

const installedOK = "merge-settings: hooks installed successfully\n"

func foreignStyleNoticeLine(path, value string) string {
	return "notice: " + path + " holds \"outputStyle\": " + value + "; it was left as it is, so the labdrian output style was not enabled (set it to \"labdrian\" or remove the key, then run install-hooks again)\n"
}

func TestUninstallHooksRemovesTheOutputStyleKeyOnlyWhenItIsLabdrian(t *testing.T) {
	for _, tc := range []struct {
		name, style string
		kept        bool
	}{{"owned", "labdrian", false}, {"foreign", "Gentleman", true}} {
		t.Run(tc.name, func(t *testing.T) {
			_, path := mergeMainAgent(t, `{"outputStyle":"`+tc.style+`","model":"opus"}`)
			p := newCapturedProcess()
			runUninstallHooks(p.process, []string{"--settings", path, "--hook-command", mainAgentHookCommand})

			root := settingsRoot(t, path)
			if _, ok := root["outputStyle"]; ok != tc.kept {
				t.Errorf("outputStyle present = %v, want %v", ok, tc.kept)
			}
			if tc.kept && root["outputStyle"] != tc.style {
				t.Errorf("outputStyle = %v, want %q kept", root["outputStyle"], tc.style)
			}
			if root["model"] != "opus" {
				t.Error("a foreign key was lost")
			}
			if p.out.String() != "uninstall-hooks: hooks removed successfully\n" || p.err.String() != "" || len(p.exits) != 0 {
				t.Errorf("stdout = %q, stderr = %q, exits = %v", p.out.String(), p.err.String(), p.exits)
			}
		})
	}
}
