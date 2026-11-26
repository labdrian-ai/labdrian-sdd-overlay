# labdrian-sdd-overlay

An end-to-end harness for solo software engineering and product development with AI agents: one person drives a goal from the idea to a merged, reviewed change, role agents do the work, and hooks enforce the rules. It deploys skills, agents and contracts to Claude Code, Codex, opencode and Pi with `labdrian apply`; Hermes counts as a runtime once its branch closes (audit-2026-11-25-4). Owner: labdrian (audit-2026-11-25-2).

## Open work

- [playbook-v5-convergence](works/playbook-v5-convergence/spec.md): converge the overlay with playbook v5.7.0. Next unit: U3c3, Claude Code only, the rest (README, CHANGELOG, tools, skills, openspec, lock fixtures).
- Efficiency work for trysm, inspired by github.com/morluto/rea and github.com/andresfrei/playbook: to be defined with `/playbook:define` after U8 of playbook-v5-convergence (playbook-v5-convergence-12).
- Skills approval gate redesign, so an agent can approve some skills: to be defined with `/playbook:define` (playbook-v5-convergence-13). Until then an agent never runs `skills approve`.

## Closed works

- Hermes runtime: closed without delivery, branch `feat/hermes-runtime-validated`, tag `archive/hermes-runtime` (playbook-v5-convergence-7).
- review-efficiency: closed without delivery, branch `feat/review-efficiency`, tag `archive/review-efficiency`; its `skills/role-chain/references/rounds.md` is read from the tag by U4 (playbook-v5-convergence-7).

## Pages

- [product.md](product.md): what the product does, for whom, and where its decisions live.
- [technology.md](technology.md): technology, versions, how a change is checked, versioning and delivery.
- [skills.md](skills.md): what the agent uses to build this repository.
- Decisions of the playbook: [works/](works/).

Last audit: 2026-11-25, after work none (adoption). Contradictions: 3, 3.
