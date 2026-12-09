package retirelongterm_test

import (
	"archive/tar"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/retirelongterm"
)

// world is a home on a temporary directory. No test here reads HOME or an environment variable: every path
// the migration touches is handed to it, so nothing of the machine of whoever runs the tests is found.
type world struct {
	t        *testing.T
	home     string
	data     string // ~/.trysm
	former   string // ~/.labdrian-overlay
	settings string // ~/.claude/settings.json
	mcp      string // ~/.claude.json
}

func newWorld(t *testing.T) world {
	t.Helper()
	home := t.TempDir()
	w := world{
		t:        t,
		home:     home,
		data:     filepath.Join(home, ".trysm"),
		former:   filepath.Join(home, ".labdrian-overlay"),
		settings: filepath.Join(home, ".claude", "settings.json"),
		mcp:      filepath.Join(home, ".claude.json"),
	}
	w.write(filepath.Join(w.data, "bin", "longterm-mem"), "#!/bin/sh\n", 0o755)
	return w
}

func (w world) paths() retirelongterm.Paths {
	return retirelongterm.Paths{Home: w.home, DataDir: w.data, FormerDataDir: w.former, Settings: w.settings}
}

func (w world) write(path, content string, mode fs.FileMode) {
	w.t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		w.t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), mode); err != nil {
		w.t.Fatal(err)
	}
}

func (w world) read(path string) string {
	w.t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		w.t.Fatal(err)
	}
	return string(data)
}

func (w world) exists(path string) bool {
	_, err := os.Lstat(path)
	return err == nil
}

// registry writes ~/.trysm/vaults.json with one row per project: project -> vault path as written.
func (w world) registry(rows map[string]string) {
	w.t.Helper()
	vaults := map[string]map[string]any{}
	for project, path := range rows {
		vaults[project] = map[string]any{"path": path, "seeded": true}
	}
	data, err := json.MarshalIndent(map[string]any{"schema": 1, "vaults": vaults}, "", "  ")
	if err != nil {
		w.t.Fatal(err)
	}
	w.write(filepath.Join(w.data, "vaults.json"), string(data)+"\n", 0o600)
}

// vault makes a vault directory with two pages and returns its path.
func (w world) vault(dir string) string {
	w.t.Helper()
	path := filepath.Join(w.home, dir)
	w.write(filepath.Join(path, "wiki", "page.md"), "# a page\n", 0o644)
	w.write(filepath.Join(path, "README.md"), "# the vault\n", 0o644)
	return path
}

// ownedEntry is the entry longterm-mem's register wrote into mcpServers: type stdio, command the binary, args mcp.
func ownedEntry(binary string) string {
	return `{"type": "stdio", "command": "` + binary + `", "args": ["mcp"]}`
}

const mcpTemplate = `{
  "numStartups": 12,
  "mcpServers": {
    "other": {"type": "stdio", "command": "/usr/bin/other", "args": []},
    "longterm-mem": %s
  },
  "projects": {"/a": {"allowedTools": []}}
}
`

func (w world) mcpConfig(entry string) {
	w.t.Helper()
	w.write(w.mcp, strings.Replace(mcpTemplate, "%s", entry, 1), 0o600)
}

const syncCommand = `command -v '/home/x/.trysm/bin/trysm-engine' >/dev/null 2>&1 && '/home/x/.trysm/bin/trysm-engine' sync-trigger --event session-end --cwd "${CLAUDE_PROJECT_DIR:-$PWD}" || true`

func settingsWith(sessionEnd string) string {
	return `{
  "hooks": {
    "PreToolUse": [{"matcher": "Agent", "hooks": [{"type": "command", "command": "keep-me"}]}],
    "SessionEnd": ` + sessionEnd + `
  },
  "model": "opus"
}
`
}

