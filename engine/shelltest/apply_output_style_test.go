package shelltest

// `trysm apply --target claude` removes the style file an earlier apply deployed under the former name, once the
// style of the current name is deployed and settings.json does not name the former one. The tests run the whole
// command with the engine they build, on a sandbox home.

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/overlaytest"
)

func TestApplyTargetClaudeRetiresTheStyleFileOfTheFormerName(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in -short mode")
	}
	copies, err := filepath.Glob(filepath.Join("..", "settings", "settingsfile", "testdata", "former-output-style", "*.md"))
	if err != nil || len(copies) == 0 {
		t.Fatalf("no copy of the former style in testdata: %v", err)
	}
	shippedBytes, err := os.ReadFile(copies[0])
	if err != nil {
		t.Fatal(err)
	}
	shipped := string(shippedBytes)

	for _, tc := range []struct {
		name, settings, former string
		gone                   bool
		says                   string
	}{
		{"a shipped copy that nothing names", `{"outputStyle":"trysm"}`, shipped, true, "removed "},
		{"a key that still names it", `{"outputStyle":"labdrian"}`, shipped, false, "still names \"labdrian\""},
		{"a copy the owner edited", `{"outputStyle":"trysm"}`, shipped + "mine\n", false, "not a copy of a style this product shipped"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			home := t.TempDir()
			_, env := overlaytest.NewOverlay(t, home, map[string]string{
				"overlay.manifest":       "trysm.md   custom   output-style\n",
				"output-styles/trysm.md": "# current style\n",
			})
			styles := filepath.Join(home, ".claude", "output-styles")
			if err := os.MkdirAll(styles, 0o755); err != nil {
				t.Fatal(err)
			}
			former := filepath.Join(styles, "labdrian.md")
			settingsJSON := filepath.Join(home, ".claude", "settings.json")
			for path, body := range map[string]string{former: tc.former, settingsJSON: tc.settings} {
				if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			settingsSum := sumOf(t, settingsJSON)

			out, err := overlaytest.Combined(t, overlaytest.Script(t), env, "", "apply", "--target", "claude")
			if err != nil {
				t.Fatalf("apply --target claude: %v\n%s", err, out)
			}
			if got, err := os.ReadFile(filepath.Join(styles, "trysm.md")); err != nil || string(got) != "# current style\n" {
				t.Errorf("the current style was not deployed: %q, %v", got, err)
			}
			_, statErr := os.Stat(former)
			if os.IsNotExist(statErr) != tc.gone {
				t.Errorf("the former file is gone = %v, want %v\n%s", os.IsNotExist(statErr), tc.gone, out)
			}
			if !strings.Contains(out, "retire-output-style: ") || !strings.Contains(out, tc.says) {
				t.Errorf("apply did not say %q:\n%s", tc.says, out)
			}
			if sumOf(t, settingsJSON) != settingsSum {
				t.Errorf("apply changed %s", settingsJSON)
			}
		})
	}
}

const retireStepSnippet = `ENGINE_BINARY="$1"
rc=0; retire_former_output_style "$2" || rc=$?; echo "exit: $rc"
`

// runRetireStep runs the step of apply that retires the style file of the former name, with the engine and the
// directory given, and returns what it printed and what the engine was called with.
func runRetireStep(t *testing.T, withEngine bool, answer, exit string) (out, record string) {
	t.Helper()
	overlaytest.RequireBash(t)
	dir := t.TempDir()
	engineBinary := filepath.Join(dir, "missing-engine")
	if withEngine {
		engineBinary = filepath.Join(dir, "engine")
		overlaytest.WriteTool(t, engineBinary, recordingEngine)
	}
	recordFile := filepath.Join(dir, "record")
	shell := overlaytest.Shell{
		Env: []string{"HOME=" + dir, "PATH=" + os.Getenv("PATH"), "RECORD=" + recordFile, "ANSWER=" + answer, "EXIT=" + exit},
		Dir: dir,
	}
	out, err := overlaytest.Source(t, overlaytest.Script(t), shell, retireStepSnippet, engineBinary, "STYLES")
	if err != nil {
		t.Fatalf("the step failed to run: %v\n%s", err, out)
	}
	data, _ := os.ReadFile(recordFile)
	return out, string(data)
}

func TestApplyRetireStepFailsWhenTheEngineDoes(t *testing.T) {
	out, record := runRetireStep(t, true, "error: retire-output-style: remove: permission denied", "1")
	if !strings.HasPrefix(record, "retire-output-style --dir STYLES|") {
		t.Errorf("the engine was called with %q, want retire-output-style --dir STYLES", record)
	}
	if !strings.Contains(out, "exit: 1") || !strings.Contains(out, "permission denied") {
		t.Errorf("want the engine's line and a step that fails, got:\n%s", out)
	}
}

func TestApplyRetireStepShowsWhatTheEngineSaidAndDoesNotFailForAFileThatStays(t *testing.T) {
	out, _ := runRetireStep(t, true, "retire-output-style: STYLES/labdrian.md stays: it is not a copy of a style this product shipped", "0")
	if !strings.Contains(out, "  retire-output-style: STYLES/labdrian.md stays") || !strings.Contains(out, "exit: 0") {
		t.Errorf("want the engine's line indented and a step that does not fail, got:\n%s", out)
	}
}

func TestApplyRetireStepWithoutAnEngineBinaryNamesTheRecoveryAndDoesNotFail(t *testing.T) {
	out, record := runRetireStep(t, false, "", "0")
	if record != "" {
		t.Errorf("an engine that is not there was called: %q", record)
	}
	if !strings.Contains(out, "engine binary not found") || !strings.Contains(out, "trysm install-hooks") || !strings.Contains(out, "exit: 0") {
		t.Errorf("want a note naming the recovery and a step that does not fail, got:\n%s", out)
	}
}
