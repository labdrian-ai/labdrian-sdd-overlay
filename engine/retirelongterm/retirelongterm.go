// Package retirelongterm is the migration that takes longterm-mem off an existing installation
// (remove-longterm-mem-6): it archives the vaults and the module's state, removes the MCP entry and the
// SessionEnd sync hook it can prove were registered by this product, removes its binary, and moves away the
// deployed copies of the skill that went with it (remove-longterm-mem-20).
//
// It never deletes data. A vault is copied into a tar.gz and left where it is; the registry, the module's
// state directory and its registration record are moved under <data dir>/archive/longterm-mem/, never over
// a file that is already there; the two files it edits are copied there first, and a deployed copy of the
// skill is removed only once the archive holds the same bytes. The one thing it removes outright is the
// binary, which is a build product. It reads no environment: every path is handed in, so a test runs it on a
// temporary home.
//
// Run is idempotent: a second run finds nothing to do, and a run that stops at a failure can be run again.
// The order is the order of risk: what preserves data comes first (the archives, then the move of the
// registry and the state), then the two edits of the owner's files, then the binary, which the MCP entry names,
// so a stop at any step leaves an installation that still works. The copies of the skill come last: nothing
// else depends on them, so they cannot keep another step from running.
package retirelongterm

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/atomicfile"
	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/settings/settingsfile"
)

// retiredCopies are the files apply deployed under the Claude Code home for the skill that went with
// longterm-mem. apply copies and never removes, so an installation keeps them.
var retiredCopies = []string{
	filepath.Join("skills", "knowledge-ingestion", "SKILL.md"),
	filepath.Join("skills", "_shared", "ingested-observation-contract.md"),
}

// ErrArchiveHasIt is returned (wrapped) when something is to be moved into the archive where a file of that
// name is already: the archive is never written over.
var ErrArchiveHasIt = errors.New("the archive already has a file of that name")

// ErrArchiveMismatch is returned (wrapped) when an archive of a vault exists and its bytes are not the ones
// the manifest recorded for it.
var ErrArchiveMismatch = errors.New("an archive exists and does not match its manifest")

const (
	binaryName       = "longterm-mem"
	stateDirName     = "longterm-mem"
	mcpServerName    = "longterm-mem"
	syncMarker       = "sync-trigger --event session-end"
	registryFile     = "vaults.json"
	registrationFile = "longterm-mem-registration.json"
	lockFile         = ".installed-targets.flock"
	manifestVersion  = 1
)

// Paths are the places the migration works in, all absolute and handed in.
type Paths struct {
	// Home is the home directory of the owner: ~/.claude.json lives in it, and a vault path may start with ~.
	Home string
	// DataDir is ~/.trysm, where the registry, the state directory and the binary are, and where the archive is made.
	DataDir string
	// FormerDataDir is the directory DataDir was called before the rename: an MCP entry registered then
	// names the binary under it. It may be empty, or a link to DataDir.
	FormerDataDir string
	// Settings is the settings.json of the Claude Code home, which holds the hook entries.
	Settings string
}

// Report says what a run did, or with a dry run what it would do.
type Report struct {
	// VaultsArchived are the projects whose vault has an archive after the run.
	VaultsArchived []string
	// VaultsMissing are the projects whose vault directory is not there to archive.
	VaultsMissing []string
	// StateMoved are the paths moved into the archive (the registry, the state directory, the records).
	StateMoved []string
	// MCPEntryRemoved says the entry of ~/.claude.json was removed.
	MCPEntryRemoved bool
	// MCPEntryKept says why an entry named longterm-mem stays: it is not exactly the one this product registered.
	MCPEntryKept string
	// HookEntriesRemoved counts the sync hook commands removed from settings.json.
	HookEntriesRemoved int
	// BinaryRemoved says a binary was removed.
	BinaryRemoved bool
	// Lines are the words a person reads, one for each thing done, kept or found.
	Lines []string

	changes int
}

// NothingToDo is true when the run found nothing to change.
func (r Report) NothingToDo() bool { return r.changes == 0 }

type runner struct {
	p      Paths
	dryRun bool
	r      Report
	// keep are the files that the command of an MCP entry that stays reaches.
	keep []string
	// unresolved is the command of an entry that stays when it names longterm-mem by a path that is not absolute.
	unresolved string
}

