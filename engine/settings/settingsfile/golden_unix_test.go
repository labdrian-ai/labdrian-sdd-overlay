//go:build unix

package settingsfile_test

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"testing"

	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/settings"
	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/settings/settingsfile"
)

// goldenFile is what the files of testdata/golden-v1 record for one file: the bytes, by digest into the
// blobs, and the permission bits.
type goldenFile struct {
	Blob string `json:"blob"`
	Mode string `json:"mode"`
}

// goldenState is the part of a world a case looks at: settings.json, its backup, and the names in
// the directory that holds them.
type goldenState struct {
	Settings  *goldenFile `json:"settings"`
	Bak       *goldenFile `json:"bak"`
	DirFiles  []string    `json:"dir_files"`
	ClaudeDir bool        `json:"claude_dir"`
}

type goldenStep struct {
	Op    string      `json:"op"`
	RC    int         `json:"rc"`
	Error string      `json:"error"`
	After goldenState `json:"after"`
}

type goldenCase struct {
	Name   string       `json:"name"`
	Before goldenState  `json:"before"`
	Steps  []goldenStep `json:"steps"`
}

type goldenDocument struct {
	RecordedFrom string            `json:"recorded_from"`
	HookCommand  string            `json:"hook_command"`
	Blobs        map[string]string `json:"blobs"`
	Cases        []goldenCase      `json:"cases"`
}

var (
	// writeTemp names the temporary files a write leaves while it runs; none may be left after.
	writeTemp = regexp.MustCompile(`^\.(settings-\d+\.json|atomicfile-\d+)\.tmp$`)
	// tempInMessage is the same name inside an error message, where the digits are random.
	tempInMessage = regexp.MustCompile(`\.settings-\d+\.json\.tmp`)
)

// failureWording lists the openings of the errors that report a failure of the file system. The
// words between the opening and the rest are not pinned: they name the package that made the call
// (the old program said `settings: create temp: open <path>: <reason>`, the adapter says
// `settings: create temp: atomicfile: create temporary file: open <path>: <reason>`). The rest, the
// call that failed, the file and the reason the system gave, is: it is what the old message said
// after its opening, and the new one must end with it.
var failureWording = []string{"settings: create temp: "}

// sameFailure reports whether a failure the adapter reports is the one the program recorded: the
// same words, or the same opening and, after any words of the adapter's own, the same ending. A
// reason that holds ": " itself, or a message with no separator at all, is compared whole, because
// the ending is everything the old message said after its opening and not the text after some
// separator.
func sameFailure(want, got string) bool {
	if want == got {
		return true
	}
	for _, opening := range failureWording {
		if strings.HasPrefix(want, opening) && strings.HasPrefix(got, opening) {
			return strings.HasSuffix(got, ": "+strings.TrimPrefix(want, opening))
		}
	}
	return false
}

// backupAfter is the backup a step must leave. A step that wrote settings.json (its content changed)
// kept the file it replaced, so the backup holds the content of the file before the step at that
// file's mode. One that wrote nothing leaves the backup it found, with the mode it had (kept); the
// recording shows 0o644 for every backup, which is what is no longer true.
func backupAfter(before goldenState, kept *goldenFile, after goldenState) *goldenFile {
	if after.Bak == nil {
		return nil
	}
	if before.Settings != nil && after.Settings != nil &&
		after.Settings.Blob != before.Settings.Blob && after.Bak.Blob == before.Settings.Blob {
		return &goldenFile{Blob: after.Bak.Blob, Mode: before.Settings.Mode}
	}
	if kept != nil && kept.Blob == after.Bak.Blob {
		return kept
	}
	return after.Bak
}

// keepsAReadOnlyBackup reports whether a case starts with a backup its owner cannot write, the
// recording of which is a refusal that no longer happens.
func keepsAReadOnlyBackup(c goldenCase) bool {
	return c.Before.Bak != nil && modeBits(c.Before.Bak.Mode)&0o200 == 0
}

// goldenRoot stands for `$W` in the recorded texts: the root the recording's hook command lived
// under (<root>/home/.claude/bin/gentle-ai-overlay). It is a fixed name, not the temporary
// directory of the replay, because the hook command is what the program tells its own entries by:
// the identity tokens (`review-receipt`, `sync-trigger`, ...) are substrings of the entries' commands,
// and a directory named after the case or the test, as t.TempDir() makes it on a Go that does not
// shorten the name, carries a token into every command and makes the program see entries that are
// not there. Only the messages of errors, which name the real files, use the real directory.
const goldenRoot = "/opt/labdrian-golden"

// goldenDir holds the recorded files: each is a document of its own (cases and the texts they
// use), at most about 60 KB, and the cases of all of them are replayed.
const goldenDir = "testdata/golden-v1"

// goldenManifest records, for each file of goldenDir, the number of cases and steps it holds (156
// cases and 468 steps in all when it was written, the day the recording was split into files). A
// file lost from the directory, emptied or cut changes what the directory holds and no longer
// matches its entry, so a replay that passes cannot be a replay of less than was recorded. A file
// added on purpose is added to the manifest by running
//
//	go test ./settings/settingsfile -run TestTheGoldenFilesHoldWhatWasRecorded -update-golden-manifest
//
// and the diff of the manifest is read before it is committed, as the diff of the data is. The
// update takes only what adds to the record (a file, more cases, more steps): it refuses, and
// writes nothing, when the directory holds less than the manifest says, because it would then
// record the loss as normal and the check could not fail. A loss made on purpose is made by
// editing the manifest by hand.
const goldenManifest = "testdata/golden-v1.manifest.json"

var updateGoldenManifest = flag.Bool(updateManifestFlag, false, "rewrite the manifest of the golden files")

// goldenCount is what one golden file holds.
type goldenCount struct {
	Cases int `json:"cases"`
	Steps int `json:"steps"`
}

func goldenFiles(t *testing.T) []string {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(goldenDir, "*.json"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no golden file in %s: %v", goldenDir, err)
	}
	return files
}

func readGoldenDocument(t *testing.T, file string) goldenDocument {
	t.Helper()
	raw, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	var doc goldenDocument
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("%s: %v", file, err)
	}
	return doc
}

