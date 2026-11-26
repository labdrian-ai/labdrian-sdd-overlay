package agentgen_test

// The projection of the role agents (per-role design v3, sections 2 and 5): each role has one source,
// roles/<role>/body.md, and the generator writes one file from it, for Claude Code.
// The tables below are written out here, not read from the generator, so that the generator is
// checked against a table it does not own. They copy the Claude agent files that exist before this
// slice (their descriptions, models and tools byte for byte) and add what the slice decides: the
// effort of each role.

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/agentgen"
	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/roles"
)

// memoryLine is the second line of the core prefix: the one that sends a role to memorycard for its
// artifacts. A role with no memorycard tool is not sent there (slice 2, L3: the projection drops it).
// memorycard replaced Engram as the memory store (Engram is frozen, read-only history), so the roles
// read and write memorycard and no role lists an Engram tool.
const memoryLine = "Read every artifact the prompt locates (file path, or memorycard topic via mem_search, then mem_get) before acting. A missing required locator is a blocker: report it, never substitute another store."

// byIDLine takes the place of memoryLine in the files of a role that reads memorycard by id and cannot
// search it: the verifier.
const byIDLine = "Read every artifact the prompt locates (file path, or memorycard id via mem_get) before acting. A missing required locator is a blocker: report it, never substitute another store."

const (
	builderClaudeTools  = "Read, Edit, Write, Glob, Grep, Bash, mcp__memorycard__mem_search, mcp__memorycard__mem_get, mcp__memorycard__mem_save, mcp__memorycard__mem_update, mcp__codegraph__codegraph_explore"
	shaperClaudeTools   = "Read, Edit, Write, Grep, Glob, mcp__memorycard__mem_search, mcp__memorycard__mem_get, mcp__memorycard__mem_save, mcp__codegraph__codegraph_explore"
	polisherClaudeTools = "Read, Glob, Grep, mcp__memorycard__mem_search, mcp__memorycard__mem_get, mcp__codegraph__codegraph_explore"
	prototypeClaudeTool = "Read, Glob, Grep, Bash, Write, Edit, mcp__memorycard__mem_search, mcp__memorycard__mem_get"
	sweeperClaudeTools  = "Read, Edit, Glob, Grep, Bash, mcp__memorycard__mem_search, mcp__memorycard__mem_get, mcp__codegraph__codegraph_explore"
	deliveryClaudeTools = "Read, Edit, Write, Glob, Bash, mcp__memorycard__mem_search, mcp__memorycard__mem_get, mcp__memorycard__mem_save, mcp__codegraph__codegraph_explore"
)

// wantRole is what is expected of one role in its file.
type wantRole struct {
	name, description string
	claudeModel       string
	claudeTools       string
	effort            string
	// memory says that the role has a memorycard tool, so its body keeps the line that sends it there.
	memory bool
}

// wantRoles are the eight roles in the order of the table of per-role design v3, section 2.
var wantRoles = []wantRole{
	{"builder", "Implements the tasks a labdrian workflow names, or fixes confirmed ledger ids, and reports the evidence of each work unit.",
		"sonnet", builderClaudeTools, "medium", true},
	{"shaper", "Writes the Specs and Tasks of the feature document of a labdrian workflow and returns open product decisions as risks.",
		"opus", shaperClaudeTools, "medium", true},
	{"polisher", "Polisher role, the read-only blind judge of an immutable target (judgment-day launches it for both judges); returns one JSON findings object.",
		"sonnet", polisherClaudeTools, "medium", true},
	{"prototyper", "Answers listed feasibility questions with throwaway spikes in a disposable worktree and returns kill, narrow or continue per question.",
		"sonnet", prototypeClaudeTool, "medium", true},
	{"sweeper", "Removal-only cleanup of dead code and stale prose that a work unit left behind; commits one chore(sweep) commit or none.",
		"sonnet", sweeperClaudeTools, "medium", true},
	{"reviewer", "Reviewer role, the read-only reader of a committed diff and its detached worktree (send base, head, diff_sha256, the diff, the worktree path and the lens rows); returns one JSON object of findings.",
		"opus", "Read, Grep, Glob", "medium", false},
	{"verifier", "Verifier role, runs the checks a prompt names and reproduces the findings it lists (send the finding ids, the exact checks and the worktree); returns reproduced, not-reproduced or not-run per id, or, with no finding id, the report of an exemption, each check as pass, fail or not-run.",
		"opus", "Read, Grep, Glob, Bash, mcp__memorycard__mem_get", "medium", true},
	{"delivery", "Closes the feature document of a finished labdrian workflow in place with a final Log entry, recording unfinished work as unfinished.",
		"haiku", deliveryClaudeTools, "low", true},
}

