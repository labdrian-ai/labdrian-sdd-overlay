# Baseline of procedural-memory (U2)

A one-time evidence note, written once on 2026-12-09 for U2 and not updated after: it is not a candidate store, keeps no counts or levels, and nothing reads it to decide (cross-work-learning-10). It answers one question: does playbook's `audit-learning` miss a repetition that `procedure-learning` (U5) would add?

## How it was run

- **Playbook side.** Step 2 of `audit-learning` 5.10.0 (`plugins/playbook/skills/audit-learning/SKILL.md:22-26`), its brief given word for word to a read-only subagent, over this repository at `0c060239`. Pending works, those whose `spec.md` has no `Learned:` line: skills-approval-gate, trysm-launch, procedural-memory. Steps 3 to 11 were not run, so nothing was proposed, written or marked `Learned:`.
- **Hand side.** A second read-only subagent read every `decisions.md` and `spec.md` under `docs/playbook/works/` for (A) the same failure recovered the same way in two different works and (B) the same procedure of several steps in two different works with evidence only in spec text. Each item it kept was checked here against the quoted lines.

## What step 2 returned

| Repetition | Kind | Evidence |
|---|---|---|
| Who may approve a skill | same question, answers in conflict | procedural-memory-6; skills-approval-gate-1; covered by `CLAUDE.md` (skills-approval-gate-1, -2) and flagged as Open question 2 of this spec |
| Stacked pull requests | same correction | skills-approval-gate-15; trysm-launch-15 |
| Every commit carries `Risk:` | same correction | skills-approval-gate-15; playbook-v5-convergence-3; covered by `CLAUDE.md` |
| `procedural-candidates` left out, then retired | same answer | procedural-memory-4; trysm-launch-17 |
| The plugin does not depend on memorycard | same answer | procedural-memory-3; `trysm-launch/inventory.md:38` |
| The agent `Explore` | conflicting answers | trysm-efficiency-9; trysm-launch-17 |
| The delivery line | same procedure | `procedural-memory/spec.md` Delivery; the same line in peer-benchmark, playbook-v5-convergence and trysm-efficiency specs; covered by `technology.md:26` |
| `odd/tasks` is history | same correction | skills-approval-gate-5; playbook-v5-convergence-5 |

None of the eight is a failure and its recovery: that is not one of the five kinds `audit-learning` returns (`audit-learning/SKILL.md:26`).

## What the hand reading found

| Item | Kind | Work and evidence | Returned by step 2? | Covered by a rule or skill? |
|---|---|---|---|---|
| Go 1.27.3 fails the `longterm-mem` goldens; they are recorded as known, and the Go of `go.mod` (1.26.1), which CI uses, is the one that counts | (A) failure and recovery | trysm-efficiency, `spec.md:32` (U5): "fail only on Go 1.27.3 ... `longterm-mem/go.mod` says 1.26.1, which CI uses"; trysm-launch (pending), `spec.md:94` ("What U6 to U8 have to handle"): "fails two tests on Go 1.27.3 ... CI, which pins the Go of its `go.mod`, passes" | No: both are spec text, not `decisions.md` | No |
| A shared page contradicts the code: the code is right and the page is corrected | (A) same correction | audit-2026-12-01-1 (audit folder, searched with `git grep`); skills-approval-gate-4 (pending): "The code is right; the page names the three plugin agents" | No, though it is in `decisions.md` and is a kind step 2 has (the same correction) | Partly: audit-2026-12-01-11 added a test for the module count only |
| An owner rule written by hand into the deployed block, moved to its source | (A) | audit-2026-11-27-6; audit-2026-12-01-4; playbook-v5-convergence-9 | No | Yes, `CLAUDE.md` (audit-2026-12-01-10) |
| The delivery line | (B) | the specs' `Delivery:` lines; trysm-launch-15 | Yes | Yes, `technology.md:26` |
| A verb's change updates `docs/reference.md` and its docs test in one commit | (B) | trysm-efficiency `spec.md:31` (U4); trysm-launch-25 | No | Yes, `CLAUDE.md` (trysm-launch-25) |

Rejected as not the same thing, or not in two works: measuring first (both occurrences cite decisions, and `CLAUDE.md` covers it); a peer-benchmark batch rerun after an expired login or a usage limit (one work); accepting review warnings before a pull request (trysm-launch only); an install pruning an older install's leftovers (playbook-v5-convergence-24 and trysm-launch-28 differ in the failure).

Only trysm-launch has sections "Left open by the review of U<n>", so no repetition crosses works through those sections today.

## Verdict

A gap exists, and it is small: one repetition of the kind `audit-learning` does not type, a failure recovered the same way in two different works whose evidence is only in spec text, not covered by any rule or skill: the Go 1.27.3 goldens (trysm-efficiency `spec.md:32`, U5; trysm-launch `spec.md:94`). It justifies U5 only for failure recoveries read from spec text; the review sections add nothing today, since one work holds them.

The second miss, the page corrected against the code (audit-2026-12-01-1, skills-approval-gate-4), is a kind step 2 already has, read from `decisions.md`: a recall miss of that run, not a gap U5 should fill.
