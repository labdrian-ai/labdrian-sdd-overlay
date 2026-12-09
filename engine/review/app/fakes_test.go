package app_test

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/review"
	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/review/app"
)

// The candidate the fakes answer for: two full commit names, the bytes of a diff and the two paths it
// changes. "HEAD~1" and "HEAD" are the revisions a person types for them.
const (
	baseSHA  = "1111111111111111111111111111111111111111"
	headSHA  = "2222222222222222222222222222222222222222"
	otherSHA = "3333333333333333333333333333333333333333"
	diffText = "diff --git a/a.go b/a.go\n"
)

var changedPaths = []string{"engine/guard.go", "engine/guard_test.go"}

// otherWriter is what the file of a writer that raced this one holds.
const otherWriter = "written by the other writer"

// fakeRepo is the repository the fake git locates: a linked worktree of a main checkout.
var fakeRepo = app.Repository{Root: "/work/wt/feature", Main: "/work/main", CommonDir: "/work/main/.git"}

// fakeGit is the Git port with canned answers. It records every call, in order, as "Name arg ..." so a
// test says which calls were made and which were not. A method named in fail returns that error.
// Worktree answers worktree to its first call; worktreeLater are the answers to its second and later calls,
// in order (a worktree that another process made in between), and worktree again once they run out.
type fakeGit struct {
	diff          []byte
	contextDiff   []byte // what ContextDiff answers
	paths         []string
	pathsOf       map[string][]string            // the paths Paths answers for a head that is a key, instead of paths
	parents       map[string]string              // the first parent of a commit; none for a commit that is not a key
	standing      app.Standing                   // what Standing answers
	messages      map[string]string              // the raw message of a commit; "" for a commit that is not a key
	trailers      map[string][]review.Trailer    // the trailers of a message; none for a message that is not a key
	deleted       []string                       // what DeletedOrRenamed answers
	removedLines  []review.ChangedLines          // what ChangedLines answers first
	addedLines    []review.ChangedLines          // what ChangedLines answers second
	modules       []string                       // what Modules answers
	mentions      map[string][]string            // the paths that mention a name; none for a name that is not a key
	mentionsAt    map[string]map[string][]string // like mentions, for a commit that is a key, instead of mentions
	treeFiles     map[string][]string            // the files of the tree of a commit; none for a commit that is not a key
	notCommit     map[string]bool                // the object names IsCommit says are not a commit; every other one is
	status        []string                       // what Status answers
	allParents    map[string][]string            // every parent of a commit; none for a commit that is not a key
	mergeBases    map[string][]string            // the merge bases of "<a> <b>"; none for a pair that is not a key
	trees         map[string]string              // the tree of a commit
	commitOf      map[string]string              // the commit Commit answers for a revision that is a key, before its own table
	worktrees     []review.Worktree              // what Worktrees answers
	merged        []string                       // what MergedBranches answers
	remotes       []string                       // what Remotes answers
	ancestors     map[string]bool                // whether IsAncestor says a head is an ancestor; false for a head that is not a key
	worktree      app.WorktreeState
	worktreeLater []worktreeAnswer
	fail          map[string]error
	calls         []string
}

// worktreeAnswer is one answer of Worktree: what is at the path, or why git could not say.
type worktreeAnswer struct {
	state app.WorktreeState
	err   error
}

func newFakeGit() *fakeGit {
	g := &fakeGit{
		diff: []byte(diffText), paths: changedPaths, parents: map[string]string{headSHA: baseSHA}, fail: map[string]error{},
		messages: map[string]string{}, trailers: map[string][]review.Trailer{},
	}
	g.declares(headSHA, "3") // the head carries the trailer `review exempt` and `review check` ask of a commit
	return g
}

// declares makes the message of commit end with the trailer "Risk: value", as git would parse it.
func (g *fakeGit) declares(commit, value string) {
	message := "subject of " + commit[:7] + "\n\nRisk: " + value
	g.messages[commit] = message
	g.trailers[message] = []review.Trailer{{Key: "Risk", Value: value}}
}

func (g *fakeGit) record(call string) { g.calls = append(g.calls, call) }

// count says how many calls were exactly call.
func (g *fakeGit) count(call string) int {
	n := 0
	for _, c := range g.calls {
		if c == call {
			n++
		}
	}
	return n
}

