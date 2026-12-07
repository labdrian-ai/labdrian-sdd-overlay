package guard

// What a stranger sees spells no former name (trysm-launch-24). Counted, on each run and on the tree
// as it is checked out, every line of these files:
//
//   - everything under skills/, agents/, roles/, instructions/, output-styles/ and bin/;
//   - README.md, CLAUDE.md, docs/reference.md, docs/development.md and the pages directly under
//     docs/playbook/;
//   - the non-test Go files of the engine, outside testdata.
//
// Left out: the approval records of the skills (.approval.json, a record of who approved), tests and
// golden files, the modules out of the launch, openspec/, odd/, the changelog and the ADRs. Links
// are not read.
//
// A line counts when it spells "labdrian", in any case, once the account name, the repository name and
// the id of the closed work that holds the plans of the review lifecycle are taken out of it. A line
// that does stays only when formerNames says why: the program or the document still has to name the
// former spelling.

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/overlaytest"
)

// notTheFormerName are the spellings taken out of a line before it is counted. The first two are
// what trysm-launch-24 leaves out; the third names a work whose records live under odd/.
var notTheFormerName = regexp.MustCompile(`(?i)labdrian-ai|labdrian-sdd-overlay|labdrian-orchestrator-opencode`)

var formerName = regexp.MustCompile(`(?i)labdrian`)

// A formerNames entry lets the lines of path that contain the text stay, because of the reason. An
// empty contains lets the whole file stay.
type formerNameEntry struct {
	path, contains, reason string
}

var formerNames = []formerNameEntry{
	{"engine/brand/brand.go", "", "the file that holds the former names the engine still reads"},
	{"bin/lib/brand.sh", "", "the file that holds the former names the script still reads"},
	{"bin/overlay", "files/home/labdrian/", "the path inside a gentle-ai backup taken on the owner's machine"},
	{"bin/lib/manifest_routes.sh", "files/home/labdrian/", "the path inside a gentle-ai backup taken on the owner's machine"},
	{"skills/_shared/actuals-record.schema.json", "https://labdrian.ai/schemas/", "the id of a schema, which tools/actuals-record-validator holds the records to"},
	{"skills/_shared/entry-contract.schema.json", "https://labdrian.ai/schemas/", "the id of a schema, kept as the one its records name"},
	{"docs/playbook/technology.md", "bin/labdrian-overlay", "the alias of the command (trysm-launch-3)"},
	{"docs/development.md", "The command was called", "the alias of the command and its link (trysm-launch-3)"},
	{"docs/development.md", "The directories under your home changed name too", "the former directories the first command moves (trysm-launch-22)"},
	{"docs/development.md", "or its former name `labdrian`", "the former output style value an uninstall removes (trysm-launch-3)"},
	{"docs/reference.md", "or its former name \"labdrian\"", "the former output style value an uninstall removes (trysm-launch-3)"},
	{"docs/reference.md", "or `\"labdrian\"`, its former", "the former output style value an uninstall removes (trysm-launch-3)"},
	{"docs/reference.md", "former name keeps it at .labdrian/", "the project directory of a lock taken under the former name (trysm-launch-21)"},
	{"docs/reference.md", "labdrian:owner-rules", "the markers of the owner rules an earlier install wrote (trysm-launch-21)"},
	{"docs/reference.md", "LABDRIAN_OVERLAY_DIR", "the alias of the environment variable (trysm-launch-3)"},
	{"docs/reference.md", "or `.labdrian/` in a project", "the project directory of a lock taken under the former name (trysm-launch-21)"},
	{"docs/reference.md", "binary, labdrian, labdrian-overlay, or gentle-ai-overlay", "the former names of the command, which the approve guard still matches (trysm-launch-3)"},
	{"engine/settings/settingsfile/output_style.go", "of output-styles/labdrian.md", "the path the shipped copies of the former style had (trysm-launch-28)"},
	{"docs/reference.md", "\"labdrian\", the style an older install wrote", "the former value of the key that install-hooks changes (trysm-launch-28)"},
	{"docs/reference.md", "removes `labdrian.md` from there", "the style file an earlier apply deployed under the former name (trysm-launch-28)"},
	{"docs/reference.md", "no longer names `\"labdrian\"` in `outputStyle`", "the former value of the key that keeps the file (trysm-launch-28)"},
	{"docs/reference.md", "`settings.local.json` that still sets", "the former value of the key, in the limit of what apply reads (trysm-launch-28)"},
	{"docs/development.md", "~/.claude/output-styles/labdrian.md", "the style file an earlier apply deployed under the former name (trysm-launch-28)"},
	{"docs/development.md", "holds `\"labdrian\"`, the style an older install wrote", "the former value of the key that install-hooks changes (trysm-launch-28)"},
}

