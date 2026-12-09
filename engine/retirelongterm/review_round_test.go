package retirelongterm_test

// The tests of the review of the migration (edd/review-results/remove-longterm-mem/8b700181ad01-3.json): each one
// is a finding the reviewer showed a way to reach, written first and seen failing.

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/retirelongterm"
)

// F1: a hook item that is not an object made the run panic after the archive and the state had moved.
func TestAHookItemThatIsNotAnObjectStaysAndDoesNotCrashTheRun(t *testing.T) {
	w := newWorld(t)
	w.write(w.settings, settingsWith(`[{"matcher": "", "hooks": [null, "text", 3, {"type": "command", "command": `+jsonString(syncCommand)+`}]}]`), 0o600)

	report := run(t, w, false)

	if report.HookEntriesRemoved != 1 {
		t.Fatalf("HookEntriesRemoved = %d, want 1; report: %v", report.HookEntriesRemoved, report.Lines)
	}
	got := w.read(w.settings)
	if strings.Contains(got, "sync-trigger") {
		t.Fatalf("the sync command is still in settings.json:\n%s", got)
	}
	for _, kept := range []string{`"text"`, `null`, `3`} {
		if !strings.Contains(got, kept) {
			t.Fatalf("the hook item %s was dropped with the sync command:\n%s", kept, got)
		}
	}
}

