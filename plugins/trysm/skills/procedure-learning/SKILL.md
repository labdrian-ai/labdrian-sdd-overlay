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

- Propose; the owner decides. Write nothing without the owner's yes.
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
2. Run the reading in a subagent; its brief lists the paths of the pending works and the rest of this step, and it returns only and writes nothing. It reads each pending work's `spec.md`, with every section "Left open by the review of U<n>", and `decisions.md`, and takes the subjects out of them: each failure or procedure that a pending work names. As a best effort, when a memory search tool, such as `mem_search`, is loaded, it searches each subject: a result is a hint, kept only when a work's `decisions.md` or `spec.md` confirms it. Write nothing to memory. A hint found twice is not a repetition until two works say it. It greps `docs/playbook/works` for each subject and kept hint, and searches `CLAUDE.md`, `.claude/rules/`, `skills/` and `.claude/skills/`. It returns each failure with its recovery, or procedure found only in those sections, that two different works say, at least one of them pending, with both IDs with their quotes, and any line of `CLAUDE.md`, `.claude/rules/` or a skill that already covers it.
3. Drop a pair whose quotes do not say the same thing; leave other kinds to `audit-learning`.
4. Propose each pair by the rows above; show and record each answer by steps 3 to 5 of `audit-learning`, one at a time.

## Output Contract

Each finding: kind, both IDs and quotes, proposal, target and the owner's answer; then hand over to `audit-learning`.
