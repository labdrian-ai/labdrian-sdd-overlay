package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDataDirIsTheOneTheInstallationHas(t *testing.T) {
	for name, tc := range map[string]struct {
		dirs []string
		link bool
		want string
	}{
		"a fresh home":                 {want: ".trysm"},
		"not moved yet":                {dirs: []string{".labdrian-overlay"}, want: ".labdrian-overlay"},
		"moved, with the link":         {dirs: []string{".trysm"}, link: true, want: ".trysm"},
		"both, which the move refuses": {dirs: []string{".trysm", ".labdrian-overlay"}, want: ".trysm"},
	} {
		t.Run(name, func(t *testing.T) {
			home := t.TempDir()
			for _, dir := range tc.dirs {
				if err := os.Mkdir(filepath.Join(home, dir), 0o700); err != nil {
					t.Fatal(err)
				}
			}
			if tc.link {
				if err := os.Symlink(".trysm", filepath.Join(home, ".labdrian-overlay")); err != nil {
					t.Fatal(err)
				}
			}

			got := dataDir(home)

			if want := filepath.Join(home, tc.want); got != want {
				t.Errorf("dataDir = %q, want %q", got, want)
			}
		})
	}
}

func TestEveryDefaultPathFollowsAnInstallationThatHasNotMoved(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv(stateDirEnvVar, "")
	t.Setenv(vaultsFileEnvVar, "")
	former := filepath.Join(home, ".labdrian-overlay")
	if err := os.Mkdir(former, 0o700); err != nil {
		t.Fatal(err)
	}

	for name, tc := range map[string]struct{ got, want string }{
		"the install-state directory": {defaultRegisterStateDir(), filepath.Join(former, "longterm-mem")},
		"the state directory":         {defaultStateDir(), filepath.Join(former, "longterm-mem")},
		"the binary":                  {defaultRegisterBinaryPath(), filepath.Join(former, "bin", "longterm-mem")},
		"the vault registry":          {defaultVaultsPath(), filepath.Join(former, "vaults.json")},
	} {
		if tc.got != tc.want {
			t.Errorf("%s = %q, want %q", name, tc.got, tc.want)
		}
	}
}