// Run is the migration. With dryRun it changes nothing and reports what it would do.
func Run(p Paths, dryRun bool) (Report, error) {
	if !filepath.IsAbs(p.Home) || !filepath.IsAbs(p.DataDir) {
		return Report{}, fmt.Errorf("retirelongterm: the home and the data directory must be absolute paths (got %q and %q)", p.Home, p.DataDir)
	}
	run := &runner{p: p, dryRun: dryRun}
	steps := []func() error{run.archiveVaults, run.moveState, run.removeMCPEntry, run.removeSyncHooks, run.removeBinary, run.moveRetiredCopies}
	for _, step := range steps {
		if err := step(); err != nil {
			return run.r, err
		}
	}
	if run.r.NothingToDo() {
		if run.r.MCPEntryKept != "" {
			run.say("nothing was changed: the entry that stays is said above")
		} else {
			run.say("nothing to do: longterm-mem is not on this installation")
		}
	}
	return run.r, nil
}

func (run *runner) say(format string, args ...any) {
	run.r.Lines = append(run.r.Lines, fmt.Sprintf(format, args...))
}

// did counts one change, and says it as a thing done, or with a dry run as a thing that would be done.
func (run *runner) did(done, would string, args ...any) {
	run.r.changes++
	if run.dryRun {
		run.say("would "+would, args...)
		return
	}
	run.say(done, args...)
}

func (run *runner) archiveDir() string {
	return filepath.Join(run.p.DataDir, "archive", "longterm-mem")
}

// --- the vaults ---

type registryDocument struct {
	Vaults map[string]struct {
		Path string `json:"path"`
	} `json:"vaults"`
}

type manifestVault struct {
	Project string `json:"project"`
	Path    string `json:"path"`
	Archive string `json:"archive"`
	Bytes   int64  `json:"bytes"`
	SHA256  string `json:"sha256"`
}

type manifest struct {
	Version int             `json:"version"`
	Vaults  []manifestVault `json:"vaults"`
}

func (run *runner) archiveVaults() error {
	registry := filepath.Join(run.p.DataDir, registryFile)
	data, err := os.ReadFile(registry)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("retirelongterm: read %s: %w", registry, err)
	}
	var doc registryDocument
	if err := json.Unmarshal(data, &doc); err != nil {
		return fmt.Errorf("retirelongterm: %s is not a vault registry: %w (nothing was changed; the vaults it names would be lost track of)", registry, err)
	}
	projects := make([]string, 0, len(doc.Vaults))
	for project := range doc.Vaults {
		projects = append(projects, project)
	}
	sort.Strings(projects)
	for _, project := range projects {
		if err := run.archiveVault(project, run.expand(doc.Vaults[project].Path)); err != nil {
			return err
		}
	}
	return nil
}

// expand turns a vault path as the registry wrote it into an absolute one: a leading ~ is the home.
func (run *runner) expand(path string) string {
	switch {
	case path == "~":
		return run.p.Home
	case strings.HasPrefix(path, "~/"):
		return filepath.Join(run.p.Home, path[2:])
	}
	return path
}

func (run *runner) archiveVault(project, path string) error {
	if !filepath.IsAbs(path) {
		run.r.VaultsMissing = append(run.r.VaultsMissing, project)
		run.say("vault of %s: %q is not an absolute path, so there is nothing to archive", project, path)
		return nil
	}
	info, err := os.Stat(path)
	if errors.Is(err, fs.ErrNotExist) || (err == nil && !info.IsDir()) {
		run.r.VaultsMissing = append(run.r.VaultsMissing, project)
		run.say("vault of %s: %s is not a directory, so there is nothing to archive", project, path)
		return nil
	}
	if err != nil {
		return fmt.Errorf("retirelongterm: vault of %s: %w", project, err)
	}
	root, err := filepath.EvalSymlinks(path)
	if err != nil {
		return fmt.Errorf("retirelongterm: vault of %s: %w", project, err)
	}
	if rel, err := filepath.Rel(root, resolveExisting(run.archiveDir())); err == nil && !strings.HasPrefix(rel, "..") {
		return fmt.Errorf("retirelongterm: the vault of %s (%s) holds the archive directory %s, so it cannot be archived into itself", project, path, run.archiveDir())
	}

	name := archiveName(project, path)
	current, err := run.readManifest()
	if err != nil {
		return err
	}
	final := filepath.Join(run.archiveDir(), "vaults", name)
	if recorded, ok := current.find(project, path); ok {
		if err := verifyArchive(final, recorded); err != nil {
			return err
		}
		run.r.VaultsArchived = append(run.r.VaultsArchived, project)
		return nil
	}
	if _, err := os.Lstat(final); err == nil {
		// A file of the name of this archive that the manifest does not record is what a run that stopped between the link
		// of the archive and the write of the manifest leaves. Nothing says what it holds, so it is kept under another
		// name, never read as the archive and never written over, and the vault is archived again.
		aside, err := asideName(final)
		if err != nil {
			return fmt.Errorf("retirelongterm: %w", err)
		}
		run.did("set aside %s, which the manifest has no entry for, as %s", "set aside %s, which the manifest has no entry for, as %s", final, aside)
		if !run.dryRun {
			if err := os.Rename(final, aside); err != nil {
				return fmt.Errorf("retirelongterm: set aside %s: %w", final, err)
			}
		}
	}

	run.did("archived the vault of %s: %s -> %s (the vault itself stays where it is)", "archive the vault of %s: %s -> %s (the vault itself stays where it is)", project, path, final)
	run.r.VaultsArchived = append(run.r.VaultsArchived, project)
	if run.dryRun {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(final), 0o755); err != nil {
		return fmt.Errorf("retirelongterm: %w", err)
	}
	size, sum, err := writeArchive(final, root, filepath.Base(path))
	if err != nil {
		return fmt.Errorf("retirelongterm: archive the vault of %s: %w", project, err)
	}
	current.upsert(manifestVault{Project: project, Path: path, Archive: filepath.Join("vaults", name), Bytes: size, SHA256: sum})
	return run.writeManifest(current)
}

