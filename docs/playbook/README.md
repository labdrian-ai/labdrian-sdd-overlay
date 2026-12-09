# labdrian-sdd-overlay

An end-to-end harness for solo software engineering and product development with AI agents: one person drives a goal from the idea to a merged, reviewed change, role agents do the work, and hooks enforce the rules. It deploys skills, agents and contracts to Claude Code with `trysm apply`, on top of the playbook plugin `playbook@playbook`; Codex, opencode, Pi and Hermes are retired (playbook-v5-convergence-6, playbook-v5-convergence-7). Owner: labdrian-ai (audit-2026-11-25-2, trysm-launch-26).

## Open work

- [edd-rename](works/edd-rename/spec.md): the flow is Evidence-Driven Development, and `odd/` becomes `edd/` with legacy reads (edd-rename-1, -2). U1 to U7 are merged (#814). Next: the owner reads U8, the backlog of SUGGESTIONs, and the note on fix rounds in the spec.
- [trysm-launch](works/trysm-launch/spec.md): the public launch as trysm, a Claude Code plugin of kadiacompany, Linux only (trysm-launch-45), in the repository `labdrian-ai/trysm`. U1 to U9b are merged (latest #811, v4.2.0; the acceptance cycle by hand passed on 2026-12-08); U10, the last unit, is built on `feat/trysm-u10`, not yet delivered. Next: `close`; the spec's "What U6 to U8 have to handle" says what is open.
- [skills-approval-gate](works/skills-approval-gate/spec.md): an agent approves a skill under an `agent:` label; merged in #799 (v3.65.0). Next: `close`.
- [procedural-memory](works/procedural-memory/spec.md): procedural memory rides playbook's learning loop (5.10.0); the September skill that counted candidates in memorycard is retired, and the skill `procedure-learning` covers what a baseline showed `audit-learning` misses (procedural-memory-1 to -11). The spec is accepted (procedural-memory-10); U2 to U9 are built on `feat/procedural-memory`, not yet delivered. Next: `close`, then push and pull request.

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
