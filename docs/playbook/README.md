# labdrian-sdd-overlay

An end-to-end harness for solo software engineering and product development with AI agents: one person drives a goal from the idea to a merged, reviewed change, role agents do the work, and hooks enforce the rules. It deploys skills, agents and contracts to Claude Code with `labdrian apply`, on top of the playbook plugin `playbook@playbook`; Codex, opencode, Pi and Hermes are retired (playbook-v5-convergence-6, playbook-v5-convergence-7). Owner: labdrian (audit-2026-11-25-2).

## Open work

- [peer-benchmark](works/peer-benchmark/spec.md): a benchmark of 6 tasks x 3 systems x 3 models x 3 runs that counts defects of labdrian-overlay against playbook and gentle-ai, then improvements the report justifies. U1 to U6e done: no difference between systems. After a hidden test for T3, a judge that counts only what the diff introduces, and T5 run again with a hidden test for the bare quote, the totals are overlay 14, playbook 11, gentle-ai 15; T3 and T5 separate models, not systems ([report](works/peer-benchmark/report.md)). Two larger tasks followed (peer-benchmark-25, -26), U6f to U6h done: T7 (every requirement stated) is flat, 2, 0, 0; T8 (requirements left out of the prompt) gives overlay 38, playbook 22, gentle-ai 38, because playbook's cells more often end with a question and get the answers, after the code and never before it. Totals over 8 tasks: 54, 33, 53. Accepted (peer-benchmark-33): U7a adds one owner rule, the overlay asks before it writes about what neither the request nor the repository says (peer-benchmark-31, -32), and U7b runs the overlay's 18 cells of T7 and T8 again. U7a and U7b done: with the rule the overlay asked before its first edit in the 9 cells of T8 (7 answered by the runner, 2 not seen as questions), and T8 goes from 38 defects to 8, T7 from 2 to 0. Open for the owner: the 2 unanswered cells, and whether 3 closing questions in T7 break the criterion.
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
