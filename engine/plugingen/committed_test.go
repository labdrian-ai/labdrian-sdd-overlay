package plugingen_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/brand"
	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/overlaytest"
	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/plugingen"
)

// The hooks and skills know the plugin's agents as <brand>:<agent>, and Claude Code takes that prefix from
// the name in the manifest, which is written by hand.
func TestTheManifestNamesThePluginAsTheBrandDoes(t *testing.T) {
	data, err := os.ReadFile(filepath.Join(overlaytest.RepoRoot(t), filepath.FromSlash(plugingen.Dir), ".claude-plugin", "plugin.json"))
	if err != nil {
		t.Fatal(err)
	}
	var manifest struct {
		Name string `json:"name"`
	}
	if err := json.Unmarshal(data, &manifest); err != nil || manifest.Name != brand.Name {
		t.Errorf("the manifest's name is %q (%v), want %q", manifest.Name, err, brand.Name)
	}
}

// What is committed is what the generator writes.
func TestTheCommittedPluginIsUpToDate(t *testing.T) {
	if err := plugingen.Check(overlaytest.RepoRoot(t)); err != nil {
		t.Error(err)
	}
}
