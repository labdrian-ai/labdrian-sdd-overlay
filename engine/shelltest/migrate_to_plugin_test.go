package shelltest

// `trysm migrate-to-plugin` turns an installation made by apply and install-hooks into one of the plugin, and
// keeps what the plugin does not carry (trysm-launch-39). The tests run the whole command with the engine they
// build, on a sandbox home, with a stub that stands for the claude CLI.

import (
	"encoding/json"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/brand"
	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/overlaytest"
)

// stubClaude records its arguments, declares the marketplace of the dependency alone, and installs by
// putting the settings the test prepared in place of those of the config home.
const stubClaude = `#!/bin/sh
echo "$*" >> "$CLAUDE_RECORD"
case "$*" in
  "plugin marketplace list --json") echo '[{"name": "playbook"}]' ;;
  "plugin install trysm@trysm")
    [ "${CLAUDE_FAILS:-}" = 1 ] && exit 1
    cp "$INSTALLED_SETTINGS" "${CLAUDE_CONFIG_DIR:-$HOME/.claude}/settings.json" ;;
esac
`

// installation is a sandbox home that an apply and an install-hooks of the former engine left.
type installation struct {
	home, claude, record, settings, linked string
	env                                    []string
}

func (i installation) path(rel string) string {
	return filepath.Join(i.claude, filepath.FromSlash(rel))
}

func (i installation) run(t *testing.T, extra []string, args ...string) overlaytest.Result {
	t.Helper()
	return overlaytest.Run(t, overlaytest.Script(t), append(append([]string{}, i.env...), extra...), "", args...)
}

