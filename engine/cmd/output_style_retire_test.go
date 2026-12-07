package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// retireHome is a Claude Code home with a settings.json (none when empty) and the style files named, each with
// its content. It returns the home and its output styles directory.
func retireHome(t *testing.T, settingsText string, files map[string]string) (home, styles string) {
	t.Helper()
	home = t.TempDir()
	styles = filepath.Join(home, "output-styles")
	if err := os.MkdirAll(styles, 0o755); err != nil {
		t.Fatal(err)
	}
	if settingsText != "" {
		if err := os.WriteFile(filepath.Join(home, "settings.json"), []byte(settingsText), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(styles, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return home, styles
}

func shippedFormerStyle(t *testing.T) string {
	t.Helper()
	copies, err := filepath.Glob(filepath.Join("..", "settings", "settingsfile", "testdata", "former-output-style", "*.md"))
	if err != nil || len(copies) == 0 {
		t.Fatalf("no copy of the former style in testdata: %v", err)
	}
	data, err := os.ReadFile(copies[0])
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestRetireOutputStyleSaysWhatItDidAndWhyAFileStays(t *testing.T) {
	shipped := shippedFormerStyle(t)
	for _, tc := range []struct {
		name     string
		settings string
		files    map[string]string
		stdout   string
		gone     bool
	}{
		{"removes a shipped copy", `{"outputStyle":"trysm"}`, map[string]string{"labdrian.md": shipped},
			"retire-output-style: removed STYLES/labdrian.md, a copy of the style this product shipped under the former name\n", true},
		{"says nothing without the file", `{"outputStyle":"trysm"}`, nil, "", true},
		{"keeps it while the key names it", `{"outputStyle":"labdrian"}`, map[string]string{"labdrian.md": shipped},
			"retire-output-style: STYLES/labdrian.md stays: \"outputStyle\" in settings.json still names \"labdrian\"; run 'trysm install-hooks' to set it to \"trysm\", then apply again\n", false},
		{"keeps an edited copy", `{"outputStyle":"trysm"}`, map[string]string{"labdrian.md": shipped + "mine\n"},
			"retire-output-style: STYLES/labdrian.md stays: it is not a copy of a style this product shipped (it was edited, or it is not a regular file)\n", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, styles := retireHome(t, tc.settings, tc.files)
			p := newCapturedProcess()
			runRetireOutputStyle(p.process, []string{"--dir", styles})
			if want := strings.ReplaceAll(tc.stdout, "STYLES", styles); p.out.String() != want || p.err.String() != "" || len(p.exits) != 0 {
				t.Errorf("stdout = %q, stderr = %q, exits = %v, want stdout %q", p.out.String(), p.err.String(), p.exits, want)
			}
			_, err := os.Stat(filepath.Join(styles, "labdrian.md"))
			if os.IsNotExist(err) != tc.gone {
				t.Errorf("the file is gone = %v, want %v", os.IsNotExist(err), tc.gone)
			}
		})
	}
}

func TestRetireOutputStyleKeepsTheFileWhenSettingsCannotBeRead(t *testing.T) {
	_, styles := retireHome(t, `{`, map[string]string{"labdrian.md": shippedFormerStyle(t)})
	p := newCapturedProcess()
	runRetireOutputStyle(p.process, []string{"--dir", styles})
	if !strings.Contains(p.out.String(), "stays: it cannot be decided") || p.err.String() != "" || len(p.exits) != 0 {
		t.Errorf("stdout = %q, stderr = %q, exits = %v", p.out.String(), p.err.String(), p.exits)
	}
	if _, err := os.Stat(filepath.Join(styles, "labdrian.md")); err != nil {
		t.Errorf("the file was removed: %v", err)
	}
}

func TestRetireOutputStyleRefusesAnArgumentItDoesNotKnow(t *testing.T) {
	for _, args := range [][]string{nil, {"--dir"}, {"--other", "x"}, {"x"}, {"--dir", "a", "--dir", "b"}, {"--dir", "", "--dir", "b"}} {
		p := newCapturedProcess()
		runRetireOutputStyle(p.process, args)
		if len(p.exits) != 1 || p.exits[0] != 1 || p.out.String() != "" || !strings.HasPrefix(p.err.String(), "error: ") {
			t.Errorf("args %q: stdout = %q, stderr = %q, exits = %v", args, p.out.String(), p.err.String(), p.exits)
		}
	}
}

func TestMergeSettingsSaysWhenItChangedTheOutputStyleKeyAndWhenItCouldNot(t *testing.T) {
	for _, tc := range []struct {
		name     string
		settings string
		files    map[string]string
		want     string
	}{
		{"changed", `{"outputStyle":"labdrian"}`, map[string]string{"trysm.md": "style"}, "merge-settings: \"outputStyle\" changed from \"labdrian\" to \"trysm\"\n"},
		{"the style is not deployed", `{"outputStyle":"labdrian"}`, nil, "merge-settings: \"outputStyle\" still names \"labdrian\": there is no file trysm.md in STYLES; run 'trysm apply' to deploy it, then install-hooks again\n"},
		{"the owner's style", `{"outputStyle":"Gentleman"}`, map[string]string{"trysm.md": "style"}, ""},
		{"no key", `{"model":"opus"}`, map[string]string{"trysm.md": "style"}, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			home, styles := retireHome(t, tc.settings, tc.files)
			p := newCapturedProcess()
			runMergeSettings(p.process, []string{"--settings", filepath.Join(home, "settings.json"), "--hook-command", mainAgentHookCommand})
			want := "merge-settings: hooks installed successfully\n" + strings.ReplaceAll(tc.want, "STYLES", styles)
			if p.out.String() != want || p.err.String() != "" || len(p.exits) != 0 {
				t.Errorf("stdout = %q, stderr = %q, exits = %v, want stdout %q", p.out.String(), p.err.String(), p.exits, want)
			}
		})
	}
}

func TestRetireOutputStyleExitsOneWhenAShippedCopyCannotBeRemoved(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root removes a file whatever the mode of its directory")
	}
	_, styles := retireHome(t, `{"outputStyle":"trysm"}`, map[string]string{"labdrian.md": shippedFormerStyle(t)})
	if err := os.Chmod(styles, 0o555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(styles, 0o755) })
	p := newCapturedProcess()
	runRetireOutputStyle(p.process, []string{"--dir", styles})
	if len(p.exits) != 1 || p.exits[0] != 1 || p.out.String() != "" || !strings.HasPrefix(p.err.String(), "error: retire-output-style: ") {
		t.Errorf("stdout = %q, stderr = %q, exits = %v", p.out.String(), p.err.String(), p.exits)
	}
}

func TestMergeSettingsDoesNotSayTheStyleIsMissingWhenTheCurrentOneIsNotAFile(t *testing.T) {
	home, styles := retireHome(t, `{"outputStyle":"labdrian"}`, nil)
	if err := os.Mkdir(filepath.Join(styles, "trysm.md"), 0o755); err != nil {
		t.Fatal(err)
	}
	p := newCapturedProcess()
	runMergeSettings(p.process, []string{"--settings", filepath.Join(home, "settings.json"), "--hook-command", mainAgentHookCommand})
	if !strings.Contains(p.out.String(), "there is no file trysm.md in "+styles) || strings.Contains(p.out.String(), "not in") {
		t.Errorf("stdout = %q, want it to say there is no file, not that it is not there yet", p.out.String())
	}
}
