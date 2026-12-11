package plugingen_test

import (
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/brand"
	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/overlaytest"
	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/plugingen"
)

// planned are the files the plugin of this checkout is to hold, by their path under the plugin root.
func planned(t *testing.T) map[string]plugingen.File {
	t.Helper()
	files, err := plugingen.Files(overlaytest.RepoRoot(t))
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]plugingen.File{}
	for _, f := range files {
		out[f.Path] = f
	}
	return out
}

// Every skill and agent of the repository is either shipped or left out on purpose, so adding one makes
// somebody say which (inventory.md of the work trysm-launch).
func TestEverySkillAndAgentIsShippedOrLeftOut(t *testing.T) {
	root := overlaytest.RepoRoot(t)
	for _, c := range []struct {
		dir, suffix      string
		shipped, leftOut []string
	}{
		{"skills", "", plugingen.Skills, plugingen.LeftOutSkills},
		{"agents", ".md", plugingen.Agents, plugingen.LeftOutAgents},
	} {
		entries, err := os.ReadDir(filepath.Join(root, c.dir))
		if err != nil {
			t.Fatal(err)
		}
		var have []string
		for _, e := range entries {
			have = append(have, strings.TrimSuffix(e.Name(), c.suffix))
		}
		said := append(append([]string{}, c.shipped...), c.leftOut...)
		slices.Sort(have)
		slices.Sort(said)
		if !slices.Equal(have, said) {
			t.Errorf("%s holds %v, the plugin's lists say %v", c.dir, have, said)
		}
	}
}

func TestThePluginHoldsWhatItShipsAndNothingElse(t *testing.T) {
	files := planned(t)
	for _, want := range []string{
		"LICENSE", "NOTICE", "hooks/hooks.json", "bin/" + brand.Name,
		"output-styles/" + brand.OutputStyleName + ".md",
		"skills/_shared/minimalism-contract.md", "skills/role-chain/references/rounds.md",
		// The sentences the role chain copies into a review: the plugin has no roles/ folder to read them from.
		"skills/role-chain/references/reviewer-rows.json",
		"agents/builder.md", "agents/reviewer.md", "agents/sweeper.md", "agents/verifier.md",
	} {
		if _, ok := files[want]; !ok {
			t.Errorf("the plugin lacks %s", want)
		}
	}
	for path := range files {
		for _, leftOut := range plugingen.LeftOutSkills {
			if strings.HasPrefix(path, "skills/"+leftOut+"/") {
				t.Errorf("the plugin ships %s, of a skill left out", path)
			}
		}
		for _, gone := range []string{".approval.json", "agents/Explore.md", "procedural-candidate-detection.md", ".claude-plugin/"} {
			if strings.Contains(path, gone) {
				t.Errorf("the plugin ships %s", path)
			}
		}
	}
	// The output style is the owner's to choose (trysm-launch-34).
	if style := string(files["output-styles/"+brand.OutputStyleName+".md"].Content); strings.Contains(style, "force-for-plugin") {
		t.Error("the output style forces itself on whoever installs the plugin")
	}
}

// A plugin's agents are named <plugin>:<agent>, and the playbook plugin it depends on has a builder and a
// reviewer of its own, so a skill that names an agent says which one it means.
func TestASkillThatNamesAnAgentSaysItsPluginName(t *testing.T) {
	files := planned(t)
	var noted []string
	for path, f := range files {
		if strings.HasSuffix(path, "/SKILL.md") && strings.Contains(string(f.Content), "## Agent names in the plugin") {
			noted = append(noted, path)
			if !strings.Contains(string(f.Content), "`"+brand.Name+":reviewer`") {
				t.Errorf("%s: the note does not name %s:reviewer", path, brand.Name)
			}
		}
	}
	slices.Sort(noted)
	if want := []string{"skills/judgment-day/SKILL.md", "skills/role-chain/SKILL.md"}; !slices.Equal(noted, want) {
		t.Errorf("the note is in %v, want %v", noted, want)
	}
}

// askFirstLine is the rule as instructions/owner-rules.md words it (peer-benchmark-32).
const askFirstLine = "Before writing code, read the repository for what the request leaves out. When something that changes the result is still undefined, such as what happens on an error, a duplicate, a boundary value or a partial failure, ask about it and wait; never invent a missing definition."

// The plugin adds one owner rule to a session, the one the benchmark measured (trysm-ask-first-3), and takes
// its words from the owner rules, so the two cannot differ.
func TestThePluginHoldsTheAskFirstRuleOfTheOwnerRules(t *testing.T) {
	f, ok := planned(t)["hooks/ask-first.md"]
	if !ok {
		t.Fatal("the plugin lacks hooks/ask-first.md")
	}
	if got := string(f.Content); got != askFirstLine+"\n" {
		t.Errorf("hooks/ask-first.md = %q, want the rule and a line break", got)
	}
}

