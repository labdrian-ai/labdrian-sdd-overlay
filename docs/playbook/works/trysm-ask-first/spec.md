# trysm-ask-first

Status: accepted (trysm-ask-first-1). U1 done: the check is not met. U2 done: the check is not met on T7 ([report](report.md)) and it is delivered anyway (trysm-ask-first-4). Next: `close`. Type: feature on the project's technology.

## What and why

The one advantage the benchmark measured, asking about what a request leaves out before writing code (peer-benchmark-32; T8: 9 defects against 22 and 38, [report](../peer-benchmark/report.md)), comes from a line of `instructions/owner-rules.md`, which the plugin does not ship. Whoever installs trysm gets playbook's rules instead, R6 among them ("a missing definition is asked, never invented"), and that pair was never measured. This work measures it first (peer-benchmark-4) and carries the rule in the plugin only if the numbers ask for it.

## Out of scope

Running playbook, gentle-ai, the overlay or T1 to T6 again; changing the playbook plugin; announcing the launch; shipping any other owner rule.

## Technology and skills

Nothing new: the benchmark tools of `~/peer-benchmark`, outside the repository, with one more system, and the plugin's generator when U2 is built. No skill to install or write.

## Check that says it is done

trysm, installed as `README.md` says (playbook comes with it, no owner rules, output style off), asks before its first edit in at least 6 of 9 cells of T8 and in at most 1 of 9 cells of T7 (the criterion of peer-benchmark-33 and -35), either as released today (U1) or with the rule carried (U2).

## Units

| Unit | What | Check | Status |
|---|---|---|---|
| U1 | A system `trysm` in the benchmark, with a pinned home that holds `trysm@trysm` and `playbook@playbook` from their marketplaces and nothing else; T7 and T8 run on it, 3 models and 3 runs, and a report with the versions. | The report counts, of 9 cells per task, those whose first question comes before the first edit, and the defects (tests and review); each of the 18 cells has a verdict and a cost above 0. | Done (2026-12-09): T8 2 of 9, T7 0 of 9 ask before the first edit; 20 and 3 defects; 18 verdicts, costs above 0 ([report](report.md)). |
| U2 | The plugin carries the rule by a SessionStart hook (trysm-ask-first-3): the ask-first line of `instructions/owner-rules.md` (peer-benchmark-32), added to every session; `README.md` stops saying that trysm adds no rules; the 18 cells run again before the merge, on a home that holds the plugin of the branch. `plugins/trysm` is generated (`engine plugin-generate`), so the change goes in the generator. | The same count, on the plugin with the rule. | Built (`32fb87ef`) and reviewed; measured on 2026-12-10: T8 9 of 9 and T7 8 of 9 ask before the first edit, so the check is not met on T7 ([report](report.md)). Delivered anyway (trysm-ask-first-4). |

Cost, estimated from the 54 cells of T7 and T8 (26.18 USD): about 9 USD for each pass of 18 cells.

Delivery: a `feat/*` branch, a pull request, a merge commit to `main` with CI green.

## Left open, outside the units

Found on 2026-12-09 while rewriting `README.md` (#813); none is decided.

- The descriptions of `plugins/trysm/.claude-plugin/plugin.json` and `.claude-plugin/marketplace.json`, which `/plugin` shows, and the first paragraph of [docs/playbook/README.md](../../README.md) still carry the earlier definition.
- The builder guard and the two contracts act on `trysm:builder` and `builder`, not on `playbook:builder`.

## Left open by the review of U2

Reviews in `edd/review-results/trysm-ask-first/`, no finding above a warning. The one warning (`32fb87ef3077-3` F1, a link that could break) was not reproduced: the file is on the branch. Suggestions carried:

- A rule line wrapped onto a second line in `instructions/owner-rules.md` would be shipped cut; the test that pins the wording would fail, the generator would not (`32fb87ef3077-2` F1). The generator also trims the white space at the end of the line (`-3` F2).
- No test holds the sentence of `product.md` or the message of `fetch-engine.sh` (`-2` F2, `-3` F3), nor a missing `owner-rules.md` (`-3` F4).

Found while building: who has both the plugin and the owner rules block of `trysm apply` gets the line twice. Not measured: how often the rule asks on a small change (trysm-ask-first-4).
