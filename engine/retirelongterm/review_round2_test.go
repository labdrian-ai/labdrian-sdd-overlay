package retirelongterm_test

// The tests of the second review of the migration (edd/review-results/remove-longterm-mem/70e9612b1e0b-2.json): each
// one answers a finding that a concrete input reaches. F6 and F7 are characterizations: they pass before and after the
// change, and say what the reviewer was unsure of.

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/retirelongterm"
)

// F1: a name that cannot be tried for a reason other than "there is nothing there" made the search for a free name loop for ever.
func TestTheSearchForAFreeAsideNameStopsOnAnErrorInsteadOfLooping(t *testing.T) {
	dir := t.TempDir()
	notADirectory := filepath.Join(dir, "file")
	if err := os.WriteFile(notADirectory, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}

	type result struct {
		name string
		err  error
	}
	done := make(chan result, 1)
	go func() {
		name, err := retirelongterm.AsideName(filepath.Join(notADirectory, "vault.tar.gz"))
		done <- result{name, err}
	}()

	select {
	case got := <-done:
		if got.err == nil {
			t.Fatalf("a name under a file cannot be free, but AsideName answered %q with no error", got.name)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("AsideName is still looking for a free name after 5 seconds: it must stop on an error that is not 'not there'")
	}
}

// F2: two projects whose names read the same once made safe, with a vault at the same path, got the same archive file.
func TestTwoProjectsWithTheSameSafeNameAndTheSameVaultHaveTheirOwnArchives(t *testing.T) {
	w := newWorld(t)
	vault := w.vault("brain")
	w.registry(map[string]string{"a/b": vault, "a?b": vault})

	run(t, w, false)

	files, err := filepath.Glob(filepath.Join(w.data, "archive", "longterm-mem", "vaults", "*.tar.gz"))
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 2 {
		t.Fatalf("each project has an archive of its own, got %d: %v", len(files), files)
	}
	for _, f := range files {
		if strings.Contains(f, "unrecorded") {
			t.Fatalf("an archive was set aside: %v", files)
		}
	}
}

// F3: an entry that stays runs the file its command reaches, whatever the way the command spells the path.
func TestAnEntryThatStaysKeepsTheBinaryItReachesThroughAnUncleanOrLinkedPath(t *testing.T) {
	for name, command := range map[string]func(w world) string{
		"a path with a ..": func(w world) string { return filepath.Join(w.data, "bin") + "/../bin/longterm-mem" },
		"a link to the directory": func(w world) string {
			link := filepath.Join(w.home, "linked-bin")
			if err := os.Symlink(filepath.Join(w.data, "bin"), link); err != nil {
				t.Fatal(err)
			}
			return filepath.Join(link, "longterm-mem")
		},
	} {
		t.Run(name, func(t *testing.T) {
			w := newWorld(t)
			w.mcpConfig(`{"type": "stdio", "command": "` + command(w) + `", "args": ["mcp"], "env": {"X": "1"}}`)

			report := run(t, w, false)

			if report.MCPEntryKept == "" {
				t.Fatalf("the entry has an extra field and must stay; report: %v", report.Lines)
			}
			if !w.exists(filepath.Join(w.data, "bin", "longterm-mem")) || report.BinaryRemoved {
				t.Fatalf("the entry that stays runs this binary, so it must stay; report: %v", report.Lines)
			}
		})
	}
}

// F4: the document says a key written twice stops the run; it did so only when the last one was ours.
func TestAnEntryWrittenTwiceStopsTheRunWhicheverOneIsOurs(t *testing.T) {
	w := newWorld(t)
	owned := ownedEntry(filepath.Join(w.data, "bin", "longterm-mem"))
	w.write(w.mcp, `{"mcpServers": {"longterm-mem": `+owned+`, "longterm-mem": {"type": "http", "url": "x"}}}`, 0o600)
	before := w.read(w.mcp)

	_, err := retirelongterm.Run(w.paths(), false)

	if err == nil || !strings.Contains(err.Error(), "twice") {
		t.Fatalf("Run must say that the entry is written twice, got: %v", err)
	}
	if w.read(w.mcp) != before {
		t.Fatal("~/.claude.json changed")
	}
}

// F6: the key is read as it is written. Claude Code writes mcpServers; another spelling is not its key.
func TestAnotherSpellingOfTheMCPServersKeyIsNotTheEntryAndIsLeftAlone(t *testing.T) {
	w := newWorld(t)
	owned := ownedEntry(filepath.Join(w.data, "bin", "longterm-mem"))
	w.write(w.mcp, `{"MCPServers": {"longterm-mem": `+owned+`}}`, 0o600)
	before := w.read(w.mcp)

	report := run(t, w, false)

	if report.MCPEntryRemoved || w.read(w.mcp) != before {
		t.Fatalf("a key that is not mcpServers is not the registry of servers; report: %v", report.Lines)
	}
}

// F7: the lock file the installed-targets record kept is moved with the state, so the data directory is left clean.
func TestTheLockFileOfTheInstalledTargetsRecordIsMovedWithTheState(t *testing.T) {
	w := newWorld(t)
	lock := filepath.Join(w.data, ".installed-targets.flock")
	w.write(lock, "", 0o600)

	report := run(t, w, false)

	if w.exists(lock) {
		t.Fatalf("the lock file is still in the data directory; report: %v", report.Lines)
	}
	if !w.exists(filepath.Join(w.data, "archive", "longterm-mem", "state", ".installed-targets.flock")) {
		t.Fatalf("the lock file is not in the archive; report: %v", report.Lines)
	}
}

// F9: a file that cannot be read the second time is not a file that changed, and the error says which.
func TestAClaudeJSONThatCannotBeReadAgainIsReportedAsUnreadableNotAsChanged(t *testing.T) {
	w := newWorld(t)
	w.mcpConfig(ownedEntry(filepath.Join(w.data, "bin", "longterm-mem")))
	defer retirelongterm.SetBeforeClaudeJSONWrite(func() {
		if err := os.Remove(w.mcp); err != nil {
			t.Fatal(err)
		}
	})()

	_, err := retirelongterm.Run(w.paths(), false)

	if err == nil || !strings.Contains(err.Error(), "could not be read again") || strings.Contains(err.Error(), "changed while") {
		t.Fatalf("the error must say that the file could not be read again, got: %v", err)
	}
}
