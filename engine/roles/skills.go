package roles

import (
	"regexp"

	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/skillid"
)

// skillMention is the one form in which a role body names a skill: the id in backticks, then the
// word skill. The id is the form of a directory under skills/. SkillsNamed also requires that the word
// ends there (RE2 has no lookahead, so it reads the byte after the match).
var skillMention = regexp.MustCompile("`(" + skillid.Pattern + ")` skill")

// SkillsNamed is the skill ids a role body names in the form "`<id>` skill", in the order of first
// mention, each once. The word skill ends there: "`<id>` skills" and "`<id>` skill-set" name nothing.
// This is the one reading of a body that says which skills
// it names: the generator checks each exists.
func SkillsNamed(body string) []string {
	var ids []string
	seen := map[string]bool{}
	for _, m := range skillMention.FindAllStringSubmatchIndex(body, -1) {
		if m[1] < len(body) && skillid.WordChar(body[m[1]]) {
			continue
		}
		id := body[m[2]:m[3]]
		if !seen[id] {
			seen[id] = true
			ids = append(ids, id)
		}
	}
	return ids
}
