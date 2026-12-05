# Inventory of the trysm plugin

Status: accepted (trysm-launch-17). What U6 puts in the plugin, of the 23 skills of `skills.registry.yaml`, the support folder `skills/_shared`, and the agents of `agents/`. Licenses are what each `SKILL.md` declares; sources and full notices are in [NOTICE](../../../../NOTICE).

A skill ships when it belongs to the core (trysm-launch-11) and works for a stranger who has Claude Code and the playbook plugin (trysm-launch-2, -6).

## Skills that ship: 17, plus `_shared`

| Skill | License | Origin |
|---|---|---|
| `anti-generic-design` | Apache-2.0 | project |
| `branch-pr` | MIT | gentle-ai |
| `chained-pr` | Apache-2.0 | gentle-ai |
| `cognitive-doc-design` | Apache-2.0 | gentle-ai |
| `comment-writer` | Apache-2.0 | gentle-ai |
| `go-testing` | Apache-2.0 | gentle-ai |
| `issue-creation` | Apache-2.0 | gentle-ai |
| `judgment-day` | Apache-2.0 | gentle-ai |
| `role-chain` | MIT | project |
| `security-audit` | MIT | Cloudflare |
| `skill-creator` | Apache-2.0 | gentle-ai |
| `skill-improver` | Apache-2.0 | gentle-ai |
| `skill-registry` | MIT | gentle-ai |
| `sweeper` | MIT | project |
| `systemic-issue-triage` | Apache-2.0 | gentle-ai |
| `test-first` | MIT | project |
| `work-unit-commits` | Apache-2.0 | gentle-ai |
| `_shared` (not invokable) | MIT | project; its `SKILL.md` from gentle-ai |

## Skills that stay out: 6

| Skill | Why |
|---|---|
| `adhd-output` | The owner's personal reply style, on for every reply from the first message |
| `chat-thread-analyzer` | Analyzes the chats of one product, Genesis, and needs read access to its PostgreSQL |
| `knowledge-ingestion` | Needs `longterm-mem`, which is out of the launch (trysm-launch-11) |
| `memory-plan` | Reads memory plans over Engram and `longterm-mem`, neither in the plugin |
| `procedural-candidates` | Stores its records in memorycard, which the plugin does not carry |
| `trysm-plugin` | Used to build this repository, not by who installs it |

## Agents

| Agent | In the plugin | Why |
|---|---|---|
| `builder` | Ships | The role chain and the review gates |
| `reviewer` | Ships | The role chain and the review gates |
| `sweeper` | Ships | The role chain |
| `verifier` | Ships | The role chain and the review gates |
| `Explore` | Stays out | A plugin's agent is registered as `trysm:Explore`; the docs name only a user or project agent as overriding the built-in `Explore` (read 2026-12-05, https://code.claude.com/docs/en/sub-agents), so shipped it would be a second search agent |

## What U6 has to handle

- A plugin's agents and skills are namespaced, as `trysm:builder` (https://code.claude.com/docs/en/plugins-reference, read 2026-12-05). The builder guard matches the `subagent_type` `builder` exactly (`engine/cmd/roles_builder_guard.go`), and skills and agents name each other without the prefix. Not tried in a session.
- `LICENSE`, `NOTICE` and `LICENSES/` have to be inside the plugin root: files outside it are not copied at install.
- The agents list memorycard and codegraph tools, which a stranger does not have.
- `_shared` holds contracts that only the skills left out read (`ingested-observation-contract.md`, `procedural-candidate-detection.md`).
