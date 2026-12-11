---
name: role-chain
description: "Main-session duties of the builder build mode: run a risky unit through the role agents. Trigger: `Build mode: builder` is set and a unit is to be built."
disable-model-invocation: true
license: MIT
metadata:
  author: labdrian-ai
  version: "2.0"
---

Chain: `builder → [sweeper] → reviewer → verifier`.

Parent: the main session, frontier, medium effort. Tiers: `references/models.md`. Rounds after a review: `references/rounds.md`.

## Appends

- `trysm roles append --project P --goal G --chain C --stdin`; `payload_kind`: `progress`, `review-report`, `verify-report`, `close-report`.
- `partial` or `blocked`: record `interrupted` with `resume_reason`.
- Before the builder: its prompt holds one line `Spec: docs/playbook/works/<work>/spec.md, U<n>`; the builder guard refuses a launch that cites no unit of that spec's table.

## Triggers

- Sweeper: on the builder's commit, load the `sweeper` skill.
- Reviewer: add a readability row when docs, public API, messages or help change, a second blind launch (another `model`) when the Risk line names an item.

## Worktrees

- Worktrees: read `references/worktrees.md` before creating or removing one.

## Binding

- `trysm review bind --base B --head H` prints `base`, `head` (full SHAs), `diff_sha256`, `paths`, `worktree`. Send `reviewer` the diff (up to 150 KB, else one launch per commit; never truncated), those, the S# criteria and the row sentences copied verbatim from `references/reviewer-rows.json` (`recall` always).
- `trysm review record --feature F --base B --head H` (stdin; `--rows R`) stores `edd/review-results/<feature>/<head12>-<n>.json`; evidence: `review-diff`, `review-result`, `verifier-report`. Exit 2 (the reviewer's contract breaks; which checks: `references/review-record.md`): record `interrupted`, `resume_reason: review not run: <reason>`; retry once with another `model`. `review check` recomputes `diff_sha256` and trusts the record only on equality.
- A severe finding blocks only if introduced, activated or worsened and reproduced (`unknown`: on `base` first) by `verifier` or you within 3 calls: `reviewer → builder` (rework), the file as ledger. WARNING: fix before delivery; SUGGESTION: carry. Else `reviewer → verifier`.
- Clear review and a next subtask of the workflow's task: `reviewer → builder`, `payload_kind` `review-report` with that review's evidence, the subtask in the summary.

## Persistence

You persist the sweeper's artifacts; others keep saving.

## Agent names in the plugin

The agents this skill names are `trysm:builder`, `trysm:reviewer`, `trysm:sweeper`, `trysm:verifier` here. Launch those, not an agent of the same name from another plugin.
