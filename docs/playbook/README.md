# labdrian-sdd-overlay

An end-to-end harness for solo software engineering and product development with AI agents: one person drives a goal from the idea to a merged, reviewed change, role agents do the work, and hooks enforce the rules. It deploys skills, agents and contracts to Claude Code with `labdrian apply`, on top of the playbook plugin `playbook@playbook`; Codex, opencode, Pi and Hermes are retired (playbook-v5-convergence-6, playbook-v5-convergence-7). Owner: labdrian (audit-2026-11-25-2).

## Open work

- [trysm-efficiency](works/trysm-efficiency/spec.md): measure first, then cut: a baseline of tokens, time, hook latency and context size, then only the cuts it justifies; U1 to U7 are built (`tools/session-baseline`, `baseline.md`, the output budget of `status` and `version`, the failing tests, `tools/test-changed`, `agents/Explore.md` on haiku) and U8 is closed without building (trysm-efficiency-10); what remains is the after numbers of U7, once `labdrian apply` deploys Explore and a run appears in `session-baseline sessions` (trysm-efficiency-6, -7).
- Skills approval gate redesign, so an agent can approve some skills: to be defined with `/playbook:define` (playbook-v5-convergence-13). Until then an agent never runs `skills approve`.

## Closed works

- [playbook-v5-convergence](works/playbook-v5-convergence/spec.md): the overlay converged with playbook v5.7.0, Claude Code only, plans in works, risk-based review gates; built on `feat/playbook-v5-convergence`, delivery by pull request is the owner's (playbook-v5-convergence-1).
- Hermes runtime: closed without delivery, branch `feat/hermes-runtime-validated`, tag `archive/hermes-runtime` (playbook-v5-convergence-7).
- review-efficiency: closed without delivery, branch `feat/review-efficiency`, tag `archive/review-efficiency`; its `skills/role-chain/references/rounds.md` is read from the tag by U4 (playbook-v5-convergence-7).

## Pages

- [product.md](product.md): what the product does, for whom, and where its decisions live.
- [technology.md](technology.md): technology, versions, how a change is checked, versioning and delivery.
- [skills.md](skills.md): what the agent uses to build this repository.
- Decisions of the playbook: [works/](works/).

Last audit: 2026-11-27, after work playbook-v5-convergence. Contradictions: 2, 2.
