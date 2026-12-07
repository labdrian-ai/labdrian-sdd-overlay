package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/brand"
	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/plugingen"
)

func pluginReleaseRun(env map[string]string, args ...string) *capturedProcess {
	p := newCapturedProcess()
	d := testDeps()
	d.getenv = environmentOf(env)
	run(p.process, d, append([]string{"plugin-release"}, args...))
	return p
}

// The three values are what the release hands over; with one missing, or an argument it does not know, the
// verb writes nothing.
func TestPluginReleaseRefusesAnIncompleteOrUnknownCommandLine(t *testing.T) {
	complete := []string{"--version", "4.0.0", "--assets-url", "https://example/x", "--checksums", "sums"}
	for name, args := range map[string][]string{
		"no version":    complete[2:],
		"no url":        append(append([]string{}, complete[:2]...), complete[4:]...),
		"no checksums":  complete[:4],
		"a positional":  append(append([]string{}, complete...), "extra"),
		"an unknown":    append(append([]string{}, complete...), "--force"),
		"a flag twice":  append(append([]string{}, complete...), "--version", "4.0.1"),
		"no value left": {"--version"},
	} {
		p := pluginReleaseRun(map[string]string{"OVERLAY_DIR": t.TempDir()}, args...)
		if len(p.exits) != 1 || p.exits[0] != 1 || p.out.Len() != 0 || !strings.Contains(p.err.String(), "plugin-release") {
			t.Errorf("%s: exits %v, stdout %q, stderr %q", name, p.exits, p.out.String(), p.err.String())
		}
	}
}

func TestPluginReleaseWritesTheReleaseIntoTheRepository(t *testing.T) {
	root := t.TempDir()
	for path, content := range map[string]string{
		filepath.Join(plugingen.Dir, ".claude-plugin", "plugin.json"): `{"name":"` + brand.Name + `"}`,
		filepath.Join(".claude-plugin", "marketplace.json"):           `{"plugins":[{"name":"` + brand.Name + `","source":{}}]}`,
	} {
		full := filepath.Join(root, path)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	sums := filepath.Join(t.TempDir(), "checksums.txt")
	var lines string
	for _, target := range plugingen.Targets {
		lines += strings.Repeat("a", 64) + "  " + brand.EngineBinaryName + "-" + target + "\n"
	}
	if err := os.WriteFile(sums, []byte(lines), 0o644); err != nil {
		t.Fatal(err)
	}

	p := pluginReleaseRun(map[string]string{"OVERLAY_DIR": root}, "--version", "4.0.0", "--assets-url", "https://example/x", "--checksums", sums)

	if len(p.exits) != 0 || p.err.Len() != 0 || p.out.String() != "plugin-release: 4.0.0 written\n" {
		t.Fatalf("exits %v, stdout %q, stderr %q", p.exits, p.out.String(), p.err.String())
	}
	data, err := os.ReadFile(filepath.Join(root, plugingen.Dir, filepath.FromSlash(plugingen.ReleaseFile)))
	if err != nil || !strings.HasPrefix(string(data), "url https://example/x\n") {
		t.Errorf("release file %q, %v", data, err)
	}
}
