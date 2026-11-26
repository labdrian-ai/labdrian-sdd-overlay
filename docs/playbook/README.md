# labdrian-sdd-overlay

An end-to-end harness for solo software engineering and product development with AI agents: one person drives a goal from the idea to a merged, reviewed change, role agents do the work, and hooks enforce the rules. It deploys skills, agents and contracts to Claude Code, Codex, opencode and Pi with `labdrian apply`; Hermes counts as a runtime once its branch closes (audit-2026-11-25-4). Owner: labdrian (audit-2026-11-25-2).

## Open work

- [playbook-v5-convergence](works/playbook-v5-convergence/spec.md): converge the overlay with playbook v5.7.0. Next unit: U2, install the playbook as a dependency.

## Closed works

- Hermes runtime: closed without delivery, branch `feat/hermes-runtime-validated`, tag `archive/hermes-runtime` (playbook-v5-convergence-7).
- review-efficiency: closed without delivery, branch `feat/review-efficiency`, tag `archive/review-efficiency`; its `skills/role-chain/references/rounds.md` is read from the tag by U4 (playbook-v5-convergence-7).

## Pages

- [product.md](product.md): what the product does, for whom, and where its decisions live.
- [technology.md](technology.md): technology, versions, how a change is checked, versioning and delivery.
- [skills.md](skills.md): what the agent uses to build this repository.
- Decisions of the playbook: [works/](works/).

Last audit: 2026-11-25, after work none (adoption). Contradictions: 3, 3.
