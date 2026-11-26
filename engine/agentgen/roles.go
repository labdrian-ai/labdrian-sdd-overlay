package agentgen

// The role agents of per-role design v3 (docs/architecture/role-design/per-role-design-v3.md, sections
// 2 and 5): one table of what differs between the runtimes, and the projection of the source of a
// role (roles/<role>/body.md) into the file of each of them.

import (
	"fmt"
	"strings"
)

// memoryLine is the second line of the core prefix every role body starts with: it sends the role to
// memorycard for the artifacts the prompt locates. A role with no memorycard tool in its list is not
// sent there, so the projection drops the line for it (slice 2 of the design, L3). memorycard replaced
// Engram as the memory store: Engram is frozen, read-only history (longterm-mem reads it), so no role
// lists an Engram tool.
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
}

// claudeOnlyRole is a role with a Claude file alone, and the only kind of role that can carry a license
// notice (T3c-f of odd/tasks/merge-playbook-into-sdd-overlay.md, L51): a role of roles or the foreman cannot
// set the fields, because the type of those has none.
type claudeOnlyRole struct {
	role
	// notice is the name of a license file in roles/<name>/ whose text the Claude file carries as comment
	// lines of its frontmatter (T3c-b, L47): the license of the source travels with the copy and adds no
	// prompt text.
	notice string
	// origin is the source repository the material of the notice comes from, as roles/<name>/PROVENANCE.md
	// names it on its Source repository line. The header of the notice names it (L52).
	origin string
	// licenseName is the name of the license as the first line of the notice file states it. The header of
	// the notice names it (L52).
	licenseName string
}

