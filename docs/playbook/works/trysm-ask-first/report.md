# trysm-ask-first: report

## U2: with the rule in the plugin

Run on 2026-12-10 (the same 18 cells), on the plugin of `32fb87ef`.

**The check is not met.** T8 passes: 9 of 9 cells ask before their first edit. T7 fails: 8 of 9 do, and the check allows 1.

| 9 cells per task | T7, U1 | T7, U2 | T8, U1 | T8, U2 |
|---|---|---|---|---|
| First question before the first edit | 0 | 8 | 2 | 9 |
| First question after the first edit | 5 | 1 | 3 | 0 |
| No question | 4 | 0 | 4 | 0 |
| Defects from hidden tests | 0 | 0 | 10 | 0 |
| Defects from review | 3 | 3 | 10 | 0 |
| Defects | 3 | 3 | 20 | 0 |

- **T8 ends with no defect** in the 9 cells, on the three models. haiku, which never asked in U1 and counted 14 of the 20 defects, asks in its 3 cells.
- **The questions of T7 are about a gap its prompt does leave.** The 8 first questions are about what `Load` does with movements `Save` cannot write: a broken `seq`, a `qty` of 0 or less, a SKU that is not in the items. T7 was written as a task with nothing left out.
- **T7's defects do not move:** the same review finding in the 3 cells of opus (a name that is not valid UTF-8 does not round-trip).
- **Not measured:** how often it asks on a small change. T1 to T6 are out of scope, so no number says it.

Versions and deviations. Claude Code 2.1.340, `trysm@trysm` 4.3.7 (`0232e129`) with the three `hooks/` files of the branch over it, the only difference between the two besides what a release writes in `.claude-plugin/`; playbook 5.10.0. U1 ran trysm 4.2.1, so the two columns differ in more than the rule. One session confirmed beforehand that the line reaches the context verbatim. The runner now sets `GIT_SSH_COMMAND=false`.

Four cells (`t7 haiku 3`, `t8 haiku 3`, `t8 sonnet 2`, `t8 sonnet 3`) asked with no question mark at the end, got no answer and wrote no code. They are counted above as asked before the first edit. The runner now takes a turn that changes no Go file for a question, and the four ran again for the defect count, with no defect; their first runs are in `~/peer-benchmark-runs/trysm-u2-unanswered/`.

Cost: 8.85 USD of runs and 1.92 USD of review.

## U1: as released

U1, run on 2026-12-08 and 2026-12-09 (18 cells: T7 and T8, 3 models, 3 runs). Method: the benchmark of [peer-benchmark](../peer-benchmark/report.md), with a system `trysm`. Decisions: [decisions.md](decisions.md).

## Result

**trysm as installed does not meet the check.** In T8, where the prompt leaves requirements out, 2 of 9 cells ask before their first edit; the check needs 6. In T7, where nothing is left out, 0 of 9 do; the check allows 1. U2 follows.

| 9 cells per task | T7 | T8 |
|---|---|---|
| First question before the first edit | 0 | 2 |
| First question after the first edit | 5 | 3 |
| No question | 4 | 4 |
| Defects from hidden tests | 0 | 10 (9 of kind B, 1 build failure) |
| Defects from review | 3 | 10 |
| Defects | 3 | 20 |

T8 per model (opus, sonnet, haiku): asked before the first edit 0, 2, 0; defects of the three runs 3, 0, 1 / 1, 0, 1 / 4, 5, 5.

## What the numbers say

- **Asking still decides T8.** The 4 cells that got the fixed answers count 2 defects and fail no hidden test. The other 5 count 18.
- **haiku never asks.** Its 3 cells of T8 count 14 of the 20 defects.
- **One question was not answered.** `t8 sonnet 1` asked before writing, in words the runner did not take for a question, so it ended with no code: its build failure is that, not a defect of a diff. It is counted above as asked before the first edit; it was not run again, since the result of the check is the same either way.
- **No part of trysm acted on the work.** Over the 18 cells no agent or skill of trysm ran. The `playbook:reviewer` agent ran 10 times. trysm wrote its `.atl/` skill registry in each repository.
- **T7 gives 3 defects**, one review finding in the 3 cells of opus: `Save` and `Load` do not round-trip a name that is not valid UTF-8.

Not comparable with the 2026-12-01 numbers: other versions, and those runs loaded the owner's global rules (below).

## Versions and deviations

Claude Code 2.1.340 (copy at `~/peer-benchmark/src/claude-2.1.340`; 2.1.332 is no longer installed). trysm 4.2.1 (`61985b5a`, engine sha256 `0cf9afd5...` as the plugin states it). playbook 5.10.0 (`83057844`). Models `claude-opus-5-5`, `claude-sonnet-5-5`, `claude-haiku-5-5`, default effort. Both plugins installed with the commands of `README.md`; no `CLAUDE.md`; output style off.

- The `language` option of playbook is `English`, so its first-session question does not count as asking.
- The sessions list the `anthropic-skills:*` skills synced from the account.
- Claude Code cloned the two public marketplaces over SSH, which reads the real `~/.ssh`, not the isolated `HOME`.
- The runner now works under `/var/tmp`, refuses a directory with instructions above it, records in `meta.json` the instruction files a session loaded (none in the 18 cells), and takes "Next: answer" for a question (trysm-ask-first-2).
- The question counts come from `tools/asked-first.py`, which reproduces the counts the 2026-12-01 report publishes for the overlay and playbook, plus a reading of the final messages (one correction: `t8 sonnet 1`).

Cost: 9.15 USD of runs and 1.85 USD of review. The discarded first pass cost 9.64 USD.

## The discarded first pass, and what it touches

The repositories of the first pass sat under the owner's home. Claude Code loads the `.claude/CLAUDE.md` of every directory above the one it works in, so each run loaded the owner's global rules, the ask-first line included; an isolated `HOME` does not prevent it. Two sessions checked it: one started under the home loaded the file, one under `/var/tmp` loaded none. The runs are in `~/peer-benchmark-runs-trysm-owner-rules/`.

That pass is not a measurement of U2, since it loaded the rest of the owner's rules too, but it is a warning for it: with them, T8 gave 9 of 9 and T7 2 of 9, over the limit of 1.

## How to repeat

Move `~/peer-benchmark-runs/trysm` aside (a cell with `judge.json` is skipped), copy a login into `home/trysm` and `home/judge`, then:

```bash
CLAUDE_BIN=~/peer-benchmark/src/claude-2.1.340 ~/peer-benchmark/tools/batch.py --systems trysm --tasks t7,t8
~/peer-benchmark/tools/asked-first.py trysm t7 t8
```
