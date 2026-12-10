# trysm

An end-to-end harness for solo software engineering and product development with AI agents: one person drives a goal from the idea to a merged, reviewed change, role agents do the work, and hooks enforce the rules. It is installed as the Claude Code plugin `trysm@trysm`, on top of the playbook plugin `playbook@playbook` (trysm-launch-10); from a clone, `trysm apply` deploys what the plugin does not carry (trysm-launch-39). Codex, opencode, Pi and Hermes are retired (playbook-v5-convergence-6, playbook-v5-convergence-7). Owner: labdrian-ai (audit-2026-11-25-2, trysm-launch-26).

## Open work

- [skills-approval-gate](works/skills-approval-gate/spec.md): an agent approves a skill under an `agent:` label; merged in #799 (v3.65.0). Next: `close`; it also fixes the section "Skill approvals" of `skills/role-chain/references/rounds.md`, which still says to ask the owner, against skills-approval-gate-1 (found at the close of edd-rename).
- trysm-ask-first: carry the ask-first rule in the plugin. U1 measured that the released plugin does not ask first; U2 is pending. Its spec and report are on the branch `feat/trysm-ask-first`, not on `main`.

## Closed works

- [trysm-launch](works/trysm-launch/spec.md): the public launch as trysm, a Claude Code plugin, Linux only (trysm-launch-2, -45). Still owed: dropping the former name's aliases after one version (trysm-launch-3); the spec's "Left open" sections hold the rest.
- [edd-rename](works/edd-rename/spec.md): the flow is Evidence-Driven Development, and `odd/review-*` became `edd/` with legacy reads (edd-rename-1, -2).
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
