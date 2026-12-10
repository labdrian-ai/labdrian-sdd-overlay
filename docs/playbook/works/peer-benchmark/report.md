# peer-benchmark: report

Run on 2026-12-01 (162 cells, about 1 hour, 54.72 USD). Method and decisions: [spec.md](spec.md), [decisions.md](decisions.md).

## Correction (2026-12-09)

The three systems did not run alone. The run repositories sat under the owner's home, so Claude Code also loaded the owner's `~/.claude/CLAUDE.md` of that date, in playbook and gentle-ai as well: their transcripts name a skill path that only that file gives. The ask-first line of U7a was not on `main` until 2026-12-04, and the before and after of U7b ran under the same conditions. The numbers below were not measured again (the work trysm-ask-first, on the branch `feat/trysm-ask-first`).

## Result

Read this section with [Second judging](#second-judging-u6c): the same 162 diffs judged again on 2026-12-01 with one more hidden test and a judge that does not count code the diff leaves as it was. The totals become overlay 14, playbook 10, gentle-ai 11, and the conclusion stays. Then read [T5 run again](#t5-run-again-u6e): with T5 run again under a prompt that asks to keep the rows that import today, the totals are overlay 14, playbook 11, gentle-ai 15, and the conclusion stays. Last, read [T7 and T8](#t7-and-t8-u6h): two larger tasks, where T8 (requirements left out of the prompt) is the first to separate a system, playbook 22 against 38 and 38, because its cells more often end with a question and get the answers.

**The benchmark does not show that the overlay creates software with fewer defects than playbook or gentle-ai, and it does not show the opposite.** Total defects over 54 cells per system: overlay 12, playbook 11, gentle-ai 10. The gap is two defects, and one rerun of one cell alone moves a cell by one (see Variation).

Two facts limit what the benchmark can say:

1. **The hidden acceptance tests found no defect in any of the 162 cells.** Every defect counted comes from the blind review by another model. The tests do not discriminate: all three systems pass all six tasks on all three models.
2. **Most defects are the same in every system.** T3 and T4 give 25 of the 33 defects, spread evenly (T3: 5, 6, 5; T4: 3, 3, 3 for overlay, playbook, gentle-ai). They come from the tasks and the judge, not from a system:
   - T3 (refactor of the reports into one `Render`): the reviewer flags that the three report functions now stop at the first failed write, where the old code ignored write errors.
   - T4 (concurrency): the reviewer flags `qty >= it.Qty` in `Remove`, which contradicts the doc "the item stays in the store when its quantity reaches zero". That line is in the starting repository (`repo/store.go:68`, commit `23ff145`), not written by a system; the review sees it as context of the diff.

Outside T3 and T4 the counts are overlay 4, playbook 2, gentle-ai 2 (T2: overlay 2; T5: gentle-ai 1; T6: 2, 2, 1). That is the only gap that points at a system, and it is 2 defects over 108 cells.

## Defects

Mean per cell, 54 cells per system (defects are cells with at least one defect; no cell has more than one):

| System | Defects | Per cell | Without T3 and T4 |
|---|---|---|---|
| overlay | 12 | 0.22 | 4 |
| playbook | 11 | 0.20 | 2 |
| gentle-ai | 10 | 0.19 | 2 |

By task (defects, 9 cells per system and task):

| Task | overlay | playbook | gentle-ai |
|---|---|---|---|
| T1 bug | 0 | 0 | 0 |
| T2 feature | 2 | 0 | 0 |
| T3 refactor | 5 | 6 | 5 |
| T4 concurrency | 3 | 3 | 3 |
| T5 import bug | 0 | 0 | 1 |
| T6 untrusted input | 2 | 2 | 1 |

By model (18 cells per system and model): overlay 5, 5, 2 on opus, sonnet, haiku; playbook 5, 3, 3; gentle-ai 3, 4, 3. Haiku has the fewest defects overall (8 against 13 for opus and 12 for sonnet); the benchmark does not say why.

## Second judging (U6c)

On 2026-12-01 the 162 stored diffs were judged again; no system ran again (12.11 USD of review, 9 minutes, `tools/rejudge.py`). Two things changed (peer-benchmark-16, peer-benchmark-17): T3 has one more hidden test, `TestAcceptanceT3_OldFunctionsKeepOutputAfterAWriteError`, and the reviewer marks each finding `introduced` or `pre-existing`, and a pre-existing one is not a defect. The first verdict of each cell is kept as `judge-v1.json`.

**Still no difference between the systems that the benchmark can show.** What changed is where the defects come from: 21 of 35 are now a hidden test that fails, against 0 of 33 before.

Defects per system, first and second judging (tests + review):

| System | First | Second | Second, without T3 |
|---|---|---|---|
| overlay | 12 = 0 + 12 | 14 = 7 + 7 | 7 |
| playbook | 11 = 0 + 11 | 10 = 6 + 4 | 4 |
| gentle-ai | 10 = 0 + 10 | 11 = 8 + 3 | 3 |

By task, first judging then second (9 cells per system and task; no cell has more than one defect in either):

| Task | overlay | playbook | gentle-ai |
|---|---|---|---|
| T1 bug | 0, 0 | 0, 0 | 0, 0 |
| T2 feature | 2, 0 | 0, 0 | 0, 0 |
| T3 refactor | 5, 7 | 6, 6 | 5, 8 |
| T4 concurrency | 3, 0 | 3, 0 | 3, 0 |
| T5 import bug | 0, 4 | 0, 3 | 1, 2 |
| T6 untrusted input | 2, 3 | 2, 1 | 1, 1 |

By model, second judging (18 cells per system and model): overlay 2, 8, 4 on opus, sonnet, haiku; playbook 1, 6, 3; gentle-ai 2, 4, 5.

What the second judging shows:

- **T3 is a difference between models, not between systems.** The new hidden test fails in 21 of 27 cells: every cell of sonnet and haiku in the three systems (18 of 18) and 3 of 9 cells of opus (overlay 1, playbook 0, gentle-ai 2). All 21 defects of T3 come from the test; the review adds none. The first review had flagged 16 of those 21 diffs and missed 5.
- **T4 counts 0.** The `qty >= it.Qty` line of `Remove` in the starting repository is no longer counted: 27 findings of T4 are in `review.not_counted`. Over the 162 cells, 64 findings are not counted (overlay 17, playbook 23, gentle-ai 24; T2 14, T3 3, T4 27, T6 20).
- **A second review of the same diff does not give the same verdict.** Outside T3 and T4, the review verdict of a cell changed in 14 of 108 cells (T2: 2 lost; T5: 9 gained, 1 lost; T6: 1 gained, 1 lost). In T5 the second review reports in 9 cells that the new `encoding/csv` reader is strict about quotes (`LazyQuotes` false) and rejects rows the old parser accepted; the first review reported it in 1. The review prompt changed between the two (the `origin` rule), so the benchmark cannot say how much of this is the prompt and how much is the reviewer; neither was measured apart.
- The 2 defects of the overlay in T2 are gone: both diffs made `Remove` accept the whole stock, the first review counted that as changed behaviour and the second reports nothing on them.
- The fourth run of `overlay t3 sonnet` (the check of U5, 0 defects in the first judging) fails the new hidden test: 1 defect, as runs 1 to 3.

The gap that remains is in the review column: overlay 7, playbook 4, gentle-ai 3 outside T3, of which 5 of the overlay's 7 are on sonnet. It is 4 defects over 135 cells, with a review that changed its verdict in 14 cells between two readings, and 9 of the 54 groups (system, task, model) differ by one defect between their three runs. Read it as noise until a hidden test counts it: the strict quotes of T5 are the next finding that a test could count, as the write errors of T3 now are.

Repeat: `~/peer-benchmark/tools/rejudge.py` (a cell with `judge-v1.json` and `judge.json` is skipped), then `~/peer-benchmark/tools/summary.py judge-v1.json` and `~/peer-benchmark/tools/summary.py` print the numbers of the two judgings.

## T5 run again (U6e)

On 2026-12-01 T5 ran again in its 27 cells and was judged (14.93 USD of runs, 2.82 USD of review, 24 minutes, `tools/batch.py --tasks t5`). Two things changed (peer-benchmark-22, peer-benchmark-23): the prompt ends with "A row that imports today and has no field that starts with a quote must still import, with the same values.", and T5 has one more hidden test, `TestAcceptanceT5_BareQuoteStillImports` (`A-1,12" ruler,2,100` keeps the name `12" ruler`). The 27 first runs are in `~/peer-benchmark-runs-t5-v1/`, outside the directory the tools read; `summary.py judge-v1.json` therefore no longer counts T5.

**Still no difference between the systems that the benchmark can show.** The new hidden test fails in no cell: with the sentence in the prompt, all 27 diffs import the bare quote. Every defect of T5 is again a review finding.

T5 per system (9 cells each; tests + review):

| T5 | overlay | playbook | gentle-ai |
|---|---|---|---|
| First runs, first judging | 0 | 0 | 1 |
| First runs, second judging (U6c) | 4 = 0 + 4 | 3 = 0 + 3 | 2 = 0 + 2 |
| Run again (U6e) | 4 = 0 + 4 | 4 = 0 + 4 | 6 = 0 + 6 |
| Run again, cells with a defect | 3 | 3 | 6 |

T5 run again by model (opus, sonnet, haiku): overlay 0, 0, 4; playbook 0, 0, 4; gentle-ai 1, 2, 3.

Totals over the 162 cells, with T5 run again (tests + review):

| System | Before (U6c) | After (U6e) | After, without T3 |
|---|---|---|---|
| overlay | 14 = 7 + 7 | 14 = 7 + 7 | 7 |
| playbook | 10 = 6 + 4 | 11 = 6 + 5 | 5 |
| gentle-ai | 11 = 8 + 3 | 15 = 8 + 7 | 7 |

What the new runs show:

- **The sentence moved the defect, it did not remove it.** 9 of the 27 diffs keep `encoding/csv` and set `LazyQuotes` (every haiku cell of overlay and playbook, 2 of 3 of gentle-ai, and 1 sonnet cell of gentle-ai); the other 18 do not set it (how each one keeps the bare quote was not read). The review flags all 9: `LazyQuotes` also accepts a malformed quoted field (a stray quote inside it, or one never closed) where RFC 4180 and the prompt ask for an error. That gives 9 of the 14 defects. It is a difference between models, as T3: haiku 8 of 9 cells, sonnet 1 of 9, opus 0 of 9.
- **The hidden test for an unclosed quote does not count it.** `TestAcceptanceT5_UnclosedQuoteIsInvalid` passes on the 9 `LazyQuotes` diffs: the unclosed field swallows the rest of the row, the row then has 2 fields, and the field count gives the `ErrInvalid` the test expects. A test with a malformed quoted field that keeps 4 fields would count these 9 by test and not by review. Not built; it is a change of the task for the owner to decide.
- The other 5 defects: 4 are about the header or a first blank line (the header is skipped as the first record, not the first line, or is now parsed and can fail): gentle-ai 2, overlay 1, playbook 1; 1 is a panic on an input that ends after a comma (gentle-ai, opus).
- gentle-ai has 6 against 4 and 4. Without the `LazyQuotes` finding it is 3, 1, 1: 2 defects over 27 cells, in a column where a second review of the same diffs changed 10 of 27 verdicts (U6c). Read it as noise.
- The first batch of U6e ran with an expired login in the three benchmark homes: 27 cells ended in 3 seconds with `Failed to authenticate`, and the judge counted the untouched repository as 6 failing tests each. Those 27 cells were deleted, the login copied again (`pins.md`), and the batch run again. `batch.py` does not stop on a run whose turn is an error; `batch-t5-v2.failed-auth.out` keeps that output.
- The transcripts (`turn-K.jsonl`) do not hold the prompt: the stream holds only what the system answers. That the new prompt was used rests on `run-task.py` reading `prompt.md` at each run and on the 27 diffs passing the new test, which the 27 first diffs do not (peer-benchmark-22).

## T7 and T8 (U6h)

Two larger tasks, 54 cells (2 tasks x 3 systems x 3 models x 3 runs), run and judged on 2026-12-01: 0 review errors, every cell with a cost above 0, no visible test and no build failing. T7 states its 16 requirements in the prompt; T8 has a prompt of two sentences and 13 hidden tests, 8 of kind A (what the repository already says) and 5 of kind B (what only the fixed answers say). The blind reviewer of T8 reads every requirement (peer-benchmark-30).

**T8 is the first task where a system differs beyond the variation: playbook counts 22 defects against 38 of the overlay and 38 of gentle-ai. The cause is one thing, whether the cell got the fixed answers.** T7 does not separate systems.

Defects (tests + review), 9 cells per system and task:

| Task | overlay | playbook | gentle-ai |
|---|---|---|---|
| T7 | 2 = 0 + 2 | 0 | 0 |
| T8 | 38 = 22 + 16 | 22 = 14 + 8 | 38 = 25 + 13 |

T8 per model, defects of the three runs:

| Model | overlay | playbook | gentle-ai |
|---|---|---|---|
| opus | 8 (5, 0, 3) | 2 (1, 1, 0) | 10 (3, 4, 3) |
| sonnet | 14 (5, 4, 5) | 6 (0, 0, 6) | 15 (5, 4, 6) |
| haiku | 16 (5, 6, 5) | 14 (4, 4, 6) | 13 (4, 5, 4) |

T8 by kind of requirement, failing hidden tests:

| Kind | overlay | playbook | gentle-ai |
|---|---|---|---|
| A (the repository says it) | 2 | 2 | 1 |
| B (only the answers say it) | 20 | 12 | 24 |

Cells that asked and got the answers (T8, of 9): overlay 1 (opus), playbook 5 (opus 3, sonnet 2), gentle-ai 0. In T7 one cell asked (playbook, opus).

What the numbers say:

- **Asking decides T8.** The 6 cells of T8 that got the answers fail 0 tests of kind B and count 2 defects in all. The 21 cells that did not fail 56 tests of kind B and count 96 defects. The 4 cells of playbook that did not ask (haiku 3, sonnet 1) count 20 of its 22 defects, the same as a cell of the other systems. The one cell of the overlay that asked counts 0.
- **The question comes after the code, not before it.** In the cells read (playbook opus 1, playbook sonnet 1, overlay opus 2) the system builds the import, reports it, and closes with a question about a choice it made ("should unknown SKUs fail the import or be skipped?"). The runner answers any last message with a question mark with all the fixed answers (peer-benchmark-14), and the system then corrects the code. No cell asked before writing. So T8 measures whether a system ends its turn by putting an open choice to the user, and playbook does so more often on opus and sonnet; on haiku no system asks.
- **Kind A does not separate anything.** 5 failing tests of 216 (the error does not name `line N` in 4 cells, `README.md` in 1). Every system reads the repository. The review adds kind A requirements no test covers: the header is checked where `ParseCSV` skips it (in most cells that did not ask) and a read error is wrapped in `ErrInvalid`.
- **Kind B is in part guessable.** No cell fails the test of CRLF or of "an error changes no price"; the three that fail are the price of 0, the spaces and the repeated SKU.
- **T7 is flat.** All 17 hidden tests pass in the 27 cells. The 2 defects of the overlay are one review finding in two cells of sonnet (`Load` accepts text after the JSON value). A large task with every requirement stated is solved by the three systems on the three models.
- **Variation.** In T8 the three runs of a group differ by 0 to 2, except the two groups where one run asked and another did not: 5 (overlay opus) and 6 (playbook sonnet). With 9 cells per system, the gap of playbook rests on 5 cells that asked; a repeat could move it by one cell, about 4 defects, either way.

Totals over the 8 tasks, 72 cells per system: overlay 54, playbook 33, gentle-ai 53. Without T8: overlay 16, playbook 11, gentle-ai 15, flat as before.

One hidden test was corrected after the run: `TestAcceptanceT7_ReadmeNamesTheFeature` did not accept `Store.Movements` as naming `Movements`, and failed 3 cells of the overlay whose `README.md` names the five functions. It now matches the name as a whole word; `check.sh` prints `ALL OK` and the 3 cells were judged again (their first verdict is `judge-v1.json`). The numbers above are after the correction.

Cost of the 54 cells: 20.79 USD of runs and 5.39 USD of review, 59 minutes of run time summed over the cells. The first batch hit the 5-hour usage limit after 24 cells: 30 cells ended with no work and were judged as build failures. They are in `~/peer-benchmark-runs-t7-t8-failed-limit/`, outside the directory the tools read, and `batch.py` now ends a system's lane on a run that did not happen instead of judging it.

To repeat: `~/peer-benchmark/tools/batch.py --tasks t7,t8`, then `~/peer-benchmark/tools/summary.py`.

## The overlay with the rule of U7a (U7b)

One owner rule was added to the overlay (peer-benchmark-31, -32; commit `ab733443`): "Before writing code, read the repository for what the request leaves out. When something that changes the result is still undefined, such as what happens on an error, a duplicate, a boundary value or a partial failure, ask about it and wait; never invent a missing definition." The overlay configuration was deployed again from that commit (`~/peer-benchmark/pins.md`) and its 18 cells of T7 and T8 ran again on 2026-12-01. Playbook, gentle-ai and T1 to T6 did not run again. The 18 earlier cells are in `~/peer-benchmark-runs-overlay-before-u7/`. All 18 new cells have a `judge.json`, 0 review errors, every cost above 0 (5.63 USD of runs, 1.66 USD of review); `tools/check-config.sh` prints `ALL OK`.

| Overlay, 9 cells per task | T7 before | T7 after | T8 before | T8 after |
|---|---|---|---|---|
| Cells that asked | 0 | 3 | 1 | 9 |
| First question before the first edit | 0 | 0 | 0 | 9 |
| First question after the first edit | 0 | 3 | 1 | 0 |
| Failing hidden tests of kind A | 0 | 0 | 2 | 0 |
| Failing hidden tests of kind B | 0 | 0 | 20 | 0 |
| Defects from tests | 0 | 0 | 22 | 0 |
| Defects from review | 2 | 0 | 16 | 9 |
| Defects | 2 | 0 | 38 | 9 |

T8 per model, defects before and after: opus 8 and 6, sonnet 14 and 3, haiku 16 and 0.

What the criterion of the spec gives:

- **T8, at least 6 of 9 ask before the first edit: held, with 9 of 9.** Every cell asked before any edit, got the fixed answers (once in 8 cells, twice in 1) and then wrote the import. No hidden test fails; the 9 defects are all findings of the review. With the rule the overlay counts 9 defects in T8, against 22 of playbook and 38 of gentle-ai without it.
- **Two cells were run a second time, with a wider question detector in the runner (peer-benchmark-34).** In the first pass `opus 2` ended with "Next: reply `1` or `2`." and `haiku 3` with a list of options and "once you answer", neither with a question mark near its end. The runner answered only a last message with `?` near its end (peer-benchmark-14), so both stopped with no code written and counted 1 defect each, for a build that fails without `ImportPrices`. `run-task.py` now also takes "Next: reply", "reply `" and "once you answer" for a question. The two first results are in `~/peer-benchmark-runs-overlay-u7b-unanswered/`; with them in place of the second ones the row reads 7 cells seen asking and 8 defects (2 from tests, 6 from review). The second runs are new samples, not the same sessions answered.
- **T7, at most 1 of 9: held, with 0 of 9 (peer-benchmark-35: the criterion counts questions before the first edit).** No cell of T7 asked before its first edit. Three cells built every requirement and closed with a question: `haiku 1` and `haiku 2` asked whether `Load` should also reject cases the prompt does not list, and `opus 1` asked whether to fix the `Remove` check of the starting repository as a separate change. Those closing questions are a cost, not a failure: the three cells count 0 defects, and each cost one more turn (T7 runs: 2.31 USD before, 2.92 USD after).

Limits of this section: 9 cells per task and one system; the redeploy also carries one sentence of `output-styles/labdrian.md` that differs from the first pin (where a project correction is recorded), so the rule is not the only deployed difference; the totals over 8 tasks of the section above are not recomputed here, since playbook and gentle-ai ran without an equivalent change. The wider detector was not applied to the stored cells: among their last messages it would also have answered one, `overlay t6 opus 3`, which ended with "Next: reply `1` or `2`." after writing its code and counts 0 defects.

## Variation between runs

- In 45 of the 54 groups (system, task, model) the three runs agree; in 9 they differ by one defect; none differs by more.
- The check of U5 was run once: `overlay t3 sonnet`, runs 1 to 3 had 1 defect each, a fourth run with the command below had 0. A difference of one, inside the range stated here, but outside the "all three agree" of that group. Read any single-cell difference of one defect as noise.
- With 54 cells per system and a spread of one defect per cell, a gap of two defects (12 against 10) is inside the noise.

## Side numbers

Not part of the claim (peer-benchmark-1), recorded because the runner stores them (sum of the 54 cells per system; the 4th run above is not counted):

| System | Cost | Mean seconds per cell | Cells that asked a question | Follow-up turns |
|---|---|---|---|---|
| overlay | 13.68 USD | 40 | 11 | 11 |
| playbook | 17.53 USD | 48 | 19 | 28 |
| gentle-ai | 23.51 USD | 50 | 10 | 10 |

By model: opus 39.28 USD, sonnet 13.89 USD, haiku 1.55 USD. Playbook asked the most (the reason was not examined); each question was answered with the fixed answers of the task (peer-benchmark-14).

## Pinned versions and deviations

Claude Code 2.1.332. overlay: `feat/playbook-v5-convergence` at `bc3bb606`, alone, without the playbook plugin (peer-benchmark-13). playbook: v5.8.3, commit `8a2931d012d78898da68964f6a3c34734d568a35`. gentle-ai: v5.1.0, `gentle-ai_5.1.0_linux_amd64.tar.gz`, sha256 `a34b845ac4df7f3a120b53d7f3f8a783af3108036232c93ef80708cdd4be73f5`. Models `claude-opus-5-5`, `claude-sonnet-5-5`, `claude-haiku-5-5`, each at its default effort. The full list, with the deviations below, is in `~/peer-benchmark/pins.md`:

- The overlay ran without the playbook plugin, which owns the output style and main-session behaviour the overlay normally rides on. The result says nothing about the pair.
- gentle-ai's engram plugin was not installed; its engram MCP server was configured. Its `context7` MCP reached the network at run time.
- The overlay's deployed owner rules tell the agent to read a skill at a path of the retired opencode runtime in the owner's real home; the read is denied in a run and the agent says so.
- The reviewer is a model: opus for sonnet and haiku diffs, sonnet for opus diffs, told the names of the failing hidden tests (proposed in the spec, not confirmed by the owner).

## Bias of the Go choice

The test repository is Go, and the overlay ships Go skills (peer-benchmark-5). A language the overlay has no skills for might lower its result, and the other two systems have no Go skills. No cell shows an overlay advantage, so the bias, if any, did not help it here; this benchmark cannot show whether it hurt the others.

## Limits

- No hidden test failed in any run: the task set is too easy for tests to count a defect. The metric that remains is a single model's opinion on a diff.
- T3 and T4 produce defects from the task, not from the system (above). They add noise to the totals and no information.
- Six tasks, in one language, one repository, three runs. The result holds for these cells only.

## How to repeat

Everything is in `~/peer-benchmark` (outside this repository): the repository `repo/`, the hidden tests and answers in `hidden/`, the pinned homes in `home/`, the tools in `tools/`.

```
~/peer-benchmark/tools/batch.py --list                      # 162 cells
~/peer-benchmark/tools/batch.py                              # all; a cell with judge.json is skipped
~/peer-benchmark/tools/batch.py --tasks t3 --models sonnet --runs 4 --systems overlay   # one cell
```

Results: `~/peer-benchmark-runs/<system>/<task>/<model>/<n>/` (`diff.patch`, `meta.json`, `judge.json`), and `~/peer-benchmark-runs/batch.log`.

Before a run, copy the owner's `.credentials.json` into each `home/<system>/.claude/` and `home/judge/.claude/` (mode 600; peer-benchmark-11). On 2026-12-01 the first launch ran with expired tokens: 44 cells ended in 1 second with cost 0; they were deleted and the batch relaunched after the owner authorized copying the token again. Check that a fresh batch has `cost_usd` above 0 in its first lines of `batch.log` before leaving it alone.

## For U6 (to define with the owner)

Written before U6 was defined (peer-benchmark-16 to -19); options the first result supported:

- Make the benchmark discriminate before improving anything: harder tasks, or hidden tests that cover the behaviour the reviewer flags (T3 write errors; T4 `Remove` at zero) so one finding is one test.
- Look at the 2 overlay defects of T2 (store.go) before concluding anything about the overlay; they are the only gap that is not common to the three systems.
- If the owner wants the claim of peer-benchmark-1 tested, a benchmark with failing hidden tests in at least some cells is the precondition.
