package agentgen

// The role agents of per-role design v3 (docs/architecture/role-design/per-role-design-v3.md, sections
// 2 and 5): one table of what differs between the runtimes, and the projection of the source of a
// role (roles/<role>/body.md) into the file of each of them.

import (
	"fmt"
	"strings"

	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/brand"
)

// memoryLine is the second line of the core prefix every role body starts with: it sends the role to
// memorycard for the artifacts the prompt locates. A role with no memorycard tool in its list is not
// sent there, so the projection drops the line for it (slice 2 of the design, L3). memorycard replaced
// Engram as the memory store: Engram is frozen, read-only history, so no role lists an Engram tool.
const memoryLine = "Read every artifact the prompt locates (file path, or memorycard topic via mem_search, then mem_get) before acting. A missing required locator is a blocker: report it, never substitute another store."

// byIDLine takes the place of memoryLine in the files of a role that can read memorycard by id but
// cannot search it (the verifier, which per-role design v3 keeps from searching memory): the prompt
// gives it a memorycard id, never a topic.
const byIDLine = "Read every artifact the prompt locates (file path, or memorycard id via mem_get) before acting. A missing required locator is a blocker: report it, never substitute another store."

// The three tiers of the tier table (skills/role-chain/references/models.md), which holds the model id
// of each tier on Claude Code.
const (
	tierFrontier = "frontier"
	tierMid      = "mid"
	tierLight    = "light"
)

// role is what the files of the runtimes hold for one role.
type role struct {
	name        string
	description string
	// tier is the model tier of the role (models.md of skills/role-chain); the ids of each runtime come from
	// the tier table there, not from this file.
	tier string
	// effort is how hard the role thinks. The owner set three tiers (per-role design v3, D15): frontier
	// and mid think at medium, light at low. The Claude file takes none, so it is recorded here only.
	effort string
	// tools are the tools of the role in the names of Claude Code, in the order its agent file lists
	// them. The Claude files that existed before the generator are the oracle for these lists, byte
	// for byte.
	tools []string
	// skills are the skills Claude Code loads into the role's context when it starts. A role that is told
	// to follow a skill lists it here: it has no tool to load a skill, and an agent of a plugin does not
	// know where the file of one is. The name is bare, which resolves in a plugin install and in an
	// install that deploys the skills under the user's level.
	skills []string
}

// roles are the four roles of the builder mode, in the order of the chain.
var roles = []role{
	{
		name:        "builder",
		description: "Implements the tasks a " + brand.Name + " workflow names, or fixes confirmed ledger ids, and reports the evidence of each work unit.",
		tier:        tierMid,
		effort:      "medium",
		tools: []string{
			"Read", "Edit", "Write", "Glob", "Grep", "Bash",
			"mcp__memorycard__mem_search", "mcp__memorycard__mem_get", "mcp__memorycard__mem_save", "mcp__memorycard__mem_update",
			"mcp__codegraph__codegraph_explore",
		},
		skills: []string{"test-first"},
	},
	{
		name:        "sweeper",
		description: "Removal-only cleanup of dead code and stale prose that a work unit left behind; commits one chore(sweep) commit or none.",
		tier:        tierMid,
		effort:      "medium",
		tools: []string{
			"Read", "Edit", "Glob", "Grep", "Bash",
			"mcp__memorycard__mem_search", "mcp__memorycard__mem_get",
			"mcp__codegraph__codegraph_explore",
		},
	},
	{
		name:        "reviewer",
		description: "Reviewer role, the read-only reader of a committed diff and its detached worktree (send base, head, diff_sha256, the diff, the worktree path and the lens rows); returns one JSON object of findings.",
		tier:        tierFrontier,
		effort:      "medium",
		tools:       []string{"Read", "Grep", "Glob"},
	},
	{
		name:        "verifier",
		description: "Verifier role, runs the checks a prompt names and reproduces the findings it lists (send the finding ids, the exact checks and the worktree); returns reproduced, not-reproduced or not-run per id, or, with no finding id, the report of an exemption, each check as pass, fail or not-run.",
		tier:        tierFrontier,
		effort:      "medium",
		tools:       []string{"Read", "Grep", "Glob", "Bash", "mcp__memorycard__mem_get"},
	},
}

// sourcePath is where the source of the role is, as a slash-separated path under the repository root.
func (r role) sourcePath() string { return "roles/" + r.name + "/body.md" }

// hasMemoryTool says whether the role can reach memorycard: one of its tools is a tool of the
// memorycard server.
func (r role) hasMemoryTool() bool {
	for _, tool := range r.tools {
		if strings.HasPrefix(tool, "mcp__memorycard__") {
			return true
		}
	}
	return false
}

// hasTool says whether the role holds the tool of that name.
func (r role) hasTool(name string) bool {
	for _, tool := range r.tools {
		if tool == name {
			return true
		}
	}
	return false
}

// body is what the three files of the role carry after their frontmatter: its source, without the
// line that sends it to memorycard when it has no memorycard tool, and with byIDLine in its place when
// it can read memorycard by id but cannot search it (the verifier), so no role is told to call a tool
// it does not hold.
func (r role) body(source string) (string, error) {
	if r.hasMemoryTool() && r.hasTool("mcp__memorycard__mem_search") {
		return source, nil
	}
	if strings.Count(source, memoryLine+"\n") != 1 {
		return "", fmt.Errorf("the line of the core prefix that sends a role to memorycard is not there exactly once, and %s has no memorycard search to keep it for", r.name)
	}
	if r.hasTool("mcp__memorycard__mem_get") {
		return strings.Replace(source, memoryLine+"\n", byIDLine+"\n", 1), nil
	}
	return strings.Replace(source, memoryLine+"\n", "", 1), nil
}

// project makes the Claude file of the role from its source.
func (r role) project(source string, models ModelTable) ([]Artifact, error) {
	file, err := r.projectClaude(source, models)
	if err != nil {
		return nil, err
	}
	return []Artifact{file}, nil
}

// claudeFile is the Claude agent file: the four keys of claudeKeys, the skills line of a role that
// preloads skills, a blank line and the body.
func (r role) claudeFile(model, body string) string {
	skills := ""
	if len(r.skills) > 0 {
		skills = "\n" + claudeSkillsKey + ": [" + strings.Join(r.skills, ", ") + "]"
	}
	return "---\nname: " + r.name + "\ndescription: " + r.description + "\nmodel: " + model +
		"\ntools: " + strings.Join(r.tools, ", ") + skills + "\n---\n\n" + body
}

// projectClaude makes the Claude file of a role: its source and the model of its tier from the table.
func (r role) projectClaude(source string, models ModelTable) (Artifact, error) {
	model, err := models.ID(r.tier, runtimeClaude)
	if err != nil {
		return Artifact{}, err
	}
	body, err := r.body(source)
	if err != nil {
		return Artifact{}, err
	}
	return Artifact{Path: "agents/" + r.name + ".md", Content: r.claudeFile(model, body)}, nil
}