func newInstallation(t *testing.T) installation {
	t.Helper()
	if testing.Short() {
		t.Skip("skipping integration test in -short mode")
	}
	home := t.TempDir()
	overlay, env := overlaytest.NewOverlay(t, home, map[string]string{
		"overlay.manifest": "role-chain/SKILL.md managed claude-skill\n" +
			"test-first/SKILL.md managed claude-skill\n" +
			"sweeper/SKILL.md managed claude-skill\n" +
			"adhd-output/SKILL.md managed\n" +
			"builder.md custom agent\n" +
			"Explore.md custom agent\n" +
			"trysm.md custom output-style\n",
		"skills/role-chain/SKILL.md":  "role chain\n",
		"skills/test-first/SKILL.md":  "test first\n",
		"skills/sweeper/SKILL.md":     "sweeper\n",
		"skills/adhd-output/SKILL.md": "adhd\n",
		"agents/builder.md":           "builder, first version\n",
		"agents/Explore.md":           "explore\n",
		"output-styles/trysm.md":      "# style\n",
	})
	i := installation{home: home, claude: filepath.Join(home, ".claude"), record: filepath.Join(home, "claude.record")}

	if out, err := overlaytest.Combined(t, overlaytest.Script(t), env, "", "apply", "--target", "claude"); err != nil {
		t.Fatalf("apply: %v\n%s", err, out)
	}
	// What was deployed is now an earlier version of the agent.
	write(t, filepath.Join(overlay, "agents", "builder.md"), "builder, second version\n")
	overlaytest.Git(t, overlay, env, "commit", "-am", "builder: second version")

	write(t, i.path("skills/test-first/SKILL.md"), "test first, as its owner wrote it\n")
	overlaytest.Git(t, overlay, env, "checkout", "-b", "work-in-progress")
	write(t, filepath.Join(overlay, "skills", "test-first", "SKILL.md"), "test first, as its owner wrote it\n")
	overlaytest.Git(t, overlay, env, "commit", "-am", "test-first: a draft")
	// The checkout stays on that branch: what is checked out was not deployed either.
	i.linked = t.TempDir()
	write(t, filepath.Join(i.linked, "SKILL.md"), "sweeper\n")
	if err := os.RemoveAll(i.path("skills/sweeper")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(i.linked, i.path("skills/sweeper")); err != nil {
		t.Fatal(err)
	}

	former := i.path("bin/" + brand.LegacyEngineBinaryName)
	overlaytest.WriteTool(t, former, "#!/bin/sh\n")
	write(t, i.path("settings.json"), `{"outputStyle":"`+brand.OutputStyleName+`"}`)
	if out, err := exec.Command(i.path("bin/"+brand.EngineBinaryName), "merge-settings",
		"--settings", i.path("settings.json"), "--hook-command", former).CombinedOutput(); err != nil {
		t.Fatalf("merge-settings: %v\n%s", err, out)
	}
	i.settings = read(t, i.path("settings.json"))

	var installed map[string]interface{}
	if err := json.Unmarshal([]byte(i.settings), &installed); err != nil {
		t.Fatal(err)
	}
	installed["enabledPlugins"] = map[string]interface{}{brand.Name + "@" + brand.Name: true}
	data, err := json.Marshal(installed)
	if err != nil {
		t.Fatal(err)
	}
	prepared := filepath.Join(home, "installed-settings.json")
	write(t, prepared, string(data))

	tools := t.TempDir()
	overlaytest.WriteTool(t, filepath.Join(tools, "claude"), stubClaude)
	i.env = append(env, "PATH="+tools+string(os.PathListSeparator)+os.Getenv("PATH"),
		"CLAUDE_RECORD="+i.record, "INSTALLED_SETTINGS="+prepared)
	return i
}

func write(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func read(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func exists(path string) bool {
	_, err := os.Lstat(path)
	return err == nil
}

// backupOf is the one backup of the migrations of home, by the file it holds.
func backupOf(t *testing.T, home, rel string) string {
	t.Helper()
	found, err := filepath.Glob(filepath.Join(home, brand.DataDirName, "backups", "plugin-migration", "*", filepath.FromSlash(rel)))
	if err != nil || len(found) != 1 {
		t.Fatalf("backups of %s = %v, %v, want one", rel, found, err)
	}
	return read(t, found[0])
}

func TestMigrateToPluginLeavesThePluginAndWhatItDoesNotCarry(t *testing.T) {
	i := newInstallation(t)

	got := i.run(t, nil, "migrate-to-plugin")

	if got.Exit != 0 {
		t.Fatalf("migrate-to-plugin exit = %d\nstdout: %s\nstderr: %s", got.Exit, got.Stdout, got.Stderr)
	}
	wantCalls := "plugin marketplace list --json\nplugin marketplace add " + brand.Repository + "\nplugin install trysm@trysm\n"
	if calls := read(t, i.record); calls != wantCalls {
		t.Errorf("claude was called with:\n%swant:\n%s", calls, wantCalls)
	}
	for rel, stays := range map[string]bool{
		"skills/role-chain":                   false,
		"agents/builder.md":                   false,
		"output-styles/trysm.md":              false,
		"bin/" + brand.LegacyEngineBinaryName: false,
		"skills/test-first/SKILL.md":          true,
		"skills/sweeper":                      true,
		"skills/adhd-output/SKILL.md":         true,
		"agents/Explore.md":                   true,
		"bin/" + brand.EngineBinaryName:       true,
	} {
		if exists(i.path(rel)) != stays {
			t.Errorf("%s is there = %v, want %v\n%s", rel, !stays, stays, got.Stdout)
		}
	}
	if read(t, filepath.Join(i.linked, "SKILL.md")) != "sweeper\n" {
		t.Errorf("a file behind a link was touched")
	}

	settings := read(t, i.path("settings.json"))
	if strings.Contains(settings, brand.LegacyEngineBinaryName) || strings.Contains(settings, "propagate") {
		t.Errorf("an old hook is left:\n%s", settings)
	}
	// The plugin carries every hook and the install holds no SessionEnd sync (remove-longterm-mem-16), so no
	// hook of ours is left in settings.json.
	if strings.Contains(settings, "sync-trigger") || strings.Contains(settings, "SessionEnd") {
		t.Errorf("a SessionEnd sync entry is left:\n%s", settings)
	}
	if !strings.Contains(settings, `"outputStyle": "trysm:trysm"`) {
		t.Errorf("the style of the plugin is not selected:\n%s", settings)
	}
	if backupOf(t, i.home, "settings.json") != i.settings {
		t.Errorf("the backup does not hold settings.json as it was")
	}
	if backupOf(t, i.home, "agents/builder.md") != "builder, first version\n" {
		t.Errorf("the backup does not hold the removed agent")
	}
	if !strings.Contains(got.Stdout, i.path("skills/test-first/SKILL.md")) {
		t.Errorf("the edited file that stays is not named:\n%s", got.Stdout)
	}

	status := i.run(t, nil, "status", "--target", "claude")
	if status.Exit != 0 || strings.Contains(status.Stdout, "MISSING in target") {
		t.Errorf("status after the migration (exit %d):\n%s%s", status.Exit, status.Stdout, status.Stderr)
	}

	applied := i.run(t, nil, "apply", "--target", "claude")
	if applied.Exit != 0 {
		t.Fatalf("apply after the migration: %s%s", applied.Stdout, applied.Stderr)
	}
	for _, rel := range []string{"skills/role-chain", "agents/builder.md", "output-styles/trysm.md"} {
		if exists(i.path(rel)) {
			t.Errorf("apply copied %s again, which the plugin carries\n%s", rel, applied.Stdout)
		}
	}

	again := i.run(t, nil, "migrate-to-plugin")
	if again.Exit != 0 || !strings.Contains(again.Stdout, "removed 0 deployed copies") {
		t.Errorf("a second run (exit %d):\n%s%s", again.Exit, again.Stdout, again.Stderr)
	}
	// backupOf fails on a second backup: a run that changes nothing keeps none.
	backupOf(t, i.home, "settings.json")
}

// A settings.json can enable a plugin that is not installed (copied from another machine, a lost cache), so
// the install is asked for again, and nothing is removed unless it succeeds.
func TestMigrateToPluginInstallsEvenWhenTheSettingsAlreadyEnableThePlugin(t *testing.T) {
	i := newInstallation(t)
	write(t, i.path("settings.json"), `{"enabledPlugins":{"`+brand.Name+"@"+brand.Name+`":true}}`)

	got := i.run(t, []string{"CLAUDE_FAILS=1"}, "migrate-to-plugin")

	if got.Exit == 0 || !exists(i.path("agents/builder.md")) {
		t.Errorf("exit = %d, builder there = %v, want a failure that removes nothing\n%s%s",
			got.Exit, exists(i.path("agents/builder.md")), got.Stdout, got.Stderr)
	}
}

func TestMigrateToPluginRecordsAnInstallationThatWasInSync(t *testing.T) {
	i := newInstallation(t)
	// As apply left it.
	write(t, i.path("skills/test-first/SKILL.md"), "test first\n")

	if got := i.run(t, nil, "migrate-to-plugin"); got.Exit != 0 {
		t.Fatalf("migrate-to-plugin: %s%s", got.Stdout, got.Stderr)
	}
	if status := i.run(t, nil, "status", "--target", "claude"); !strings.Contains(status.Stdout, "version: in sync") {
		t.Errorf("the removed copies are reported as drift:\n%s", status.Stdout)
	}
}

// A kept file that differed from what the last apply recorded still differs after the migration, and
// restore says what it leaves to the plugin.
func TestMigrateToPluginDoesNotRecordADriftAsDeployedAndRestoreNamesThePlugin(t *testing.T) {
	i := newInstallation(t)
	write(t, i.path("skills/adhd-output/SKILL.md"), "adhd, as its owner wrote it\n")

	if got := i.run(t, nil, "migrate-to-plugin"); got.Exit != 0 {
		t.Fatalf("migrate-to-plugin: %s%s", got.Stdout, got.Stderr)
	}
	if status := i.run(t, nil, "status", "--target", "claude"); !strings.Contains(status.Stdout, "drift detected") {
		t.Errorf("the drift of a kept file became what was deployed:\n%s", status.Stdout)
	}
	if applied := i.run(t, nil, "apply", "--target", "claude"); applied.Exit != 0 {
		t.Fatalf("apply: %s%s", applied.Stdout, applied.Stderr)
	}
	restored := i.run(t, nil, "restore", "--target", "claude")
	if restored.Exit != 0 || !strings.Contains(restored.Stdout, "the plugin "+brand.Name+"@"+brand.Name+" carries") {
		t.Errorf("restore (exit %d) does not say what it leaves to the plugin:\n%s%s", restored.Exit, restored.Stdout, restored.Stderr)
	}
}

func TestMigrateToPluginRemovesNothingWhenTheInstallFails(t *testing.T) {
	i := newInstallation(t)
	before := tree(t, i.claude)

	got := i.run(t, []string{"CLAUDE_FAILS=1"}, "migrate-to-plugin")

	if got.Exit == 0 || !strings.Contains(got.Stderr, "nothing was removed") {
		t.Fatalf("exit = %d, want a failure that says nothing was removed\n%s%s", got.Exit, got.Stdout, got.Stderr)
	}
	if after := tree(t, i.claude); after != before {
		t.Errorf("the home changed:\n%s\nwant:\n%s", after, before)
	}
}

func TestMigrateToPluginMigratesTheHomeOfCLAUDE_CONFIG_DIR(t *testing.T) {
	i := newInstallation(t)
	other := filepath.Join(t.TempDir(), "claude")
	write(t, filepath.Join(other, "agents", "builder.md"), "builder, first version\n")
	before := tree(t, i.claude)

	got := i.run(t, []string{"CLAUDE_CONFIG_DIR=" + other}, "migrate-to-plugin")

	if got.Exit != 0 {
		t.Fatalf("exit = %d\n%s%s", got.Exit, got.Stdout, got.Stderr)
	}
	if exists(filepath.Join(other, "agents", "builder.md")) {
		t.Errorf("the copy in the named home stays:\n%s", got.Stdout)
	}
	// The former engine is still named by the hooks of the default home, so it stays.
	if after := tree(t, i.claude); after != before {
		t.Errorf("the default home changed:\n%s\nwant:\n%s", after, before)
	}
}

// tree lists the files of root with their content, the engine binary aside.
func tree(t *testing.T, root string) string {
	t.Helper()
	var out strings.Builder
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || !entry.Type().IsRegular() || entry.Name() == brand.EngineBinaryName {
			return err
		}
		data, err := os.ReadFile(path)
		out.WriteString(path + ": " + string(data) + "\n")
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return out.String()
}