// roles are the eight roles in the order of the table of per-role design v3, section 2.
var roles = []role{
	{
		name:        "builder",
		description: "Implements the tasks a labdrian workflow names, or fixes confirmed ledger ids, and reports the evidence of each work unit.",
		tier:        tierMid,
		effort:      "medium",
		tools: []string{
			"Read", "Edit", "Write", "Glob", "Grep", "Bash",
			"mcp__memorycard__mem_search", "mcp__memorycard__mem_get", "mcp__memorycard__mem_save", "mcp__memorycard__mem_update",
			"mcp__codegraph__codegraph_explore",
		},
	},
	{
		name:        "shaper",
		description: "Writes the Specs and Tasks of the feature document of a labdrian workflow and returns open product decisions as risks.",
		tier:        tierFrontier,
		effort:      "medium",
		tools: []string{
			"Read", "Edit", "Write", "Grep", "Glob",
			"mcp__memorycard__mem_search", "mcp__memorycard__mem_get", "mcp__memorycard__mem_save",
			"mcp__codegraph__codegraph_explore",
		},
	},
	{
		name:        "polisher",
		description: "Polisher role, the read-only blind judge of an immutable target (judgment-day launches it for both judges); returns one JSON findings object.",
		tier:        tierMid,
		effort:      "medium",
		tools: []string{
			"Read", "Glob", "Grep",
			"mcp__memorycard__mem_search", "mcp__memorycard__mem_get",
			"mcp__codegraph__codegraph_explore",
		},
	},
	{
		name:        "prototyper",
		description: "Answers listed feasibility questions with throwaway spikes in a disposable worktree and returns kill, narrow or continue per question.",
		tier:        tierMid,
		effort:      "medium",
		tools: []string{
			"Read", "Glob", "Grep", "Bash", "Write", "Edit",
			"mcp__memorycard__mem_search", "mcp__memorycard__mem_get",
		},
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
	{
		name:        "delivery",
		description: "Closes the feature document of a finished labdrian workflow in place with a final Log entry, recording unfinished work as unfinished.",
		tier:        tierLight,
		effort:      "low",
		tools: []string{
			"Read", "Edit", "Write", "Glob", "Bash",
			"mcp__memorycard__mem_search", "mcp__memorycard__mem_get", "mcp__memorycard__mem_save",
			"mcp__codegraph__codegraph_explore",
		},
	},
}

// foreman is the parent of the role chain (S2 of odd/tasks/labdrian-orchestrator-opencode.md): the agent a
// main session runs as, which talks with the owner and launches the eight roles. It is not one of them:
// the closed role vocabulary of engine/roles has no foreman, and it has two files here, the Claude one and the OpenCode one (S5).
// Its model is the frontier row of the tier table, as the parent's is (S18, models.md of role-chain). Its
// tools are the Claude names; the subagent tool is Agent (T1 of the feature), which the eight roles never
// hold. AskUserQuestion shows the owner a question menu; in OpenCode it keeps the question tool (T48, L134).
// It writes only the feature document: the Edit and Write it holds are a limit of its instructions,
// not of its tool list (S16 B8).
var foreman = role{
	name:        "foreman",
	description: "Talks with the owner and drives the labdrian workflow: entry, the role chain and closure; writes only the feature document.",
	tier:        tierFrontier,
	// Its OpenCode file keeps the skill tool (S7): the recorded run of S13 loads a skill body in its session.
	tools: []string{
		"Read", "Grep", "Glob", "Edit", "Write", "Bash", "Agent", "AskUserQuestion",
		"mcp__memorycard__mem_search", "mcp__memorycard__mem_get", "mcp__memorycard__mem_save", "mcp__memorycard__mem_update",
		"mcp__codegraph__codegraph_explore",
	},
}

// claudeOnlyRoles are the roles that have a Claude file and no Pi, Codex or OpenCode file. The classifier
// is off the role chain (L10 of odd/tasks/merge-playbook-into-sdd-overlay.md) and Claude Code only (OD-7,
// L21): the learning loop is deployed there alone. It has no effort, because the Claude file takes none
// (claudeKeys), and no memorycard tool, so body drops the line of the core prefix that sends a role there.
// The classifier is read-only by its tools (owner, L47): Claude Code enforces it, and its rows are appended
// by the parent (T4). Its file carries the MIT notice of roles/classifier/LICENSE as frontmatter comments.
var claudeOnlyRoles = []claudeOnlyRole{
	{
		role: role{
			name:        "classifier",
			description: "Classifier role, off the role chain, read-only: classifies the findings one review kept (send them, the review identifier and date, the evidence page path, the general rules path and the evidence index) by the classify rules, and returns the Kinds and Evidence rows for the parent to append to docs/wiki/evidence.md.",
			tier:        tierMid,
			tools:       []string{"Read", "Grep", "Glob"},
		},
		notice:      "LICENSE",
		origin:      "andresfrei/playbook",
		licenseName: "MIT License",
	},
}

// sourcePath is where the source of the role is, as a slash-separated path under the repository root.
func (r role) sourcePath() string { return "roles/" + r.name + "/body.md" }

// noticePath is where the license file of the role is, as a slash-separated path under the repository
// root; it is empty when the role carries no notice.
func (r claudeOnlyRole) noticePath() string {
	if r.notice == "" {
		return ""
	}
	return "roles/" + r.name + "/" + r.notice
}

// noticeHeader is the first comment line of the notice, with no line break: it names the origin and the license,
// taken from the origin and licenseName fields of the role (L52).
func (r claudeOnlyRole) noticeHeader() string {
	return "# This agent includes material from " + r.origin + " under the " + r.licenseName + " below; see roles/" + r.name + "/PROVENANCE.md in the source repository."
}

// noticeRole is the Claude-only role of that name that carries a notice.
func noticeRole(name string) (claudeOnlyRole, bool) {
	for _, r := range claudeOnlyRoles {
		if r.name == name && r.notice != "" {
			return r, true
		}
	}
	return claudeOnlyRole{}, false
}

// noticeComments are the frontmatter comment lines that carry the license text: a header line that names
// the origin and the license, taken from the origin and licenseName fields of the role (L52), a "#" line,
// then each line of the text as "# " plus the line, or "#" for a blank one.
func (r claudeOnlyRole) noticeComments(text string) string {
	out := r.noticeHeader() + "\n#\n"
	for _, line := range strings.Split(strings.TrimSuffix(text, "\n"), "\n") {
		if line == "" {
			out += "#\n"
		} else {
			out += "# " + line + "\n"
		}
	}
	return out
}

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
	file, err := r.projectClaude(source, "", models)
	if err != nil {
		return nil, err
	}
	return []Artifact{file}, nil
}

// claudeFile is the Claude agent file: the four keys of claudeKeys, a blank line and the body. A role
// with a license notice carries its comment lines (claudeOnlyRole.noticeComments, empty for none) right
// after the opening ---; with none, the file is as it was before notices.
func (r role) claudeFile(model, notice, body string) string {
	return "---\n" + notice + "name: " + r.name + "\ndescription: " + r.description + "\nmodel: " + model +
		"\ntools: " + strings.Join(r.tools, ", ") + "\n---\n\n" + body
}

// projectClaude makes the Claude file of a role that has no Pi or Codex file (the foreman and the roles
// of claudeOnlyRoles): its source, the comment lines of its notice (empty for none), the model of its tier
// from the table, and no Pi or Codex file.
func (r role) projectClaude(source, notice string, models ModelTable) (Artifact, error) {
	model, err := models.ID(r.tier, runtimeClaude)
	if err != nil {
		return Artifact{}, err
	}
	body, err := r.body(source)
	if err != nil {
		return Artifact{}, err
	}
	return Artifact{Path: "agents/" + r.name + ".md", Content: r.claudeFile(model, notice, body)}, nil
}