// called says how many calls began with prefix.
func (g *fakeGit) called(prefix string) int {
	n := 0
	for _, c := range g.calls {
		if strings.HasPrefix(c, prefix) {
			n++
		}
	}
	return n
}

func (g *fakeGit) Locate(dir string) (app.Repository, error) {
	g.record("Locate " + dir)
	if err := g.fail["Locate"]; err != nil {
		return app.Repository{}, err
	}
	return fakeRepo, nil
}

func (g *fakeGit) Commit(repo app.Repository, rev string) (string, error) {
	g.record("Commit " + rev)
	if err := g.fail["Commit "+rev]; err != nil {
		return "", err
	}
	if commit, ok := g.commitOf[rev]; ok {
		return commit, nil
	}
	switch rev {
	case "HEAD~1", baseSHA:
		return baseSHA, nil
	case "HEAD", headSHA:
		return headSHA, nil
	case otherSHA:
		return otherSHA, nil
	case thirdSHA:
		return thirdSHA, nil
	}
	return "", fmt.Errorf("fakeGit: unknown revision %q", rev)
}

func (g *fakeGit) Parent(repo app.Repository, commit string) (string, error) {
	g.record("Parent " + commit)
	if err := g.fail["Parent"]; err != nil {
		return "", err
	}
	return g.parents[commit], nil
}

func (g *fakeGit) Parents(repo app.Repository, commit string) ([]string, error) {
	g.record("Parents " + commit)
	if err := g.fail["Parents"]; err != nil {
		return nil, err
	}
	return g.allParents[commit], nil
}

func (g *fakeGit) MergeBases(repo app.Repository, a, b string) ([]string, error) {
	g.record("MergeBases " + a + " " + b)
	if err := g.fail["MergeBases"]; err != nil {
		return nil, err
	}
	return g.mergeBases[a+" "+b], nil
}

func (g *fakeGit) Tree(repo app.Repository, commit string) (string, error) {
	g.record("Tree " + commit)
	if err := g.fail["Tree"]; err != nil {
		return "", err
	}
	return g.trees[commit], nil
}

func (g *fakeGit) Diff(repo app.Repository, base, head string) ([]byte, error) {
	g.record("Diff " + base + " " + head)
	if err := g.fail["Diff"]; err != nil {
		return nil, err
	}
	return g.diff, nil
}

func (g *fakeGit) ContextDiff(repo app.Repository, base, head string) ([]byte, error) {
	g.record("ContextDiff " + base + " " + head)
	if err := g.fail["ContextDiff"]; err != nil {
		return nil, err
	}
	return g.contextDiff, nil
}

func (g *fakeGit) Paths(repo app.Repository, base, head string) ([]string, error) {
	g.record("Paths " + base + " " + head)
	if err := g.fail["Paths"]; err != nil {
		return nil, err
	}
	if own, ok := g.pathsOf[head]; ok {
		return own, nil
	}
	return g.paths, nil
}

func (g *fakeGit) Worktree(repo app.Repository, path string) (app.WorktreeState, error) {
	g.record("Worktree " + path)
	if err := g.fail["Worktree"]; err != nil {
		return app.WorktreeState{}, err
	}
	if later := g.count("Worktree "+path) - 2; later >= 0 && later < len(g.worktreeLater) {
		return g.worktreeLater[later].state, g.worktreeLater[later].err
	}
	return g.worktree, nil
}

func (g *fakeGit) AddWorktree(repo app.Repository, path, head string) error {
	g.record("AddWorktree " + path + " " + head)
	return g.fail["AddWorktree"]
}

func (g *fakeGit) Standing(repo app.Repository) (app.Standing, error) {
	g.record("Standing")
	if err := g.fail["Standing"]; err != nil {
		return app.Standing{}, err
	}
	return g.standing, nil
}

func (g *fakeGit) Message(repo app.Repository, commit string) (string, error) {
	g.record("Message " + commit)
	if err := g.fail["Message"]; err != nil {
		return "", err
	}
	return g.messages[commit], nil
}

func (g *fakeGit) Trailers(repo app.Repository, message string) ([]review.Trailer, error) {
	g.record("Trailers")
	if err := g.fail["Trailers"]; err != nil {
		return nil, err
	}
	return g.trailers[message], nil
}

