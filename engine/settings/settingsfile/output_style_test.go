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
