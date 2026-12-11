package guard

// The command is trysm (trysm-launch-10): no document writes `overlay <verb>`. Counted: every line of
// every tracked Markdown file, outside the history (odd/, edd/, openspec/, docs/playbook/works/, the
// ADRs and CHANGELOG.md; trysm-cleanup-1), that writes the word overlay followed by a verb of the
// dispatch of bin/trysm. "the overlay checkout" and the other uses of the word are not counted.

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/overlaytest"
)

var dispatchedVerb = regexp.MustCompile(`(?m)^    ([a-z][a-z-]*)(?:\|--version)?\)`)

// oldSpelling matches `overlay <verb>` for the verbs of the script, for `runtime`, which the docs name
// as an engine verb with no wrapper, and for the placeholders <verb> and <command>.
func oldSpelling(t *testing.T, script string) *regexp.Regexp {
	t.Helper()
	_, dispatch, found := strings.Cut(script, "case \"$COMMAND\" in\n")
	if !found {
		t.Fatal("bin/trysm: the dispatch of the commands is not there")
	}
	verbs := []string{"runtime", "<verb>", "<command>"}
	for _, m := range dispatchedVerb.FindAllStringSubmatch(dispatch, -1) {
		verbs = append(verbs, m[1])
	}
	if len(verbs) < 20 {
		t.Fatalf("only %d verbs read from the dispatch of bin/trysm", len(verbs))
	}
	return regexp.MustCompile(`(?:^|[^\w/.-])overlay (?:` + strings.Join(verbs, "|") + `)(?:$|[^\w-])`)
}

func isHistory(path string) bool {
	for _, prefix := range []string{"odd/", "edd/", "openspec/", "docs/playbook/works/", "docs/architecture/adr-"} {
		if strings.HasPrefix(path, prefix) {
			return true
		}
	}
	return path == "CHANGELOG.md"
}

func TestNoDocumentWritesTheCommandAsOverlay(t *testing.T) {
	root := overlaytest.RepoRoot(t)
	script, err := os.ReadFile(filepath.Join(root, "bin", "trysm"))
	if err != nil {
		t.Fatal(err)
	}
	spelling := oldSpelling(t, string(script))
	counted := 0
	for _, path := range strings.Split(overlaytest.Git(t, root, os.Environ(), "ls-files", "-z", "*.md"), "\x00") {
		path = strings.TrimSpace(path)
		if path == "" || isHistory(path) {
			continue
		}
		data, err := os.ReadFile(filepath.Join(root, path))
		if err != nil {
			t.Fatal(err)
		}
		for i, line := range strings.Split(string(data), "\n") {
			counted++
			if spelling.MatchString(line) {
				t.Errorf("%s:%d: %s\n\tthe command is trysm", path, i+1, strings.TrimSpace(line))
			}
		}
	}
	if counted < 1000 {
		t.Errorf("only %d lines were counted: the scan lost its files", counted)
	}
}

func TestTheOldSpellingIsACommandAndNotTheWord(t *testing.T) {
	spelling := oldSpelling(t, "case \"$COMMAND\" in\n"+strings.Repeat("    status)\n", 20))
	for line, want := range map[string]bool{
		"overlay status":               true,
		"run `overlay status-x` twice": false,
		"| `overlay <verb>` |":         true,
		"the overlay checkout":         false,
		"bin/overlay status":           false,
		"labdrian-overlay status":      false,
	} {
		if got := spelling.MatchString(line); got != want {
			t.Errorf("%q: matched = %v, want %v", line, got, want)
		}
	}
}
