package main

// The 'retire-longterm-mem' verb (remove-longterm-mem-6): its arguments, what it says, and that the engine usage and
// docs/reference.md say it (trysm-launch-25). What the migration does to the files is tested in engine/retirelongterm,
// on temporary homes; these tests run the verb on a temporary home too, and never read the home of whoever runs them.

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// anInstallationWithLongtermMem is a home holding what an install of longterm-mem left: the binary, a registry
// with one vault, the MCP entry and the SessionEnd sync hook.
func anInstallationWithLongtermMem(t *testing.T) (home string) {
	t.Helper()
	home = t.TempDir()
	binary := filepath.Join(home, ".trysm", "bin", "longterm-mem")
	vault := filepath.Join(home, "brain")
	for path, body := range map[string]string{
		binary: "#!/bin/sh\n",
		filepath.Join(home, ".trysm", "vaults.json"):    `{"schema": 1, "vaults": {"p": {"path": "~/brain"}}}` + "\n",
		filepath.Join(vault, "page.md"):                 "# page\n",
		filepath.Join(home, ".claude.json"):             `{"mcpServers": {"longterm-mem": {"type": "stdio", "command": "` + binary + `", "args": ["mcp"]}}}` + "\n",
		filepath.Join(home, ".claude", "settings.json"): `{"hooks": {"SessionEnd": [{"hooks": [{"type": "command", "command": "'x' sync-trigger --event session-end --cwd \"$PWD\" || true"}]}]}}` + "\n",
	} {
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return home
}

type commandRun struct {
	stdout, stderr string
	exits          []int
}

// runInHomeOfItsOwn runs a command line over home, with HOME the only variable set.
func runInHomeOfItsOwn(t *testing.T, home string, args ...string) commandRun {
	t.Helper()
	var stdout, stderr bytes.Buffer
	var got commandRun
	d := productionDeps()
	d.userHomeDir = func() (string, error) { return home, nil }
	d.getenv = environmentOf(map[string]string{"HOME": home})
	run(process{stdin: strings.NewReader(""), stdout: &stdout, stderr: &stderr, exit: func(c int) { got.exits = append(got.exits, c) }}, d, args)
	got.stdout, got.stderr = stdout.String(), stderr.String()
	return got
}

func TestRetireLongtermMemMigratesTheHomeItIsGiven(t *testing.T) {
	home := anInstallationWithLongtermMem(t)

	got := runInHomeOfItsOwn(t, home, "retire-longterm-mem")

	if len(got.exits) != 0 {
		t.Fatalf("exits = %v, want none; stderr: %s", got.exits, got.stderr)
	}
	for _, want := range []string{"retire-longterm-mem: archived the vault of p", "retire-longterm-mem: removed the longterm-mem entry of " + filepath.Join(home, ".claude.json"), "retire-longterm-mem: removed the SessionEnd sync hook", "retire-longterm-mem: removed " + filepath.Join(home, ".trysm", "bin", "longterm-mem")} {
		if !strings.Contains(got.stdout, want) {
			t.Errorf("stdout lacks %q:\n%s", want, got.stdout)
		}
	}
	if _, err := os.Stat(filepath.Join(home, ".trysm", "bin", "longterm-mem")); err == nil {
		t.Error("the binary is still there")
	}
	if _, err := os.Stat(filepath.Join(home, "brain", "page.md")); err != nil {
		t.Errorf("the vault must stay where it is: %v", err)
	}
}

func TestRetireLongtermMemDryRunChangesNothingAndSaysSo(t *testing.T) {
	home := anInstallationWithLongtermMem(t)
	before := readTree(t, home)

	got := runInHomeOfItsOwn(t, home, "retire-longterm-mem", "--dry-run")

	if len(got.exits) != 0 {
		t.Fatalf("exits = %v, want none; stderr: %s", got.exits, got.stderr)
	}
	if !strings.Contains(got.stdout, "retire-longterm-mem: dry run: nothing was changed") || !strings.Contains(got.stdout, "retire-longterm-mem: would remove ") {
		t.Errorf("stdout must say it is a dry run and what it would do:\n%s", got.stdout)
	}
	if after := readTree(t, home); after != before {
		t.Error("a dry run changed the home")
	}
}

func TestRetireLongtermMemTakesTheSettingsAndTheDataDirectoryItIsNamed(t *testing.T) {
	home := anInstallationWithLongtermMem(t)
	other := filepath.Join(t.TempDir(), "claude-home", "settings.json")
	if err := os.MkdirAll(filepath.Dir(other), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(other, []byte(`{"hooks": {"SessionEnd": [{"hooks": [{"type": "command", "command": "e sync-trigger --event session-end || true"}]}]}}`+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	got := runInHomeOfItsOwn(t, home, "retire-longterm-mem", "--settings", other, "--data-dir", filepath.Join(home, ".trysm"))

	if len(got.exits) != 0 {
		t.Fatalf("exits = %v; stderr: %s", got.exits, got.stderr)
	}
	if data, _ := os.ReadFile(other); strings.Contains(string(data), "sync-trigger") {
		t.Errorf("the settings it was named were not migrated:\n%s", data)
	}
	if data, _ := os.ReadFile(filepath.Join(home, ".claude", "settings.json")); !strings.Contains(string(data), "sync-trigger") {
		t.Error("the default settings.json was changed although another was named")
	}
}

func TestRetireLongtermMemTwiceSaysThereIsNothingToDo(t *testing.T) {
	home := anInstallationWithLongtermMem(t)
	runInHomeOfItsOwn(t, home, "retire-longterm-mem")

	got := runInHomeOfItsOwn(t, home, "retire-longterm-mem")

	if len(got.exits) != 0 || !strings.Contains(got.stdout, "retire-longterm-mem: nothing to do") {
		t.Errorf("a second run says nothing to do; exits %v, stdout:\n%s", got.exits, got.stdout)
	}
}

func TestRetireLongtermMemRefusesWhatItDoesNotKnow(t *testing.T) {
	home := t.TempDir()
	for _, args := range [][]string{{"--bogus"}, {"--settings"}, {"--dry-run", "--dry-run"}, {"extra"}, {"--data-dir", "relative/dir"}} {
		got := runInHomeOfItsOwn(t, home, append([]string{"retire-longterm-mem"}, args...)...)
		if len(got.exits) != 1 || got.exits[0] != 1 || got.stdout != "" || !strings.HasPrefix(got.stderr, "error: retire-longterm-mem: ") {
			t.Errorf("%v: exits %v, stdout %q, stderr %q; want one exit 1 and an error: retire-longterm-mem line", args, got.exits, got.stdout, got.stderr)
		}
	}
}

func TestTheDocsSayWhatRetireLongtermMemDoes(t *testing.T) {
	var out bytes.Buffer
	usage(&out)
	engineUsage := flatText(out.String())
	reference := flatText(readRepositoryFile(t, "docs/reference.md"))
	shellUsage := flatText(readRepositoryFile(t, "bin/lib/usage.sh"))

	for _, tc := range []struct{ where, text, want string }{
		{"engine usage", engineUsage, "engine retire-longterm-mem [--dry-run] [--settings <settings.json>] [--data-dir <dir>]"},
		{"engine usage (archive)", engineUsage, "archives each vault of vaults.json as a tar.gz and leaves the vault where it is"},
		{"engine usage (never deletes)", engineUsage, "never deletes data"},
		{"shell usage", shellUsage, "retire-longterm-mem [--dry-run]"},
		{"docs/reference.md (heading)", reference, "trysm retire-longterm-mem [--dry-run]"},
		{"docs/reference.md (archive)", reference, "archives each vault of ~/.trysm/vaults.json as a tar.gz under ~/.trysm/archive/longterm-mem/vaults/ and leaves the vault where it is"},
		{"docs/reference.md (never deletes)", reference, "Nothing is deleted but the binary"},
		{"docs/reference.md (MCP entry)", reference, "removes the longterm-mem entry of ~/.claude.json only when it is exactly the one this product registered"},
		{"docs/reference.md (hook)", reference, "removes the SessionEnd hook command that runs sync-trigger"},
		{"docs/reference.md (idempotent)", reference, "A second run finds nothing to do"},
		{"docs/reference.md (not run by anything)", reference, "No other command runs it"},
		{"docs/reference.md (the lock file)", reference, "~/.trysm/.installed-targets.flock"},
		{"docs/reference.md (a stray archive)", reference, "sets an archive the manifest has no entry for aside as <name>.unrecorded-<n> and archives the vault again"},
		{"docs/reference.md (the binary an entry runs)", reference, "of an entry named longterm-mem which stays reaches, whatever way it spells the path; a command named longterm-mem"},
		{"docs/reference.md (a command that is not a path)", reference, "that is not an absolute path keeps the binary too, and the report says so"},
		{"docs/reference.md (a key twice)", reference, "a longterm-mem key inside it, written twice in ~/.claude.json stops the"},
		{"docs/reference.md (a file that changed)", reference, "a ~/.claude.json that is not the same when it is read again just before its replacement is not written"},
		{"docs/reference.md (which file)", reference, "the ~/.claude.json of the home directory, where longterm-mem registered it, whatever CLAUDE_CONFIG_DIR says"},
		{"engine usage (the deployed skill)", engineUsage, "moves the deployed copies of the knowledge-ingestion skill into the archive"},
		{"docs/reference.md (the deployed skill)", reference, "moves skills/knowledge-ingestion/SKILL.md and skills/_shared/ingested-observation-contract.md of the Claude Code home into ~/.trysm/archive/longterm-mem/skills/"},
		{"docs/reference.md (a skill that is not ours)", reference, "A file of one of those names that does not name longterm-mem stays"},
	} {
		if !strings.Contains(tc.text, tc.want) {
			t.Errorf("%s lacks %q", tc.where, tc.want)
		}
	}
}

// readTree is every path under root with the size and content of each file, as one string.
func readTree(t *testing.T, root string) string {
	t.Helper()
	var b strings.Builder
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		b.WriteString(path + "\n")
		if d.Type().IsRegular() {
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			b.Write(data)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return b.String()
}
