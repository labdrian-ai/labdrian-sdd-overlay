# labdrian-sdd-overlay

An end-to-end harness for solo software engineering and product development with AI agents: one person drives a goal from the idea to a merged, reviewed change, role agents do the work, and hooks enforce the rules. It deploys skills, agents and contracts to Claude Code with `trysm apply`, on top of the playbook plugin `playbook@playbook`; Codex, opencode, Pi and Hermes are retired (playbook-v5-convergence-6, playbook-v5-convergence-7). Owner: labdrian-ai (audit-2026-11-25-2, trysm-launch-26).

## Open work

- [edd-rename](works/edd-rename/spec.md): the flow is Evidence-Driven Development, and `odd/` becomes `edd/` with legacy reads (edd-rename-1, -2). U1 to U7 are done on `feat/edd-rename`, not yet delivered. Next: the owner reads U8, the backlog of SUGGESTIONs, and the note on fix rounds in the spec, runs the sweeps the stop hook asks for (`deadcode` must be on PATH), then push and pull request.
- [trysm-launch](works/trysm-launch/spec.md): the public launch as trysm, a Claude Code plugin of kadiacompany. U1–U8 done and merged (U5: #805, U6: #806, U7: #807, which released v4.0.0 with the engine's binaries, U8: #808, v4.1.0, `trysm migrate-to-plugin`). U9, the acceptance script, is merged (#809, v4.1.1) and passes in CI. Its cycle by hand passed on Linux on 2026-12-08, after a fix of the script (#810, v4.1.2). The launch is Linux only (trysm-launch-45). U9b, which takes macOS out of what is offered, is merged (#811, v4.2.0). The repository is `labdrian-ai/trysm`, and U10, the last unit, is built on `feat/trysm-u10`, not yet delivered. Next: `close`; the spec's "What U6 to U8 have to handle" says what is open.
- [skills-approval-gate](works/skills-approval-gate/spec.md): an agent approves a skill under an `agent:` label; merged in #799 (v3.65.0). Next: `close`.
- [procedural-memory](works/procedural-memory/spec.md): procedural memory rides playbook's learning loop (5.10.0) and the September skill that counted candidates in memorycard is retired (procedural-memory-1 to -6); trysm builds only what a baseline shows `audit-learning` misses. The spec is proposed, not accepted, on `feat/procedural-memory`. U2, the baseline, is done and finds one gap; U3 and U4 retire the skill and the engine code only it used; U5 adds the skill `procedure-learning` for that gap, U6 keeps memory an optional hint with no memorycard dependency, and U7 updates this wiki. All are built ahead of the owner's acceptance, with the orchestrator's defaults for Open questions 1 to 3. Next: the owner accepts the spec, answers those questions and U5's proposal, then `close`.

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
