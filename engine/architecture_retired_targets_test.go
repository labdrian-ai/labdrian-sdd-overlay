package guard

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
)

// The overlay targets Claude Code alone (playbook-v5-convergence-6). Codex, OpenCode and Pi are retired
// targets: no Go file of the engine names one, so no code of the engine can still deploy to it, read its
// files or say it supports it. This guard reads every .go file under engine/ and fails on a line that
// names a retired target as a word: codex, opencode, pi, gentle-pi, and the two packages that served Pi,
// pipkg and piguard.
//
// "labdrian-orchestrator-opencode" is not a mention: it is the name of an earlier work of this
// repository (odd/tasks/labdrian-orchestrator-opencode.md), which comments cite as the place a decision
// was made, and it is taken out of the line before the line is read.
//
// A file or directory in exemptFromRetiredTargets is read for what it is, and each entry says why. An
// exemption is deleted with the last mention it covers: one that covers none fails the guard, so none is
// left behind (the way knownDebt works in architecture_test.go).
var retiredTarget = regexp.MustCompile(`(?i)(?:^|[^\w-])(codex|opencode|pipkg|piguard|gentle-pi|pi)(?:$|[^\w])`)

// citedWork is the earlier work whose name holds a retired target.
const citedWork = "labdrian-orchestrator-opencode"

// exemptFromRetiredTargets maps a path under engine/, or a directory with a trailing slash, to the reason
// it may still name a retired target.
var exemptFromRetiredTargets = map[string]string{
	// The skill registry lists the skill directories of the agents it scans, one of the twenty and more
	// agents of the machine among them. They are directory names read from the machine, not targets the
	// overlay deploys to.
	"skillregistry/": "the scan list of the skill registry names the skill directories of other agents",

	// The shaper's clearance is a record the Pi dialog wrote ("channel.runtime must be pi"), and its
	// guards, readiness text and commands say so. The role is retired with the shaper by U4.
	"shaper/":               "retired with the shaper role by U4 of playbook-v5-convergence",
	"cmd/shaper.go":         "retired with the shaper role by U4 of playbook-v5-convergence",
	"cmd/shaper_test.go":    "retired with the shaper role by U4 of playbook-v5-convergence",
	"cmd/shaper_v2_test.go": "retired with the shaper role by U4 of playbook-v5-convergence",
	"cmd/shaper_v3_test.go": "retired with the shaper role by U4 of playbook-v5-convergence",
	"cmd/usage.go":          "the usage of the shaper verbs names the Pi dialog; retired with the shaper by U4",
	"cmd/deps.go":           "the shaper refuses to run inside a gentle-pi agent child; retired with the shaper by U4",
	"cmd/deps_test.go":      "the shaper refuses to run inside a gentle-pi agent child; retired with the shaper by U4",

	// These tests pin the text of files outside engine/ that U3c and U4 rewrite; each is edited with
	// the file it pins.
	"cmd/roles_builder_guard_docs_test.go":         "pins README and CHANGELOG text; U3c",
	"shelltest/memory_live_acceptance_test.go":     "pins tools/memory-live-acceptance/run.sh, which names Codex and Pi; U3c",
	"skills/procedural_candidate_contract_test.go": "pins skills/_shared/procedural-candidate-detection.md; U3c",
	"skills/role_chain_artifact_test.go":           "pins skills/role-chain references; U4",
}

func TestNoGoFileOfTheEngineNamesARetiredTarget(t *testing.T) {
	covered := map[string]bool{}
	err := filepath.WalkDir(".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		slash := filepath.ToSlash(path)
		if d.IsDir() || !strings.HasSuffix(slash, ".go") || slash == "architecture_retired_targets_test.go" {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		key, exempt := exemptionOf(slash)
		for i, line := range strings.Split(string(data), "\n") {
			if !retiredTarget.MatchString(strings.ReplaceAll(line, citedWork, "")) {
				continue
			}
			if exempt {
				covered[key] = true
				continue
			}
			t.Errorf("%s:%d names a retired target: %s", slash, i+1, strings.TrimSpace(line))
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	var unused []string
	for key := range exemptFromRetiredTargets {
		if !covered[key] {
			unused = append(unused, key)
		}
	}
	sort.Strings(unused)
	for _, key := range unused {
		t.Errorf("%s is exempt (%s) and names no retired target: delete the exemption", key, exemptFromRetiredTargets[key])
	}
}

// TestTheRetiredTargetGuardReadsWordsAndNotPartsOfWords pins the reading of a line: the names are found as
// words, and a word that only holds one is not a mention.
func TestTheRetiredTargetGuardReadsWordsAndNotPartsOfWords(t *testing.T) {
	for line, want := range map[string]bool{
		`runs under Codex`:                        true,
		`.opencode/skills`:                        true,
		`the Pi package`:                          true,
		`gentle-pi child`:                         true,
		`pipkg build`:                             true,
		`"pi"`:                                    true,
		`api, pivot, pie, spice, piped, topic`:    false,
		`CODEXES and opencodes are other words`:   false,
		`labdrian-orchestrator-opencode T46`:      false,
		`a pi-claude-cli id`:                      true,
		fmt.Sprintf("%s and Pi", citedWork):       true,
		`no mention of a runtime, only of Claude`: false,
	} {
		if got := retiredTarget.MatchString(strings.ReplaceAll(line, citedWork, "")); got != want {
			t.Errorf("%q: names a retired target = %v, want %v", line, got, want)
		}
	}
}

// exemptionOf is the key of the exemption that covers path, and whether one does.
func exemptionOf(path string) (string, bool) {
	if _, ok := exemptFromRetiredTargets[path]; ok {
		return path, true
	}
	for key := range exemptFromRetiredTargets {
		if strings.HasSuffix(key, "/") && strings.HasPrefix(path, key) {
			return key, true
		}
	}
	return "", false
}