// F2: an archive that was linked into place and not written into the manifest (the run stopped between the two)
// made every later run refuse, so the owner had to find and move a file by hand.
func TestAnArchiveLeftWithNoManifestEntryIsSetAsideAndTheVaultArchivedAgain(t *testing.T) {
	w := newWorld(t)
	vault := w.vault("brain")
	w.registry(map[string]string{"brain": vault})
	run(t, w, false)

	// What a stop between the link of the archive and the write of the manifest leaves: the archive, no manifest, and the
	// registry and state where they were.
	archive := filepath.Join(w.data, "archive", "longterm-mem")
	if err := os.Remove(filepath.Join(archive, "MANIFEST.json")); err != nil {
		t.Fatal(err)
	}
	moved, err := os.ReadDir(filepath.Join(archive, "state"))
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range moved {
		if err := os.Rename(filepath.Join(archive, "state", entry.Name()), filepath.Join(w.data, entry.Name())); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Remove(filepath.Join(archive, "state")); err != nil {
		t.Fatal(err)
	}

	report, err := retirelongterm.Run(w.paths(), false)
	if err != nil {
		t.Fatalf("a second run after the stop must go through, got: %v (report: %v)", err, report.Lines)
	}

	if !w.exists(filepath.Join(archive, "MANIFEST.json")) {
		t.Fatal("the manifest was not written")
	}
	files, err := filepath.Glob(filepath.Join(archive, "vaults", "*"))
	if err != nil {
		t.Fatal(err)
	}
	var archives, aside int
	for _, f := range files {
		switch {
		case strings.HasSuffix(f, ".tar.gz"):
			archives++
		case strings.Contains(f, ".tar.gz.unrecorded"):
			aside++
		}
	}
	if archives != 1 || aside != 1 {
		t.Fatalf("want one archive made again and the old one set aside, got %d and %d: %v", archives, aside, files)
	}
	if !w.exists(vault) {
		t.Fatal("the vault must stay where it is")
	}
}

// F3: an entry that names this product's binary and is not exactly the one registered stays, so the binary it names stays too.
func TestAnEntryThatNamesOurBinaryButIsNotExactlyOursKeepsTheBinary(t *testing.T) {
	w := newWorld(t)
	binary := filepath.Join(w.data, "bin", "longterm-mem")
	w.mcpConfig(`{"type": "stdio", "command": "` + binary + `", "args": ["mcp"], "env": {"X": "1"}}`)

	report := run(t, w, false)

	if report.MCPEntryKept == "" || report.MCPEntryRemoved {
		t.Fatalf("the entry has an extra field and must stay; report: %v", report.Lines)
	}
	if !w.exists(binary) || report.BinaryRemoved {
		t.Fatalf("the entry that stays runs %s, so the binary must stay; report: %v", binary, report.Lines)
	}
	if want := "the binary " + binary + " stays: an entry of ~/.claude.json that stays still runs it"; !strings.Contains(strings.Join(report.Lines, "\n"), want) {
		t.Fatalf("the report must say that the binary stays and why (%q): %v", want, report.Lines)
	}
}

func TestAnEntryThatNamesTheBinaryOfTheFormerDirectoryKeepsThatBinary(t *testing.T) {
	w := newWorld(t)
	former := filepath.Join(w.former, "bin", "longterm-mem")
	w.write(former, "#!/bin/sh\n", 0o755)
	w.mcpConfig(`{"type": "stdio", "command": "` + former + `", "args": ["mcp", "--debug"]}`)

	run(t, w, false)

	if !w.exists(former) {
		t.Fatal("the binary the entry names under the former directory was removed")
	}
	if w.exists(filepath.Join(w.data, "bin", "longterm-mem")) {
		t.Fatal("the binary of the data directory is named by no entry and goes")
	}
}

func TestAnEntryOfAnotherProgramDoesNotKeepOurBinary(t *testing.T) {
	w := newWorld(t)
	w.mcpConfig(`{"type": "stdio", "command": "/opt/their/longterm-mem", "args": ["mcp"]}`)

	report := run(t, w, false)

	if !report.BinaryRemoved || w.exists(filepath.Join(w.data, "bin", "longterm-mem")) {
		t.Fatalf("an entry that runs another program says nothing about our binary; report: %v", report.Lines)
	}
}

// F5: ~/.claude.json is read, edited and replaced; a change made between the read and the replace is not written over.
func TestClaudeJSONThatChangedWhileTheMigrationRanIsNotWrittenOver(t *testing.T) {
	w := newWorld(t)
	w.mcpConfig(ownedEntry(filepath.Join(w.data, "bin", "longterm-mem")))
	defer retirelongterm.SetBeforeClaudeJSONWrite(func() {
		w.write(w.mcp, `{"numStartups": 13}`, 0o600)
	})()

	_, err := retirelongterm.Run(w.paths(), false)

	if err == nil || !strings.Contains(err.Error(), "changed") {
		t.Fatalf("Run must refuse to replace a file that changed under it, got: %v", err)
	}
	if got := w.read(w.mcp); got != `{"numStartups": 13}` {
		t.Fatalf("what the other writer wrote was replaced:\n%s", got)
	}
	if !w.exists(filepath.Join(w.data, "bin", "longterm-mem")) {
		t.Fatal("the run stopped before the binary, which the entry still names")
	}
}

// F6: a former data directory that is a link to the data directory is one binary, and a dry run counts it once.
func TestADryRunThroughALinkedFormerDirectoryCountsTheBinaryOnce(t *testing.T) {
	w := newWorld(t)
	if err := os.Symlink(w.data, w.former); err != nil {
		t.Fatal(err)
	}

	report := run(t, w, true)

	var lines int
	for _, line := range report.Lines {
		if strings.HasPrefix(line, "would remove") {
			lines++
		}
	}
	if lines != 1 {
		t.Fatalf("the binary is one file reached by two names, but the dry run says it would remove it %d times: %v", lines, report.Lines)
	}
}

// F9: a key written twice is read one way by the check and the other by the splice: the run stops.
func TestAKeyWrittenTwiceInClaudeJSONStopsTheRunAndChangesNothing(t *testing.T) {
	w := newWorld(t)
	owned := ownedEntry(filepath.Join(w.data, "bin", "longterm-mem"))
	w.write(w.mcp, `{"mcpServers": {"longterm-mem": {"type": "http", "url": "x"}, "longterm-mem": `+owned+`}}`, 0o600)
	before := w.read(w.mcp)

	_, err := retirelongterm.Run(w.paths(), false)

	if err == nil || !strings.Contains(err.Error(), "twice") {
		t.Fatalf("Run must say that the entry is written twice, got: %v", err)
	}
	if w.read(w.mcp) != before {
		t.Fatal("~/.claude.json changed")
	}
	if !w.exists(filepath.Join(w.data, "bin", "longterm-mem")) {
		t.Fatal("the binary went although the file was refused")
	}
}

// F11: a data directory reached through a link that lands inside a vault is inside it all the same.
func TestADataDirectoryReachedThroughALinkIntoAVaultIsRefused(t *testing.T) {
	home := t.TempDir()
	vault := filepath.Join(home, "vault")
	realData := filepath.Join(vault, "state")
	if err := os.MkdirAll(realData, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(vault, "page.md"), []byte("# page\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	linked := filepath.Join(home, ".trysm")
	if err := os.Symlink(realData, linked); err != nil {
		t.Fatal(err)
	}
	registry := `{"schema": 1, "vaults": {"brain": {"path": "` + vault + `"}}}`
	if err := os.WriteFile(filepath.Join(realData, "vaults.json"), []byte(registry), 0o600); err != nil {
		t.Fatal(err)
	}

	_, err := retirelongterm.Run(retirelongterm.Paths{Home: home, DataDir: linked}, false)

	if err == nil || !strings.Contains(err.Error(), "archive directory") {
		t.Fatalf("a vault that holds the archive directory through a link must be refused, got: %v", err)
	}
	if errors.Is(err, retirelongterm.ErrArchiveMismatch) {
		t.Fatalf("this is not a mismatch of an archive: %v", err)
	}
	if _, statErr := os.Stat(filepath.Join(realData, "archive")); statErr == nil {
		t.Fatal("an archive directory was made inside the vault")
	}
}