// maxAside is how many names asideName tries: a directory holding that many files set aside from one archive is
// not one this run can make sense of.
const maxAside = 1000

// asideName is the first name of the form <file>.unrecorded-<n> that nothing has. A name it cannot try, for a reason
// other than there being nothing there, stops it with that reason.
func asideName(file string) (string, error) {
	for n := 1; n <= maxAside; n++ {
		name := fmt.Sprintf("%s.unrecorded-%d", file, n)
		_, err := os.Lstat(name)
		if errors.Is(err, fs.ErrNotExist) {
			return name, nil
		}
		if err != nil {
			return "", fmt.Errorf("look for a name to set %s aside: %w", file, err)
		}
	}
	return "", fmt.Errorf("%s has %d files set aside already; move them away and run this again", file, maxAside)
}

// resolveExisting is path with the links of the part of it that exists followed: the directory the archive will be
// made in is not there yet on a first run, and a link on the way to it still decides where it lands.
func resolveExisting(path string) string {
	rest := ""
	for current := path; ; current = filepath.Dir(current) {
		if real, err := filepath.EvalSymlinks(current); err == nil {
			return filepath.Join(real, rest)
		}
		if parent := filepath.Dir(current); parent == current {
			return path
		}
		rest = filepath.Join(filepath.Base(current), rest)
	}
}

func archiveName(project, path string) string {
	safe := strings.Map(func(r rune) rune {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '.', r == '_', r == '-':
			return r
		}
		return '_'
	}, project)
	if len(safe) > 80 {
		safe = safe[:80]
	}
	if safe == "" {
		safe = "vault"
	}
	// Two projects can read the same once made safe and name the same vault: the project is in the hash, so each has its own file.
	sum := sha256.Sum256([]byte(project + "\x00" + path))
	return safe + "-" + hex.EncodeToString(sum[:4]) + ".tar.gz"
}

// writeArchive writes the tar.gz of the directory root to final, through a temporary file, never over a file.
// Links inside the vault are stored as links and never followed; a file that is neither a regular file, a
// directory nor a link (a socket, a pipe) is left out.
func writeArchive(final, root, top string) (size int64, sum string, err error) {
	tmp, err := os.CreateTemp(filepath.Dir(final), ".archive-*.tmp")
	if err != nil {
		return 0, "", err
	}
	defer func() {
		if err != nil {
			_ = tmp.Close()
			_ = os.Remove(tmp.Name())
		}
	}()
	hash := sha256.New()
	counter := &countingWriter{w: io.MultiWriter(tmp, hash)}
	gz := gzip.NewWriter(counter)
	tw := tar.NewWriter(gz)
	walkErr := filepath.WalkDir(root, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		link := ""
		switch {
		case info.Mode()&fs.ModeSymlink != 0:
			if link, err = os.Readlink(path); err != nil {
				return err
			}
		case !info.Mode().IsRegular() && !info.IsDir():
			return nil
		}
		header, err := tar.FileInfoHeader(info, link)
		if err != nil {
			return err
		}
		header.Name = filepath.ToSlash(filepath.Join(top, rel))
		if info.IsDir() {
			header.Name += "/"
		}
		if err := tw.WriteHeader(header); err != nil {
			return err
		}
		if !info.Mode().IsRegular() {
			return nil
		}
		f, err := os.Open(path)
		if err != nil {
			return err
		}
		_, err = io.CopyN(tw, f, header.Size)
		_ = f.Close() // a read-only handle: its close says nothing the copy did not
		return err
	})
	if walkErr != nil {
		return 0, "", walkErr
	}
	if err = tw.Close(); err != nil {
		return 0, "", err
	}
	if err = gz.Close(); err != nil {
		return 0, "", err
	}
	if err = tmp.Sync(); err != nil {
		return 0, "", err
	}
	if err = tmp.Close(); err != nil {
		return 0, "", err
	}
	// A hard link refuses a name that is taken, so an archive is never written over.
	if err = os.Link(tmp.Name(), final); err != nil {
		return 0, "", err
	}
	_ = os.Remove(tmp.Name())
	return counter.n, hex.EncodeToString(hash.Sum(nil)), nil
}

