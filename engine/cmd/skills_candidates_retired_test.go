package main

import (
	"bytes"
	"strings"
	"testing"
)

// The read-only candidate listing served only the retired procedural candidates skill, so it is
// retired with it (procedural-memory U4): `skills candidates` is an unknown verb, and neither the
// verb list, the usage nor docs/reference.md names it. The --candidate key of project-register and
// project-revise stays: it names a draft, not this verb.
func TestSkillsCandidatesIsRetired(t *testing.T) {
	var out, errOut strings.Builder
	var exits []int
	runSkillsCore(testDeps(), "candidates", []string{"candidates"}, &out, &errOut, func(c int) { exits = append(exits, c) })
	if want := "error: unknown skills verb \"candidates\" (supported: " + skillsVerbList + ")\n"; out.String() != "" || errOut.String() != want || len(exits) != 1 || exits[0] != 1 {
		t.Errorf("skills candidates: stdout %q, stderr %q, exits %v, want exit 1 and %q", out.String(), errOut.String(), exits, want)
	}
	for _, verb := range strings.Split(skillsVerbList, ", ") {
		if verb == "candidates" {
			t.Errorf("the verb list still names candidates: %s", skillsVerbList)
		}
	}
	var help bytes.Buffer
	usage(&help)
	for name, text := range map[string]string{"usage": help.String(), "docs/reference.md": readRepositoryFile(t, "docs/reference.md")} {
		for _, line := range strings.Split(text, "\n") {
			if strings.HasPrefix(strings.TrimSpace(line), "candidates ") || strings.Contains(line, "status, candidates, validate") {
				t.Errorf("%s still names the skills candidates verb: %q", name, line)
			}
		}
		if !strings.Contains(text, "--candidate <key>") {
			t.Errorf("%s no longer names the --candidate key of project-register and project-revise", name)
		}
	}
}
