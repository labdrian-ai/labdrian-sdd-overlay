---
name: procedure-learning
description: "Trigger: learn from the works, repeated failure recovery, before audit-learning. Proposes a rule for a failure recovered the same way in two works."
license: MIT
metadata:
  author: labdrian-ai
  version: "1.0"
---

## Activation Contract

Run before `audit-learning`, over the same pending works, when the owner asks to learn from the works. It adds only what `audit-learning` does not type or read.

## Hard Rules

- Propose; the owner decides. Write nothing without the owner's yes.
- Keep no record of its own: no list of candidates, no count, no level, no threshold. A repetition is the same thing in two different works, at least one of them pending.
- Read only inside `docs/playbook/works/`.
- Never write `Learned:`; `audit-learning` writes it after this skill.

## Decision Gates

| What repeats | What to propose |
|---|---|
| The same failure recovered the same way | A rule line, or a gotcha of the skill that covers its procedure |
| The same procedure, found in a "Left open by the review of U<n>" section | What `audit-learning` proposes for a procedure |

## Execution Steps

1. List the pending works as step 1 of `audit-learning` defines them.
2. In each, read `spec.md` (its units and every section "Left open by the review of U<n>") and `decisions.md`. Search the other works for each subject with `git grep -n -i "<subject>" -- docs/playbook/works`.
3. Keep each failure and its recovery, or procedure, found in two different works, at least one of them pending, with both IDs with their quotes. Drop a pair whose quotes do not say the same thing, and what `audit-learning` already returns.
4. Propose, show, and record each answer as steps 3 to 5 of `audit-learning` say, adding the recovery row above.

## Output Contract

Each finding: the kind, both IDs with their quotes, the proposal, where it goes, and the owner's answer; then hand over to `audit-learning`.

## References

- Playbook's `audit-learning` skill: step 1 (pending works), steps 3 to 5 (proposals and answers); its step 6 writes the mark.