type countingWriter struct {
	w io.Writer
	n int64
}

func (c *countingWriter) Write(p []byte) (int, error) {
	n, err := c.w.Write(p)
	c.n += int64(n)
	return n, err
}

// verifyArchive holds an archive that exists to what the manifest recorded for it.
func verifyArchive(path string, recorded manifestVault) error {
	f, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("retirelongterm: %w: the manifest records %s and it cannot be read: %v", ErrArchiveMismatch, path, err)
	}
	defer func() { _ = f.Close() }()
	hash := sha256.New()
	size, err := io.Copy(hash, f)
	if err != nil {
		return fmt.Errorf("retirelongterm: %w: the manifest records %s and it cannot be read: %v", ErrArchiveMismatch, path, err)
	}
	if sum := hex.EncodeToString(hash.Sum(nil)); size != recorded.Bytes || sum != recorded.SHA256 {
		return fmt.Errorf("retirelongterm: %w: %s holds %d bytes and the manifest says %d with sha256 %s; it is left as it is", ErrArchiveMismatch, path, size, recorded.Bytes, recorded.SHA256)
	}
	return nil
}

func (run *runner) manifestPath() string { return filepath.Join(run.archiveDir(), "MANIFEST.json") }

func (run *runner) readManifest() (*manifest, error) {
	data, err := os.ReadFile(run.manifestPath())
	if errors.Is(err, fs.ErrNotExist) {
		return &manifest{Version: manifestVersion}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("retirelongterm: %w", err)
	}
	var m manifest
	if err := json.Unmarshal(data, &m); err != nil {
		return nil, fmt.Errorf("retirelongterm: %s is not a manifest: %w", run.manifestPath(), err)
	}
	return &m, nil
}

func (run *runner) writeManifest(m *manifest) error {
	sort.Slice(m.Vaults, func(i, j int) bool { return m.Vaults[i].Project < m.Vaults[j].Project })
	data, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	return atomicfile.WriteFile(run.manifestPath(), append(data, '\n'), atomicfile.Options{Perm: 0o600, Sync: true})
}

func (m *manifest) find(project, path string) (manifestVault, bool) {
	for _, v := range m.Vaults {
		if v.Project == project && v.Path == path {
			return v, true
		}
	}
	return manifestVault{}, false
}

func (m *manifest) upsert(v manifestVault) {
	for i := range m.Vaults {
		if m.Vaults[i].Project == v.Project && m.Vaults[i].Path == v.Path {
			m.Vaults[i] = v
			return
		}
	}
	m.Vaults = append(m.Vaults, v)
}

// --- the registry and the state ---

// moveState moves what longterm-mem kept under the data directory into <archive>/state/, each under its own
// name. Every destination is checked before anything is moved.
func (run *runner) moveState() error {
	var items []string
	for _, name := range []string{registryFile, stateDirName, registrationFile, lockFile} {
		if _, err := os.Lstat(filepath.Join(run.p.DataDir, name)); err == nil {
			items = append(items, name)
		}
	}
	state := filepath.Join(run.archiveDir(), "state")
	for _, name := range items {
		if _, err := os.Lstat(filepath.Join(state, name)); err == nil {
			return fmt.Errorf("retirelongterm: %w: %s (nothing was moved)", ErrArchiveHasIt, filepath.Join(state, name))
		}
	}
	for _, name := range items {
		from, to := filepath.Join(run.p.DataDir, name), filepath.Join(state, name)
		run.did("moved %s -> %s", "move %s -> %s", from, to)
		run.r.StateMoved = append(run.r.StateMoved, from)
		if run.dryRun {
			continue
		}
		if err := os.MkdirAll(state, 0o755); err != nil {
			return fmt.Errorf("retirelongterm: %w", err)
		}
		if err := os.Rename(from, to); err != nil {
			return fmt.Errorf("retirelongterm: move %s: %w", from, err)
		}
	}
	return nil
}

// --- the MCP entry ---

