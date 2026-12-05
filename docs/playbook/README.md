# labdrian-sdd-overlay

An end-to-end harness for solo software engineering and product development with AI agents: one person drives a goal from the idea to a merged, reviewed change, role agents do the work, and hooks enforce the rules. It deploys skills, agents and contracts to Claude Code with `labdrian apply`, on top of the playbook plugin `playbook@playbook`; Codex, opencode, Pi and Hermes are retired (playbook-v5-convergence-6, playbook-v5-convergence-7). Owner: labdrian (audit-2026-11-25-2).

## Open work

- [trysm-launch](works/trysm-launch/spec.md): the public launch as trysm, a Claude Code plugin of kadiacompany. U1–U4a done; U4a is on `feat/trysm-u4a`: its push and pull request are approved (trysm-launch-23), its merge is the owner's. Next: U4b, once it is merged; the spec's "What U4b has to handle" says what U4a left to it. Open for U4b: its check, `git grep -i labdrian` finds nothing, would also match `labdrian-ai` (trysm-launch-8, -9).
- [skills-approval-gate](works/skills-approval-gate/spec.md): an agent approves a skill under an `agent:` label; merged in #799 (v3.65.0). Next: `close`.

## Closed works

- [peer-benchmark](works/peer-benchmark/spec.md): defects against playbook and gentle-ai ([report](works/peer-benchmark/report.md)); built on `chore/on-demand-owner-rules`.
- [trysm-efficiency](works/trysm-efficiency/spec.md): measured first, then cut.
- [playbook-v5-convergence](works/playbook-v5-convergence/spec.md): converged with playbook v5.7.0, Claude Code only.
- Closed without delivery (playbook-v5-convergence-7): Hermes runtime (tag `archive/hermes-runtime`) and review-efficiency (tag `archive/review-efficiency`, whose `skills/role-chain/references/rounds.md` U4 reads from the tag).

## Pages

- [product.md](product.md): what the product does, for whom, and where its decisions live.
- [technology.md](technology.md): technology, versions, how a change is checked, versioning and delivery.
- [skills.md](skills.md): what the agent uses to build this repository.
- Decisions of the playbook: [works/](works/).

Last audit: 2026-12-04, after work peer-benchmark. Contradictions: 2, 2.
