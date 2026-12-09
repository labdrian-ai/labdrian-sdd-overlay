---
name: procedure-learning
description: "Trigger: learn from the works, repeated failure recovery, before audit-learning. Proposes a rule for a failure recovered the same way in two works."
license: MIT
metadata:
  author: labdrian-ai
  version: "1.0"
---

## Activation Contract

Run before `audit-learning`, over the same pending works, when the owner asks to learn from the works. It adds only what `audit-learning` does not type or read: a failure and its recovery, and the sections "Left open by the review of U<n>".

## Hard Rules

- Propose; the owner decides. Write nothing without the owner's yes.
- Keep no record of its own: no list of candidates, no count, no level, no threshold. A repetition is the same thing in two different works, at least one of them pending.
- Find repetitions only inside `docs/playbook/works/`. Outside it, read `CLAUDE.md`, `.claude/rules/` and the skills only to check whether a piece already covers a repetition.
- An ID is a decision ID, or, for spec text, the work, `spec.md:<line>` and the unit or section; the quote is the evidence, the line only where it was read.
- Never write `Learned:`; `audit-learning` writes it after this skill.

## Decision Gates

| What repeats | What to propose |
|---|---|
| The same failure recovered the same way | A rule line, or a gotcha of the skill that covers its procedure |
| The same procedure, found only in a "Left open by the review of U<n>" section | A skill, written with `skill-creator`, as `audit-learning` proposes for a procedure |
| Already covered by a piece | Adjusting that piece instead of a new one |

## Execution Steps

1. List the pending works as `audit-learning` defines them in its step 1 (no `Learned:` line in `spec.md`). With none pending, say so in one line and hand over to `audit-learning`.
2. Run the reading in a subagent, as step 2 of `audit-learning` does, so the files stay out of the conversation. It does not see the conversation, so its brief lists the paths of the pending works and says everything below. In each pending work it reads `spec.md` (its units and every section "Left open by the review of U<n>") and `decisions.md`, then searches the other works for each subject with `git grep -n -i "<subject>" -- docs/playbook/works`, and returns each failure with its recovery, or procedure from those sections, found in two different works, at least one of them pending, with both IDs with their quotes, and any line of `CLAUDE.md`, `.claude/rules/` or a skill that already covers it.
3. Drop a pair whose quotes do not say the same thing. Leave the other kinds to `audit-learning`.
4. Propose, show, and record each answer as steps 3 to 5 of `audit-learning` say (choose, show one at a time, write on the yes and record the answer), using the rows above.

## Output Contract

Each finding: the kind, both IDs with their quotes, the proposal, where it goes, and the owner's answer; then hand over to `audit-learning`.

## References

- Playbook's `audit-learning` skill, steps 1 to 5.
