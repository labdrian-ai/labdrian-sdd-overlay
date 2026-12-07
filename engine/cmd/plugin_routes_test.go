package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/brand"
	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/settings"
)

// Where the plugin is enabled in a Claude Code home, a deploy leaves out what the plugin carries
// (trysm-launch-39). The verbs that read what is deployed, and the migration, ask otherwise.

const carriedManifest = "role-chain/SKILL.md managed claude-skill\nadhd-output/SKILL.md managed\nbuilder.md custom agent\nExplore.md custom agent\n"

// claudeHome is a Claude Code home whose settings.json holds settingsJSON, or none when it is empty.
func claudeHome(t *testing.T, settingsJSON string) string {
	t.Helper()
	home := t.TempDir()
	if settingsJSON != "" {
		if err := os.WriteFile(filepath.Join(home, "settings.json"), []byte(settingsJSON), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return home
}

// destinations runs 'manifest routes' for home and says, for each row it tells, whether it has a destination.
func destinations(t *testing.T, home string, extra ...string) (map[string]bool, string) {
	t.Helper()
	args := append([]string{"routes", "--overlay-root", "/o", "--target", "claude",
		"--skills-root", home + "/skills", "--agents-root", home + "/agents"}, extra...)
	run := runManifestWith(manifestPorts(carriedManifest), args...)
	if run.exit != 0 {
		t.Fatalf("manifest routes exit %d: %s", run.exit, run.stderr)
	}
	out := map[string]bool{}
	for _, line := range strings.Split(strings.TrimSuffix(run.stdout, "\n"), "\n") {
		columns := strings.Split(line, "\t")
		out[columns[0]] = len(columns) == 5 && columns[4] != ""
	}
	return out, run.stderr
}

func TestManifestRoutesLeavesOutWhatThePluginCarries(t *testing.T) {
	enabled := `{"enabledPlugins":{"` + settings.PluginID + `":true}}`
	all := map[string]bool{"role-chain/SKILL.md": true, "adhd-output/SKILL.md": true, "builder.md": true, "Explore.md": true}
	left := map[string]bool{"role-chain/SKILL.md": false, "adhd-output/SKILL.md": true, "builder.md": false, "Explore.md": true}
	for _, c := range []struct {
		name     string
		settings string
		args     []string
		want     map[string]bool
	}{
		{"no settings", "", nil, all},
		{"not enabled", `{}`, nil, all},
		{"enabled", enabled, nil, left},
		{"enabled, all destinations", enabled, []string{"--all-destinations"}, all},
		{"carried alone, enabled", enabled, []string{"--carried"}, map[string]bool{"role-chain/SKILL.md": true, "builder.md": true}},
		{"carried alone, not enabled", "", []string{"--carried"}, map[string]bool{"role-chain/SKILL.md": true, "builder.md": true}},
	} {
		t.Run(c.name, func(t *testing.T) {
			got, stderr := destinations(t, claudeHome(t, c.settings), c.args...)
			if len(got) != len(c.want) || stderr != "" {
				t.Fatalf("rows = %v (stderr %q), want %v", got, stderr, c.want)
			}
			for path, want := range c.want {
				if has, told := got[path]; !told || has != want {
					t.Errorf("%s has a destination: %v (told %v), want %v", path, has, told, want)
				}
			}
		})
	}
}

func TestManifestRoutesSaysWhenItCannotTellWhetherThePluginIsEnabled(t *testing.T) {
	got, stderr := destinations(t, claudeHome(t, "{not json"))
	if !got["builder.md"] || !strings.Contains(stderr, "whether the plugin is enabled is not known") {
		t.Errorf("rows = %v, stderr = %q, want every destination and a warning", got, stderr)
	}
}

func TestPluginEnabledAnswersByItsExitCode(t *testing.T) {
	for _, c := range []struct {
		name string
		args []string
		want int
	}{
		{"enabled", []string{"--settings", filepath.Join(claudeHome(t, `{"enabledPlugins":{"`+brand.Name+"@"+brand.Name+`":true}}`), "settings.json")}, 0},
		{"not enabled", []string{"--settings", filepath.Join(claudeHome(t, `{}`), "settings.json")}, 1},
		{"no file", []string{"--settings", filepath.Join(t.TempDir(), "settings.json")}, 1},
		{"not JSON", []string{"--settings", filepath.Join(claudeHome(t, "{"), "settings.json")}, 2},
		{"no argument", nil, 2},
	} {
		t.Run(c.name, func(t *testing.T) {
			exit := -1
			var stdout, stderr strings.Builder
			runPluginEnabled(process{stdout: &stdout, stderr: &stderr, exit: func(code int) { exit = code }}, c.args)
			if exit != c.want || stdout.String() != "" {
				t.Errorf("exit = %d, stdout = %q (stderr %q), want exit %d", exit, stdout.String(), stderr.String(), c.want)
			}
		})
	}
}
