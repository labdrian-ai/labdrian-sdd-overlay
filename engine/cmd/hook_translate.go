package main

// The place where the hook protocol meets the policies. engine/hookwire reads and writes what
// Claude Code reads and writes, and knows no policy; engine/projection, engine/gate and the
// other policies decide what a hook says, and know no wire. This file is the translation
// between the two, the one thing the composition root adds: which tools the engine gates, and
// the mapping of each decoded value to the value a policy takes and of each decision to the
// reply that says it.

import (
	"path/filepath"
	"strings"

	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/brand"
	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/gate"
	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/hookwire"
	"github.com/labdrian-ai/labdrian-sdd-overlay/engine/projection"
)

// gatedEditTools are the tools that edit a file, which the PreToolUse gate denies while the
// workflow of a bound repository is paused, matched exactly. It is the one list: README, the
// help text and the Claude Code cancellation declaration retype it in prose, and the settings
// matcher that routes these tools to the hook retypes it (settings.ProjectionEditToolMatcher);
// tests check each copy against it. A tool added here is gated only once the matcher installed
// in Claude Code names it too, which is what the test of the matcher is for.
//
// Each call returns a list of its own, as the gate has always been given one, so that nothing
// that holds the list can change it for the next hook call of the process.
func gatedEditTools() []string { return []string{"Write", "Edit", "MultiEdit", "NotebookEdit"} }

// occasionOf is what the projection hook is doing when it answers event, for the wording of a
// warning after a panic.
func occasionOf(event string) projection.Occasion {
	switch event {
	case hookwire.EventUserPromptSubmit:
		return projection.OccasionPrompt
	case hookwire.EventPreToolUse:
		return projection.OccasionToolCall
	default:
		return projection.OccasionUnknown
	}
}

// gateCall is a tool call of a PreToolUse input as the projection gate reads it. The arguments
// are read as those of a memory read, and only when the gate asks for them (projection.ToolCall):
// reading them decodes the whole input of the call, which for a file edit is the file, and the
// gate wants them for a memory read that names a project alone. So are the skill of a Skill call and
// the file of a Read (C23 M4 decision 5), each for its own tool alone.
func gateCall(in hookwire.PreToolUse) projection.ToolCall {
	return projection.ToolCall{
		Name: in.Tool,
		ReadQuery: func() projection.QueryArguments {
			q := in.Query()
			return projection.QueryArguments{Named: q.Named, Project: q.Project, AllProjects: q.AllProjects, Goal: q.Goal}
		},
		ReadSkill:    in.Skill,
		ReadFilePath: onceString(func() string { return realSkillFile(in.FilePath()) }),
	}
}

// resultCall is a tool call of a PostToolUse input as the evidence of a read reads it (C23 M7): the
// call as gateCall reads a PreToolUse one, and the record a read by id names.
func resultCall(in hookwire.PostToolUse) projection.ToolCall {
	return projection.ToolCall{
		Name: in.Tool,
		ReadQuery: func() projection.QueryArguments {
			q := in.Query()
			return projection.QueryArguments{Named: q.Named, Project: q.Project, AllProjects: q.AllProjects, Goal: q.Goal}
		},
		ReadSkill:    in.Skill,
		ReadFilePath: onceString(func() string { return realSkillFile(in.FilePath()) }),
		ReadRecordID: in.RecordID,
	}
}

// onceString is read, called at most once: the hook asks for the file of a Read several times
// (whether the gate looks at it, whether the lock is read, and the rule itself), and resolving its
// links each time could give the questions different answers if a link changed in between.
func onceString(read func() string) func() string {
	var value string
	done := false
	return func() string {
		if !done {
			value, done = read(), true
		}
		return value
	}
}

// realSkillFile is path with its symbolic links resolved when it is an absolute path to a SKILL.md
// that exists, so a skill file read through a link to the repository is the file the lock names
// (proceduralLockReader lists the real paths too); any other path is returned as it is, without
// touching the file system.
func realSkillFile(path string) string {
	if filepath.Base(path) != "SKILL.md" || !filepath.IsAbs(path) {
		return path
	}
	if real, err := filepath.EvalSymlinks(path); err == nil {
		return real
	}
	return path
}

// gateReply is what a decision of the projection gate says to Claude Code. Only a denial has a
// reason to give: an allow says nothing, or its warning.
func gateReply(r projection.GateResult) hookwire.PreToolUseReply {
	reply := hookwire.PreToolUseReply{Deny: r.Deny, Warning: r.Warning}
	if r.Deny {
		reply.Reason = r.Explanation()
	}
	return reply
}

// promptReply is what a projection says to Claude Code.
func promptReply(r projection.ProjectionResult) hookwire.PromptReply {
	return hookwire.PromptReply{Context: r.Context, Warning: r.Warning}
}

// agentGateAnswer is what 'gate-task' prints for the hook input raw: the call with the prompt
// the gate gives it, or, for everything the gate leaves alone and everything it cannot read, the
// pass-through that leaves the call as it is. It never fails, and never denies. instructions is
// the memory instructions block of the workflow the repository of a directory is bound to ("" for
// none), asked for the directory the call names, and only for a call with a prompt; nil asks
// nothing.
func agentGateAnswer(raw []byte, cfg gate.Config, instructions func(inputDir string) string, role func(subagentType string) string) []byte {
	if out, ok := rewrittenAgentCall(raw, cfg, instructions, role, hookwire.AgentCall.UpdatedInput); ok {
		return out
	}
	return hookwire.PassThrough()
}

// agentRole is the role an Agent call names: its subagent_type without the prefix a plugin install gives
// the product's own agents (trysm:builder). An agent under another prefix is another plugin's and keeps it.
// What is sent back to Claude Code still names the agent as it was launched.
func agentRole(subagentType string) string {
	if role, ours := strings.CutPrefix(subagentType, brand.Name+":"); ours && role != "" {
		return role
	}
	return subagentType
}

// pluginAgentRole is the role an Agent call names to a hook of the plugin, which judges only the plugin's
// own agents: any other name, a bare one included, is an agent of the user's and has no role, because
// Claude Code does not resolve a bare name to a plugin's agent (trysm-launch-48).
func pluginAgentRole(subagentType string) string {
	if !strings.HasPrefix(subagentType, brand.Name+":") {
		return ""
	}
	return agentRole(subagentType)
}

// rewrittenAgentCall is the answer that carries the call of raw with the prompt the gate gives it,
// written by encode, and whether there is one: it is not when the input cannot be read, when the
// gate leaves the call alone, and when the answer cannot be written. The caller says the same
// thing in each of the three cases, the pass-through, which is why they are one. encode is the
// writing of the answer, a parameter so that its failure, which cannot happen for text, is
// tested instead of read. The instructions block joins the contracts in the same rewrite (C23 M6
// decision 2), so an Agent call is rewritten once.
func rewrittenAgentCall(raw []byte, cfg gate.Config, instructions func(inputDir string) string, role func(subagentType string) string, encode func(hookwire.AgentCall, string) ([]byte, error)) ([]byte, bool) {
	call, err := hookwire.DecodeAgentCall(raw)
	if err != nil {
		return nil, false
	}
	if instructions != nil && call.Prompt != "" {
		cfg.Instructions = instructions(call.Cwd)
	}
	prompt, changed := gate.Rewrite(gate.Call{SubagentType: role(call.SubagentType), Prompt: call.Prompt}, cfg)
	if !changed {
		return nil, false
	}
	out, err := encode(call, prompt)
	if err != nil {
		return nil, false
	}
	return out, true
}
