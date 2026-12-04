package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// The golden files under testdata/register-golden pin what `register` and `unregister` print, exit with and
// leave in the runtime's configuration (and in install-state.json) when they are run over a machine: the target a
// --target names, what is refused, what cannot be resolved, and the exit code that is chosen. Claude Code is the
// only runtime; any other target is refused.
//
// Each scenario is a machine of its own: a HOME the test made, with no STATE_DIR (so every default path is under
// it), and the files the scenario puts there. What a scenario ran, and what was
// left on the machine, is rendered with the paths of the machine masked.
//
// To rewrite them after a change that is MEANT to alter the output:
//
//	go test ./cmd/longterm-mem -run TestRegisterGolden -update-promote-golden
//
// and read the diff before committing it.

// registerFingerprint is the digest install-state.json records for an entry. The entry holds the path of the binary,
// which is under the machine's home unless a scenario gives one, so the digest differs from one run to the next and
// is masked by where it is; the entry it covers is in the golden, and the digest of an entry is held by the tests
// of internal/register.
var registerFingerprint = regexp.MustCompile(`"fingerprint": "[0-9a-f]{64}"`)

// registerWorld is a machine for `register` and `unregister` to act on.
type registerWorld struct {
	home string
}

func (w *registerWorld) write(t *testing.T, rel, content string) {
	t.Helper()
	path := filepath.Join(w.home, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("mkdir for %s: %v", rel, err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write %s: %v", rel, err)
	}
}

// directory makes a directory where a runtime's file should be, so that reading the file fails.
func (w *registerWorld) directory(t *testing.T, rel string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Join(w.home, filepath.FromSlash(rel)), 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", rel, err)
	}
}

const (
	registerEmptyClaude = `{"mcpServers": {}}` + "\n"

	// registerForeignClaude holds an entry of the name longterm-mem registers under that longterm-mem did not write.
	registerForeignClaude = `{"mcpServers": {"longterm-mem": {"type": "stdio", "command": "/someone/elses/binary", "args": ["mcp"]}}}` + "\n"
)

// putClaude puts the configuration Claude Code keeps on a machine that has it.
func putClaude(t *testing.T, w *registerWorld) {
	t.Helper()
	w.write(t, ".claude.json", registerEmptyClaude)
}

type registerScenario struct {
	name string
	// setup puts the files of the machine.
	setup func(t *testing.T, w *registerWorld)
	// homeless runs the commands with no HOME at all, so that nothing derived from it can be resolved.
	homeless bool
	commands [][]string
}

