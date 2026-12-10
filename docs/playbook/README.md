# trysm

A harness for one developer who works with Claude Code: the playbook defines a change before it is built and records the decisions, and trysm adds agents that build and review it, a stored review for each commit, and hooks that check some of the steps (audit-2026-11-25-2, audit-2026-12-10-2). It is installed as the Claude Code plugin `trysm@trysm`, on top of the playbook plugin `playbook@playbook` (trysm-launch-10); from a clone, `trysm apply` deploys what the plugin does not carry (trysm-launch-39). Codex, opencode, Pi and Hermes are retired (playbook-v5-convergence-6, playbook-v5-convergence-7). Owner: labdrian-ai (audit-2026-11-25-2, trysm-launch-26).

## Open work

- Next, on the branch `fix/skills-odd-wording` (the owner chose it on 2026-12-10): `branch-pr`, `work-unit-commits` and `chained-pr` still plan work in ODD documents and should name the work's `spec.md`, with a review and a pull request of their own (audit-2026-12-10-6, playbook-v5-convergence-5).
- Cleanup, then telemetry: what the order after the launch left in the roadmap (telemetry is its Phase 10, with the store-agnostic tasks). The scope of cleanup is Open (audit-2026-12-10-5).
- trysm-ask-first: carry the ask-first rule in the plugin. U1 measured that the released plugin does not ask first; U2 is pending. Its spec and report are on the branch `feat/trysm-ask-first`, not on `main`.

## Closed works

- [skills-approval-gate](works/skills-approval-gate/spec.md): an agent approves a skill under an `agent:` label (skills-approval-gate-1, -2). The spec's "Left open" holds what is left.
- [trysm-launch](works/trysm-launch/spec.md): the public launch as trysm, a Claude Code plugin, Linux only (trysm-launch-2, -45). Still owed: dropping the former name's aliases after one version (trysm-launch-3); the spec's "Left open" sections hold the rest.
- [edd-rename](works/edd-rename/spec.md): the flow is Evidence-Driven Development, and `odd/review-*` became `edd/` with legacy reads (edd-rename-1, -2).
- [peer-benchmark](works/peer-benchmark/spec.md): defects against playbook and gentle-ai ([report](works/peer-benchmark/report.md)); built on `chore/on-demand-owner-rules`.
- [trysm-efficiency](works/trysm-efficiency/spec.md): measured first, then cut.
- [playbook-v5-convergence](works/playbook-v5-convergence/spec.md): converged with playbook v5.7.0, Claude Code only.
- Closed without delivery (playbook-v5-convergence-7): Hermes runtime (tag `archive/hermes-runtime`) and review-efficiency (tag `archive/review-efficiency`).

## Pages

- [product.md](product.md): what the product does, for whom, and where its decisions live.
- [technology.md](technology.md): technology, versions, how a change is checked, versioning and delivery.
- [skills.md](skills.md): what the agent uses to build this repository.
- Decisions of the playbook: [works/](works/).

Last audit: 2026-12-10, after work skills-approval-gate. Contradictions: 7, 7.
