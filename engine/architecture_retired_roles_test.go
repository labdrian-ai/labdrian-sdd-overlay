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
	exemptGuardU7     = "the builder guard reads the `shaped: L<n>` marks and the shaper Log entries of odd/tasks until U7 rewrites it over docs/playbook/works (playbook-v5-convergence-24)"
	exemptOddDocU7    = "pins the text of the skill odd-feature-doc, which names the foreman, the shaper and delivery until U7 retires it"
	exemptMigration   = "an older install wrote a foreman agent key or the shaper clearance guard: install prunes it, so the code and its fixtures must name the old value"
	exemptGuardCommit = "describes or pins the text of the builder guard, which names the shaper until U7"
)

// exemptFromRetiredRoles maps a path under engine/ to the reason it may still name a retired role.
var exemptFromRetiredRoles = map[string]string{
	"cmd/roles_builder_guard.go":                  exemptGuardU7,
	"cmd/roles_builder_guard_test.go":             exemptGuardU7,
	"cmd/roles_builder_guard_docs_test.go":        exemptGuardU7,
	"cmd/usage.go":                                exemptGuardU7 + "; and the foreman key install prunes",
	"cmd/workflow_open_test.go":                   exemptGuardU7,
	"oddtask/oddtask.go":                          exemptGuardU7,
	"oddtask/oddtask_test.go":                     exemptGuardU7,
	"oddtask/reason.go":                           exemptGuardU7,
	"oddtask/app/guard.go":                        exemptGuardU7,
	"oddtask/app/guard_test.go":                   exemptGuardU7,
	"settings/builder_guard.go":                   exemptGuardU7,
	"settings/settingsfile/builder_guard_test.go": exemptGuardU7,
	"capability/declarations.go":                  exemptGuardCommit,
	"capability/declarations_test.go":             exemptGuardCommit,
	"status/status.go":                            exemptGuardCommit,
	"status/status_test.go":                       exemptGuardCommit,
	"runtime/claude_test.go":                      exemptGuardCommit,
	"workflow/app/open_test.go":                   exemptGuardU7,
	"architecture_edges_test.go":                  exemptGuardCommit,
	"architecture_test.go":                        exemptGuardCommit,
	"skills/foreman_restored_duties_test.go":      exemptOddDocU7,
	"skills/foreman_skills_test.go":               exemptOddDocU7,
	"skills/odd_role_skills_artifact_test.go":     exemptOddDocU7,
	"skills/odd_role_skills_registry_test.go":     exemptOddDocU7,
	"settings/identity.go":                        exemptMigration,
	"settings/main_agent.go":                      exemptMigration,
	"settings/main_agent_test.go":                 exemptMigration,
	"settings/settingsfile/approve_guard_test.go": exemptMigration,
	"settings/settingsfile/golden_unix_test.go":   exemptMigration,
	"settings/settingsfile/settings_test.go":      exemptMigration,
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
