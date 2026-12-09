---
name: procedure-learning
description: "Trigger: learn from the works, repeated failure recovery, before audit-learning. Proposes a rule for a failure recovered the same way in two works."
license: MIT
metadata:
  author: labdrian-ai
  version: "1.0"
---

## Activation Contract

Run before `audit-learning` when the owner asks to learn from the works.

## Hard Rules

- Propose, then accept as the agent (procedural-memory-7): write the rule line, or the skill with `skill-creator`, or the gotcha in the skill that covers it, and approve a skill you wrote or changed with `trysm skills approve --approver agent:<name>` after reading every file of it. The proposals `audit-learning` makes itself stay the owner's.
- Keep no record of its own: no list of candidates, no count, no level, no threshold; a repetition is two works saying it (step 2).
- Find repetitions only inside `docs/playbook/works/`. Outside it, read `CLAUDE.md`, `.claude/rules/` and the skills only to check whether a piece already covers a repetition, and memory only for hints (step 2). A memory entry is never evidence.
- Write the mark `Learned: <YYYY-MM-DD>` only in step 5, never when it hands over to `audit-learning`, which writes it at its step 6 (procedural-memory-8).

## Decision Gates

| What repeats | What to propose |
|---|---|
| The same failure recovered the same way | A rule line, or a gotcha of the skill that covers its procedure |
| A procedure found only in a "Left open by the review of U<n>" section | A skill, written with `skill-creator` |
| Already covered by a piece | Adjusting that piece instead of a new one |

## Execution Steps

1. List the pending works as step 1 of `audit-learning` does (no `Learned:` line in `spec.md`). With none pending, say so in one line and hand over to `audit-learning`.
2. Run the reading in a subagent; its brief is the paths of the pending works and `references/reading.md`, and it returns only and writes nothing.
3. Drop a pair whose quotes do not say the same thing; leave other kinds to `audit-learning`.
4. Propose each pair by the rows above and show it; accept it as the agent and write it, then record the acceptance as step 5 of `audit-learning` records an answer.
5. Decide the end first: it ends here only when the owner said to stop after it or `audit-learning` is not available; otherwise hand over and mark nothing. Ending here, mark each pending work whose `spec.md` and `decisions.md` the reading reports it read in full: write one line `Learned: <YYYY-MM-DD>` under the `Status:` line of its `spec.md`, or under the title when it has none, only when that `spec.md` has no `Learned:` line, never a second one and never changing one. Then run playbook's `check-wiki.sh docs/playbook` and fix what it lists; with no such script, say the check did not run.

## Output Contract

Each finding: kind, IDs, quotes, proposal, target, what was written; then hand over to `audit-learning`, or, when it ends here, name the works marked `Learned:` and say `audit-learning` no longer reads them in full.