func (g *fakeGit) DeletedOrRenamed(repo app.Repository, base, head string) ([]string, error) {
	g.record("DeletedOrRenamed " + base + " " + head)
	if err := g.fail["DeletedOrRenamed"]; err != nil {
		return nil, err
	}
	return g.deleted, nil
}

func (g *fakeGit) ChangedLines(repo app.Repository, base, head string) ([]review.ChangedLines, []review.ChangedLines, error) {
	g.record("ChangedLines " + base + " " + head)
	if err := g.fail["ChangedLines"]; err != nil {
		return nil, nil, err
	}
	return g.removedLines, g.addedLines, nil
}

func (g *fakeGit) Modules(repo app.Repository, commit string) ([]string, error) {
	g.record("Modules " + commit)
	if err := g.fail["Modules"]; err != nil {
		return nil, err
	}
	return g.modules, nil
}

func (g *fakeGit) TreeFiles(repo app.Repository, commit string) ([]string, error) {
	g.record("TreeFiles " + commit)
	if err := g.fail["TreeFiles"]; err != nil {
		return nil, err
	}
	return g.treeFiles[commit], nil
}

func (g *fakeGit) Mentions(repo app.Repository, commit string, names []string) (map[string][]string, error) {
	g.record("Mentions " + commit + " " + strings.Join(names, ","))
	if err := g.fail["Mentions"]; err != nil {
		return nil, err
	}
	found := map[string][]string{}
	table := g.mentions
	if at, ok := g.mentionsAt[commit]; ok {
		table = at
	}
	for _, name := range names {
		if paths := table[name]; len(paths) > 0 {
			found[name] = paths
		}
	}
	return found, nil
}

func (g *fakeGit) IsCommit(repo app.Repository, name string) (bool, error) {
	g.record("IsCommit " + name)
	if err := g.fail["IsCommit"]; err != nil {
		return false, err
	}
	return !g.notCommit[name], nil
}

func (g *fakeGit) Worktrees(repo app.Repository) ([]review.Worktree, error) {
	g.record("Worktrees")
	if err := g.fail["Worktrees"]; err != nil {
		return nil, err
	}
	return g.worktrees, nil
}

func (g *fakeGit) MergedBranches(repo app.Repository, into string) ([]string, error) {
	g.record("MergedBranches " + into)
	if err := g.fail["MergedBranches"]; err != nil {
		return nil, err
	}
	return g.merged, nil
}

func (g *fakeGit) IsAncestor(repo app.Repository, a, b string) (bool, error) {
	g.record("IsAncestor " + a + " " + b)
	if err := g.fail["IsAncestor"]; err != nil {
		return false, err
	}
	return g.ancestors[a], nil
}

func (g *fakeGit) Remotes(repo app.Repository) ([]string, error) {
	g.record("Remotes")
	if err := g.fail["Remotes"]; err != nil {
		return nil, err
	}
	return g.remotes, nil
}

func (g *fakeGit) Status(repo app.Repository) ([]string, error) {
	g.record("Status")
	if err := g.fail["Status"]; err != nil {
		return nil, err
	}
	return g.status, nil
}

func (g *fakeGit) Archive(repo app.Repository, commit, dir string) error {
	g.record("Archive " + commit + " " + dir)
	return g.fail["Archive"]
}

// fakeAnalyzers is the Analyzers port with canned output. Every call is recorded as "Tool root module args"; the
// output of a call is out[call], and a call named in fail returns that error.
type fakeAnalyzers struct {
	out   map[string][]string
	fail  map[string]error
	calls []string
}

func newFakeAnalyzers() *fakeAnalyzers {
	return &fakeAnalyzers{out: map[string][]string{}, fail: map[string]error{}}
}

func (a *fakeAnalyzers) answer(tool, call string) ([]string, error) {
	a.calls = append(a.calls, call)
	if err := a.fail[tool]; err != nil {
		return nil, err
	}
	return a.out[call], nil
}

func (a *fakeAnalyzers) Deadcode(root, module string) ([]string, error) {
	return a.answer("Deadcode", "Deadcode "+root+" "+module)
}

func (a *fakeAnalyzers) Staticcheck(root, module string, packages []string) ([]string, error) {
	return a.answer("Staticcheck", "Staticcheck "+root+" "+module+" "+strings.Join(packages, ","))
}

