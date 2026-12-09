---
name: procedure-learning
description: "Trigger: learn from the works, repeated failure recovery, before audit-learning. Proposes a rule for a failure recovered the same way in two works."
license: MIT
metadata:
  author: labdrian-ai
  version: "1.0"
---

## Activation Contract

Run before `audit-learning`, over its pending works, when the owner asks to learn from the works. It adds what `audit-learning` does not type or read: a failure and its recovery, and the sections "Left open by the review of U<n>".

## Hard Rules

- Propose; the owner decides. Write nothing without the owner's yes.
- Keep no record of its own: no list of candidates, no count, no level, no threshold. A repetition is the same thing in two different works, at least one of them pending.
- Find repetitions only inside `docs/playbook/works/`. Outside it, read `CLAUDE.md`, `.claude/rules/` and the skills only to check whether a piece already covers a repetition.
- An ID is a decision ID, or, for spec text, the work, `spec.md:<line>` and the unit or section; the quote is the evidence.
- Never write `Learned:`; `audit-learning` writes it after this skill.

## Decision Gates

| What repeats | What to propose |
|---|---|
| The same failure recovered the same way | A rule line, or a gotcha of the skill that covers its procedure |
| A procedure found only in a "Left open by the review of U<n>" section | A skill, written with `skill-creator` |
| Already covered by a piece | Adjusting that piece instead of a new one |

## Execution Steps

1. List the pending works as step 1 of `audit-learning` does (no `Learned:` line in `spec.md`). With none pending, say so in one line and hand over to `audit-learning`.
2. Run the reading in a subagent, so the files stay out of the conversation; its brief lists the paths of the pending works and the rest of this step, and it returns only and writes nothing. It reads each pending work's `spec.md` and `decisions.md`, runs `git grep -n -i "<subject>" -- docs/playbook/works` for each subject, and searches `CLAUDE.md`, `.claude/rules/`, `skills/` and `.claude/skills/`. It returns each failure with its recovery, or procedure, found in two different works, at least one of them pending, with both IDs with their quotes, and any line of `CLAUDE.md`, `.claude/rules/` or a skill that already covers it.
3. As a best effort, when a memory search tool, such as `mem_search`, is loaded, call it with each subject: a result is a hint, kept only when a work's `decisions.md` or `spec.md` confirms it. Write nothing to memory. A hint found twice is not a repetition until two works say it.
4. Drop a pair whose quotes do not say the same thing. Leave the other kinds to `audit-learning`.
5. Propose, show and record each answer as steps 3 to 5 of `audit-learning` say, one at a time, using the rows above.

## Output Contract

Each finding: the kind, both IDs with their quotes, the proposal, where it goes, and the owner's answer; then hand over to `audit-learning`.
