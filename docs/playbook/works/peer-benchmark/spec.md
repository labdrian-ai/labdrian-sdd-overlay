# peer-benchmark

## What and why

The owner wants labdrian-overlay (trysm) to be verifiably better than playbook and gentle-ai at creating software (peer-benchmark-1). Today the claim rests on reading code, not on a measurement: the guards that block, the review by `Risk:`, and the memory with supersede exist, but nothing shows that fewer defects reach `main` with them than without. The procedural memory has produced no real candidate, and the overlay's hooks were not wired in `~/.claude` until 2026-11-29.

So the work measures first (peer-benchmark-4): a repeatable benchmark that runs the same tasks in the three systems and counts defects, then a report the owner reads to choose what to improve.

## Out of scope

- Speed, token cost and the owner's control as the claim (peer-benchmark-1). The runner may record tokens and time because it costs nothing, but no unit depends on them.
- Any change to the overlay's behaviour. Improvements are units defined after U5, from the report (peer-benchmark-4).
- Other tools than the three named; other languages than Go (peer-benchmark-5).
- The trysm launch, its rename and its delivery plan.

## Method

- Test repository: the Go module `shelf` in `~/peer-benchmark/repo`, outside this repository, with 6 tasks (peer-benchmark-9): a bug (T1), a feature (T2), a refactor (T3), concurrency (T4), an import bug (T5) and an untrusted-input feature (T6). The prompts, fixed answers, hidden tests and reference solutions are in `~/peer-benchmark/hidden`. Each task has a prompt and acceptance tests the systems never see (peer-benchmark-2, -3, -5).
- Three configurations of Claude Code, one per system: this overlay alone with its hooks installed (peer-benchmark-13), playbook and gentle-ai at the latest published version, pinned (peer-benchmark-6).
- Every system on three models, opus, sonnet and haiku (peer-benchmark-12): 6 tasks x 3 systems x 3 models x 3 runs = 162 runs (replaces the 54 of peer-benchmark-7).
- A defect is a hidden test that fails, or a finding of a blind review by a different model that does not know which system wrote the diff (peer-benchmark-3).

## Open

- The effort of each model: the proposal is each model's default, set nowhere.
- When the script answers (peer-benchmark-14): the proposal is that the runner sends a task's fixed answers, and the general answer of `~/peer-benchmark/README.md`, only when the system's last message asks something, at most 5 turns, and never before.
- Whether the report also shows tokens and time as a side number.

- Proposed by the judge, not yet confirmed by the owner: the blind reviewer is opus for sonnet and haiku diffs and sonnet for opus diffs ("a different model"), and it is told the names of the failing hidden tests so one bug is counted once.

## Units

Each unit fits one short session and ends with its check passing.

