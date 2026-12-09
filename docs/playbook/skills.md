# Skills for building this repository

These are the skills and tools the agent uses to build this repository, not the skills the product ships (those are in `skills/` and `skills.registry.yaml`).

| Job | Tool |
|---|---|
| Structure, call flow, impact | CodeGraph (`codegraph_explore`), only where the Claude instance has it; the playbook instance (`~/.claude-instances/playbook`) does not (audit-2026-11-25-7) |
| Memory across sessions | memorycard (MCP) for sessions and learnings; decisions and open work stay in the wiki and its works (audit-2026-11-27-2); Engram is frozen read-only |
| Procedural memory: learn from the works | The skill `procedure-learning` in `skills/`, run before playbook's `audit-learning`: it proposes a rule for a failure recovered the same way in two works, or a skill for a procedure left only in "Left open by the review" sections, and the agent accepts and writes it (procedural-memory-7); `audit-learning` does the rest and writes `Learned:`, unless `procedure-learning` ends without handing over and writes it itself (procedural-memory-8). A memory search, when loaded, gives only hints (procedural-memory-1 to -6) |
| Define, close, audit | playbook skills `define`, `close`, `audit`; `release` is available but unused here, since `Versioning:` is never (audit-2026-11-27-1) |
| Feature work in progress | `docs/playbook/works/<work>/spec.md` and `decisions.md`; `odd/tasks/` is history (playbook-v5-convergence-5) |
| Build a risky unit | `Build mode: builder`: the agents `builder`, `sweeper`, `reviewer` and `verifier`, generated from `roles/` (playbook-v5-convergence-8). They exist where `trysm apply` deploys, `~/.claude/agents/`; a Claude instance with its own config directory and no `agents/`, as the playbook instance, has only the plugin's agents `auditor`, `builder` and `reviewer`, of which `builder` and `reviewer` build (skills-approval-gate-4) |
| Measure tokens, time and hook latency | `tools/session-baseline` (`sessions`, `hooks`), run by hand and not deployed; numbers in [baseline.md](works/trysm-efficiency/baseline.md) (trysm-efficiency-2, trysm-efficiency-3) |
| Package trysm as a Claude Code plugin | The skill `trysm-plugin` in `skills/`, with its facts and their sources in `references/plugin-facts.md` (trysm-launch-14) |
| Search the code broadly | The agent `Explore`, installed by `trysm apply` from `agents/Explore.md` on haiku, read-only (trysm-efficiency-9); in an instance without it, Claude Code's built-in `Explore` answers (audit-2026-12-01-2) |

The playbook is installed as a plugin and never copied (playbook-v5-convergence-2). Open: how jobs split between the playbook and the project's own earlier method (`odd/`, `openspec/`); the tools part of the audit raises it.