// A reworded owner rules file must not ship a plugin with no rule, or with two.
func TestGenerateRefusesOwnerRulesWithoutOneAskFirstLine(t *testing.T) {
	for name, rules := range map[string]string{
		"none": "## Rules\n\n- Be brief.\n",
		"two":  "## Rules\n\n- " + askFirstLine + "\n- " + askFirstLine + "\n",
	} {
		t.Run(name, func(t *testing.T) {
			root, plugin := repoWithAPlugin(t)
			write(t, filepath.Join(root, "instructions", "owner-rules.md"), rules)
			write(t, filepath.Join(plugin, "mine.txt"), "untouched")

			err := plugingen.Generate(root)

			if err == nil || !strings.Contains(err.Error(), "instructions/owner-rules.md") {
				t.Errorf("Generate = %v, want an error that names the owner rules", err)
			}
			if _, err := os.Stat(filepath.Join(plugin, "mine.txt")); err != nil {
				t.Errorf("Generate changed the folder before it failed: %v", err)
			}
		})
	}
}

// repoWithAPlugin is a copy of the sources the generator reads, with the manifest, which is written by hand,
// in its place.
func repoWithAPlugin(t *testing.T) (root, plugin string) {
	t.Helper()
	source, root := overlaytest.RepoRoot(t), t.TempDir()
	for _, dir := range []string{"skills", "agents", "output-styles", "LICENSES", "instructions"} {
		copyTree(t, filepath.Join(source, dir), filepath.Join(root, dir))
	}
	for _, file := range []string{"LICENSE", "NOTICE"} {
		data, err := os.ReadFile(filepath.Join(source, file))
		if err != nil {
			t.Fatal(err)
		}
		write(t, filepath.Join(root, file), string(data))
	}
	plugin = filepath.Join(root, filepath.FromSlash(plugingen.Dir))
	write(t, filepath.Join(plugin, ".claude-plugin", "plugin.json"), `{"name":"`+brand.Name+`"}`)
	return root, plugin
}