// beforeClaudeJSONWrite runs between the last read of ~/.claude.json and its replacement. It does nothing; a
// test sets it to be the other writer that the guard below is for.
var beforeClaudeJSONWrite = func() {}

func (run *runner) removeMCPEntry() error {
	path := filepath.Join(run.p.Home, ".claude.json")
	raw, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("retirelongterm: read %s: %w", path, err)
	}
	var doc map[string]json.RawMessage
	if err := json.Unmarshal(raw, &doc); err != nil {
		return fmt.Errorf("retirelongterm: %s is not a JSON object, and is left as it is: %w", path, err)
	}
	rawServers, ok := doc["mcpServers"]
	if !ok {
		return nil
	}
	var servers map[string]json.RawMessage
	if err := json.Unmarshal(rawServers, &servers); err != nil {
		run.say("the mcpServers of %s is not an object, so it is left as it is: %v", path, err)
		return nil
	}
	entry, ok := servers[mcpServerName]
	if !ok {
		return nil
	}
	// The splice is made before anything is said or written, so that a dry run takes the decision a real run takes, and
	// before the entry is judged, so that a key written twice stops the run whichever of the two is ours.
	edited, err := removeMember(raw, "mcpServers", mcpServerName)
	if err != nil {
		return fmt.Errorf("retirelongterm: %s: %w", path, err)
	}
	if reason := run.notOurs(entry); reason != "" {
		run.r.MCPEntryKept = reason
		run.say("the %s entry of %s stays: %s", mcpServerName, path, reason)
		run.keepTheBinaryItNames(entry)
		return nil
	}
	run.did("removed the %s entry of %s", "remove the %s entry of %s", mcpServerName, path)
	run.r.MCPEntryRemoved = true
	if run.dryRun {
		return nil
	}
	if err := run.backUp(path, raw, "claude.json"); err != nil {
		return err
	}
	// Claude Code rewrites this file while it runs. A change made since the read above is not written over: the
	// file is read again, and a run that finds it different stops, with the binary the entry names still there.
	beforeClaudeJSONWrite()
	again, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("retirelongterm: %s could not be read again before it was written, and was not written over: %w; close Claude Code and run this again", path, err)
	}
	if !bytes.Equal(again, raw) {
		return fmt.Errorf("retirelongterm: %s changed while this run was editing it, and was not written over; close Claude Code and run it again", path)
	}
	if err := writeKeepingMode(path, edited); err != nil {
		return err
	}
	run.say("Claude Code rewrites %s while it runs: if it was open and the entry comes back, close it and run this again", path)
	return nil
}

// keepTheBinaryItNames records the program the entry that stays runs, so that removeBinary does not remove that file: it
// compares files, not spellings, so a command written with a .. or through a link is still the binary it reaches. A command
// that is not an absolute path is looked up on a PATH, or in a directory, that this run does not know: when it names
// longterm-mem it may be this product's binary, and it is kept (run.unresolved says so), because a build product that
// stays does less harm than one that an entry still runs and is gone. Any other command keeps nothing.
func (run *runner) keepTheBinaryItNames(entry json.RawMessage) {
	var fields struct {
		Command string `json:"command"`
	}
	if json.Unmarshal(entry, &fields) != nil || fields.Command == "" {
		return
	}
	if !filepath.IsAbs(fields.Command) {
		if filepath.Base(fields.Command) == binaryName && run.unresolved == "" {
			run.unresolved = fields.Command
		}
		return
	}
	run.keep = append(run.keep, fields.Command)
}

// notOurs says why an entry is not the one this product registered, or is empty when it is: exactly
// {"type": "stdio", "command": <the binary under the data directory or its former name>, "args": ["mcp"]}.
func (run *runner) notOurs(entry json.RawMessage) string {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(entry, &fields); err != nil || fields == nil {
		return "it is not an object"
	}
	var typ, command string
	var args []string
	if len(fields) != 3 || json.Unmarshal(fields["type"], &typ) != nil || json.Unmarshal(fields["command"], &command) != nil || json.Unmarshal(fields["args"], &args) != nil {
		return "it is not exactly the entry longterm-mem registered (type, command and args)"
	}
	if typ != "stdio" || len(args) != 1 || args[0] != "mcp" {
		return "it is not exactly the entry longterm-mem registered (stdio, args mcp)"
	}
	for _, dir := range []string{run.p.DataDir, run.p.FormerDataDir} {
		if dir != "" && command == filepath.Join(dir, "bin", binaryName) {
			return ""
		}
	}
	return fmt.Sprintf("its command is %s, not the binary this product installed", command)
}

