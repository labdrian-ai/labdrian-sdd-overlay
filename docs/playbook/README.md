# labdrian-sdd-overlay

An end-to-end harness for solo software engineering and product development with AI agents: one person drives a goal from the idea to a merged, reviewed change, role agents do the work, and hooks enforce the rules. It deploys skills, agents and contracts to Claude Code with `labdrian apply`, on top of the playbook plugin `playbook@playbook`; Codex, opencode, Pi and Hermes are retired (playbook-v5-convergence-6, playbook-v5-convergence-7). Owner: labdrian (audit-2026-11-25-2).

## Open work

- [skills-approval-gate](works/skills-approval-gate/spec.md): an agent may approve any skill when its approver label starts with `agent:` (skills-approval-gate-1, -2). U1 (the guard), U2 (`skills validate` counts) and U3 (wiki and rule) are built on `feat/skills-approval-gate`; `reviewer` read the guard (R20) and found a second `--approver` hidden behind a quoted separator, fixed in `bd32cd2b`; the spec's check ran on a binary built from the branch and passed; delivery by pull request is the owner's.

## Closed works

- [peer-benchmark](works/peer-benchmark/spec.md): a benchmark of 8 tasks x 3 systems x 3 models x 3 runs that counts defects of the overlay against playbook and gentle-ai ([report](works/peer-benchmark/report.md)). T1 to T7 show no difference; T8, whose prompt leaves requirements out, gave 38, 22, 38. One owner rule followed, the overlay asks before it writes (peer-benchmark-32): it asked first in the 9 cells of T8, which goes from 38 defects to 9 (peer-benchmark-35). Built on `chore/on-demand-owner-rules`; delivery by pull request is the owner's.
- [trysm-efficiency](works/trysm-efficiency/spec.md): measured first, then cut: `tools/session-baseline` and `baseline.md`, the output budget of `status` and `version`, the failing tests, `tools/test-changed`, `agents/Explore.md` on haiku; U8 closed without building (trysm-efficiency-10). U7 after: one Explore run on haiku, 0.11 M cache-read tokens against 0.48 M per run before (hand-copied agent; `apply` deploys it after the merge); delivery by pull request is the owner's (trysm-efficiency-6).
- [playbook-v5-convergence](works/playbook-v5-convergence/spec.md): the overlay converged with playbook v5.7.0, Claude Code only, plans in works, risk-based review gates; built on `feat/playbook-v5-convergence`, delivery by pull request is the owner's (playbook-v5-convergence-1).
- Hermes runtime: closed without delivery, branch `feat/hermes-runtime-validated`, tag `archive/hermes-runtime` (playbook-v5-convergence-7).
- review-efficiency: closed without delivery, branch `feat/review-efficiency`, tag `archive/review-efficiency`; its `skills/role-chain/references/rounds.md` is read from the tag by U4 (playbook-v5-convergence-7).

## Pages

- [product.md](product.md): what the product does, for whom, and where its decisions live.
- [technology.md](technology.md): technology, versions, how a change is checked, versioning and delivery.
- [skills.md](skills.md): what the agent uses to build this repository.
- Decisions of the playbook: [works/](works/).

Last audit: 2026-12-01, after work peer-benchmark. Contradictions: 3, 3.