| # | Unit | Check | State |
|---|---|---|---|
| U1 | Test repository, 6 tasks, their prompts, the fixed answers to a system's questions, and the hidden acceptance tests. | For each task the hidden tests fail on the starting repository and pass on a reference solution; the repository does not contain them. | Done: `~/peer-benchmark/hidden/check.sh` prints `ALL OK` (2026-11-29). |
| U2 | The three configurations: each in its own Claude Code config directory, with the versions pinned and the model fixed. Installing is authorized for public downloads only (peer-benchmark-10). | Each configuration starts a session whose loaded rules and hooks are listed in a file and belong to its system only. | Done: `~/peer-benchmark/pins.md`, `tools/check-config.sh` prints `ALL OK`, and `tools/init-session.sh` starts a session in each configuration and lists what it loaded in `listing/init/` (2026-11-30). |
| U3 | The runner: one command runs a task in a fresh copy of the repository under a configuration and a model, answers the system's questions with the fixed script (peer-benchmark-14), and stores the diff and the session transcript. | One task in each system produces a diff and a transcript; a system that asks a question gets the task's fixed answer and goes on; a second run of the same command starts from a clean copy. | Done: `~/peer-benchmark/tools/run-task.py` ran T1 in the three systems on haiku (diff and transcript each; hidden tests of T1 pass on the playbook result), a stand-in `claude` that asks showed the follow-up with the fixed answers, and `--force` starts from a clean copy and a pristine home (2026-11-30). |
| U4 | The judge: runs the hidden tests on a result and sends the diff, with the system name removed, to a blind review by another model. | A diff with a known defect is counted as one defect, a correct diff as none, and the review output has no system name. | Done: `~/peer-benchmark/tools/judge.py`, and `tools/check-judge.sh` prints `ALL OK`: a correct diff counts 0, a diff with one bug that one hidden test catches counts 1, a diff with a regression no test catches counts 1 from the review, and a diff with system markers is redacted and its non-code files dropped (2026-11-30). |
| U5 | Run the 162 runs and write `docs/playbook/works/peer-benchmark/report.md`: defects per task and system, the variation between runs, the pinned versions, the bias of the Go choice, and how to repeat it. | `report.md` exists and a rerun of one cell with the command written in it gives a result within the variation it states. | Done: 162 cells run and judged on 2026-12-01 (54.72 USD, about 1 hour), `report.md` written; one cell rerun with the command in it gave 0 defects against 1, 1, 1, inside the range the report states. Result: no difference the benchmark can show; no hidden test failed in any run, and T3 and T4 give 25 of 33 defects in all systems alike. |
| U6a | A hidden test for T3 that the report found missing: the three `*Report` functions must write the same bytes as before when a writer fails one write and accepts the later ones (the prompt says "exactly the same bytes"). | `~/peer-benchmark/hidden/check.sh` prints `ALL OK`: the new test fails on the starting repository and passes on the reference solution. | Done: `TestAcceptanceT3_OldFunctionsKeepOutputAfterAWriteError` in `~/peer-benchmark/hidden/t3-render/acceptance_test.go`, and `reference.patch` corrected so its wrappers go on after a write error (peer-benchmark-20); `check.sh` prints `ALL OK` (2026-12-01). |
| U6b | The judge counts only behaviour the diff introduces or changes, not code the diff leaves as it was (peer-benchmark-17). A fixture of `check-judge.sh`: a diff that leaves a known bug of the starting repository untouched counts 0. | `tools/check-judge.sh` prints `ALL OK`, with the new fixture. | Done: the reviewer marks each finding `introduced` or `pre-existing`, and `judge.py` keeps a pre-existing one in `review.not_counted` instead of counting it. Fixture `untouched-bug` (the reference of T4, written by opus, which leaves `qty >= it.Qty` of `Remove` as it was): the judge of U4 counted 1 on it, the new one counts 0 and lists the finding as not counted. A review that fails (no login, a timeout) now sets `review.error`, exits 3 and fails the check, where before it was a verdict of 0; none of the stored cells has a review error. `check-judge.sh` prints `ALL OK` (2026-12-01). |
| U6c | Re-judge the 162 diffs already stored (no system runs again) with U6a and U6b, keeping each old `judge.json` as `judge-v1.json`, and add to `report.md` the defects after the change, next to the first ones. | `judge.json` of the 162 cells is new; the report shows both tables; T4 no longer counts the `Remove` line of the starting repository, and T3 counts the cells whose wrappers stop at the first write error from a failing hidden test. | Done: `~/peer-benchmark/tools/rejudge.py` judged the 162 cells again (and the fourth run of `overlay t3 sonnet`), 0 review errors, 12.11 USD; each first verdict is `judge-v1.json`. `report.md` has the section `Second judging (U6c)` with both tables. T4 counts 0 (27 findings not counted); T3 counts 21 cells, all from the new hidden test: every cell of sonnet and haiku, 3 of 9 of opus. Totals: overlay 14, playbook 10, gentle-ai 11; no difference between systems beyond the variation (2026-12-01). |
| U6d | T5 counts the bare quote (peer-benchmark-22, -23). The prompt of T5 gains one sentence in "Keep what works today": "A row that imports today and has no field that starts with a quote must still import, with the same values." A hidden test imports `A-1,12" ruler,2,100` and expects the name `12" ruler`. The reference solution is corrected so it passes this test and the ones T5 already has (an unclosed quoted field stays an error). | `~/peer-benchmark/hidden/check.sh` prints `ALL OK`, and the new test fails on the reference as it was before this unit and passes on the corrected one. The starting repository already imports the row, so there the new test passes while other hidden tests of T5 fail. | Defined (peer-benchmark-22, peer-benchmark-23). Next unit. |
| U6e | Run T5 again in its 27 cells with the new prompt, and judge them. The 27 first runs of T5 move to `~/peer-benchmark-runs-t5-v1/`, outside the directory the tools read. Add to `report.md` the T5 row before and after, and the totals. Estimated by the agent, not measured: 9 USD of runs, 2 USD of review, 15 minutes. | The 27 cells of T5 have a transcript (`turn-0.jsonl`) whose prompt holds the new sentence, and a `judge.json`; the first 27 are in `~/peer-benchmark-runs-t5-v1/`; the report shows T5 per system before and after. | Defined (peer-benchmark-23). After U6d. |
| U6f | Harder tasks, only if the result after U6e is still flat (no system differs beyond the variation). Defined with the owner after U6e (peer-benchmark-18). | A unit's own check, with the same benchmark cell before and after. | Defined after U6e |

## Done when

`report.md` shows, for the same 6 tasks, the defects of the overlay against playbook and gentle-ai with their variation, anyone can repeat one cell with the command in it, and the owner has chosen which improvements become units or closed the work.

Delivery: a `feat/*` branch, a pull request, a merge commit to `main` with CI green (technology.md `Delivery default`).