func loadGolden(t *testing.T) goldenDocument {
	t.Helper()
	merged := goldenDocument{Blobs: map[string]string{}}
	for _, file := range goldenFiles(t) {
		doc := readGoldenDocument(t, file)
		merged.RecordedFrom, merged.HookCommand = doc.RecordedFrom, doc.HookCommand
		for key, text := range doc.Blobs {
			if previous, ok := merged.Blobs[key]; ok && previous != text {
				t.Fatalf("%s: blob %s differs from the one an earlier file holds", file, key)
			}
			merged.Blobs[key] = text
		}
		merged.Cases = append(merged.Cases, doc.Cases...)
	}
	return merged
}

// fixedUmask sets the umask the recorded modes were made under (022) for the length of the test and
// restores it. The umask belongs to the process, so a test that sets it must not run beside another:
// TestNoTestOfThisPackageRunsInParallel keeps that true.
func fixedUmask(t *testing.T) {
	t.Helper()
	previous := syscall.Umask(0o022)
	t.Cleanup(func() { syscall.Umask(previous) })
}

// rootDefeatsBackupProtection reports whether a case relies on a backup that its owner cannot write
// (a .bak of mode 0444): for root the open succeeds, so the recorded refusal does not happen and the
// case says nothing about the adapter.
func rootDefeatsBackupProtection(euid int, c goldenCase) bool {
	if euid != 0 || c.Before.Bak == nil {
		return false
	}
	return modeBits(c.Before.Bak.Mode)&0o200 == 0
}

func modeBits(text string) uint64 {
	bits, err := strconv.ParseUint(text, 0, 32)
	if err != nil {
		return 0
	}
	return bits
}

func modeOf(t *testing.T, text string) os.FileMode {
	t.Helper()
	bits, err := strconv.ParseUint(text, 0, 32)
	if err != nil {
		t.Fatalf("mode %q: %v", text, err)
	}
	return os.FileMode(bits)
}

func writeGoldenFile(t *testing.T, doc goldenDocument, root, path string, file *goldenFile) {
	t.Helper()
	if file == nil {
		return
	}
	text, ok := doc.Blobs[file.Blob]
	if !ok {
		t.Fatalf("blob %q is not in the golden", file.Blob)
	}
	if err := os.WriteFile(path, []byte(strings.ReplaceAll(text, "$W", root)), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(path, modeOf(t, file.Mode)); err != nil {
		t.Fatal(err)
	}
}

func readGoldenFile(t *testing.T, path string) (text string, mode os.FileMode, present bool) {
	t.Helper()
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return "", 0, false
	}
	if err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data), info.Mode().Perm(), true
}

// checkNothingNamesTheWorld fails when one of the files holds the directory of the replay. The
// world is where the test runs and its name may carry the name of the test, so a file that names it
// would hold, in a command, text the program tells its entries by that only this run has. The
// expected text is built on goldenRoot and the comparison is exact, so this is already true when
// the files match; the check says it in so many words, and a file that leaks fails with that
// reason and not as a difference of bytes.
func checkNothingNamesTheWorld(t *testing.T, label, world string, paths ...string) {
	t.Helper()
	for _, path := range paths {
		if text, _, present := readGoldenFile(t, path); present && strings.Contains(text, world) {
			t.Errorf("%s: %s holds the directory of the replay, %s, so its commands depend on where the test runs", label, path, world)
		}
	}
}

func checkGoldenFile(t *testing.T, doc goldenDocument, root, label, path string, want *goldenFile, merged bool) {
	t.Helper()
	text, mode, present := readGoldenFile(t, path)
	if want == nil {
		if present {
			t.Errorf("%s exists, the program left none", label)
		}
		return
	}
	if !present {
		t.Errorf("%s is missing", label)
		return
	}
	text = withoutTheRetiredSyncTrigger(t, label, withoutTheRetiredLongtermQueryEntry(t, label, withoutEntriesAddedSinceTheRecording(t, label, text, merged)))
	wantText := withoutTheRetiredSyncTrigger(t, label, withoutTheRetiredLongtermQueryEntry(t, label, withoutTheRetiredClearanceGuard(t, label, strings.ReplaceAll(doc.Blobs[want.Blob], "$W", root))))
	if strings.HasSuffix(path, ".bak") {
		// A backup holds the file as it was before the step, which may still hold the guard.
		text = withoutTheRetiredClearanceGuard(t, label, text)
	}
	if text != wantText {
		t.Errorf("%s differs from what the program wrote:\n got: %q\nwant: %q", label, text, wantText)
	}
	if wantMode := modeOf(t, want.Mode); mode != wantMode {
		t.Errorf("%s has mode %v, the program left %v", label, mode, wantMode)
	}
}

// THE MEMORY GATE OF C23 M4 adds PreToolUse entries to the projection family, which the recording
// does not hold, and this file says so in code and leaves the recorded data as it was: wherever the
// program writes the family's edit-tool entry it now writes one entry per matcher of
// addedProjectionMatchers too, which withoutEntriesAddedSinceTheRecording takes out of what the
// program wrote before it is compared with the recording, after checking, for a file a merge just
// wrote, that each is there as often as the edit-tool entry (a starting file, or its backup, predates
// them). Everything else must still be byte for byte what was recorded.
var addedProjectionMatchers = []string{settings.ProjectionEngramReadMatcher, settings.ProjectionProceduralSkillMatcher,
	settings.ProjectionMemorycardReadMatcher}

// THE RETIRED LONGTERM-MEM SOURCE (remove-longterm-mem-5) took the entry of its query out of the family:
// the recording holds it, in the family it recorded, and the program no longer writes it, and takes
// it out of an install that has it. This file says so in code and leaves the recorded data as it was:
// withoutTheRetiredLongtermQueryEntry takes the entry, whichever binary it runs, out of a recorded
// text and out of what the program wrote (where it is there only in a file or a backup the program
// left as it found it), and the two are compared without it. The matcher is
// retiredLongtermQueryMatcher (projection_test.go).

// withoutTheRetiredLongtermQueryEntry is text without the PreToolUse entries of the projection family
// of the retired longterm-mem query matcher.
func withoutTheRetiredLongtermQueryEntry(t *testing.T, label, text string) string {
	t.Helper()
	text, _ = withoutOwnedEntriesOfMatcher(t, label, text, retiredLongtermQueryMatcher)
	return text
}

