# labdrian-sdd-overlay

An end-to-end harness for solo software engineering and product development with AI agents: one person drives a goal from the idea to a merged, reviewed change, role agents do the work, and hooks enforce the rules. It deploys skills, agents and contracts to Claude Code with `labdrian apply`, on top of the playbook plugin `playbook@playbook`; Codex, opencode, Pi and Hermes are retired (playbook-v5-convergence-6, playbook-v5-convergence-7). Owner: labdrian (audit-2026-11-25-2).

## Open work

- [peer-benchmark](works/peer-benchmark/spec.md): a benchmark of 6 tasks x 3 systems x 3 models x 3 runs that counts defects of labdrian-overlay against playbook and gentle-ai, then improvements the report justifies. U1 to U5 done: the report finds no difference the benchmark can show (hidden tests failed in no run; T3 and T4 give 25 of 33 defects in every system alike). U6a to U6c are done: with a hidden test for T3 and a judge that counts only what the diff introduces, the 162 stored diffs give overlay 14, playbook 10, gentle-ai 11; T3 fails its new test in every cell of sonnet and haiku in the three systems, so it separates models, not systems. U6d is done: the prompt of T5 asks that a row that imports today still imports, a hidden test counts the bare quote that a strict CSV reader rejects, and the reference is corrected. U6e is the next unit: T5 runs again in its 27 cells, the first 27 runs kept apart. Harder tasks (U6f) only if the result stays flat (peer-benchmark-18, peer-benchmark-22 to -24).
- Skills approval gate redesign, so an agent can approve some skills: to be defined with `/playbook:define` (playbook-v5-convergence-13). Until then an agent never runs `skills approve`.

## Closed works

- [trysm-efficiency](works/trysm-efficiency/spec.md): measured first, then cut: `tools/session-baseline` and `baseline.md`, the output budget of `status` and `version`, the failing tests, `tools/test-changed`, `agents/Explore.md` on haiku; U8 closed without building (trysm-efficiency-10). U7 after: one Explore run on haiku, 0.11 M cache-read tokens against 0.48 M per run before (hand-copied agent; `apply` deploys it after the merge); delivery by pull request is the owner's (trysm-efficiency-6).
- [playbook-v5-convergence](works/playbook-v5-convergence/spec.md): the overlay converged with playbook v5.7.0, Claude Code only, plans in works, risk-based review gates; built on `feat/playbook-v5-convergence`, delivery by pull request is the owner's (playbook-v5-convergence-1).
- Hermes runtime: closed without delivery, branch `feat/hermes-runtime-validated`, tag `archive/hermes-runtime` (playbook-v5-convergence-7).
- review-efficiency: closed without delivery, branch `feat/review-efficiency`, tag `archive/review-efficiency`; its `skills/role-chain/references/rounds.md` is read from the tag by U4 (playbook-v5-convergence-7).

## Pages

- [product.md](product.md): what the product does, for whom, and where its decisions live.
- [technology.md](technology.md): technology, versions, how a change is checked, versioning and delivery.
- [skills.md](skills.md): what the agent uses to build this repository.
- Decisions of the playbook: [works/](works/).

Last audit: 2026-11-27, after work playbook-v5-convergence. Contradictions: 2, 2.