func (a *fakeAnalyzers) Errcheck(root, module string, packages []string) ([]string, error) {
	return a.answer("Errcheck", "Errcheck "+root+" "+module+" "+strings.Join(packages, ","))
}

func (a *fakeAnalyzers) Nilerr(root, module string, packages []string) ([]string, error) {
	return a.answer("Nilerr", "Nilerr "+root+" "+module+" "+strings.Join(packages, ","))
}

func (a *fakeAnalyzers) Tidy(root, module string) ([]string, error) {
	return a.answer("Tidy", "Tidy "+root+" "+module)
}

func (a *fakeAnalyzers) Shellcheck(root string, files []string) ([]string, error) {
	return a.answer("Shellcheck", "Shellcheck "+root+" "+strings.Join(files, ","))
}

// fakeCopies is the Copies port: the lock of the sweep and the two directories the copies are made in, which are
// /state/base and /state/head.
type fakeCopies struct {
	fail  map[string]error
	calls []string
}

func newFakeCopies() *fakeCopies { return &fakeCopies{fail: map[string]error{}} }

func (c *fakeCopies) Lock(repo app.Repository) (func(), error) {
	c.calls = append(c.calls, "Lock "+repo.Main)
	if err := c.fail["Lock"]; err != nil {
		return nil, err
	}
	return func() { c.calls = append(c.calls, "Unlock") }, nil
}

func (c *fakeCopies) Reset(repo app.Repository, side string) (string, error) {
	c.calls = append(c.calls, "Reset "+side)
	if err := c.fail["Reset"]; err != nil {
		return "", err
	}
	return "/state/" + side, nil
}

// fakeResults is the Results port over a map: the names of a feature's directory and what was created.
// races is how many of the first Create calls find their name taken by another writer that got there a
// moment before: the fake stores that writer's file under the name, so the next listing shows it.
type fakeResults struct {
	files map[string]map[string][]byte // feature -> name -> content
	// kept says that the tree has odd/review-results, which makes it one that keeps features even with no result stored.
	kept  bool
	fail  map[string]error
	calls []string
	races int
	// unflushed, when set, is what Create returns after it stored the file: a store that published the
	// result but could not flush its directory.
	unflushed error
}

func newFakeResults() *fakeResults {
	return &fakeResults{files: map[string]map[string][]byte{}, fail: map[string]error{}}
}

func (r *fakeResults) put(feature, name string, data []byte) {
	if r.files[feature] == nil {
		r.files[feature] = map[string][]byte{}
	}
	r.files[feature][name] = data
}

// callsTo says how many calls began with prefix.
func (r *fakeResults) callsTo(prefix string) int {
	n := 0
	for _, c := range r.calls {
		if strings.HasPrefix(c, prefix) {
			n++
		}
	}
	return n
}

func (r *fakeResults) created() int { return r.callsTo("Create ") }

func (r *fakeResults) listed() int { return r.callsTo("Names ") }

// pauses records the waits a Service asks for instead of making them, so that no test sleeps.
type pauses struct{ asked []time.Duration }

func (p *pauses) sleep(d time.Duration) { p.asked = append(p.asked, d) }

// Path is where the fake keeps every file: one folder, the one the engine writes. It is no call a test counts.
func (r *fakeResults) Path(_, feature, name string) string {
	return review.ResultPath(feature, name)
}

func (r *fakeResults) Names(root, feature string) ([]string, error) {
	r.calls = append(r.calls, "Names "+root+" "+feature)
	if err := r.fail["Names"]; err != nil {
		return nil, err
	}
	var names []string
	for name := range r.files[feature] {
		names = append(names, name)
	}
	sort.Strings(names)
	return names, nil
}

func (r *fakeResults) Features(root string) (app.Features, error) {
	r.calls = append(r.calls, "Features "+root)
	if err := r.fail["Features"]; err != nil {
		return app.Features{}, err
	}
	features := app.Features{Tracked: r.kept || len(r.files) > 0}
	for name := range r.files {
		features.Names = append(features.Names, name)
	}
	sort.Strings(features.Names)
	return features, nil
}