// seededRoot is a root with the role sources of this repository under roles/ and nothing else: all
// that Generate and Check read.
func seededRoot(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	source := filepath.Join(repoRoot(t), "roles")
	err := filepath.Walk(source, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(source, path)
		if err != nil {
			return err
		}
		target := filepath.Join(root, "roles", rel)
		if info.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(target, data, 0o644)
	})
	if err != nil {
		t.Fatalf("copying the role sources: %v", err)
	}
	// Each skill a body names must be in the repository, so the root has a SKILL.md for each (empty: the
	// generator checks that the file is there and reads nothing from it).
	sources := []string{"foreman", "classifier"}
	for _, r := range wantRoles {
		sources = append(sources, r.name)
	}
	for _, name := range sources {
		for _, id := range roles.SkillsNamed(readText(t, filepath.Join(root, "roles", name, "body.md"))) {
			stub := filepath.Join(root, "skills", id, "SKILL.md")
			if err := os.MkdirAll(filepath.Dir(stub), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(stub, nil, 0o644); err != nil {
				t.Fatal(err)
			}
		}
	}
	// The model ids of the files come from the tier table of the role-chain reference.
	table := readText(t, filepath.Join(repoRoot(t), filepath.FromSlash(modelsRel)))
	if err := os.MkdirAll(filepath.Dir(modelsPath(root)), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(modelsPath(root), []byte(table), 0o644); err != nil {
		t.Fatal(err)
	}
	return root
}

func readText(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return string(data)
}

// wantBody is the body of a role in the three files: its source, without the line that sends it to
// memorycard when it has no memorycard tool, and with the by-id line in its place when it can read
// memorycard but not search it.
func wantBody(t *testing.T, root string, r wantRole) string {
	t.Helper()
	source := readText(t, filepath.Join(root, "roles", r.name, "body.md"))
	if r.memory && strings.Contains(r.claudeTools, "mcp__memorycard__mem_search") {
		return source
	}
	if strings.Count(source, memoryLine+"\n") != 1 {
		t.Fatalf("roles/%s/body.md must carry the memory line of the core prefix exactly once", r.name)
	}
	if r.memory {
		return strings.Replace(source, memoryLine+"\n", byIDLine+"\n", 1)
	}
	return strings.Replace(source, memoryLine+"\n", "", 1)
}

// generated is a root with the role sources, after Generate has written everything from them.
func generated(t *testing.T) string {
	t.Helper()
	root := seededRoot(t)
	if err := agentgen.Generate(root); err != nil {
		t.Fatalf("Generate: %v", err)
	}
	return root
}

func TestGenerateWritesTheClaudeFileOfEveryRole(t *testing.T) {
	root := generated(t)
	for _, r := range wantRoles {
		for _, path := range []string{"agents/" + r.name + ".md"} {
			if data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(path))); err != nil || len(data) == 0 {
				t.Errorf("%s: (%d bytes, %v), want a file with something in it", path, len(data), err)
			}
		}
	}
}

// The Claude file of a role is its frontmatter (name, description, model, tools, in that order), a
// blank line and its body, nothing else: the files that exist before this slice, byte for byte.
func TestTheClaudeFileOfARoleIsItsFrontmatterAndItsBody(t *testing.T) {
	root := generated(t)
	for _, r := range wantRoles {
		t.Run(r.name, func(t *testing.T) {
			want := "---\nname: " + r.name + "\ndescription: " + r.description + "\nmodel: " + r.claudeModel + "\ntools: " + r.claudeTools + "\n---\n\n" + wantBody(t, root, r)
			if got := readText(t, filepath.Join(root, "agents", r.name+".md")); got != want {
				t.Errorf("agents/%s.md =\n%s\nwant\n%s", r.name, got, want)
			}
		})
	}
}

// A role with no memorycard tool is not sent to memorycard by its instructions, in any of the three
// files; a role with one keeps the line. Only the reviewer has none. No file sends a role to Engram.
func TestARoleWithNoMemoryToolIsNotSentToMemorycardInAnyFile(t *testing.T) {
	root := generated(t)
	for _, r := range wantRoles {
		t.Run(r.name, func(t *testing.T) {
			for _, path := range []string{"agents/" + r.name + ".md"} {
				text := readText(t, filepath.Join(root, filepath.FromSlash(path)))
				has := strings.Contains(text, "memorycard topic via mem_search, then mem_get") || strings.Contains(text, "memorycard id via mem_get")
				if has != r.memory {
					t.Errorf("%s carries a memory line = %v, want %v", path, has, r.memory)
				}
				if strings.Contains(strings.ToLower(text), "engram") {
					t.Errorf("%s still names Engram, the frozen store", path)
				}
			}
		})
	}
}

// The files of the roles are plain: no generated-file comment (the Claude files of the roles carry none
// today), only ASCII.
func TestTheFilesOfTheRolesAreAsciiWithNoGeneratedHeader(t *testing.T) {
	root := generated(t)
	for _, r := range wantRoles {
		for _, path := range []string{"agents/" + r.name + ".md"} {
			text := readText(t, filepath.Join(root, filepath.FromSlash(path)))
			if strings.Contains(text, "<!--") || strings.Contains(strings.ToLower(text), "do not edit") {
				t.Errorf("%s carries a generated-file header", path)
			}
			for i := 0; i < len(text); i++ {
				if text[i] > 0x7e || (text[i] < 0x20 && text[i] != '\n') {
					t.Fatalf("%s has a byte that is not plain ASCII text at offset %d", path, i)
				}
			}
		}
	}
}

// No file of a role tells it to call a memorycard tool it does not hold: the memory line names
// mem_search and mem_get, the by-id line mem_get alone, and each tool a file names is in the tools of
// the role.
func TestNoRoleIsToldToCallAMemoryToolItDoesNotHold(t *testing.T) {
	root := generated(t)
	for _, r := range wantRoles {
		for path, tools := range map[string]string{"agents/" + r.name + ".md": r.claudeTools} {
			text := readText(t, filepath.Join(root, filepath.FromSlash(path)))
			for line, names := range map[string][]string{memoryLine: {"mem_search", "mem_get"}, byIDLine: {"mem_get"}} {
				if !strings.Contains(text, line) {
					continue
				}
				for _, name := range names {
					if !slices.Contains(strings.Split(tools, ", "), "mcp__memorycard__"+name) {
						t.Errorf("%s tells the role to call %s, which its tools (%s) miss", path, name, tools)
					}
				}
			}
		}
	}
}
