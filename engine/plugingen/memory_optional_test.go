package plugingen_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/overlaytest"
	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/plugingen"
)

func namesMemorycard(s string) bool { return strings.Contains(strings.ToLower(s), "memorycard") }

// memorycardDependencies returns what a plugin manifest (plugin.json or .mcp.json) declares of memorycard:
// its `dependencies` and `mcpServers` members are read raw, whatever their shape (a list of names or of
// objects, a map of servers, a path to a server file), so a dependency written another way is still seen.
func memorycardDependencies(t *testing.T, manifest []byte) []string {
	t.Helper()
	var m map[string]json.RawMessage
	if err := json.Unmarshal(manifest, &m); err != nil {
		t.Fatalf("decoding a plugin manifest: %v", err)
	}
	var found []string
	for _, key := range []string{"dependencies", "mcpServers"} {
		if raw, ok := m[key]; ok && namesMemorycard(string(raw)) {
			found = append(found, key+" "+string(raw))
		}
	}
	return found
}

// memorycardHookCommands returns the hook commands of a hooks.json that launch memorycard. A matcher that
// names a memorycard tool only observes a call the session makes; it does not need memorycard installed.
func memorycardHookCommands(t *testing.T, hooksJSON []byte) []string {
	t.Helper()
	var h struct {
		Hooks map[string][]struct {
			Hooks []struct {
				Command string `json:"command"`
			} `json:"hooks"`
		} `json:"hooks"`
	}
	if err := json.Unmarshal(hooksJSON, &h); err != nil {
		t.Fatalf("decoding hooks.json: %v", err)
	}
	var found []string
	for event, groups := range h.Hooks {
		for _, g := range groups {
			for _, hook := range g.Hooks {
				if namesMemorycard(hook.Command) {
					found = append(found, event+": "+hook.Command)
				}
			}
		}
	}
	return found
}

// memorycardAgentServers returns the frontmatter lines of an agent that declare MCP servers naming
// memorycard. A `tools:` line that lists memorycard tools is optional use: without the server those tools
// are absent and the agent runs with the rest.
func memorycardAgentServers(agent string) []string {
	parts := strings.SplitN(agent, "---", 3)
	if len(parts) < 3 {
		return nil
	}
	var found []string
	inServers := false
	for _, line := range strings.Split(parts[1], "\n") {
		if line != "" && line[0] != ' ' && line[0] != '\t' && line[0] != '-' {
			inServers = strings.HasPrefix(line, "mcpServers:")
		}
		if inServers && namesMemorycard(line) {
			found = append(found, strings.TrimSpace(line))
		}
	}
	return found
}

// The checks themselves find what they look for, so the guard below is not satisfied by a reader that
// finds nothing.
func TestTheMemorycardChecksFindWhatTheyLookFor(t *testing.T) {
	for name, manifest := range map[string]string{
		"a dependency":            `{"dependencies":["playbook@playbook","memorycard@labdrian"]}`,
		"a dependency object":     `{"dependencies":[{"name":"memorycard","marketplace":"labdrian"}]}`,
		"an MCP server":           `{"mcpServers":{"memorycard":{"command":"memorycard","args":["mcp"]}}}`,
		"a server by its command": `{"mcpServers":{"memory":{"command":"/usr/bin/memorycard"}}}`,
		"a server file":           `{"mcpServers":"./memorycard.mcp.json"}`,
	} {
		if got := memorycardDependencies(t, []byte(manifest)); len(got) != 1 {
			t.Errorf("%s: found %q, want one", name, got)
		}
	}
	if got := memorycardDependencies(t, []byte(`{"description":"works with memorycard","dependencies":["playbook@playbook"]}`)); len(got) != 0 {
		t.Errorf("playbook alone: found %q, want none", got)
	}
	hooks := `{"hooks":{"SessionStart":[{"hooks":[{"type":"command","command":"memorycard serve"}]}],` +
		`"PreToolUse":[{"matcher":"^mcp__memorycard__mem_get$","hooks":[{"type":"command","command":"trysm hook"}]}]}}`
	if got := memorycardHookCommands(t, []byte(hooks)); len(got) != 1 {
		t.Errorf("hooks: found %q, want the launch alone, not the matcher", got)
	}
	agent := "---\nname: a\ntools: Read, mcp__memorycard__mem_get\nmcpServers:\n  - memorycard\n---\nbody memorycard\n"
	if got := memorycardAgentServers(agent); len(got) != 1 {
		t.Errorf("agent: found %q, want the server alone, not the tools or the body", got)
	}
}