// removeMember returns raw without the member memberKey of the object containerKey, its key, value and the one comma its
// removal leaves dangling, and every other byte as it was.
func removeMember(raw []byte, containerKey, memberKey string) ([]byte, error) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	if tok, err := dec.Token(); err != nil || tok != json.Delim('{') {
		return nil, errors.New("the document is not a JSON object")
	}
	// The whole document is read, so that a key written twice is seen: the check of the entry reads the last one
	// (encoding/json) and a splice at the first would cut another entry than the one that was checked.
	containers, matches := 0, 0
	var start, end int
	for dec.More() {
		tok, err := dec.Token()
		if err != nil {
			return nil, err
		}
		key, _ := tok.(string)
		if key != containerKey {
			if _, err := skipValue(dec); err != nil {
				return nil, err
			}
			continue
		}
		containers++
		if open, err := dec.Token(); err != nil || open != json.Delim('{') {
			return nil, fmt.Errorf("%q is not an object", containerKey)
		}
		for dec.More() {
			memberStart := dec.InputOffset()
			tok, err := dec.Token()
			if err != nil {
				return nil, err
			}
			memberEnd, err := skipValue(dec)
			if err != nil {
				return nil, err
			}
			if name, _ := tok.(string); name == memberKey {
				matches++
				start = int(memberStart) + bytes.IndexByte(raw[memberStart:], '"')
				end = int(memberEnd)
			}
		}
		if _, err := dec.Token(); err != nil { // the brace that closes the container
			return nil, err
		}
	}
	switch {
	case containers > 1:
		return nil, fmt.Errorf("%q is written twice in the document, so the entry to remove is ambiguous; remove the one that is not ours by hand and run this again", containerKey)
	case matches > 1:
		return nil, fmt.Errorf("member %q of %q is written twice, so the entry to remove is ambiguous; remove the one that is not ours by hand and run this again", memberKey, containerKey)
	case matches == 0:
		return nil, fmt.Errorf("member %q of %q not found", memberKey, containerKey)
	}
	return spliceOut(raw, start, end), nil
}

// skipValue consumes one JSON value and returns the offset after its last byte.
func skipValue(dec *json.Decoder) (int64, error) {
	tok, err := dec.Token()
	if err != nil {
		return 0, err
	}
	depth := 0
	if d, ok := tok.(json.Delim); ok && (d == '{' || d == '[') {
		depth = 1
	}
	for depth > 0 {
		tok, err := dec.Token()
		if err != nil {
			return 0, err
		}
		if d, ok := tok.(json.Delim); ok {
			switch d {
			case '{', '[':
				depth++
			case '}', ']':
				depth--
			}
		}
	}
	return dec.InputOffset(), nil
}

// spliceOut cuts the member at [start, end): the comma that follows it when there is one, else the comma
// before it, and the white space on the side the cut closes.
func spliceOut(raw []byte, start, end int) []byte {
	isSpace := func(b byte) bool { return b == ' ' || b == '\t' || b == '\n' || b == '\r' }
	forward := end
	for forward < len(raw) && isSpace(raw[forward]) {
		forward++
	}
	trailing := forward < len(raw) && raw[forward] == ','
	if trailing {
		end = forward + 1
	}
	back := start
	for back > 0 && isSpace(raw[back-1]) {
		back--
	}
	if !trailing && back > 0 && raw[back-1] == ',' {
		back--
	}
	out := make([]byte, 0, len(raw))
	out = append(out, raw[:back]...)
	return append(out, raw[end:]...)
}

// backUp keeps the file as it was in <archive>/backups/<name>, unless a backup is there already: the first
// one is the original.
func (run *runner) backUp(path string, content []byte, name string) error {
	to := filepath.Join(run.archiveDir(), "backups", name)
	if _, err := os.Lstat(to); err == nil {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
		return fmt.Errorf("retirelongterm: %w", err)
	}
	mode := fs.FileMode(0o600)
	if info, err := os.Stat(path); err == nil {
		mode = info.Mode().Perm()
	}
	return atomicfile.WriteFile(to, content, atomicfile.Options{Perm: mode, Sync: true})
}

// writeKeepingMode replaces the file at path, or the file a link at path leads to, with the same permission bits.
func writeKeepingMode(path string, data []byte) error {
	target, err := filepath.EvalSymlinks(path)
	if err != nil {
		return fmt.Errorf("retirelongterm: %w", err)
	}
	info, err := os.Stat(target)
	if err != nil {
		return fmt.Errorf("retirelongterm: %w", err)
	}
	return atomicfile.WriteFile(target, data, atomicfile.Options{Perm: info.Mode().Perm(), Sync: true})
}

// --- the hook ---

