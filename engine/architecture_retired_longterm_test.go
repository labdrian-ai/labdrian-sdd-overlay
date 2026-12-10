package guard

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/overlaytest"
)

// longterm-mem is removed (remove-longterm-mem-1): nothing outside the lists below names it, so that no later
// change, such as a branch made before the removal, brings it back unseen. A name is read in the path of a
// file and in every line of it, after the two tokens that are not a mention of the module are taken out:
// the name of the work that removed it, which comments cite with a decision number, and the file that
// declares a repository's project identity, which repositories in the field hold (remove-longterm-mem-10).
var retiredLongterm = regexp.MustCompile(`(?i)long-?term-?mem|longterm`)

var longtermNotAMention = strings.NewReplacer("remove-longterm-mem", "", ".longterm-mem-project", "")

// longtermHistory is text that records what was, and keeps it (remove-longterm-mem-9). A key with a trailing
// slash covers a directory.
var longtermHistory = []string{
	"edd/",
	"odd/",
	"openspec/changes/archive/",
	"openspec/decisions/",
	"docs/architecture/",
	"docs/playbook/works/",
	"tools/review-bench/",
	"tools/archive-anchor-gate/",
	"tools/entry-contract-validator/",
	"CHANGELOG.md",
}

// longtermKept is what may still name it, each with its reason. A key that covers no mention fails the guard,
// so none is left behind. Tests and their recorded fixtures under engine/ and tui/ are read apart: they pin
// what was removed and the value that is still read.
var longtermKept = map[string]string{
	"engine/retirelongterm/":                     "the migration",
	"engine/cmd/retire_longterm_mem.go":          "the verb that runs the migration",
	"engine/cmd/dispatch.go":                     "the dispatch of that verb",
	"engine/cmd/usage.go":                        "the usage of that verb",
	"bin/lib/longterm_retirement.sh":             "the shell verb of the migration",
	"bin/lib/usage.sh":                           "the usage of the shell verb",
	"bin/trysm":                                  "the dispatch of the shell verb",
	"bin/labdrian-overlay":                       "the former path of that script, which dispatches the same verbs",
	"docs/reference.md":                          "the reference of the migration and of what stays readable",
	"docs/development.md":                        "points at the migration",
	"engine/memoryscope/memoryscope.go":          "the retired source still parses (remove-longterm-mem-5)",
	"engine/workflowprofile/workflowprofile.go":  "the retired source still parses (remove-longterm-mem-5)",
	"engine/workflowprofile/snapshot.go":         "the retired source still parses (remove-longterm-mem-5)",
	"engine/projection/gate.go":                  "says that no tool of the retired source is a read",
	"engine/projection/render.go":                "says why a recorded plan's retired source gets no project",
	"engine/capability/presence/doc.go":          "says what the retired source of a recorded plan answers",
	"engine/capability/declarations.go":          "cites the test that pins the retired tool",
	"engine/cmd/session_availability.go":         "says what the retired source of a recorded plan gets",
	"engine/hookwire/posttooluse.go":             "says that the retired tool is not recorded",
	"engine/settings/projection.go":              "says why an older install's entries are pruned",
}

// longtermTest reports whether path is a test of the engine or of the TUI, or a fixture one reads.
func longtermTest(path string) bool {
	if !strings.HasPrefix(path, "engine/") && !strings.HasPrefix(path, "tui/") {
		return false
	}
	return strings.HasSuffix(path, "_test.go") || strings.HasSuffix(path, "_test.sh") || strings.Contains(path, "/testdata/")
}

// longtermKeyOf is the key of keys that covers path.
func longtermKeyOf(path string, keys []string) (string, bool) {
	for _, key := range keys {
		if path == key || (strings.HasSuffix(key, "/") && strings.HasPrefix(path, key)) {
			return key, true
		}
	}
	return "", false
}

func namesLongterm(line string) bool {
	return retiredLongterm.MatchString(longtermNotAMention.Replace(line))
}

func TestNothingElseNamesTheRetiredLongtermMemory(t *testing.T) {
	root := overlaytest.RepoRoot(t)
	listed := overlaytest.Git(t, root, nil, "ls-files", "-z", "--cached", "--others", "--exclude-standard")
	var kept []string
	for key := range longtermKept {
		kept = append(kept, key)
	}
	covered := map[string]bool{}
	read := 0
	for _, path := range strings.Split(listed, "\x00") {
		if path == "" {
			continue
		}
		if _, history := longtermKeyOf(path, longtermHistory); history {
			continue
		}
		if longtermTest(path) {
			continue
		}
		data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(path)))
		if errors.Is(err, fs.ErrNotExist) {
			continue // deleted in the working tree and still in the index
		}
		if err != nil {
			t.Fatal(err)
		}
		read++
		key, allowed := longtermKeyOf(path, kept)
		var named []string
		if namesLongterm(path) {
			named = append(named, "its path")
		}
		for _, line := range strings.Split(string(data), "\n") {
			if namesLongterm(line) {
				named = append(named, strings.TrimSpace(line))
				break
			}
		}
		if len(named) == 0 {
			continue
		}
		if allowed {
			covered[key] = true
			continue
		}
		t.Errorf("%s names longterm-mem, which is removed: %.200s", path, named[0])
	}
	if read == 0 {
		t.Fatal("the guard read no file")
	}
	sort.Strings(kept)
	for _, key := range kept {
		if !covered[key] {
			t.Errorf("%s may name longterm-mem (%s) and does not: delete the entry", key, longtermKept[key])
		}
	}
}

func TestTheLongtermGuardReadsWhatIsAMention(t *testing.T) {
	for line, want := range map[string]bool{
		"call mcp__longterm-mem__query":                  true,
		"the Longterm-Mem Tests job":                     true,
		"MemorySourceLongtermMem":                        true,
		"keep it in long-term-mem":                       true,
		"decided in remove-longterm-mem-5":               false,
		"the file .longterm-mem-project names it":        false,
		"remove-longterm-mem-1 dropped longterm-mem too": true,
		"a long-term memory is not the module":           false,
	} {
		if got := namesLongterm(line); got != want {
			t.Errorf("%q: names longterm-mem = %v, want %v", line, got, want)
		}
	}
}