// strangerFiles are the paths, relative to the root of the checkout, that a stranger reads.
func strangerFiles(t *testing.T, root string) []string {
	t.Helper()
	var files []string
	add := func(rel string) { files = append(files, rel) }
	for _, dir := range []string{"skills", "agents", "roles", "instructions", "output-styles", "bin", "engine"} {
		err := filepath.WalkDir(filepath.Join(root, dir), func(path string, entry fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			rel, _ := filepath.Rel(root, path)
			if entry.IsDir() {
				if entry.Name() == "testdata" || entry.Name() == ".git" {
					return filepath.SkipDir
				}
				return nil
			}
			if !entry.Type().IsRegular() || entry.Name() == ".approval.json" {
				return nil
			}
			if dir == "engine" && (!strings.HasSuffix(rel, ".go") || strings.HasSuffix(rel, "_test.go")) {
				return nil
			}
			add(rel)
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	for _, rel := range []string{"README.md", "CLAUDE.md", "docs/reference.md", "docs/development.md"} {
		add(rel)
	}
	pages, err := filepath.Glob(filepath.Join(root, "docs", "playbook", "*.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, page := range pages {
		rel, _ := filepath.Rel(root, page)
		add(rel)
	}
	return files
}

// formerNameLines names every line of text that spells the former name, once the spellings that are not
// counted are taken out, and that no entry of allowed lets stay. used marks the entries that did.
func formerNameLines(path, text string, allowed []formerNameEntry, used map[int]bool) []string {
	var hits []string
	for i, line := range strings.Split(text, "\n") {
		if !formerName.MatchString(notTheFormerName.ReplaceAllString(line, "")) {
			continue
		}
		stays := false
		for n, entry := range allowed {
			if entry.path == path && strings.Contains(line, entry.contains) {
				used[n] = true
				stays = true
			}
		}
		if !stays {
			hits = append(hits, path+":"+itoa(i+1)+": "+strings.TrimSpace(line))
		}
	}
	return hits
}

func itoa(n int) string {
	digits := ""
	for n > 0 {
		digits = string(rune('0'+n%10)) + digits
		n /= 10
	}
	if digits == "" {
		return "0"
	}
	return digits
}

func TestWhatAStrangerSeesSpellsNoFormerName(t *testing.T) {
	root := overlaytest.RepoRoot(t)
	used := map[int]bool{}
	counted := 0
	for _, rel := range strangerFiles(t, root) {
		data, err := os.ReadFile(filepath.Join(root, rel))
		if err != nil {
			t.Fatal(err)
		}
		counted += strings.Count(string(data), "\n") + 1
		for _, hit := range formerNameLines(rel, string(data), formerNames, used) {
			t.Errorf("%s\n\tsay trysm, or add the line to formerNames with its reason", hit)
		}
	}
	if counted < 1000 {
		t.Errorf("only %d lines were counted: the scan lost its files", counted)
	}
	for n, entry := range formerNames {
		if !used[n] {
			t.Errorf("formerNames[%d] (%s, %q) stays no line: remove it", n, entry.path, entry.contains)
		}
	}
}

func TestTheStrangerScanSeesALineAndAnEntry(t *testing.T) {
	allowed := []formerNameEntry{{"a.md", "former name", "test"}}
	used := map[int]bool{}
	text := "run labdrian doctor\nthe former name labdrian stays\nlabdrian-ai and labdrian-sdd-overlay do not count\nLabdrian-Orchestrator-Opencode T1 does not\n"
	hits := formerNameLines("a.md", text, allowed, used)
	if len(hits) != 1 || !strings.HasPrefix(hits[0], "a.md:1: ") {
		t.Errorf("hits = %q, want the first line alone", hits)
	}
	if !used[0] {
		t.Error("the entry that let the second line stay was not marked used")
	}
	if hits := formerNameLines("b.md", "the former name labdrian\n", allowed, map[int]bool{}); len(hits) != 1 {
		t.Errorf("an entry of another file let a line stay: %q", hits)
	}
}