func (run *runner) removeSyncHooks() error {
	if run.p.Settings == "" {
		return nil
	}
	file := settingsfile.File{Path: run.p.Settings}
	doc, found, err := file.Read()
	if err != nil {
		return fmt.Errorf("retirelongterm: %s: %w", run.p.Settings, err)
	}
	if !found || doc.Null() {
		return nil
	}
	original, _, err := file.Bytes()
	if err != nil {
		return fmt.Errorf("retirelongterm: %s: %w", run.p.Settings, err)
	}
	n := dropSyncHooks(doc.Root())
	if n == 0 {
		return nil
	}
	run.did("removed the SessionEnd sync hook from %s", "remove the SessionEnd sync hook from %s", run.p.Settings)
	run.r.HookEntriesRemoved = n
	if run.dryRun {
		return nil
	}
	if err := run.backUp(run.p.Settings, original, "settings.json"); err != nil {
		return err
	}
	if err := file.Write(doc); err != nil {
		return fmt.Errorf("retirelongterm: %s: %w", run.p.Settings, err)
	}
	return nil
}

// dropSyncHooks removes from hooks.SessionEnd every hook command that runs the sync-trigger, the entry it
// leaves empty, the list that leaves empty and the hooks object that leaves empty, and returns how many commands
// it removed. Every other hook stays.
func dropSyncHooks(root map[string]interface{}) int {
	hooks, _ := root["hooks"].(map[string]interface{})
	list, _ := hooks["SessionEnd"].([]interface{})
	removed := 0
	var kept []interface{}
	for _, item := range list {
		entry, ok := item.(map[string]interface{})
		inner, okInner := entry["hooks"].([]interface{})
		if !ok || !okInner {
			kept = append(kept, item)
			continue
		}
		var keptInner []interface{}
		for _, h := range inner {
			// A hook item that is not an object (null, a string) is somebody's, and stays.
			hook, _ := h.(map[string]interface{})
			command, _ := hook["command"].(string)
			if strings.Contains(command, syncMarker) {
				removed++
				continue
			}
			keptInner = append(keptInner, h)
		}
		if len(keptInner) == len(inner) {
			kept = append(kept, item)
			continue
		}
		if len(keptInner) > 0 {
			entry["hooks"] = keptInner
			kept = append(kept, entry)
		}
	}
	if removed == 0 {
		return 0
	}
	if len(kept) == 0 {
		delete(hooks, "SessionEnd")
	} else {
		hooks["SessionEnd"] = kept
	}
	if len(hooks) == 0 {
		delete(root, "hooks")
	}
	return removed
}

// --- the deployed copies of the skill ---

// moveRetiredCopies moves each of retiredCopies that names longterm-mem from the Claude Code home, which is the
// directory of settings.json, into <archive>/<same path>, and then removes the directory of the skill if that
// left it empty, or an earlier run that stopped did. _shared keeps the other contracts.
func (run *runner) moveRetiredCopies() error {
	if run.p.Settings == "" {
		return nil
	}
	claudeHome := filepath.Dir(run.p.Settings)
	moving := map[string]bool{}
	for _, rel := range retiredCopies {
		from := filepath.Join(claudeHome, rel)
		link, err := linkOnTheWay(claudeHome, filepath.Dir(rel))
		if err != nil {
			return err
		}
		if link != "" {
			if _, err := os.Lstat(from); err == nil {
				run.say("%s stays: it is reached through the link %s, so this run cannot tell whose directory it is in; move it by hand", from, link)
			}
			continue
		}
		moved, err := run.moveRetiredCopy(from, filepath.Join(run.archiveDir(), rel))
		if err != nil {
			return err
		}
		moving[from] = moved
	}
	return run.removeEmptySkillDir(claudeHome, moving)
}

// linkOnTheWay is the first component of rel under root that is a link, or "" when there is none. root itself
// may be a link: it is the home that was named.
func linkOnTheWay(root, rel string) (string, error) {
	path := root
	for _, part := range strings.Split(rel, string(filepath.Separator)) {
		path = filepath.Join(path, part)
		info, err := os.Lstat(path)
		if errors.Is(err, fs.ErrNotExist) {
			return "", nil
		}
		if err != nil {
			return "", fmt.Errorf("retirelongterm: %w", err)
		}
		if info.Mode()&fs.ModeSymlink != 0 {
			return path, nil
		}
	}
	return "", nil
}

