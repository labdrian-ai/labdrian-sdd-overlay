---
name: procedure-learning
description: "Trigger: learn from the works, repeated failure recovery, before audit-learning. Proposes a rule for a failure recovered the same way in two works."
license: MIT
metadata:
  author: labdrian-ai
  version: "1.0"
---

## Activation Contract

Run before `audit-learning` when the owner asks to learn from the works. It adds what `audit-learning` misses: a failure and its recovery, and the sections "Left open by the review of U<n>".

## Hard Rules

- Propose, then accept as the agent (procedural-memory-7): write the rule line, or the skill with `skill-creator`, approved with `trysm skills approve --approver agent:<name>`. The proposals `audit-learning` makes itself stay the owner's.
- Keep no record of its own: no list of candidates, no count, no level, no threshold; a repetition is two works saying it (step 2).
- Find repetitions only inside `docs/playbook/works/`. Outside it, read `CLAUDE.md`, `.claude/rules/` and the skills only to check whether a piece already covers a repetition, and memory only for hints (step 2). A memory entry is never evidence.
- An ID is a decision ID, or, for spec text, the work, `spec.md:<line>` and the unit or section; the quote is the evidence.
- Never write `Learned:`; `audit-learning` writes it.

## Decision Gates

| What repeats | What to propose |
|---|---|
| The same failure recovered the same way | A rule line, or a gotcha of the skill that covers its procedure |
| A procedure found only in a "Left open by the review of U<n>" section | A skill, written with `skill-creator` |
| Already covered by a piece | Adjusting that piece instead of a new one |

## Execution Steps

1. List the pending works as step 1 of `audit-learning` does (no `Learned:` line in `spec.md`). With none pending, say so in one line and hand over to `audit-learning`.
2. Run the reading in a subagent; its brief is the paths of the pending works and `references/reading.md`, and it returns only and writes nothing. It takes the subjects out of the works, searches memory for hints when a memory search tool is loaded, and returns each repetition with both IDs, their quotes and any piece that covers it.
3. Drop a pair whose quotes do not say the same thing; leave other kinds to `audit-learning`.
4. Propose each pair by the rows above and show it; accept it as the agent and write it, then record the acceptance as step 5 of `audit-learning` records an answer, one at a time.

## Output Contract

Each finding: kind, both IDs and quotes, proposal, target and what was written; then hand over to `audit-learning`.
