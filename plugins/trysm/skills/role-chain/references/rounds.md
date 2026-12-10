# Review rounds

Read this before you open a fix round, brief its builder or reviewer, or approve the skills of a batch.

## What opens a fix round

- Only a WARNING or worse opens a fix round.
- In a fix round, a text imprecision is a SUGGESTION unless it leads an agent or a person to a wrong action.
- A SUGGESTION goes to the work's backlog: the main session lists it as an open unit in `docs/playbook/works/<name>/spec.md`, or the owner discards it.

## The fix round

- It fixes the findings it names and nothing else. It adds no new mechanism and no test that reads a doc; anything new goes to the backlog as a unit.
- The builder's brief names the finding ids only. The builder does RED then GREEN and tests the touched packages only, with no mutation table.
- The commit names the finding ids it fixes in one `Review-Fix:` trailer, so the gates know it is a fix round.
- One reviewer. Its brief says "correctness only, skip style", sends `recall` as its only row, and asks it to check that the fix closes the finding and breaks nothing. No blind second launch. The sweep still runs.
- Two fix rounds at most. What is left after the second goes to the owner. Once the cap is spent, redefine the unit with `/playbook:define` instead of patching.
- A delegation to decide technical questions does not lift the cap: stop and report what is left.

## Once per batch

A fix-round commit, the one with a `Review-Fix:` trailer, skips these; every other commit keeps what the gates and the sweeper skill ask of it. Run once per batch, never per fix round:

- the full test suite and the mutation table;
- the readability row, when docs, public API, messages or help change;
- the blind second launch (another `model`), when the Risk line names an item.

## Skill approvals

The main session approves the skills a batch changed once, just before delivery, never per commit: after reading every file of the skill it runs `trysm skills approve --id <id> --approver agent:<name>`, and does not ask the owner. No role records an approval or a clearance.