// THE RETIRED SYNC TRIGGER (remove-longterm-mem-16) took the SessionEnd entry out of what a merge writes: the
// recording holds it, as the entry the program wrote then, and the program no longer writes it, takes it out of
// an install that has it, and an uninstall still finds it. This file says so in code and leaves the recorded data as
// it was: withoutTheRetiredSyncTrigger takes the entry out of a recorded text and out of what the program wrote (where
// it is there only in a file or a backup the program left as it found it), and the two are compared without it.

// retiredSyncCommand is what the command of that entry runs, after the path of the binary. It is no more than the
// words of the verb and its first flag, which no other entry of the recording holds.
const retiredSyncCommand = " sync-trigger --event session-end"

// withoutTheRetiredSyncTrigger is text, a settings.json, without the entries of its SessionEnd list that run the
// retired sync trigger, and without the list when that leaves it empty, as a merge or an uninstall leaves it.
func withoutTheRetiredSyncTrigger(t *testing.T, label, text string) string {
	t.Helper()
	text, _ = withoutTheEventEntries(t, label, "SessionEnd", retiredSyncCommand, text)
	return text
}

// withoutOwnedEntriesOfMatcher is text, a settings.json, without every entry of the projection
// family whose matcher is matcher, and how many it took out. An entry sits at an indent of six
// spaces in the program's output, and is cut with the comma that separates it from its neighbor, so
// the list reads as the program wrote it before. An entry of the matcher that carries no projection
// identity is another program's, and stays.
func withoutOwnedEntriesOfMatcher(t *testing.T, label, text, matcher string) (string, int) {
	t.Helper()
	const open, close = "\n      {", "\n      }"
	removed := 0
	for from := 0; ; {
		i := strings.Index(text[from:], `"matcher": "`+matcher+`"`)
		if i < 0 {
			return text, removed
		}
		i += from
		start := strings.LastIndex(text[:i], open)
		end := strings.Index(text[i:], close)
		if start < 0 || end < 0 || !strings.Contains(text[start:i], settings.ProjectionIdentity) {
			from = i + 1
			continue
		}
		end += i + len(close)
		switch {
		case end < len(text) && text[end] == ',':
			text = text[:start] + text[end+1:]
		case start > 0 && text[start-1] == ',':
			text = text[:start-1] + text[end:]
		default:
			t.Fatalf("%s: the entry of matcher %q is neither followed nor preceded by a comma", label, matcher)
		}
		removed++
		from = start - 1
		if from < 0 {
			from = 0
		}
	}
}

// startsFromAnInstallBeforeTheMemoryReadMatchers reports whether a case merges, first, into a
// settings.json that already holds the projection family as it was recorded, without the matchers
// C23 M4 added, the SessionStart entry of C23 M6 or the PostToolUse entries of C23 M7, and the recording has that merge write nothing (formatting, line endings and mode
// kept). The merge now completes the family and writes the file, so what the case recorded no
// longer applies. A case whose first merge rewrote the file anyway, or that uninstalls first, is
// replayed as recorded.
func startsFromAnInstallBeforeTheMemoryReadMatchers(doc goldenDocument, c goldenCase) bool {
	if c.Before.Settings == nil || len(c.Steps) == 0 || c.Steps[0].Op != "merge" ||
		c.Steps[0].After.Settings == nil || c.Steps[0].After.Settings.Blob != c.Before.Settings.Blob {
		return false
	}
	text := doc.Blobs[c.Before.Settings.Blob]
	if !strings.Contains(text, settings.ProjectionIdentity) || !strings.Contains(text, retiredLongtermQueryMatcher) {
		return false
	}
	for _, matcher := range addedProjectionMatchers {
		if !strings.Contains(text, matcher) {
			return true
		}
	}
	return !strings.Contains(text, eventCommand("SessionStart")) || !strings.Contains(text, eventCommand("PostToolUse"))
}

// eventCommand is what the command of a projection entry of event runs. The recording holds no
// SessionStart entry of the family (C23 M6) and no PostToolUse entry (C23 M7).
func eventCommand(event string) string {
	return settings.ProjectionIdentity + " --event " + event
}

// withoutTheEventEntries is text, a settings.json the program wrote, without every entry under event
// whose command runs command (the command of a projection entry, eventCommand, or the identity of
// the review stop-hook or of the builder guard), and how many it took out. It cuts text, not parsed JSON, because
// what remains is compared byte for byte with a recording, formatting included, as
// withoutEntriesAddedSinceTheRecording does. The hook list sits at an indent of four spaces and its
// entries at six in the program's output: the entries are cut one at a time, and the last one of
// the list goes with its key; either way with the comma beside it.
func withoutTheEventEntries(t *testing.T, label, event, command, text string) (string, int) {
	t.Helper()
	listStart := "\n    \"" + event + "\": ["
	const listEnd, entryStart, entryEnd = "\n    ]", "\n      {", "\n      }"
	for removed := 0; ; removed++ {
		start := strings.Index(text, listStart)
		if start < 0 {
			return text, removed
		}
		end := strings.Index(text[start:], listEnd)
		if end < 0 {
			t.Fatalf("%s: the %s list has no end", label, event)
		}
		end += start + len(listEnd)
		list := text[start:end]
		if !strings.Contains(list, command) {
			return text, removed
		}
		if strings.Count(list, entryStart) == 1 {
			text = cutWithComma(t, label+": the "+event+" list", text, start, end)
			continue
		}
		at := start + strings.Index(list, command)
		from := strings.LastIndex(text[:at], entryStart)
		to := at + strings.Index(text[at:], entryEnd) + len(entryEnd)
		text = cutWithComma(t, label+": the "+event+" entry", text, from, to)
	}
}

// cutWithComma is text without text[from:to] and the comma that separates it from its neighbor in
// its JSON list or object: the one after it, or else the one before it. what names the cut part
// when it has neither.
func cutWithComma(t *testing.T, what, text string, from, to int) string {
	t.Helper()
	switch {
	case to < len(text) && text[to] == ',':
		return text[:from] + text[to+1:]
	case from > 0 && text[from-1] == ',':
		return text[:from-1] + text[to:]
	}
	t.Fatalf("%s is neither followed nor preceded by a comma", what)
	return text
}