// snapshot is the whole tree under root: for each path its kind, mode, and the digest of its content or the
// target of its link. Two equal snapshots mean nothing was added, removed, moved or changed.
func snapshot(t *testing.T, root string) map[string]string {
	t.Helper()
	out := map[string]string{}
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(root, path)
		info, err := os.Lstat(path)
		if err != nil {
			return err
		}
		switch {
		case info.Mode()&os.ModeSymlink != 0:
			target, _ := os.Readlink(path)
			out[rel] = "link " + target
		case info.IsDir():
			out[rel] = "dir " + info.Mode().Perm().String()
		default:
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			sum := sha256.Sum256(data)
			out[rel] = "file " + info.Mode().Perm().String() + " " + hex.EncodeToString(sum[:])
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func sameSnapshot(t *testing.T, before, after map[string]string) {
	t.Helper()
	var diffs []string
	for path, v := range before {
		if after[path] != v {
			diffs = append(diffs, "changed or gone: "+path)
		}
	}
	for path := range after {
		if _, ok := before[path]; !ok {
			diffs = append(diffs, "new: "+path)
		}
	}
	sort.Strings(diffs)
	if len(diffs) > 0 {
		t.Fatalf("the tree changed (%d differences):\n%s", len(diffs), strings.Join(diffs, "\n"))
	}
}

func run(t *testing.T, w world, dry bool) retirelongterm.Report {
	t.Helper()
	report, err := retirelongterm.Run(w.paths(), dry)
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	return report
}

func TestRemovesTheMCPEntryItRegisteredAndNothingElse(t *testing.T) {
	w := newWorld(t)
	w.mcpConfig(ownedEntry(filepath.Join(w.data, "bin", "longterm-mem")))

	report := run(t, w, false)

	if !report.MCPEntryRemoved {
		t.Fatalf("MCPEntryRemoved = false, want true; report: %v", report.Lines)
	}
	want := strings.Replace(mcpTemplate, `,
    "longterm-mem": %s`, "", 1)
	if got := w.read(w.mcp); got != want {
		t.Fatalf("~/.claude.json after the removal:\n%s\nwant (every other byte as it was):\n%s", got, want)
	}
	backup := w.read(filepath.Join(w.data, "archive", "longterm-mem", "backups", "claude.json"))
	if !strings.Contains(backup, `"longterm-mem"`) || !strings.Contains(backup, `"numStartups": 12`) {
		t.Fatalf("the backup must hold ~/.claude.json as it was, got:\n%s", backup)
	}
}

func TestTheEntryOfTheFormerDataDirectoryIsOursToo(t *testing.T) {
	w := newWorld(t)
	w.mcpConfig(ownedEntry(filepath.Join(w.former, "bin", "longterm-mem")))

	report := run(t, w, false)

	if !report.MCPEntryRemoved {
		t.Fatalf("an entry that names the binary under the former data directory was registered by this product: removed = false; report: %v", report.Lines)
	}
}

func TestAnEntryThatIsNotExactlyOursStaysAndIsSaid(t *testing.T) {
	cases := map[string]string{
		"another command":      `{"type": "stdio", "command": "/opt/their/longterm-mem", "args": ["mcp"]}`,
		"an extra field":       `{"type": "stdio", "command": "BIN", "args": ["mcp"], "env": {"X": "1"}}`,
		"another args list":    `{"type": "stdio", "command": "BIN", "args": ["serve"]}`,
		"another type":         `{"type": "http", "command": "BIN", "args": ["mcp"]}`,
		"not an object":        `"longterm-mem"`,
		"a null entry":         `null`,
		"an entry with no cmd": `{"type": "stdio", "args": ["mcp"]}`,
	}
	for name, entry := range cases {
		t.Run(name, func(t *testing.T) {
			w := newWorld(t)
			w.mcpConfig(strings.ReplaceAll(entry, "BIN", filepath.Join(w.data, "bin", "longterm-mem")))
			before := w.read(w.mcp)

			report := run(t, w, false)

			if report.MCPEntryRemoved {
				t.Fatal("an entry this product did not write must not be removed")
			}
			if report.MCPEntryKept == "" {
				t.Fatal("MCPEntryKept must say why the entry stays")
			}
			if got := w.read(w.mcp); got != before {
				t.Fatalf("~/.claude.json changed:\n%s", got)
			}
			if w.exists(filepath.Join(w.data, "archive", "longterm-mem", "backups")) {
				t.Fatal("no backup is made of a file that is not edited")
			}
		})
	}
}

func TestAnMCPServersValueThatIsNotAnObjectIsSaidAndLeftAlone(t *testing.T) {
	w := newWorld(t)
	w.write(w.mcp, "{\n  \"numStartups\": 12,\n  \"mcpServers\": \"broken\"\n}\n", 0o600)
	before := w.read(w.mcp)

	report := run(t, w, false)

	if report.MCPEntryRemoved {
		t.Fatal("nothing can be removed from a mcpServers that is not an object")
	}
	if got := w.read(w.mcp); got != before {
		t.Fatalf("~/.claude.json changed:\n%s", got)
	}
	said := strings.Join(report.Lines, "\n")
	if !strings.Contains(said, "mcpServers") || !strings.Contains(said, "not an object") {
		t.Fatalf("the report must say that mcpServers is not an object, got: %v", report.Lines)
	}
}

func TestAHomeWhoseClaudeJSONHoldsNoMCPServersSaysNothingOfIt(t *testing.T) {
	w := newWorld(t)
	w.write(w.mcp, "{\n  \"numStartups\": 12\n}\n", 0o600)

	report := run(t, w, false)

	if report.MCPEntryRemoved || report.MCPEntryKept != "" {
		t.Fatalf("a file with no mcpServers has no entry to remove or to keep, got: %v", report.Lines)
	}
	if strings.Contains(strings.Join(report.Lines, "\n"), "mcpServers") {
		t.Fatalf("a missing mcpServers is not worth a line, got: %v", report.Lines)
	}
}

func TestRemovesTheSessionEndSyncAndKeepsEveryOtherHook(t *testing.T) {
	w := newWorld(t)
	other := `{"hooks": [{"type": "command", "command": "their-session-end"}]}`
	sync := `{"hooks": [{"type": "command", "command": ` + jsonString(syncCommand) + `}]}`
	w.write(w.settings, settingsWith("["+sync+", "+other+"]"), 0o600)

	report := run(t, w, false)

	if report.HookEntriesRemoved != 1 {
		t.Fatalf("HookEntriesRemoved = %d, want 1; report: %v", report.HookEntriesRemoved, report.Lines)
	}
	got := w.read(w.settings)
	if strings.Contains(got, "sync-trigger") {
		t.Fatalf("the sync entry is still in settings.json:\n%s", got)
	}
	for _, kept := range []string{"their-session-end", "keep-me", `"model": "opus"`} {
		if !strings.Contains(got, kept) {
			t.Fatalf("settings.json lost %q:\n%s", kept, got)
		}
	}
	if !strings.Contains(w.read(filepath.Join(w.data, "archive", "longterm-mem", "backups", "settings.json")), "sync-trigger") {
		t.Fatal("the backup must hold settings.json as it was")
	}
}

func TestAnEntryThatMixesTheSyncWithAnotherHookLosesOnlyTheSync(t *testing.T) {
	w := newWorld(t)
	mixed := `{"hooks": [{"type": "command", "command": ` + jsonString(syncCommand) + `}, {"type": "command", "command": "their-hook"}]}`
	w.write(w.settings, settingsWith("["+mixed+"]"), 0o600)

	report := run(t, w, false)

	if report.HookEntriesRemoved != 1 {
		t.Fatalf("HookEntriesRemoved = %d, want 1", report.HookEntriesRemoved)
	}
	got := w.read(w.settings)
	if strings.Contains(got, "sync-trigger") || !strings.Contains(got, "their-hook") {
		t.Fatalf("only the sync command goes:\n%s", got)
	}
}

func TestWhenTheSyncWasTheOnlySessionEndHookTheEmptyKeyGoesToo(t *testing.T) {
	w := newWorld(t)
	sync := `{"hooks": [{"type": "command", "command": ` + jsonString(syncCommand) + `}]}`
	w.write(w.settings, settingsWith("["+sync+"]"), 0o600)

	run(t, w, false)

	var doc map[string]json.RawMessage
	if err := json.Unmarshal([]byte(w.read(w.settings)), &doc); err != nil {
		t.Fatalf("settings.json must stay valid JSON: %v", err)
	}
	var hooks map[string]json.RawMessage
	if err := json.Unmarshal(doc["hooks"], &hooks); err != nil {
		t.Fatalf("hooks must stay an object: %v", err)
	}
	if _, ok := hooks["SessionEnd"]; ok {
		t.Fatal("an empty SessionEnd list is not left behind")
	}
	if _, ok := hooks["PreToolUse"]; !ok {
		t.Fatal("the other events stay")
	}
}

func TestArchivesEachVaultAndLeavesItWhereItIs(t *testing.T) {
	w := newWorld(t)
	brain := w.vault("labdrian-brain")
	lab := w.vault(filepath.Join("memorycard-lab", "vault"))
	w.registry(map[string]string{"labdrian-sdd-overlay": brain, "memorycard": "~/memorycard-lab/vault"})
	registryBytes := w.read(filepath.Join(w.data, "vaults.json"))
	w.write(filepath.Join(w.data, "longterm-mem", "installed-targets"), "claude\n", 0o644)
	w.write(filepath.Join(w.data, "longterm-mem", "install-state.json"), "{}\n", 0o600)
	w.write(filepath.Join(w.data, "longterm-mem-registration.json"), "{}\n", 0o600)
	w.write(filepath.Join(w.data, ".installed-targets.flock"), "", 0o600)
	brainBefore, labBefore := snapshot(t, brain), snapshot(t, lab)

	report := run(t, w, false)

	if len(report.VaultsArchived) != 2 {
		t.Fatalf("VaultsArchived = %v, want the 2 projects of the registry", report.VaultsArchived)
	}
	sameSnapshot(t, brainBefore, snapshot(t, brain))
	sameSnapshot(t, labBefore, snapshot(t, lab))

	archive := filepath.Join(w.data, "archive", "longterm-mem")
	var manifest struct {
		Vaults []struct {
			Project string `json:"project"`
			Path    string `json:"path"`
			Archive string `json:"archive"`
			Bytes   int64  `json:"bytes"`
			SHA256  string `json:"sha256"`
		} `json:"vaults"`
	}
	if err := json.Unmarshal([]byte(w.read(filepath.Join(archive, "MANIFEST.json"))), &manifest); err != nil {
		t.Fatalf("MANIFEST.json: %v", err)
	}
	if len(manifest.Vaults) != 2 {
		t.Fatalf("MANIFEST.json lists %d vaults, want 2", len(manifest.Vaults))
	}
	for _, v := range manifest.Vaults {
		data, err := os.ReadFile(filepath.Join(archive, v.Archive))
		if err != nil {
			t.Fatalf("the archive of %s: %v", v.Project, err)
		}
		sum := sha256.Sum256(data)
		if hex.EncodeToString(sum[:]) != v.SHA256 || int64(len(data)) != v.Bytes {
			t.Fatalf("MANIFEST.json says %d bytes and %s for %s, the file is %d bytes", v.Bytes, v.SHA256, v.Project, len(data))
		}
		names := tarNames(t, filepath.Join(archive, v.Archive))
		if len(names) < 2 || !containsSuffix(names, "wiki/page.md") || !containsSuffix(names, "README.md") {
			t.Fatalf("the archive of %s holds %v, want both pages of the vault", v.Project, names)
		}
	}

	if got := w.read(filepath.Join(archive, "state", "vaults.json")); got != registryBytes {
		t.Fatal("the registry must be moved byte for byte")
	}
	for _, moved := range []string{
		filepath.Join(archive, "state", "longterm-mem", "installed-targets"),
		filepath.Join(archive, "state", "longterm-mem", "install-state.json"),
		filepath.Join(archive, "state", "longterm-mem-registration.json"),
		filepath.Join(archive, "state", ".installed-targets.flock"),
	} {
		if !w.exists(moved) {
			t.Errorf("%s was not moved into the archive", moved)
		}
	}
	for _, gone := range []string{
		filepath.Join(w.data, "vaults.json"),
		filepath.Join(w.data, "longterm-mem"),
		filepath.Join(w.data, "longterm-mem-registration.json"),
		filepath.Join(w.data, ".installed-targets.flock"),
		filepath.Join(w.data, "bin", "longterm-mem"),
	} {
		if w.exists(gone) {
			t.Errorf("%s is still there", gone)
		}
	}
	if !report.BinaryRemoved {
		t.Error("BinaryRemoved = false")
	}
}

func TestAVaultWhoseDirectoryIsMissingIsReportedAndTheRestGoOn(t *testing.T) {
	w := newWorld(t)
	brain := w.vault("labdrian-brain")
	w.registry(map[string]string{"a": brain, "b": filepath.Join(w.home, "gone", "vault")})

	report := run(t, w, false)

	if len(report.VaultsArchived) != 1 || report.VaultsArchived[0] != "a" {
		t.Fatalf("VaultsArchived = %v, want [a]", report.VaultsArchived)
	}
	if len(report.VaultsMissing) != 1 || report.VaultsMissing[0] != "b" {
		t.Fatalf("VaultsMissing = %v, want [b]", report.VaultsMissing)
	}
	if !w.exists(filepath.Join(w.data, "archive", "longterm-mem", "state", "vaults.json")) {
		t.Fatal("the registry is moved even when a vault is missing: its row is evidence of where it was")
	}
}

func TestAVaultThatIsALinkIsArchivedThroughIt(t *testing.T) {
	w := newWorld(t)
	real := w.vault("real-vault")
	link := filepath.Join(w.home, "linked-vault")
	if err := os.Symlink(real, link); err != nil {
		t.Fatal(err)
	}
	w.registry(map[string]string{"linked": link})

	report := run(t, w, false)

	if len(report.VaultsArchived) != 1 {
		t.Fatalf("VaultsArchived = %v, want the linked vault", report.VaultsArchived)
	}
}

func TestALinkInsideAVaultIsStoredAsALinkAndNeverFollowed(t *testing.T) {
	w := newWorld(t)
	brain := w.vault("labdrian-brain")
	outside := filepath.Join(w.home, "outside-secret.txt")
	w.write(outside, "do-not-archive-this", 0o600)
	if err := os.Symlink(outside, filepath.Join(brain, "escape")); err != nil {
		t.Fatal(err)
	}
	w.registry(map[string]string{"a": brain})

	run(t, w, false)

	archive := filepath.Join(w.data, "archive", "longterm-mem", "vaults")
	entries, err := os.ReadDir(archive)
	if err != nil || len(entries) != 1 {
		t.Fatalf("want one archive in %s, got %v (%v)", archive, entries, err)
	}
	linkTarget, content := tarLink(t, filepath.Join(archive, entries[0].Name()), "escape")
	if linkTarget != outside {
		t.Fatalf("the link inside the vault must be stored as a link to %s, got target %q", outside, linkTarget)
	}
	if strings.Contains(content, "do-not-archive-this") {
		t.Fatal("the archive holds the content of a file outside the vault")
	}
}

func TestASecondRunFindsNothingToDoAndChangesNothing(t *testing.T) {
	w := newWorld(t)
	brain := w.vault("labdrian-brain")
	w.registry(map[string]string{"a": brain})
	w.mcpConfig(ownedEntry(filepath.Join(w.data, "bin", "longterm-mem")))
	w.write(w.settings, settingsWith("["+`{"hooks": [{"type": "command", "command": `+jsonString(syncCommand)+`}]}`+"]"), 0o600)
	first := run(t, w, false)
	if first.NothingToDo() {
		t.Fatal("the first run did things")
	}
	home := snapshot(t, w.home)

	second := run(t, w, false)

	if !second.NothingToDo() {
		t.Fatalf("the second run must find nothing to do, report: %v", second.Lines)
	}
	sameSnapshot(t, home, snapshot(t, w.home))
}

func TestARunOnAHomeThatNeverHadItDoesNothing(t *testing.T) {
	w := newWorld(t)
	if err := os.RemoveAll(filepath.Join(w.data, "bin")); err != nil {
		t.Fatal(err)
	}
	before := snapshot(t, w.home)

	report := run(t, w, false)

	if !report.NothingToDo() {
		t.Fatalf("NothingToDo = false: %v", report.Lines)
	}
	sameSnapshot(t, before, snapshot(t, w.home))
}

func TestDryRunReportsEveryStepAndChangesNothing(t *testing.T) {
	w := newWorld(t)
	brain := w.vault("labdrian-brain")
	w.registry(map[string]string{"a": brain})
	w.mcpConfig(ownedEntry(filepath.Join(w.data, "bin", "longterm-mem")))
	w.write(w.settings, settingsWith("["+`{"hooks": [{"type": "command", "command": `+jsonString(syncCommand)+`}]}`+"]"), 0o600)
	w.write(filepath.Join(w.data, "longterm-mem", "installed-targets"), "claude\n", 0o644)
	before := snapshot(t, w.home)

	report := run(t, w, true)

	sameSnapshot(t, before, snapshot(t, w.home))
	if report.NothingToDo() {
		t.Fatal("a dry run on an installation that holds everything has things to report")
	}
	joined := strings.Join(report.Lines, "\n")
	for _, step := range []string{"archive", ".claude.json", "settings.json", "bin/longterm-mem"} {
		if !strings.Contains(joined, step) {
			t.Errorf("the dry run does not name %q:\n%s", step, joined)
		}
	}
}

func TestAnArchiveThatCannotBeMadeStopsTheRunBeforeAnythingIsMoved(t *testing.T) {
	w := newWorld(t)
	brain := w.vault("labdrian-brain")
	w.registry(map[string]string{"a": brain})
	w.mcpConfig(ownedEntry(filepath.Join(w.data, "bin", "longterm-mem")))
	// A file where the directory of the archives should be: nothing can be made under it, as root or not.
	w.write(filepath.Join(w.data, "archive", "longterm-mem", "vaults"), "in the way", 0o644)
	before := snapshot(t, w.home)

	_, err := retirelongterm.Run(w.paths(), false)

	if err == nil {
		t.Fatal("Run must fail when a vault cannot be archived")
	}
	sameSnapshot(t, before, snapshot(t, w.home))
}

func TestARegistryThatIsNotJSONStopsTheRunAndMovesNothing(t *testing.T) {
	w := newWorld(t)
	w.write(filepath.Join(w.data, "vaults.json"), "{not json", 0o600)
	w.mcpConfig(ownedEntry(filepath.Join(w.data, "bin", "longterm-mem")))
	before := snapshot(t, w.home)

	_, err := retirelongterm.Run(w.paths(), false)

	if err == nil {
		t.Fatal("Run must fail on a registry it cannot read: the vaults it names would be lost track of")
	}
	sameSnapshot(t, before, snapshot(t, w.home))
}

func TestAnArchiveThatExistsAndDoesNotMatchItsManifestIsNeverOverwritten(t *testing.T) {
	w := newWorld(t)
	brain := w.vault("labdrian-brain")
	w.registry(map[string]string{"a": brain})
	run(t, w, false) // makes the archive and the manifest
	archive := filepath.Join(w.data, "archive", "longterm-mem")
	entries, _ := os.ReadDir(filepath.Join(archive, "vaults"))
	archived := filepath.Join(archive, "vaults", entries[0].Name())
	w.write(archived, "tampered", 0o600)
	// The registry comes back, as if the owner restored it, so that the vault is a candidate again.
	w.registry(map[string]string{"a": brain})

	_, err := retirelongterm.Run(w.paths(), false)

	if err == nil {
		t.Fatal("Run must refuse to replace an archive whose bytes are not the ones its manifest recorded")
	}
	if got := w.read(archived); got != "tampered" {
		t.Fatal("the archive that exists was overwritten")
	}
	if !w.exists(filepath.Join(w.data, "vaults.json")) {
		t.Fatal("the registry must stay where it is when the run stops")
	}
}

func TestARegistryInTheArchiveAlreadyIsNeverOverwritten(t *testing.T) {
	w := newWorld(t)
	w.registry(map[string]string{})
	w.write(filepath.Join(w.data, "archive", "longterm-mem", "state", "vaults.json"), "an earlier one", 0o600)

	_, err := retirelongterm.Run(w.paths(), false)

	if err == nil || !errors.Is(err, retirelongterm.ErrArchiveHasIt) {
		t.Fatalf("Run = %v, want ErrArchiveHasIt", err)
	}
	if got := w.read(filepath.Join(w.data, "archive", "longterm-mem", "state", "vaults.json")); got != "an earlier one" {
		t.Fatal("the archived registry was overwritten")
	}
}

func jsonString(s string) string {
	b, _ := json.Marshal(s)
	return string(b)
}

func containsSuffix(names []string, suffix string) bool {
	for _, n := range names {
		if strings.HasSuffix(n, suffix) {
			return true
		}
	}
	return false
}

func tarNames(t *testing.T, path string) []string {
	t.Helper()
	var names []string
	walkTar(t, path, func(h *tar.Header, _ []byte) { names = append(names, h.Name) })
	return names
}

func tarLink(t *testing.T, path, name string) (target, content string) {
	t.Helper()
	walkTar(t, path, func(h *tar.Header, body []byte) {
		if strings.HasSuffix(h.Name, "/"+name) || h.Name == name {
			if h.Typeflag == tar.TypeSymlink {
				target = h.Linkname
			}
			content = string(body)
		}
	})
	return target, content
}

func walkTar(t *testing.T, path string, each func(*tar.Header, []byte)) {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	gz, err := gzip.NewReader(f)
	if err != nil {
		t.Fatalf("%s is not gzip: %v", path, err)
	}
	tr := tar.NewReader(gz)
	for {
		h, err := tr.Next()
		if err == io.EOF {
			return
		}
		if err != nil {
			t.Fatalf("%s is not a tar: %v", path, err)
		}
		body, _ := io.ReadAll(tr)
		each(h, body)
	}
}
