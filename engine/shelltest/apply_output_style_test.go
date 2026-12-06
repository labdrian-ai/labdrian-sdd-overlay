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