// Memory is optional and the plugin does not depend on memorycard (procedural-memory-3, U6): its
// manifests declare no memorycard dependency or MCP server, its hooks launch no memorycard, its agents
// declare no memorycard server, no path it ships names memorycard, and procedure-learning's memory
// step is a best-effort hint that names no product and no memory tool but the example mem_search.
func TestThePluginDoesNotDependOnMemorycard(t *testing.T) {
	root := overlaytest.RepoRoot(t)
	plugin := filepath.Join(root, filepath.FromSlash(plugingen.Dir))
	manifest, err := os.ReadFile(filepath.Join(plugin, ".claude-plugin", "plugin.json"))
	if err != nil {
		t.Fatalf("the plugin has no .claude-plugin/plugin.json to check: %v", err)
	}
	if got := memorycardDependencies(t, manifest); len(got) != 0 {
		t.Errorf("plugin.json declares %q", got)
	}
	if mcp, err := os.ReadFile(filepath.Join(plugin, ".mcp.json")); err == nil {
		if got := memorycardDependencies(t, mcp); len(got) != 0 {
			t.Errorf(".mcp.json declares %q", got)
		}
	} else if !os.IsNotExist(err) {
		t.Fatal(err)
	}
	hooks, err := os.ReadFile(filepath.Join(plugin, "hooks", "hooks.json"))
	if err != nil {
		t.Fatal(err)
	}
	if got := memorycardHookCommands(t, hooks); len(got) != 0 {
		t.Errorf("hooks.json launches memorycard: %q", got)
	}
	agents, err := filepath.Glob(filepath.Join(plugin, "agents", "*.md"))
	if err != nil || len(agents) == 0 {
		t.Fatalf("the plugin has no agents to check: %v", err)
	}
	for _, path := range agents {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if got := memorycardAgentServers(string(data)); len(got) != 0 {
			t.Errorf("%s declares a memorycard server: %q", filepath.Base(path), got)
		}
	}
	files, err := plugingen.Files(root)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range files {
		if namesMemorycard(f.Path) {
			t.Errorf("the plugin ships %s", f.Path)
		}
	}
	for _, rel := range []string{"skills.registry.yaml", "overlay.manifest"} {
		data, err := os.ReadFile(filepath.Join(root, rel))
		if err != nil {
			t.Fatal(err)
		}
		for _, line := range strings.Split(string(data), "\n") {
			field := strings.Fields(strings.TrimPrefix(strings.TrimSpace(line), "- "))
			if len(field) == 0 {
				continue
			}
			entry := field[0]
			if len(field) > 1 && (field[0] == "id:" || field[0] == "path:") {
				entry = field[1]
			}
			if namesMemorycard(entry) {
				t.Errorf("%s ships the entry %q", rel, strings.TrimSpace(line))
			}
		}
	}
	var skill []string
	for _, rel := range []string{"SKILL.md", "references/reading.md"} {
		data, err := os.ReadFile(filepath.Join(root, "skills", "procedure-learning", filepath.FromSlash(rel)))
		if err != nil {
			t.Fatal(err)
		}
		skill = append(skill, string(data))
	}
	text := strings.Join(strings.Fields(strings.Join(skill, "\n")), " ")
	if namesMemorycard(text) {
		t.Error("procedure-learning names memorycard")
	}
	for _, tool := range regexp.MustCompile(`mem_[a-z_]+`).FindAllString(text, -1) {
		if tool != "mem_search" {
			t.Errorf("procedure-learning names the memory tool %q; only the example mem_search is allowed", tool)
		}
	}
	for _, want := range []string{
		"a memory search tool, such as `mem_search`",
		"best effort",
		"a hint",
		"kept only when a work's `decisions.md` or `spec.md` confirms it",
		"Write nothing to memory",
		"A hint found twice is not a repetition until two works say it",
		"A memory entry is never evidence",
		"and memory only for hints",
		"and memory only for hints (step 2)",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("procedure-learning does not say %q", want)
		}
	}
}