// withoutEntriesAddedSinceTheRecording is text, a settings.json the program wrote, without the
// projection entries of addedProjectionMatchers, those of SessionStart and PostToolUse, the Stop
// entry of the review stop-hook and the PreToolUse entry of the builder guard. An entry of the PreToolUse list sits at an indent of
// six spaces in the program's output; the entry is cut with the comma that separates it from its
// neighbor, so the list reads as the program wrote it before.
func withoutEntriesAddedSinceTheRecording(t *testing.T, label, text string, merged bool) string {
	t.Helper()
	// The PostToolUse entries of C23 M7 repeat the memory-read matchers, so they go first, before
	// the PreToolUse entries are counted by matcher.
	text, posts := withoutTheEventEntries(t, label, "PostToolUse", eventCommand("PostToolUse"), text)
	// The families the program wrote are counted by their edit-tool entry, which the recording holds and
	// the program writes once per family.
	_, families := withoutOwnedEntriesOfMatcher(t, label, text, settings.ProjectionEditToolMatcher)
	for _, matcher := range addedProjectionMatchers {
		var removed int
		text, removed = withoutOwnedEntriesOfMatcher(t, label, text, matcher)
		if merged && removed != families {
			t.Errorf("%s: %d projection entries of matcher %q, want one per edit-tool entry (%d)", label, removed, matcher, families)
		}
	}
	text, removed := withoutTheEventEntries(t, label, "SessionStart", eventCommand("SessionStart"), text)
	if merged && removed != families {
		t.Errorf("%s: %d SessionStart projection entries, want one per edit-tool entry (%d)", label, removed, families)
	}
	if want := len(addedProjectionMatchers) * families; merged && posts != want {
		t.Errorf("%s: %d PostToolUse projection entries, want one per memory-read matcher per edit-tool entry (%d)", label, posts, want)
	}
	// The Stop entry of the review stop-hook (own-rdd T6a) is not in the recording either: a file a merge just wrote holds
	// it once, and the Stop entries of other programs stay as they were.
	text, stops := withoutTheEventEntries(t, label, "Stop", settings.ReviewStopIdentity, text)
	if merged && stops != 1 {
		t.Errorf("%s: %d review stop-hook entries, want the one a merge writes", label, stops)
	}
	// The PreToolUse entry of the builder guard (own-rdd T11d) is not in the recording either: a file a merge just wrote
	// holds it once, and the entries of the other families on the same Agent matcher stay as they were.
	text, guards := withoutTheEventEntries(t, label, "PreToolUse", settings.BuilderGuardIdentity, text)
	if merged && guards != 1 {
		t.Errorf("%s: %d builder guard entries, want the one a merge writes", label, guards)
	}
	// The UserPromptSubmit entry of the registry refresh (T30) is not in the recording either: a file a merge just wrote holds
	// it once. It is told from the refresh entry of gentle-ai, which a recording may hold, by its whole command line
	// (as JSON writes it, with the quotes escaped), not by the words they share.
	const refreshCommand = settings.RegistryRefreshIdentity + ` --cwd \"${CLAUDE_PROJECT_DIR:-$PWD}\" --quiet`
	text, refreshes := withoutTheEventEntries(t, label, "UserPromptSubmit", refreshCommand, text)
	if merged && refreshes != 1 {
		t.Errorf("%s: %d registry refresh entries, want the one a merge writes", label, refreshes)
	}
	// A merge writes neither the "agent" nor the "outputStyle" key (playbook-v5-convergence-2): the playbook plugin owns them.
	return text
}

// The clearance guard of the shaper role (two PreToolUse entries and a permissions.deny rule) is in the
// recording and the program no longer writes it: a merge prunes it from an older file and an uninstall
// finds it. This file says so in code and leaves the recorded data as it was:
// withoutTheRetiredClearanceGuard takes the guard out of a recorded text, in the program's formatting, and
// the settings.json the program wrote is compared with that.

// retiredDenyRuleLine is the deny rule of the guard as the program's output holds it: one line of a list
// at an indent of six spaces.
const retiredDenyRuleLine = `      "` + retiredClearanceDenyRule + `"`

// withoutTheRetiredClearanceGuard is text, a recorded settings.json, without the entries of the retired
// clearance guard and its deny rule. The deny list goes with it when that leaves the list empty, and the
// permissions object when that leaves it empty, as a merge or an uninstall leaves them.
func withoutTheRetiredClearanceGuard(t *testing.T, label, text string) string {
	t.Helper()
	text, _ = withoutTheEventEntries(t, label, "PreToolUse", retiredClearanceGuardIdentity, text)
	lines := strings.Split(text, "\n")
	for i := 0; i < len(lines); i++ {
		if strings.TrimSuffix(lines[i], ",") != retiredDenyRuleLine {
			continue
		}
		lines = cutLines(lines, i, i)
		i--
		for _, empty := range [][2]string{{`    "deny": [`, `    ]`}, {`  "permissions": {`, `  }`}} {
			at := indexOfLine(lines, empty[0])
			if at >= 0 && at+1 < len(lines) && strings.TrimSuffix(lines[at+1], ",") == empty[1] {
				lines = cutLines(lines, at, at+1)
			}
		}
	}
	return strings.Join(lines, "\n")
}

func indexOfLine(lines []string, line string) int {
	for i, l := range lines {
		if l == line {
			return i
		}
	}
	return -1
}

// cutLines is lines without lines[from..to], and without the comma of the line before the cut when the cut
// ended its list: the last one of a list has none.
func cutLines(lines []string, from, to int) []string {
	endedTheList := !strings.HasSuffix(lines[to], ",")
	out := append(append([]string{}, lines[:from]...), lines[to+1:]...)
	if endedTheList && from > 0 && strings.HasSuffix(out[from-1], ",") {
		out[from-1] = strings.TrimSuffix(out[from-1], ",")
	}
	return out
}

