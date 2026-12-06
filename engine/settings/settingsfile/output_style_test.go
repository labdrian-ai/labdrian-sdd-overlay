package settingsfile

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const styleHookCommand = "/h/.claude/bin/engine"

// claudeHome is a Claude Code home in a temporary directory, with the settings.json text given (none when
// empty) and the style files named in files, each with its content.
func claudeHome(t *testing.T, settingsText string, files map[string]string) (home string) {
	t.Helper()
	home = t.TempDir()
	if err := os.MkdirAll(filepath.Join(home, "output-styles"), 0o755); err != nil {
		t.Fatal(err)
	}
	if settingsText != "" {
		if err := os.WriteFile(filepath.Join(home, "settings.json"), []byte(settingsText), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(home, "output-styles", name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return home
}

func settingsText(t *testing.T, home string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(home, "settings.json"))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestInstallChangesTheFormerOutputStyleKeyOnceTheCurrentStyleIsDeployed(t *testing.T) {
	home := claudeHome(t, `{"outputStyle":"labdrian","model":"opus"}`, map[string]string{"trysm.md": "style"})
	if err := (Installer{}).Install(filepath.Join(home, "settings.json"), styleHookCommand); err != nil {
		t.Fatal(err)
	}
	got := settingsText(t, home)
	if !strings.Contains(got, `"outputStyle": "trysm"`) || strings.Contains(got, `"labdrian"`) || !strings.Contains(got, `"model": "opus"`) {
		t.Errorf("settings after Install = %s, want the key changed to trysm and the foreign key kept", got)
	}
	before := got
	if err := (Installer{}).Install(filepath.Join(home, "settings.json"), styleHookCommand); err != nil {
		t.Fatal(err)
	}
	if settingsText(t, home) != before {
		t.Error("a second Install changed the file")
	}
}

func TestInstallLeavesTheOutputStyleKeyWhenItsStyleIsNotThereOrIsTheOwners(t *testing.T) {
	for name, tc := range map[string]struct {
		settings string
		files    map[string]string
		want     string
	}{
		"the current style is not deployed":  {`{"outputStyle":"labdrian"}`, nil, `"outputStyle": "labdrian"`},
		"the former file is not the current": {`{"outputStyle":"labdrian"}`, map[string]string{"labdrian.md": "style"}, `"outputStyle": "labdrian"`},
		"a style of the owner":               {`{"outputStyle":"Gentleman"}`, map[string]string{"trysm.md": "style"}, `"outputStyle": "Gentleman"`},
		"no key":                             {`{"model":"opus"}`, map[string]string{"trysm.md": "style"}, `"model": "opus"`},
	} {
		t.Run(name, func(t *testing.T) {
			home := claudeHome(t, tc.settings, tc.files)
			if err := (Installer{}).Install(filepath.Join(home, "settings.json"), styleHookCommand); err != nil {
				t.Fatal(err)
			}
			got := settingsText(t, home)
			if !strings.Contains(got, tc.want) || (strings.Contains(got, `"outputStyle": "trysm"`) && !strings.Contains(tc.settings, "trysm")) {
				t.Errorf("settings after Install = %s, want it to hold %s", got, tc.want)
			}
		})
	}
}

// The three copies in testdata are the versions of the style file the product shipped; each is named by the start of
// its digest, so a copy cannot change without its name and the table of digests saying so.
func TestTheShippedCopiesAreTheDigestsTheRetirementKnows(t *testing.T) {
	copies, err := filepath.Glob(filepath.Join("testdata", "former-output-style", "*.md"))
	if err != nil || len(copies) != len(formerOutputStyleCopies) {
		t.Fatalf("copies = %v, %v, want one for each of the %d digests", copies, err, len(formerOutputStyleCopies))
	}
	for _, copy := range copies {
		data, err := os.ReadFile(copy)
		if err != nil {
			t.Fatal(err)
		}
		sum := sha256.Sum256(data)
		digest := hex.EncodeToString(sum[:])
		if !formerOutputStyleCopies[digest] || !strings.HasPrefix(filepath.Base(copy), digest[:12]) {
			t.Errorf("%s has the digest %s, which is not the one its name or the table says", copy, digest)
		}
	}
}

func TestRetireFormerOutputStyleRemovesACopyTheProductShipped(t *testing.T) {
	copies, _ := filepath.Glob(filepath.Join("testdata", "former-output-style", "*.md"))
	for _, copy := range copies {
		data, err := os.ReadFile(copy)
		if err != nil {
			t.Fatal(err)
		}
		home := claudeHome(t, `{"outputStyle":"trysm"}`, map[string]string{"labdrian.md": string(data), "trysm.md": "current"})
		got, err := RetireFormerOutputStyle(filepath.Join(home, "output-styles"))
		if err != nil || got != RetiredRemoved {
			t.Errorf("%s: RetireFormerOutputStyle = %q, %v, want removed", filepath.Base(copy), got, err)
		}
		if _, err := os.Stat(filepath.Join(home, "output-styles", "labdrian.md")); !os.IsNotExist(err) {
			t.Errorf("%s: the file is still there (%v)", filepath.Base(copy), err)
		}
		if _, err := os.Stat(filepath.Join(home, "output-styles", "trysm.md")); err != nil {
			t.Errorf("%s: the current style was touched: %v", filepath.Base(copy), err)
		}
	}
}

func TestRetireFormerOutputStyleLeavesWhatItCannotTellIsOurs(t *testing.T) {
	copies, _ := filepath.Glob(filepath.Join("testdata", "former-output-style", "*.md"))
	shipped, err := os.ReadFile(copies[0])
	if err != nil {
		t.Fatal(err)
	}
	for name, tc := range map[string]struct {
		settings string
		file     string
		want     Retirement
	}{
		"no file":                          {`{}`, "", RetiredAbsent},
		"the key still names it":           {`{"outputStyle":"labdrian"}`, string(shipped), RetiredInUse},
		"an edited copy":                   {`{"outputStyle":"trysm"}`, string(shipped) + "\nmine\n", RetiredKept},
		"another file of that name":        {`{"outputStyle":"trysm"}`, "something else", RetiredKept},
		"no settings.json, a shipped copy": {``, string(shipped), RetiredRemoved},
		"a settings.json that is not JSON": {`{`, string(shipped), RetiredUnread},
	} {
		t.Run(name, func(t *testing.T) {
			files := map[string]string{}
			if tc.file != "" {
				files["labdrian.md"] = tc.file
			}
			home := claudeHome(t, tc.settings, files)
			got, err := RetireFormerOutputStyle(filepath.Join(home, "output-styles"))
			if got != tc.want || (err != nil) != (tc.want == RetiredUnread) {
				t.Fatalf("RetireFormerOutputStyle = %q, %v, want %q", got, err, tc.want)
			}
			_, statErr := os.Stat(filepath.Join(home, "output-styles", "labdrian.md"))
			if gone := os.IsNotExist(statErr); gone != (tc.want == RetiredAbsent || tc.want == RetiredRemoved) {
				t.Errorf("the file is gone = %v after %q", gone, tc.want)
			}
		})
	}
}

func TestRetireFormerOutputStyleKeepsALinkAndNeverFollowsIt(t *testing.T) {
	copies, _ := filepath.Glob(filepath.Join("testdata", "former-output-style", "*.md"))
	home := claudeHome(t, `{"outputStyle":"trysm"}`, nil)
	target, err := filepath.Abs(copies[0])
	if err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(home, "output-styles", "labdrian.md")
	if err := os.Symlink(target, link); err != nil {
		t.Skipf("symbolic links are not available: %v", err)
	}
	got, err := RetireFormerOutputStyle(filepath.Join(home, "output-styles"))
	if err != nil || got != RetiredKept {
		t.Fatalf("RetireFormerOutputStyle over a link = %q, %v, want kept", got, err)
	}
	if _, err := os.Lstat(link); err != nil {
		t.Errorf("the link was removed: %v", err)
	}
	if _, err := os.Stat(target); err != nil {
		t.Errorf("the file the link names was removed: %v", err)
	}
}

// The settings.json is the one beside the output styles directory, whatever way the directory is written: a trailing
// slash must not make it the directory itself, where no file names the former style.
func TestRetireFormerOutputStyleFindsTheSettingsBesideTheDirectoryHoweverItIsWritten(t *testing.T) {
	copies, _ := filepath.Glob(filepath.Join("testdata", "former-output-style", "*.md"))
	shipped, err := os.ReadFile(copies[0])
	if err != nil {
		t.Fatal(err)
	}
	for name, write := range map[string]func(t *testing.T, home string) string{
		"a trailing slash": func(t *testing.T, home string) string {
			return filepath.Join(home, "output-styles") + string(filepath.Separator)
		},
		"a dot segment": func(t *testing.T, home string) string {
			return filepath.Join(home, "output-styles") + string(filepath.Separator) + "."
		},
		"a relative path": func(t *testing.T, home string) string {
			wd, err := os.Getwd()
			if err != nil {
				t.Fatal(err)
			}
			rel, err := filepath.Rel(wd, filepath.Join(home, "output-styles"))
			if err != nil {
				t.Skipf("no relative path to the sandbox: %v", err)
			}
			return rel
		},
	} {
		t.Run(name, func(t *testing.T) {
			home := claudeHome(t, `{"outputStyle":"labdrian"}`, map[string]string{"labdrian.md": string(shipped)})
			got, err := RetireFormerOutputStyle(write(t, home))
			if err != nil || got != RetiredInUse {
				t.Errorf("RetireFormerOutputStyle = %q, %v, want in-use: the settings beside the directory name the former style", got, err)
			}
			if _, err := os.Stat(filepath.Join(home, "output-styles", "labdrian.md")); err != nil {
				t.Errorf("the file the key names was removed: %v", err)
			}
		})
	}
}

func TestRetireFormerOutputStyleKeepsAFileItCannotRead(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root reads a file whatever its mode")
	}
	home := claudeHome(t, `{"outputStyle":"trysm"}`, map[string]string{"labdrian.md": "x"})
	file := filepath.Join(home, "output-styles", "labdrian.md")
	if err := os.Chmod(file, 0); err != nil {
		t.Fatal(err)
	}
	got, err := RetireFormerOutputStyle(filepath.Join(home, "output-styles"))
	if err == nil || got != RetiredUnread {
		t.Fatalf("RetireFormerOutputStyle = %q, %v, want unread with the error", got, err)
	}
	if _, err := os.Lstat(file); err != nil {
		t.Errorf("the file was removed: %v", err)
	}
}

func TestRetireFormerOutputStyleFailsWhenAShippedCopyCannotBeRemoved(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root removes a file whatever the mode of its directory")
	}
	copies, _ := filepath.Glob(filepath.Join("testdata", "former-output-style", "*.md"))
	shipped, err := os.ReadFile(copies[0])
	if err != nil {
		t.Fatal(err)
	}
	home := claudeHome(t, `{"outputStyle":"trysm"}`, map[string]string{"labdrian.md": string(shipped)})
	styles := filepath.Join(home, "output-styles")
	if err := os.Chmod(styles, 0o555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(styles, 0o755) })
	if got, err := RetireFormerOutputStyle(styles); err == nil || got == RetiredRemoved {
		t.Errorf("RetireFormerOutputStyle = %q, %v, want an error and no removal", got, err)
	}
}

// A link to a regular file is a deployed style (a dotfile manager keeps it elsewhere); a link that leads nowhere is not.
func TestInstallCountsALinkedCurrentStyleAsDeployedAndADanglingOneAsNot(t *testing.T) {
	for name, tc := range map[string]struct {
		target string
		want   string
	}{
		"a link to a file":  {"real.md", `"outputStyle": "trysm"`},
		"a link to nothing": {"missing.md", `"outputStyle": "labdrian"`},
	} {
		t.Run(name, func(t *testing.T) {
			home := claudeHome(t, `{"outputStyle":"labdrian"}`, map[string]string{"real.md": "style"})
			if err := os.Symlink(tc.target, filepath.Join(home, "output-styles", "trysm.md")); err != nil {
				t.Skipf("symbolic links are not available: %v", err)
			}
			if err := (Installer{}).Install(filepath.Join(home, "settings.json"), styleHookCommand); err != nil {
				t.Fatal(err)
			}
			if got := settingsText(t, home); !strings.Contains(got, tc.want) {
				t.Errorf("settings after Install = %s, want it to hold %s", got, tc.want)
			}
		})
	}
}