// moveRetiredCopy writes the archived copy first and removes the deployed one after, so it works across file
// systems and a stop between the two loses nothing. A file of that name that does not name longterm-mem is not
// the one this product deployed, and stays. It says whether it moves the file, which with a dry run stays.
func (run *runner) moveRetiredCopy(from, to string) (bool, error) {
	info, err := os.Lstat(from)
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("retirelongterm: %w", err)
	}
	if !info.Mode().IsRegular() {
		run.say("%s stays: it is not a regular file, so it is not a copy apply made", from)
		return false, nil
	}
	content, err := os.ReadFile(from)
	if err != nil {
		return false, fmt.Errorf("retirelongterm: read %s: %w", from, err)
	}
	if !bytes.Contains(content, []byte(binaryName)) {
		run.say("%s stays: it does not name %s, so it is not the file this product deployed", from, binaryName)
		return false, nil
	}
	// What is at the archive's name is never written over: the same bytes in a regular file are a move that an
	// earlier run did not finish, and anything else, a link included, stops the run.
	held := false
	switch there, err := os.Lstat(to); {
	case errors.Is(err, fs.ErrNotExist):
	case err != nil:
		return false, fmt.Errorf("retirelongterm: %w", err)
	default:
		var archived []byte
		if there.Mode().IsRegular() {
			if archived, err = os.ReadFile(to); err != nil {
				return false, fmt.Errorf("retirelongterm: read %s: %w", to, err)
			}
		}
		if !there.Mode().IsRegular() || !bytes.Equal(archived, content) {
			return false, fmt.Errorf("retirelongterm: %w: %s (%s stays)", ErrArchiveHasIt, to, from)
		}
		held = true
	}
	run.did("moved %s -> %s", "move %s -> %s", from, to)
	if run.dryRun {
		return true, nil
	}
	if !held {
		if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
			return false, fmt.Errorf("retirelongterm: %w", err)
		}
		if err := atomicfile.WriteFile(to, content, atomicfile.Options{Perm: info.Mode().Perm(), Sync: true}); err != nil {
			return false, fmt.Errorf("retirelongterm: archive %s: %w", from, err)
		}
	}
	if err := os.Remove(from); err != nil {
		return false, fmt.Errorf("retirelongterm: %w", err)
	}
	return true, nil
}

// removeEmptySkillDir removes the directory of the retired skill when nothing is in it, or when a dry run
// would move the only thing there is. A link at that name, or on the way to it, stays.
func (run *runner) removeEmptySkillDir(claudeHome string, moving map[string]bool) error {
	skill := filepath.Join(claudeHome, retiredCopies[0])
	dir := filepath.Dir(skill)
	link, err := linkOnTheWay(claudeHome, filepath.Dir(retiredCopies[0]))
	if err != nil || link != "" {
		return err
	}
	entries, err := os.ReadDir(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("retirelongterm: %w", err)
	}
	onlyWhatGoes := run.dryRun && moving[skill] && len(entries) == 1 && entries[0].Name() == filepath.Base(skill)
	if len(entries) > 0 && !onlyWhatGoes {
		return nil
	}
	run.did("removed the empty directory %s", "remove the empty directory %s", dir)
	if run.dryRun {
		return nil
	}
	if err := os.Remove(dir); err != nil {
		return fmt.Errorf("retirelongterm: %w", err)
	}
	return nil
}

// --- the binary ---

func (run *runner) removeBinary() error {
	var seen []os.FileInfo // the files reached so far: the former directory may be a link to the data directory, which an earlier version left
	var kept []os.FileInfo
	for _, path := range run.keep {
		if info, err := os.Stat(path); err == nil {
			kept = append(kept, info)
		}
	}
	sameAsOneOf := func(info os.FileInfo, list []os.FileInfo) bool {
		for _, other := range list {
			if os.SameFile(info, other) {
				return true
			}
		}
		return false
	}
	for _, dir := range []string{run.p.DataDir, run.p.FormerDataDir} {
		if dir == "" {
			continue
		}
		path := filepath.Join(dir, "bin", binaryName)
		if _, err := os.Lstat(path); err != nil {
			continue
		}
		if run.unresolved != "" {
			run.say("the binary %s stays: an entry of ~/.claude.json that stays runs %q, which this run cannot resolve to a file", path, run.unresolved)
			continue
		}
		if info, err := os.Stat(path); err == nil {
			if sameAsOneOf(info, kept) {
				run.say("the binary %s stays: an entry of ~/.claude.json that stays still runs it", path)
				continue
			}
			if sameAsOneOf(info, seen) {
				continue
			}
			seen = append(seen, info)
		}
		run.did("removed %s", "remove %s", path)
		run.r.BinaryRemoved = true
		if run.dryRun {
			continue
		}
		if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return fmt.Errorf("retirelongterm: %w", err)
		}
	}
	return nil
}