func registerScenarios() []registerScenario {
	register := func(args ...string) []string { return append([]string{"register"}, args...) }
	unregister := func(args ...string) []string { return append([]string{"unregister"}, args...) }
	foreign := func(t *testing.T, w *registerWorld) { w.write(t, ".claude.json", registerForeignClaude) }
	elsewhere := func(t *testing.T, w *registerWorld) { w.write(t, "elsewhere/.claude.json", registerEmptyClaude) }

	return []registerScenario{
		// register: what is refused before the runtime is touched.
		{name: "01-register-with-no-target", commands: [][]string{register()}},
		{name: "02-register-an-unknown-target", commands: [][]string{register("--target", "bogus")}},
		{name: "03-register-every-runtime", commands: [][]string{register("--target", "all")}},
		{name: "04-register-an-unresolvable-state-directory", homeless: true, commands: [][]string{register("--target", "claude", "--config-root", "{home}", "--binary", "/opt/bin/longterm-mem")}},
		{name: "05-register-an-unresolvable-binary", homeless: true, commands: [][]string{register("--target", "claude", "--config-root", "{home}", "--state-dir", "{home}/state")}},

		// register: Claude.
		{name: "06-register-claude", setup: putClaude, commands: [][]string{register("--target", "claude")}},
		{name: "07-register-claude-twice", setup: putClaude, commands: [][]string{register("--target", "claude"), register("--target", "claude")}},
		{name: "08-register-claude-when-it-has-no-configuration", commands: [][]string{register("--target", "claude")}},
		{name: "09-register-over-a-config-that-cannot-be-read", setup: func(t *testing.T, w *registerWorld) { w.directory(t, ".claude.json") }, commands: [][]string{register("--target", "claude")}},
		{name: "10-register-over-an-entry-that-is-not-ours", setup: foreign, commands: [][]string{register("--target", "claude")}},
		{name: "11-register-with-every-path-given", setup: elsewhere, commands: [][]string{register("--target", "claude", "--config-root", "{home}/elsewhere", "--state-dir", "{home}/state", "--binary", "/opt/bin/longterm-mem")}},
		{name: "12-register-with-a-config-root-that-cannot-be-resolved", homeless: true, commands: [][]string{register("--target", "claude", "--state-dir", "{home}/state", "--binary", "/opt/bin/longterm-mem")}},

		// unregister: refused before the runtime is touched, or with nothing to do.
		{name: "13-unregister-with-no-target", commands: [][]string{unregister()}},
		{name: "14-unregister-an-unknown-target", commands: [][]string{unregister("--target", "bogus")}},
		{name: "15-unregister-every-runtime", commands: [][]string{unregister("--target", "all")}},
		{name: "16-unregister-an-unresolvable-state-directory", homeless: true, commands: [][]string{unregister("--target", "claude", "--config-root", "{home}")}},
		{name: "17-unregister-on-a-machine-with-none", commands: [][]string{unregister("--target", "claude")}},
		{name: "18-unregister-on-a-machine-with-a-config-and-no-entry", setup: putClaude, commands: [][]string{unregister("--target", "claude")}},

		// unregister: what register put is taken away, and what it did not put is left and reported.
		{name: "19-unregister-claude-twice", setup: putClaude, commands: [][]string{register("--target", "claude"), unregister("--target", "claude"), unregister("--target", "claude")}},
		{name: "20-unregister-an-entry-that-is-not-ours", setup: foreign, commands: [][]string{unregister("--target", "claude")}},
		{name: "21-unregister-with-a-config-root-that-cannot-be-resolved", homeless: true, commands: [][]string{unregister("--target", "claude", "--state-dir", "{home}/state")}},
		{name: "22-unregister-claude-with-every-path-given", setup: elsewhere, commands: [][]string{
			register("--target", "claude", "--config-root", "{home}/elsewhere", "--state-dir", "{home}/state", "--binary", "/opt/bin/longterm-mem"),
			unregister("--target", "claude", "--config-root", "{home}/elsewhere", "--state-dir", "{home}/state"),
		}},
	}
}

func TestRegisterGolden(t *testing.T) {
	goldenDir, err := filepath.Abs(filepath.Join("testdata", "register-golden"))
	if err != nil {
		t.Fatalf("resolve the golden directory: %v", err)
	}
	for _, scenario := range registerScenarios() {
		t.Run(scenario.name, func(t *testing.T) {
			fixedUmask(t)
			w := &registerWorld{home: realTempDir(t)}
			t.Setenv("HOME", w.home)
			t.Setenv("STATE_DIR", "")
			t.Chdir(t.TempDir())
			if scenario.setup != nil {
				scenario.setup(t, w)
			}
			if scenario.homeless {
				t.Setenv("HOME", "")
			}

			var out strings.Builder
			for _, args := range scenario.commands {
				args = append([]string(nil), args...)
				for i := range args {
					args[i] = strings.ReplaceAll(args[i], "{home}", w.home)
				}
				var code int
				stdout, stderr := captureStreams(t, func() { code = run(args) })
				fmt.Fprintf(&out, "args: %s\nexit: %d\n--- stdout ---\n%s--- stderr ---\n%s", strings.Join(args, " "), code, stdout, stderr)
			}
			out.WriteString("--- machine ---\n" + renderPromoteGoldenTree(t, w.home))
			checkPromoteGolden(t, goldenDir, scenario.name, registerFingerprint.ReplaceAllString(strings.ReplaceAll(out.String(), w.home, "<home>"), `"fingerprint": "<sha256>"`))
		})
	}
}