func copyTree(t *testing.T, from, to string) {
	t.Helper()
	err := filepath.WalkDir(from, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		rel, err := filepath.Rel(from, path)
		if err != nil {
			return err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		write(t, filepath.Join(to, rel), string(data))
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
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

func TestCheckPassesAfterGenerateAndNamesWhatDiffers(t *testing.T) {
	root, plugin := repoWithAPlugin(t)
	if err := plugingen.Generate(root); err != nil {
		t.Fatal(err)
	}
	if err := plugingen.Check(root); err != nil {
		t.Fatalf("Check after Generate: %v", err)
	}

	write(t, filepath.Join(plugin, "agents", "builder.md"), "edited by hand")
	write(t, filepath.Join(plugin, "skills", "gone", "SKILL.md"), "a skill no longer shipped")
	if err := os.Remove(filepath.Join(plugin, "NOTICE")); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(filepath.Join(plugin, "bin", brand.Name), 0o644); err != nil {
		t.Fatal(err)
	}
	err := plugingen.Check(root)
	if err == nil {
		t.Fatal("Check passes over a plugin that differs")
	}
	for _, want := range []string{"agents/builder.md", "skills/gone/SKILL.md", "NOTICE", "bin/" + brand.Name} {
		if !strings.Contains(err.Error(), plugingen.Dir+"/"+want) {
			t.Errorf("Check does not name %s:\n%v", want, err)
		}
	}

	if err := plugingen.Generate(root); err != nil {
		t.Fatal(err)
	}
	if err := plugingen.Check(root); err != nil {
		t.Errorf("Check after generating again: %v", err)
	}
	if _, err := os.Stat(filepath.Join(plugin, "skills", "gone")); !os.IsNotExist(err) {
		t.Errorf("the directory of a skill no longer shipped stays: %v", err)
	}
	if data, err := os.ReadFile(filepath.Join(plugin, ".claude-plugin", "plugin.json")); err != nil || !strings.Contains(string(data), brand.Name) {
		t.Errorf("the manifest was touched: %q, %v", data, err)
	}
}

// Generate removes what it does not plan, so it writes only into a folder that is a plugin: one that has its
// manifest.
func TestGenerateRefusesAFolderWithoutAManifest(t *testing.T) {
	root, plugin := repoWithAPlugin(t)
	if err := os.RemoveAll(filepath.Join(plugin, ".claude-plugin")); err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(plugin, "mine.txt"), "keep me")

	if err := plugingen.Generate(root); err == nil {
		t.Error("Generate writes into a folder that has no manifest")
	}
	if _, err := os.Stat(filepath.Join(plugin, "mine.txt")); err != nil {
		t.Errorf("a file was removed: %v", err)
	}
}

// installedCommand lays the plugin's command out as an install does, under
// <plugins>/cache/<marketplace>/<plugin>/<version>/bin, and returns it with where the engine is looked for.
func installedCommand(t *testing.T) (command, engine string) {
	t.Helper()
	plugins := filepath.Join(t.TempDir(), "plugins")
	command = filepath.Join(plugins, "cache", brand.Name, brand.Name, "4.0.0", "bin", brand.Name)
	write(t, command, string(planned(t)["bin/"+brand.Name].Content))
	if err := os.Chmod(command, 0o755); err != nil {
		t.Fatal(err)
	}
	return command, filepath.Join(plugins, "data", brand.Name+"-"+brand.Name, "bin", brand.EngineBinaryName)
}

func TestThePluginCommandRunsTheEngineOfThePluginData(t *testing.T) {
	command, engine := installedCommand(t)
	write(t, engine, "#!/bin/sh\nfor a in \"$@\"; do printf '[%s]' \"$a\"; done\n")
	if err := os.Chmod(engine, 0o755); err != nil {
		t.Fatal(err)
	}
	project := t.TempDir()
	for _, c := range []struct {
		args []string
		want string
	}{
		{[]string{"review", "check", "--head", "a b"}, "[review][check][--head][a b]"},
		{[]string{"skill-registry", "refresh"}, "[registry][refresh][--cwd][" + project + "]"},
		{[]string{"skill-registry", "refresh", "--cwd", "/x"}, "[registry][refresh][--cwd][" + project + "][--cwd][/x]"},
	} {
		run := exec.Command(command, c.args...)
		run.Dir = project
		out, err := run.CombinedOutput()
		if err != nil || string(out) != c.want {
			t.Errorf("%v = %q, %v, want %q", c.args, out, err, c.want)
		}
	}
}

func TestThePluginCommandSaysTheEngineIsMissing(t *testing.T) {
	command, engine := installedCommand(t)
	out, err := exec.Command(command, "review").CombinedOutput()
	if err == nil || !strings.Contains(string(out), "start a new") || !strings.Contains(string(out), filepath.Base(filepath.Dir(filepath.Dir(engine)))) {
		t.Errorf("with no engine = %q, %v, want a failure that says where it is looked for and what to do", out, err)
	}
}

func TestAScriptOfAShippedSkillStaysAProgram(t *testing.T) {
	root, plugin := repoWithAPlugin(t)
	const script = "skills/security-audit/validate-findings.cjs"
	if err := os.Chmod(filepath.Join(root, filepath.FromSlash(script)), 0o755); err != nil {
		t.Fatal(err)
	}

	if err := plugingen.Generate(root); err != nil {
		t.Fatal(err)
	}

	info, err := os.Stat(filepath.Join(plugin, filepath.FromSlash(script)))
	if err != nil || info.Mode()&0o111 == 0 {
		t.Errorf("%s is not a program in the plugin: %v, %v", script, info, err)
	}
}

func TestGenerateNeverWritesThroughALinkInThePluginFolder(t *testing.T) {
	root, plugin := repoWithAPlugin(t)
	outside := filepath.Join(t.TempDir(), "mine")
	write(t, outside, "not the generator's")
	planted := filepath.Join(plugin, "NOTICE")
	if err := os.Symlink(outside, planted); err != nil {
		t.Fatal(err)
	}

	if err := plugingen.Generate(root); err != nil {
		t.Fatal(err)
	}

	if data, err := os.ReadFile(outside); err != nil || string(data) != "not the generator's" {
		t.Errorf("the target of the link was written: %q, %v", data, err)
	}
	if info, err := os.Lstat(planted); err != nil || !info.Mode().IsRegular() {
		t.Errorf("the link was not replaced by the file: %v, %v", info, err)
	}
}

func TestCarriesSaysWhichDeployedFilesThePluginProvides(t *testing.T) {
	for repoRel, want := range map[string]bool{
		"skills/role-chain/SKILL.md":                       true,
		"skills/_shared/minimalism-contract.md":            true,
		"skills/_shared/procedural-candidate-detection.md": false,
		"skills/adhd-output/SKILL.md":                      false,
		"agents/builder.md":                                true,
		"agents/Explore.md":                                false,
		"output-styles/" + brand.OutputStyleName + ".md":   true,
		"engine/go.mod":                                    false,
		"skills/role-chain-of-another/SKILL.md":            false,
	} {
		if got := plugingen.Carries(repoRel); got != want {
			t.Errorf("Carries(%q) = %v, want %v", repoRel, got, want)
		}
	}
}

// Every file Carries says yes to for a source of the repository is in the plugin, and the other way round,
// so apply never leaves out a file the plugin does not have.
func TestCarriesAgreesWithTheFilesOfThePlugin(t *testing.T) {
	files, err := plugingen.Files(overlaytest.RepoRoot(t))
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range files {
		top, _, _ := strings.Cut(f.Path, "/")
		if (top == "skills" || top == "agents" || top == "output-styles") && !plugingen.Carries(f.Path) {
			t.Errorf("the plugin holds %s and Carries says no", f.Path)
		}
	}
}

// namesASource finds a path under engine/ or roles/: folders of this repository that a plugin does not carry,
// so a shipped file that names one points its reader at a file that is not there (trysm-launch-50, U4 of
// trysm-cleanup). It reads a path that starts after a space, a quote, a backtick or an opening bracket, so
// "${CLAUDE_PLUGIN_ROOT}/engine/..." or a longer path that ends in engine/ is not one.
var namesASource = regexp.MustCompile("(^|[ \"'`(\\[<])(engine|roles)/[A-Za-z0-9_.*-]")

func TestNoShippedFileNamesAFileOfTheEngineOrTheRoles(t *testing.T) {
	for path, f := range planned(t) {
		for i, line := range strings.Split(string(f.Content), "\n") {
			if namesASource.MatchString(line) {
				t.Errorf("%s:%d names a source the plugin does not carry: %s", path, i+1, strings.TrimSpace(line))
			}
		}
	}
}

func TestTheScanForSourcesSeesAPathAndNotAFolderOfTheUser(t *testing.T) {
	for _, c := range []struct {
		line string
		want bool
	}{
		{"`engine/gate/gate.go` matches the type", true},
		{"(source: engine/skills/lint.go; print with", true},
		{"engine/agentgen reads the ids", true},
		{"see roles/builder/body.md", true},
		{"the engine reads the table", false},
		{"/home/me/project/engine/ of the user", false},
		{"a docs/playbook/works/<work>/spec.md of the user", false},
	} {
		if got := namesASource.MatchString(c.line); got != c.want {
			t.Errorf("%q: names a source = %v, want %v", c.line, got, c.want)
		}
	}
}

// An agent that preloads a skill (the skills line of its file) names one the plugin ships: Claude Code skips
// a name that does not resolve, with a line in its debug log and nothing else, so the agent would go on
// without the rule it is told to follow.
func TestEverySkillAnAgentPreloadsIsOneThePluginShips(t *testing.T) {
	files := planned(t)
	preloaded := 0
	for _, agent := range plugingen.Agents {
		for _, line := range strings.Split(string(files["agents/"+agent+".md"].Content), "\n") {
			list, ok := strings.CutPrefix(line, "skills: [")
			if !ok {
				continue
			}
			for _, name := range strings.Split(strings.TrimSuffix(list, "]"), ", ") {
				preloaded++
				if !slices.Contains(plugingen.Skills, name) {
					t.Errorf("agents/%s.md preloads %q, a skill the plugin does not ship", agent, name)
				}
			}
		}
	}
	if preloaded == 0 {
		t.Error("no agent of the plugin preloads a skill; the builder is told to follow test-first and has no tool to load it")
	}
}

// pluginContractPath finds a file a hook of the plugin hands to the engine as the path of a contract.
// It reads the text of hooks.json, in which the quotes of a command are escaped.
var pluginContractPath = regexp.MustCompile(`--contract-path \\?"\$\{CLAUDE_PLUGIN_ROOT\}/([^"\\]+)`)

// A registry row that names the plugin's copy of a contract points at a file the plugin holds (U4 of
// trysm-cleanup, 'bd491c70a22b-2' F2): the four hooks that name one, two that inject and two that propagate.
func TestEveryContractPathOfThePluginsHooksIsAFileThePluginHolds(t *testing.T) {
	files := planned(t)
	matches := pluginContractPath.FindAllStringSubmatch(string(files["hooks/hooks.json"].Content), -1)
	if len(matches) != 4 {
		t.Errorf("hooks/hooks.json has %d contract paths, want 4", len(matches))
	}
	for _, m := range matches {
		if _, ok := files[m[1]]; !ok {
			t.Errorf("a hook names %s as a contract, and the plugin holds no such file", m[1])
		}
	}
}
