package plugingen_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/brand"
	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/overlaytest"
	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/plugingen"
)

const assetsURL = "https://github.example/owner/repo/releases/download/v4.0.0"

// checksums is what sha256sum prints for the binaries of a release, in no particular order.
func checksums(targets ...string) []byte {
	var out strings.Builder
	for i, target := range targets {
		out.WriteString(strings.Repeat(string(rune('a'+i)), 64) + "  " + brand.Name + "-" + target + "\n")
	}
	return []byte(out.String())
}

var allTargets = []string{"linux-arm64", "linux-amd64"}

// releaseRepo holds the two manifests a release writes, as main has them.
func releaseRepo(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	write(t, filepath.Join(root, filepath.FromSlash(plugingen.Dir), ".claude-plugin", "plugin.json"),
		`{"name":"`+brand.Name+`","description":"d","dependencies":["playbook@playbook"]}`)
	write(t, filepath.Join(root, ".claude-plugin", "marketplace.json"),
		`{"name":"m","allowCrossMarketplaceDependenciesOn":["playbook"],"plugins":[{"name":"`+brand.Name+
			`","source":{"source":"git-subdir","url":"o/r","path":"plugins/x","ref":"stable"},"description":"d"}]}`)
	return root
}

func readJSON(t *testing.T, path string) map[string]any {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var out map[string]any
	if err := json.Unmarshal(data, &out); err != nil {
		t.Fatalf("%s: %v\n%s", path, err, data)
	}
	return out
}

// A release gives the plugin its version, which is how Claude Code sees there is an update, and makes the
// marketplace of that commit take the plugin from the commit itself, which is what a rollback installs.
func TestWriteReleaseGivesTheVersionAndTakesThePluginFromTheCommit(t *testing.T) {
	root := releaseRepo(t)
	if err := plugingen.WriteRelease(root, "4.0.0", assetsURL, checksums(allTargets...)); err != nil {
		t.Fatal(err)
	}
	manifest := readJSON(t, filepath.Join(root, filepath.FromSlash(plugingen.Dir), ".claude-plugin", "plugin.json"))
	if manifest["version"] != "4.0.0" || manifest["name"] != brand.Name || manifest["description"] != "d" || manifest["dependencies"] == nil {
		t.Errorf("manifest = %v", manifest)
	}
	market := readJSON(t, filepath.Join(root, ".claude-plugin", "marketplace.json"))
	entry := market["plugins"].([]any)[0].(map[string]any)
	if entry["source"] != "./"+plugingen.Dir || entry["description"] != "d" || market["allowCrossMarketplaceDependenciesOn"] == nil {
		t.Errorf("marketplace = %v", market)
	}
}

// The download hook reads the file by lines: "url <where the assets are>", then what sha256sum printed.
func TestWriteReleaseWritesWhatTheDownloadHookReads(t *testing.T) {
	root := releaseRepo(t)
	if err := plugingen.WriteRelease(root, "4.0.0", assetsURL, checksums(allTargets...)); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(plugingen.Dir), filepath.FromSlash(plugingen.ReleaseFile)))
	if err != nil {
		t.Fatal(err)
	}
	want := "url " + assetsURL + "\n" +
		strings.Repeat("b", 64) + "  " + brand.Name + "-linux-amd64\n" +
		strings.Repeat("a", 64) + "  " + brand.Name + "-linux-arm64\n"
	if string(data) != want {
		t.Errorf("%s =\n%s\nwant\n%s", plugingen.ReleaseFile, data, want)
	}
}

// A release with a binary missing, or with a value the hook would put in a URL or a path as it is, is not
// published, and nothing of the repository changes.
func TestWriteReleaseRefusesWhatItCannotPublishAndWritesNothing(t *testing.T) {
	good := checksums(allTargets...)
	for name, tc := range map[string]struct {
		version, url string
		checksums    []byte
	}{
		"a version with a v":       {"v4.0.0", assetsURL, good},
		"a version that is a path": {"4.0.0/..", assetsURL, good},
		"a url that is not https":  {"4.0.0", "http://example/x", good},
		"a url with a space":       {"4.0.0", "https://example/x y", good},
		"a binary missing":         {"4.0.0", assetsURL, checksums(allTargets[:1]...)},
		"a binary twice":           {"4.0.0", assetsURL, checksums(append(allTargets, "linux-amd64")...)},
		"a file of no target":      {"4.0.0", assetsURL, checksums(append(allTargets, "windows-amd64")...)},
		"a macOS binary":           {"4.0.0", assetsURL, checksums(append(allTargets, "darwin-arm64")...)},
		"a sum that is not sha256": {"4.0.0", assetsURL, []byte("abc  " + brand.Name + "-linux-amd64\n")},
	} {
		t.Run(name, func(t *testing.T) {
			root := releaseRepo(t)
			manifest := filepath.Join(root, filepath.FromSlash(plugingen.Dir), ".claude-plugin", "plugin.json")
			before, _ := os.ReadFile(manifest)
			if err := plugingen.WriteRelease(root, tc.version, tc.url, tc.checksums); err == nil {
				t.Fatal("it was published")
			}
			if after, _ := os.ReadFile(manifest); string(after) != string(before) {
				t.Errorf("the manifest changed: %s", after)
			}
			if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(plugingen.Dir), filepath.FromSlash(plugingen.ReleaseFile))); !os.IsNotExist(err) {
				t.Errorf("the release file was written: %v", err)
			}
		})
	}
}

// The marketplace of main takes the plugin from the branch that follows the releases, not from main itself,
// whose manifest has no version (trysm-launch-37).
func TestTheCommittedMarketplaceTakesThePluginFromTheStableBranch(t *testing.T) {
	market := readJSON(t, filepath.Join(overlaytest.RepoRoot(t), ".claude-plugin", "marketplace.json"))
	entry := market["plugins"].([]any)[0].(map[string]any)
	source, ok := entry["source"].(map[string]any)
	if !ok {
		t.Fatalf("the source is %v, want a git-subdir object", entry["source"])
	}
	if source["source"] != "git-subdir" || source["ref"] != plugingen.StableBranch || source["path"] != plugingen.Dir {
		t.Errorf("source = %v", source)
	}
	// A git-subdir url written owner/name is cloned over SSH, which fails for whoever has no key there.
	if want := "https://github.com/" + brand.Repository + ".git"; source["url"] != want {
		t.Errorf("url = %q, want %q", source["url"], want)
	}
	manifest := readJSON(t, filepath.Join(overlaytest.RepoRoot(t), filepath.FromSlash(plugingen.Dir), ".claude-plugin", "plugin.json"))
	if v, ok := manifest["version"]; ok {
		t.Errorf("the manifest of main has the version %v: only a release writes one", v)
	}
}

// A stranger adds the marketplace by the repository's name, which is the one migrate-to-plugin adds.
func TestTheReadmeAddsTheRepositoryOfTheBrand(t *testing.T) {
	data, err := os.ReadFile(filepath.Join(overlaytest.RepoRoot(t), "README.md"))
	if err != nil {
		t.Fatal(err)
	}
	if brand.Repository != "labdrian-ai/trysm" {
		t.Errorf("brand.Repository = %q, want labdrian-ai/trysm (trysm-launch-47)", brand.Repository)
	}
	if want := "claude plugin marketplace add " + brand.Repository + "\n"; !strings.Contains(string(data), want) {
		t.Errorf("README.md holds no line %q", want)
	}
}
