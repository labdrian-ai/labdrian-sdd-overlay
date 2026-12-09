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

// memorycardDependencies returns what a plugin manifest (plugin.json or .mcp.json) declares of memorycard:
// a dependency that names it, or an MCP server keyed or launched by that name.
func memorycardDependencies(t *testing.T, manifest []byte) []string {
	t.Helper()
	var m struct {
		Dependencies []string                   `json:"dependencies"`
		MCPServers   map[string]json.RawMessage `json:"mcpServers"`
	}
	if err := json.Unmarshal(manifest, &m); err != nil {
		t.Fatalf("decoding a plugin manifest: %v", err)
	}
	var found []string
	for _, d := range m.Dependencies {
		if strings.Contains(strings.ToLower(d), "memorycard") {
			found = append(found, "dependency "+d)
		}
	}
	for name, server := range m.MCPServers {
		if strings.Contains(strings.ToLower(name+string(server)), "memorycard") {
			found = append(found, "MCP server "+name)
		}
	}
	return found
}

// The check itself finds a memorycard dependency and a memorycard MCP server, so the guard below is not
// satisfied by a reader that finds nothing.
func TestTheMemorycardCheckFindsADependencyAndAServer(t *testing.T) {
	for name, manifest := range map[string]string{
		"a dependency":            `{"dependencies":["playbook@playbook","memorycard@labdrian"]}`,
		"an MCP server":           `{"mcpServers":{"memorycard":{"command":"memorycard","args":["mcp"]}}}`,
		"a server by its command": `{"mcpServers":{"memory":{"command":"/usr/bin/memorycard"}}}`,
	} {
		if got := memorycardDependencies(t, []byte(manifest)); len(got) != 1 {
			t.Errorf("%s: found %q, want one", name, got)
		}
	}
	if got := memorycardDependencies(t, []byte(`{"dependencies":["playbook@playbook"]}`)); len(got) != 0 {
		t.Errorf("playbook alone: found %q, want none", got)
	}
}

// Memory is optional and the plugin does not depend on memorycard (procedural-memory-3, U6): the plugin's
// manifests declare no memorycard dependency or MCP server, the registry and the manifest of the overlay
// ship no memorycard skill, and procedure-learning's memory step is a best-effort hint that names no
// product and no memory tool but the example mem_search.
func TestThePluginDoesNotDependOnMemorycard(t *testing.T) {
	root := overlaytest.RepoRoot(t)
	files, err := plugingen.Files(root)
	if err != nil {
		t.Fatal(err)
	}
	manifests := map[string][]byte{}
	for _, f := range files {
		if base := filepath.Base(f.Path); base == "plugin.json" || base == ".mcp.json" {
			manifests[f.Path] = f.Content
		}
	}
	for _, rel := range []string{".claude-plugin/plugin.json", ".mcp.json"} {
		data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(plugingen.Dir), filepath.FromSlash(rel)))
		if err == nil {
			manifests[rel] = data
		} else if !os.IsNotExist(err) {
			t.Fatal(err)
		}
	}
	if _, ok := manifests[".claude-plugin/plugin.json"]; !ok {
		t.Fatal("the plugin has no .claude-plugin/plugin.json to check")
	}
	for path, data := range manifests {
		if got := memorycardDependencies(t, data); len(got) != 0 {
			t.Errorf("%s declares %q", path, got)
		}
	}
	for _, rel := range []string{"skills.registry.yaml", "overlay.manifest"} {
		data, err := os.ReadFile(filepath.Join(root, rel))
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(strings.ToLower(string(data)), "memorycard") {
			t.Errorf("%s ships something named memorycard", rel)
		}
	}
	skill, err := os.ReadFile(filepath.Join(root, "skills", "procedure-learning", "SKILL.md"))
	if err != nil {
		t.Fatal(err)
	}
	text := strings.Join(strings.Fields(string(skill)), " ")
	if strings.Contains(strings.ToLower(text), "memorycard") {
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
	} {
		if !strings.Contains(text, want) {
			t.Errorf("procedure-learning does not say %q", want)
		}
	}
}
