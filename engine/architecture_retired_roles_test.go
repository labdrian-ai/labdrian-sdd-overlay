package guard

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
)

// The overlay keeps four execution roles: builder, sweeper, reviewer and verifier (playbook-v5-convergence-8,
// -22). Foreman, shaper, estimator, prototyper, polisher and classifier are retired, and "delivery" is no longer
// a role: the chain ends at the verifier. This guard reads every .go file under engine/ and fails on a line
// that names a retired role as a word, so no code of the engine can still route to one, write its records or
// say it exists. A file in exemptFromRetiredRoles is read for what it is, and each entry says why. An
// exemption is deleted with the last mention it covers: one that covers none fails the guard.
var retiredRole = regexp.MustCompile(`(?i)(?:^|[^\w-])(foreman|shaper|estimator|prototyper|polisher|classifier)(?:$|[^\w-])`)

const (
	exemptMigration = "an older install wrote a foreman agent key or the shaper clearance guard: install prunes it, so the code and its fixtures must name the old value"
)

// exemptFromRetiredRoles maps a path under engine/ to the reason it may still name a retired role.
var exemptFromRetiredRoles = map[string]string{
	"settings/identity.go":                        exemptMigration,
	"settings/main_agent.go":                      exemptMigration,
	"settings/main_agent_test.go":                 exemptMigration,
	"settings/settingsfile/approve_guard_test.go": exemptMigration,
	"settings/settingsfile/golden_unix_test.go":   exemptMigration,
	"settings/settingsfile/settings_test.go":      exemptMigration,
	"capability/declarations.go":                  exemptMigration,
	"cmd/usage.go":                                exemptMigration,
	"cmd/main_agent_files_test.go":                exemptMigration,
	"cmd/main_agent_notice_test.go":               exemptMigration,
	"cmd/hook_golden_guards_test.go":              exemptMigration,
	"cmd/hook_golden_test.go":                     exemptMigration,
	"cmd/live_guard_test.go":                      exemptMigration,
	"cmd/status_callers_test.go":                  exemptMigration,
	"cmd/status_golden_test.go":                   exemptMigration,
}

func TestNoGoFileOfTheEngineNamesARetiredRole(t *testing.T) {
	covered := map[string]bool{}
	err := filepath.WalkDir(".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		slash := filepath.ToSlash(path)
		if d.IsDir() || !strings.HasSuffix(slash, ".go") || slash == "architecture_retired_roles_test.go" {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		_, exempt := exemptFromRetiredRoles[slash]
		for i, line := range strings.Split(string(data), "\n") {
			if !retiredRole.MatchString(line) {
				continue
			}
			if exempt {
				covered[slash] = true
				continue
			}
			t.Errorf("%s:%d names a retired role: %s", slash, i+1, strings.TrimSpace(line))
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	var unused []string
	for key := range exemptFromRetiredRoles {
		if !covered[key] {
			unused = append(unused, key)
		}
	}
	sort.Strings(unused)
	for _, key := range unused {
		t.Errorf("%s is exempt (%s) and names no retired role: delete the exemption", key, exemptFromRetiredRoles[key])
	}
}

// TestTheRetiredRoleGuardReadsWordsAndNotPartsOfWords pins the reading of a line.
func TestTheRetiredRoleGuardReadsWordsAndNotPartsOfWords(t *testing.T) {
	for line, want := range map[string]bool{
		`the Shaper designs`:         true,
		`"agent":"foreman"`:          true,
		`the polisher's findings`:    true,
		`a token estimator`:          true,
		`shaped: L3`:                 false,
		`ShapeReceipt and reshaper`:  false,
		`a foreman-less chain`:       false,
		`builder, sweeper, reviewer`: false,
	} {
		if got := retiredRole.MatchString(line); got != want {
			t.Errorf("%q: names a retired role = %v, want %v", line, got, want)
		}
	}
}