func dirFiles(t *testing.T, dir string) []string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var names []string
	for _, entry := range entries {
		name := entry.Name()
		if writeTemp.MatchString(name) {
			name = ".TMP"
		}
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

// OWNER DECISION 2 OF 2026-10-09 changes two things the recording holds, and this file says so in
// code and leaves the recorded data as it was: the backup is written by atomicfile at the mode of
// the file it keeps (the recording has 0o644 whatever the file's mode was), and a read-only backup
// is replaced (the recording has a refusal). backupAfter gives the backup a step must leave, and
// keepsAReadOnlyBackup names the cases whose recorded refusal no longer applies.
//
// The recorded modes (0o664 for a starting file the recording made, 0o600 for one the program wrote)
// are set on the starting files explicitly, under the umask fixedUmask sets, so the replay does not
// depend on the umask of whoever runs it. The cases pin what the program did, quirks included (a
// backup overwritten on each change, 0600 for the file and 0644 for its backup): a change that
// fixes one is a decision, and changes the file with its reason.
//
// TestSettingsJSONIsWhatTheProgramWroteBeforeH27 replays the cases recorded from the program as it
// was before settings was split (testdata/golden-v1): the same starting file, the same calls, and
// after each one the bytes of settings.json, its mode, its backup and its mode, the names left in
// the directory, and whether the call failed with the same words. It runs the file adapter; the
// Merger it replaced (settings, before the adapter existed) passed the same file.
func TestSettingsJSONIsWhatTheProgramWroteBeforeH27(t *testing.T) {
	fixedUmask(t)
	golden := loadGolden(t)
	if len(golden.Cases) == 0 {
		t.Fatal("the golden holds no case")
	}
	for _, c := range golden.Cases {
		t.Run(c.Name, func(t *testing.T) {
			if reason, ok := casesRepairedSinceM9[c.Name]; ok {
				t.Skip("recorded: " + reason + "; since C23 M9 every family repairs an owned entry that differs from what this version writes (TestEveryFamilyReplacesAnInstalledEntryWithAnOlderCommand)")
			}
			if reason, ok := casesChangedByTheRetiredClearanceGuard[c.Name]; ok {
				t.Skip("recorded: " + reason + "; the retired clearance guard is pruned now (TestInstallPrunesTheRetiredClearanceGuardOfAnOlderInstall)")
			}
			if reason, ok := casesChangedByTheRetiredSyncTrigger[c.Name]; ok {
				t.Skip("recorded: " + reason + "; the sync trigger is gone now (TestInstall_TakesTheSessionEndSyncOfAnOlderInstall_LeavesForeign)")
			}
			if rootDefeatsBackupProtection(os.Geteuid(), c) {
				t.Skip("root writes through a read-only backup, so the refusal the case records cannot happen")
			}
			if keepsAReadOnlyBackup(c) {
				t.Skip("recorded: a read-only backup stopped the write; since owner decision 2 it is replaced (TestAReadOnlyBackupIsReplacedAtTheModeOfTheOriginal)")
			}
			if startsFromAnInstallBeforeTheMemoryReadMatchers(golden, c) {
				t.Skip("recorded: a merge of a complete install wrote nothing; since C23 M4, M6 and M7 an install made before them lacks the memory read matchers, the SessionStart entry and the PostToolUse entries, so the merge adds them (TestInstall_AddsTheMemoryReadMatchersToAnInstallThatPredatesThem)")
			}
			world := t.TempDir()
			claude := filepath.Join(world, "home", ".claude")
			path := filepath.Join(claude, "settings.json")
			if c.Before.ClaudeDir {
				if err := os.MkdirAll(claude, 0o755); err != nil {
					t.Fatal(err)
				}
			}
			writeGoldenFile(t, golden, goldenRoot, path, c.Before.Settings)
			writeGoldenFile(t, golden, goldenRoot, path+".bak", c.Before.Bak)
			installer := settingsfile.Installer{}
			hookCommand := strings.ReplaceAll(golden.HookCommand, "$W", goldenRoot)

			previous, kept := c.Before, c.Before.Bak
			for n, step := range c.Steps {
				var err error
				switch step.Op {
				case "merge":
					err = installer.Install(path, hookCommand)
				case "uninstall":
					err = installer.Uninstall(path, hookCommand)
				default:
					t.Fatalf("step %d: unknown op %q", n, step.Op)
				}
				if (err == nil) != (step.RC == 0) {
					t.Fatalf("step %d (%s): error = %v, the program exited %d", n, step.Op, err, step.RC)
				}
				if err != nil {
					want := strings.ReplaceAll(step.Error, "$W", world)
					want = strings.TrimPrefix(strings.TrimPrefix(want, "error: merge-settings: "), "error: uninstall-hooks: ")
					got := tempInMessage.ReplaceAllString(err.Error(), ".settings-N.json.tmp")
					if !sameFailure(want, got) {
						t.Errorf("step %d (%s): error\n got: %s\nwant: %s", n, step.Op, got, want)
					}
				}
				label := "step " + strconv.Itoa(n) + " (" + step.Op + ")"
				checkGoldenFile(t, golden, goldenRoot, label+" settings.json", path, step.After.Settings, step.Op == "merge" && err == nil)
				kept = backupAfter(previous, kept, step.After)
				checkGoldenFile(t, golden, goldenRoot, label+" settings.json.bak", path+".bak", kept, false)
				checkNothingNamesTheWorld(t, label, world, path, path+".bak")
				previous = step.After
				if got := dirFiles(t, claude); strings.Join(got, "|") != strings.Join(step.After.DirFiles, "|") {
					t.Errorf("%s: the directory holds %q, the program left %q", label, got, step.After.DirFiles)
				}
			}
		})
	}
}

// casesRepairedSinceM9 names the recorded cases whose merge left an owned entry that differed from
// what the program writes as it was, and the reason: the minimalism, design, sync, receipt and shaper
// families kept such an entry, and since C23 M9 they repair it like the projection and approve
// families always did.
var casesRepairedSinceM9 = map[string]string{
	"hook-command-prefix-of-longer-path.merge": "a merge kept an entry the program takes for its own by substring although it runs another binary",
	"hook-command-substring-of-owner.merge":    "a merge kept an entry the program takes for its own by substring although it runs another binary",
	"old-unquoted-entry-edited-command.merge":  "a merge kept an owned entry whose command was edited",
	"shaper-guard-edited-matcher.merge":        "a merge kept an owned shaper entry whose matcher was edited",
	"shaper-guard-without-matcher.merge":       "a merge kept an owned shaper entry that had no matcher",
}

// casesChangedByTheRetiredClearanceGuard names the recorded cases whose result rests on the guard of the
// shaper role, which a merge no longer writes: withoutTheRetiredClearanceGuard cannot take it out of them
// because what the merge did to the file around it (replace a deny value that is not a list, or a
// permissions value that is not an object, with the guard's own; start from a file that holds nothing
// else) is the guard.
var casesChangedByTheRetiredClearanceGuard = map[string]string{
	"deny-not-a-list.merge":                                        "a merge replaced a permissions.deny that was not a list with the list that held the guard's rule",
	"deny-not-a-list.uninstall-first":                              "a merge replaced a permissions.deny that was not a list with the list that held the guard's rule",
	"permissions-not-an-object.merge":                              "a merge replaced a permissions value that was not an object with the one that held the guard's rule",
	"permissions-not-an-object.uninstall-first":                    "a merge replaced a permissions value that was not an object with the one that held the guard's rule",
	"only-shaper-guard.merge":                                      "a file that held nothing but the guard was completed around it",
	"only-shaper-guard.uninstall-first":                            "a file that held nothing but the guard was completed around it",
	"deny-rule-only-uninstall-empties-permissions.uninstall-first": "a file that held nothing but the guard's rule kept it through an uninstall and a merge",
}

// casesChangedByTheRetiredSyncTrigger names the recorded cases whose result rests on the SessionEnd entry of
// the sync trigger, which a merge no longer writes: withoutTheRetiredSyncTrigger cannot take it out of them
// because what the merge did to the file around it (replace a SessionEnd value that was not a list with the
// list that held the entry; start from a file that holds nothing else) is the entry.
var casesChangedByTheRetiredSyncTrigger = map[string]string{
	"event-is-a-string.merge":           "a merge replaced a SessionEnd value that was not a list with the list that held the sync entry",
	"event-is-a-string.uninstall-first": "a merge replaced a SessionEnd value that was not a list with the list that held the sync entry",
	"only-sync-trigger.merge":           "a file that held nothing but the sync entry was completed around it",
	"only-sync-trigger.uninstall-first": "a file that held nothing but the sync entry was completed around it",
}

// The files are the ones that were recorded, all of them read: the cases and steps add up, and none
// is empty, so a lost or emptied file fails here and not by shrinking the replay.
func TestTheGoldenFilesHoldWhatWasRecorded(t *testing.T) {
	held := map[string]goldenCount{}
	for _, file := range goldenFiles(t) {
		doc := readGoldenDocument(t, file)
		count := goldenCount{Cases: len(doc.Cases)}
		for _, c := range doc.Cases {
			count.Steps += len(c.Steps)
		}
		held[filepath.Base(file)] = count
	}
	if *updateGoldenManifest {
		if err := updateManifest(goldenManifest, held); err != nil {
			t.Fatal(err)
		}
	}
	problems, err := checkManifest(goldenManifest, held)
	if err != nil {
		t.Fatal(err)
	}
	for _, problem := range problems {
		t.Error(problem)
	}
}

// updateManifestFlag is the name of the flag that rewrites the manifest, written once for the flag
// and for the messages that tell a person to use it.
const updateManifestFlag = "update-golden-manifest"

// updateManifest records held as the manifest at path. Rewriting the manifest from the directory
// and then comparing the directory with it could never fail, so a file lost or cut since the last
// recording would be recorded as normal. The update therefore only accepts what adds to the record:
// when the directory holds less than the manifest says it writes nothing and returns the loss; a
// loss on purpose is made by editing the manifest by hand, where the diff shows it. A path with no
// manifest yet is created.
func updateManifest(path string, held map[string]goldenCount) error {
	recorded, ok, err := readManifest(path)
	if err != nil {
		return err
	}
	if ok {
		if losses := manifestLosses(recorded, held); len(losses) > 0 {
			return fmt.Errorf("-%s would record a loss, and did not write the manifest:\n%s", updateManifestFlag, strings.Join(losses, "\n"))
		}
	}
	raw, err := json.MarshalIndent(held, "", " ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(raw, '\n'), 0o644)
}

// checkManifest says where the files held differ from the manifest at path. A manifest that does
// not exist is a problem that names the flag that creates it; one that cannot be read or parsed is
// an error.
func checkManifest(path string, held map[string]goldenCount) ([]string, error) {
	recorded, ok, err := readManifest(path)
	if err != nil {
		return nil, err
	}
	if !ok {
		return []string{fmt.Sprintf("%s does not exist; run the test with -%s to create it from the files held", path, updateManifestFlag)}, nil
	}
	return manifestProblems(recorded, held), nil
}

// manifestProblems says where the files a directory holds differ from the manifest: a file the
// manifest names and the directory lacks, a file the directory has and the manifest does not
// name, a file with no case, and a file whose cases or steps are not the recorded number. The
// answer is in the order of the names, so a failure reads the same on every run.
func manifestProblems(recorded, held map[string]goldenCount) []string {
	names := map[string]bool{}
	for name := range recorded {
		names[name] = true
	}
	for name := range held {
		names[name] = true
	}
	sorted := make([]string, 0, len(names))
	for name := range names {
		sorted = append(sorted, name)
	}
	sort.Strings(sorted)

	var problems []string
	for _, name := range sorted {
		want, isRecorded := recorded[name]
		got, isHeld := held[name]
		switch {
		case !isHeld:
			problems = append(problems, name+" is in the manifest and not in the directory")
		case !isRecorded:
			problems = append(problems, name+" is in the directory and not in the manifest")
		case got.Cases == 0:
			problems = append(problems, name+" holds no case")
		case got != want:
			problems = append(problems, fmt.Sprintf("%s holds %d cases and %d steps, the manifest has %d and %d",
				name, got.Cases, got.Steps, want.Cases, want.Steps))
		}
	}
	return problems
}

// readManifest reads the manifest at path. The boolean is false only when the file does not exist;
// any other failure to read or parse it is an error.
func readManifest(path string) (map[string]goldenCount, bool, error) {
	raw, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	var recorded map[string]goldenCount
	if err := json.Unmarshal(raw, &recorded); err != nil {
		return nil, false, fmt.Errorf("%s: %w", path, err)
	}
	return recorded, true, nil
}

// manifestLosses says what a directory has lost against a recorded manifest: a recorded file it
// lacks or holds without a case, and a file that holds fewer cases or fewer steps than were
// recorded. What the directory adds is not a loss. The answer is in the order of the names.
func manifestLosses(recorded, held map[string]goldenCount) []string {
	sorted := make([]string, 0, len(recorded))
	for name := range recorded {
		sorted = append(sorted, name)
	}
	sort.Strings(sorted)

	var losses []string
	for _, name := range sorted {
		want := recorded[name]
		got, isHeld := held[name]
		switch {
		case !isHeld:
			losses = append(losses, name+" is in the manifest and not in the directory")
		case got.Cases == 0:
			losses = append(losses, name+" holds no case")
		case got.Cases < want.Cases || got.Steps < want.Steps:
			losses = append(losses, fmt.Sprintf("%s holds %d cases and %d steps, the manifest has %d and %d",
				name, got.Cases, got.Steps, want.Cases, want.Steps))
		}
	}
	return losses
}

func TestManifestLossesNamesWhatTheDirectoryHasLostAndNothingItAdds(t *testing.T) {
	recorded := map[string]goldenCount{"a.json": {2, 6}, "b.json": {1, 3}, "c.json": {4, 12}, "d.json": {1, 1}, "f.json": {2, 4}, "g.json": {2, 4}}
	held := map[string]goldenCount{"a.json": {2, 6}, "c.json": {4, 11}, "d.json": {0, 0}, "e.json": {1, 1}, "f.json": {3, 9}, "g.json": {1, 8}}
	want := []string{
		"b.json is in the manifest and not in the directory",
		"c.json holds 4 cases and 11 steps, the manifest has 4 and 12",
		"d.json holds no case",
		"g.json holds 1 cases and 8 steps, the manifest has 2 and 4",
	}
	if got := manifestLosses(recorded, held); strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("losses\n got: %q\nwant: %q", got, want)
	}
	if got := manifestLosses(recorded, recorded); len(got) != 0 {
		t.Errorf("a directory that is the manifest has losses: %q", got)
	}
}

// writeManifest puts a manifest of the given counts in a directory of its own and returns its path.
func writeManifest(t *testing.T, counts map[string]goldenCount) string {
	t.Helper()
	raw, err := json.MarshalIndent(counts, "", " ")
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "m.json")
	if err := os.WriteFile(path, append(raw, '\n'), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestUpdatingTheManifestRefusesALossAndLeavesTheFileAsItWas(t *testing.T) {
	path := writeManifest(t, map[string]goldenCount{"a.json": {2, 6}, "b.json": {1, 3}})
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	err = updateManifest(path, map[string]goldenCount{"a.json": {2, 6}, "c.json": {5, 9}})
	if err == nil {
		t.Fatal("the update recorded a directory that lost b.json")
	}
	if !strings.Contains(err.Error(), "would record a loss") || !strings.Contains(err.Error(), "b.json is in the manifest and not in the directory") {
		t.Errorf("the refusal does not name the loss: %v", err)
	}
	after, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(after) != string(before) {
		t.Errorf("the manifest was written although the update refused:\n%s", after)
	}
}

func TestUpdatingTheManifestRecordsWhatTheDirectoryAdds(t *testing.T) {
	path := writeManifest(t, map[string]goldenCount{"a.json": {2, 6}})
	held := map[string]goldenCount{"a.json": {3, 9}, "b.json": {1, 1}}
	if err := updateManifest(path, held); err != nil {
		t.Fatal(err)
	}
	recorded, ok, err := readManifest(path)
	if err != nil || !ok {
		t.Fatalf("reading the updated manifest: %v (found %v)", err, ok)
	}
	if problems := manifestProblems(recorded, held); len(problems) != 0 {
		t.Errorf("the updated manifest is not what the directory holds: %q", problems)
	}
}

func TestUpdatingTheManifestCreatesItWhenThereIsNone(t *testing.T) {
	path := filepath.Join(t.TempDir(), "m.json")
	held := map[string]goldenCount{"a.json": {2, 6}}
	if err := updateManifest(path, held); err != nil {
		t.Fatal(err)
	}
	recorded, ok, err := readManifest(path)
	if err != nil || !ok || recorded["a.json"] != (goldenCount{2, 6}) {
		t.Errorf("created manifest = %v (found %v, error %v)", recorded, ok, err)
	}
}

func TestAMissingManifestSaysWhichFlagCreatesIt(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "m.json")
	problems, err := checkManifest(missing, map[string]goldenCount{"a.json": {2, 6}})
	if err != nil {
		t.Fatal(err)
	}
	if len(problems) != 1 || !strings.Contains(problems[0], "does not exist") || !strings.Contains(problems[0], "-update-golden-manifest") {
		t.Errorf("problems for a missing manifest = %q, want one that says it does not exist and names -update-golden-manifest", problems)
	}
}

func TestACheckedManifestThatMatchesHasNoProblemAndAMalformedOneIsAnError(t *testing.T) {
	counts := map[string]goldenCount{"a.json": {2, 6}}
	problems, err := checkManifest(writeManifest(t, counts), counts)
	if err != nil || len(problems) != 0 {
		t.Errorf("a matching manifest: problems %q, error %v", problems, err)
	}
	bad := filepath.Join(t.TempDir(), "m.json")
	if err := os.WriteFile(bad, []byte("{not json"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := checkManifest(bad, counts); err == nil {
		t.Error("a manifest that is not JSON was read without an error")
	}
}

func TestManifestProblemsNamesEachWayAFileDiffers(t *testing.T) {
	recorded := map[string]goldenCount{"a.json": {2, 6}, "b.json": {1, 3}, "c.json": {4, 12}, "d.json": {1, 1}}
	held := map[string]goldenCount{"a.json": {2, 6}, "c.json": {4, 11}, "d.json": {0, 0}, "e.json": {1, 1}}
	want := []string{
		"b.json is in the manifest and not in the directory",
		"c.json holds 4 cases and 11 steps, the manifest has 4 and 12",
		"d.json holds no case",
		"e.json is in the directory and not in the manifest",
	}
	got := manifestProblems(recorded, held)
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("problems\n got: %q\nwant: %q", got, want)
	}
	if problems := manifestProblems(recorded, recorded); len(problems) != 0 {
		t.Errorf("a directory that is the manifest has problems: %q", problems)
	}
	if problems := manifestProblems(map[string]goldenCount{"a.json": {2, 6}}, map[string]goldenCount{"a.json": {3, 6}}); len(problems) != 1 {
		t.Errorf("a file with another number of cases and the same steps has problems %q, want one", problems)
	}
}

func TestSameFailurePinsTheEndingAndNotTheWordsBetween(t *testing.T) {
	old := "settings: create temp: open /d/.settings-N.json.tmp: permission denied"
	cases := []struct {
		name, want, got string
		same            bool
	}{
		{"identical", old, old, true},
		{"the adapter's words between", old, "settings: create temp: atomicfile: create temporary file: open /d/.settings-N.json.tmp: permission denied", true},
		{"another reason", old, "settings: create temp: atomicfile: create temporary file: open /d/.settings-N.json.tmp: no such file or directory", false},
		{"the same reason of another file", old, "settings: create temp: atomicfile: create temporary file: open /e/.settings-N.json.tmp: permission denied", false},
		{"the same reason of another call", old, "settings: create temp: atomicfile: create temporary file: mkdir /d/.settings-N.json.tmp: permission denied", false},
		{"only the reason", old, "settings: create temp: permission denied", false},
		{"another opening", old, "settings: replace /d/x: permission denied", false},
		{"no opening of the three", old, "something else: permission denied", false},
		{"a reason that holds the separator", "settings: create temp: open /d/t: bad: thing", "settings: create temp: atomicfile: open /d/t: bad: thing", true},
		{"a reason that holds the separator, cut", "settings: create temp: open /d/t: bad: thing", "settings: create temp: atomicfile: open /d/t: other: thing", false},
		{"a message with no separator after its opening", "settings: create temp: boom", "settings: create temp: atomicfile: boom", true},
		{"a message with no separator, another word", "settings: create temp: boom", "settings: create temp: atomicfile: bang", false},
		{"an ending that is part of a longer word", "settings: create temp: boom", "settings: create temp: atomicfile: kaboom", false},
	}
	for _, c := range cases {
		if got := sameFailure(c.want, c.got); got != c.same {
			t.Errorf("%s: sameFailure = %v, want %v", c.name, got, c.same)
		}
	}
}

func TestRootDefeatsOnlyABackupItsOwnerCannotWrite(t *testing.T) {
	readOnly := goldenCase{Before: goldenState{Bak: &goldenFile{Mode: "0o444"}}}
	writable := goldenCase{Before: goldenState{Bak: &goldenFile{Mode: "0o644"}}}
	none := goldenCase{}
	for _, c := range []struct {
		name string
		euid int
		c    goldenCase
		want bool
	}{
		{"root, read-only backup", 0, readOnly, true},
		{"not root, read-only backup", 1000, readOnly, false},
		{"root, writable backup", 0, writable, false},
		{"root, no backup", 0, none, false},
	} {
		if got := rootDefeatsBackupProtection(c.euid, c.c); got != c.want {
			t.Errorf("%s: %v, want %v", c.name, got, c.want)
		}
	}
}

// fixedUmask changes a setting of the whole process, so no test of this package may run beside
// another. This scan keeps it true: it fails on a test that asks for it.
func TestNoTestOfThisPackageRunsInParallel(t *testing.T) {
	files, err := filepath.Glob("*_test.go")
	if err != nil || len(files) == 0 {
		t.Fatalf("no test file found: %v", err)
	}
	call := "t.Para" + "llel("
	for _, file := range files {
		data, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(data), call) {
			t.Errorf("%s runs a test in parallel; fixedUmask would race with it", file)
		}
	}
}

func TestBackupAfterFollowsTheModeOfTheFileItKept(t *testing.T) {
	file := func(blob, mode string) *goldenFile { return &goldenFile{Blob: blob, Mode: mode} }
	state := func(settings, bak *goldenFile) goldenState { return goldenState{Settings: settings, Bak: bak} }
	recorded := file("old", "0o644")

	cases := []struct {
		name         string
		before, post goldenState
		kept         *goldenFile
		want         *goldenFile
	}{
		{"a write keeps the file it replaced at its mode",
			state(file("old", "0o664"), nil), state(file("new", "0o600"), recorded), nil, file("old", "0o664")},
		{"a step that wrote nothing leaves the backup it found",
			state(file("new", "0o600"), file("old", "0o664")), state(file("new", "0o600"), recorded), file("old", "0o664"), file("old", "0o664")},
		{"no backup stays none", state(nil, nil), state(file("new", "0o600"), nil), nil, nil},
		{"a backup the recording shows and nothing explains is taken as recorded",
			state(nil, nil), state(file("new", "0o600"), recorded), nil, recorded},
	}
	for _, c := range cases {
		got := backupAfter(c.before, c.kept, c.post)
		if (got == nil) != (c.want == nil) || (got != nil && *got != *c.want) {
			t.Errorf("%s: backupAfter = %v, want %v", c.name, got, c.want)
		}
	}
}

// The root stands in for the recording's directory, and the program tells its entries by substrings
// of their commands: a root that held an identity token would be read as part of every entry.
func TestTheGoldenRootCarriesNoIdentityToken(t *testing.T) {
	for _, token := range []string{
		settings.MinimalismIdentity, settings.DesignIdentity, retiredSyncTriggerIdentity,
		settings.ReviewReceiptIdentity, retiredClearanceGuardIdentity,
		settings.ProjectionIdentity, settings.ApproveGuardIdentity,
		"skill-discovery-safety", "review-projection-contract",
	} {
		if strings.Contains(goldenRoot, token) {
			t.Errorf("goldenRoot %q contains the identity token %q", goldenRoot, token)
		}
	}
}
