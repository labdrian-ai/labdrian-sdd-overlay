package plugingen

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/brand"
)

// A release publishes the plugin in a commit of its own, outside main, which is protected
// (trysm-launch-37): the commit holds the version, which is how Claude Code sees there is an update, a
// marketplace that takes the plugin from that same commit, and the file the download of the engine reads.

// StableBranch is the branch that follows the newest of those commits; the marketplace of main takes the
// plugin from it.
const StableBranch = "stable"

// ReleaseFile is the path, under the plugin's root, of what the download of the engine reads: the line
// "url <where the release's binaries are>", then their sha256 as sha256sum prints them.
const ReleaseFile = manifestDir + "/engine.release"

// Targets are the platforms a release builds the engine for, as <GOOS>-<GOARCH>, in order.
var Targets = []string{"darwin-amd64", "darwin-arm64", "linux-amd64", "linux-arm64"}

var (
	versionForm = regexp.MustCompile(`^[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z.]+)?$`)
	urlForm     = regexp.MustCompile(`^https://[A-Za-z0-9._~/-]+$`)
	sumForm     = regexp.MustCompile(`^([0-9a-f]{64}) [ *](\S+)$`)
)

// WriteRelease writes into the repository at repoRoot what the commit of the release of version holds.
// assetsURL is where its binaries are downloaded from and checksums what sha256sum printed for them,
// each of them named <brand>-<target>. It checks and reads everything before it changes the first file.
func WriteRelease(repoRoot, version, assetsURL string, checksums []byte) error {
	if !versionForm.MatchString(version) {
		return fmt.Errorf("plugin: %q is not a version such as 4.0.0", version)
	}
	if !urlForm.MatchString(assetsURL) {
		return fmt.Errorf("plugin: %q is not an https URL", assetsURL)
	}
	sums, err := releaseFile(assetsURL, checksums)
	if err != nil {
		return err
	}
	plugin, err := pluginFolder(repoRoot)
	if err != nil {
		return err
	}
	manifestPath := filepath.Join(plugin, manifestDir, "plugin.json")
	manifest, err := readObject(manifestPath)
	if err != nil {
		return err
	}
	manifest["version"] = version

	marketPath := filepath.Join(repoRoot, manifestDir, "marketplace.json")
	market, err := readObject(marketPath)
	if err != nil {
		return err
	}
	entry, err := pluginEntry(market)
	if err != nil {
		return fmt.Errorf("plugin: %s: %w", marketPath, err)
	}
	entry["source"] = "./" + Dir

	if err := writeObject(manifestPath, manifest); err != nil {
		return err
	}
	if err := writeObject(marketPath, market); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(plugin, filepath.FromSlash(ReleaseFile)), sums, 0o644); err != nil {
		return fmt.Errorf("plugin: %w", err)
	}
	return nil
}

// releaseFile is the content of ReleaseFile. checksums must name the binary of every target once and
// nothing else.
func releaseFile(assetsURL string, checksums []byte) ([]byte, error) {
	sums := map[string]string{}
	lines := bufio.NewScanner(bytes.NewReader(checksums))
	for lines.Scan() {
		m := sumForm.FindStringSubmatch(lines.Text())
		if m == nil {
			return nil, fmt.Errorf("plugin: %q is not a line of sha256sum", lines.Text())
		}
		target, ours := strings.CutPrefix(m[2], brand.EngineBinaryName+"-")
		if !ours || !slices.Contains(Targets, target) {
			return nil, fmt.Errorf("plugin: %q is the binary of no target", m[2])
		}
		if _, twice := sums[target]; twice {
			return nil, fmt.Errorf("plugin: %q has two checksums", m[2])
		}
		sums[target] = m[1]
	}
	if err := lines.Err(); err != nil {
		return nil, fmt.Errorf("plugin: read the checksums: %w", err)
	}
	out := "url " + assetsURL + "\n"
	for _, target := range Targets {
		sum, ok := sums[target]
		if !ok {
			return nil, fmt.Errorf("plugin: no checksum for %s-%s", brand.EngineBinaryName, target)
		}
		out += sum + "  " + brand.EngineBinaryName + "-" + target + "\n"
	}
	return []byte(out), nil
}

// pluginEntry is the entry of this plugin in a marketplace.
func pluginEntry(market map[string]any) (map[string]any, error) {
	entries, _ := market["plugins"].([]any)
	for _, e := range entries {
		if entry, ok := e.(map[string]any); ok && entry["name"] == brand.Name {
			return entry, nil
		}
	}
	return nil, fmt.Errorf("no plugin named %s", brand.Name)
}

func readObject(path string) (map[string]any, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("plugin: %w", err)
	}
	var out map[string]any
	if err := json.Unmarshal(data, &out); err != nil {
		return nil, fmt.Errorf("plugin: %s: %w", path, err)
	}
	return out, nil
}

func writeObject(path string, object map[string]any) error {
	var out bytes.Buffer
	encoder := json.NewEncoder(&out)
	encoder.SetEscapeHTML(false)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(object); err != nil {
		return fmt.Errorf("plugin: marshal %s: %w", path, err)
	}
	if err := os.WriteFile(path, out.Bytes(), 0o644); err != nil {
		return fmt.Errorf("plugin: %w", err)
	}
	return nil
}