func (r *fakeResults) Read(root, feature, name string) ([]byte, error) {
	r.calls = append(r.calls, "Read "+root+" "+feature+" "+name)
	if err := r.fail["Read"]; err != nil {
		return nil, err
	}
	if err := r.fail["Read "+name]; err != nil { // one file that cannot be read
		return nil, err
	}
	data, stored := r.files[feature][name]
	if !stored {
		return nil, app.ErrNotFound
	}
	return data, nil
}

func (r *fakeResults) Lock(root, feature string) (func(), error) {
	r.calls = append(r.calls, "Lock "+root+" "+feature)
	if err := r.fail["Lock"]; err != nil {
		return nil, err
	}
	return func() { r.calls = append(r.calls, "Unlock "+root+" "+feature) }, nil
}

func (r *fakeResults) Create(root, feature, name string, data []byte) error {
	r.calls = append(r.calls, "Create "+root+" "+feature+" "+name)
	if err := r.fail["Create"]; err != nil {
		return err
	}
	if r.races > 0 {
		r.races--
		r.put(feature, name, []byte(otherWriter))
		return app.ErrExists
	}
	if _, taken := r.files[feature][name]; taken {
		return app.ErrExists
	}
	r.put(feature, name, data)
	return r.unflushed
}

// candidateOf is the candidate the fake git gives, as the domain binds it.
func candidateOf(t *testing.T, g *fakeGit) review.Candidate {
	t.Helper()
	c, err := review.NewCandidate(baseSHA, headSHA, g.diff, g.paths)
	if err != nil {
		t.Fatalf("setup: NewCandidate() error = %v", err)
	}
	return c
}

// replyFor is a reply of a reviewer that inspected every path of c and found nothing, echoing the
// candidate it was given.
func replyFor(t *testing.T, c review.Candidate) []byte {
	t.Helper()
	return replyWith(t, c.Base, c.Head, c.DiffSHA256, "completed", c.Paths)
}

// replyWith is a clean reply that echoes the given values and lists the given paths.
func replyWith(t *testing.T, base, head, digest, status string, paths []string) []byte {
	t.Helper()
	reply := map[string]any{
		"candidate":  map[string]string{"base": base, "head": head, "diff_sha256": digest},
		"inspection": map[string]any{"status": status, "paths": paths, "reason": ""},
		"findings":   []any{},
		"evidence":   []string{"read every changed path"},
	}
	data, err := json.Marshal(reply)
	if err != nil {
		t.Fatalf("setup: %v", err)
	}
	return data
}

// storedWithoutRows is the stored file of a clean result of c with its rows member taken out: the shape of a result
// stored before the rows were recorded.
func storedWithoutRows(t *testing.T, c review.Candidate) []byte {
	t.Helper()
	file, err := review.EncodeResult(c, []string{"default"}, replyFor(t, c))
	if err != nil {
		t.Fatalf("setup: %v", err)
	}
	var members map[string]json.RawMessage
	if err := json.Unmarshal(file, &members); err != nil {
		t.Fatalf("setup: %v", err)
	}
	delete(members, "rows")
	out, err := json.Marshal(members)
	if err != nil {
		t.Fatalf("setup: %v", err)
	}
	return out
}

// sweptFor stores a sweep record of the commits from base to head, number n, in a feature, with the given T3 findings
// (none for a clean sweep), and returns its name.
func sweptFor(t *testing.T, store *fakeResults, feature, base, head string, n int, t3 ...string) string {
	t.Helper()
	c := candidateFor(t, base, head)
	file, err := review.EncodeSweep(c, review.SweepFindings{T3: t3})
	if err != nil {
		t.Fatalf("setup: %v", err)
	}
	name := review.SweepName(c, n)
	store.put(feature, name, file)
	return name
}

// sweptBranch stores a clean sweep record of each commit of the branch of branchWorld, in the feature own-rdd.
func sweptBranch(t *testing.T, store *fakeResults) {
	t.Helper()
	sweptFor(t, store, "own-rdd", baseSHA, headSHA, 1)
	sweptFor(t, store, "own-rdd", headSHA, otherSHA, 1)
}

// sha256Of is the SHA-256 of data, written without the code under test.
func sha256Of(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

// newFakeGitNone is newFakeGit whose head declares Risk: none, the one commit `review exempt` accepts.
func newFakeGitNone() *fakeGit {
	g := newFakeGit()
	g.declares(headSHA, "none")
	return g
}
