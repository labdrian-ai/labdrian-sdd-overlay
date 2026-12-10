# review-bench

A measurement harness for Phase 9 item C25 (`odd/tasks/phase9-c25-review-hunt.md`): it runs a code review over
commits that are known to carry a defect a later commit fixed, and records what the review found and how many
prompt bytes it sent. It decides whether our own review beats gentle-ai's native review on recall at no higher cost.
It is not part of the product and never runs against the main repository.

## Layout

- `corpus.json`: the cases. `real` holds commits with a real defect (`head`, `base`, `range`, `bytes` of the diff,
  the `fix` commit and the `defect` file, lines and text read from the fix diff); `mutants` holds planted defects.
  Real cases with `"holdout": true` form the hold-out on which the bar is measured.
- `run-gentle.sh <id>`: runs gentle-ai native review (lenses `reliability,risk`, committed range `base..head`) on one
  case and writes `$BENCH/out/<id>/summary.json` (`id`, `state`, `secs`, `lenses[]` with `lens`, `n`, `findings`,
  `runs[]` with the stdin and stdout bytes of every model process).
- `run-ours.sh <id>`: runs our review on one case: `labdrian review sweep` (feature `review-bench`), then
  `labdrian review bind` and one `labdrian review launch --runtime claude` per row of `ROWS` (default `default,hunt`;
  C27 measures `ROWS=recall,hunt`, where `recall` is the `default` row with its gating relaxed; rows read from `ROWS_FILE`, default `skills/role-chain/references/reviewer-rows.json`; model `MODEL`, default `claude-sonnet-5-5`), each with
  a brief of five lines, `Lens: <the row's sentence>` and the binding's `base:`, `head:`, `diff_sha256:` and `worktree:`
  (the `worktree:` line only because `review launch` requires the brief to name it); the launch puts its lean preamble
  and JSON Schema before it. It writes `$BENCH/out/ours/<id>/summary.json` in the shape of
  gentle's (`state` is `recorded`, or what failed) plus `analyzers[]`, the sweep's T2 lines as repository paths. A
  failed sweep, bind or launch stops the case with exit 4; an unknown case or row is refused with exit 2.
- `shim/claude`: put first on the `PATH` by the runners; logs the arguments and byte sizes of every reviewer process to
  `$BENCH/scratch/shim.log`, then runs `~/bin/claude`.
- `score.sh <id>...`: prints, per case, every finding and analyzer line of `$OUT/<id>/summary.json` located in the
  defect's file within its lines ±3, and the prompt bytes of the case. It never scores: the parent judges each printed
  line by the scoring rule below and records it in `scores/<runner>.json` as `{"id", "score", "quote"}`.
- `findings.sh <id>...` (C28): with `RUNNER=ours` or `RUNNER=gentle`, prints as one JSON array every finding of that
  runner's summaries for the ids given and the runs of `RUNS` (default `1 2 3`): `$BENCH/out/ours/run<k>/<id>` for
  ours, `$BENCH/out/run<k>/<id>` for gentle. Each entry carries an opaque `key` (the first 12 hex digits of the sha256
  of `<runner>/<id>/<run>/<row>/<finding>`), the runner, case, run, row and finding id, and the finding's severity,
  location, claim, proof refs, evidence class and causal disposition (`null` when the finding leaves them out), and
  `c27_control`, true when a score-1 or score-0.5 quote of the scores file `$SCORES` (no default: unset, nothing is
  marked) for the same case and run starts with `<row> <SEVERITY> <location>:` of exactly one finding; a quote that
  names no finding or several marks none and is named on stderr. An unknown runner, an unknown case, a case named
  twice, a bad, empty or repeated `RUNS`, a missing `$SCORES` file or a missing summary exits 2 with nothing on
  stdout. Findings are never deduplicated: each is one a delivery must resolve.
- `findings/<runner>-c27.json`: the output of `findings.sh` for R34-R43, the 158 findings of ours and the 31 of
  gentle in C27's 30 runs each, frozen because a rerun erases a case's output.
- `judge-brief.md` (C28): the brief of the blind judge, with `{{CASE_DIR}}` (a case export) and `{{OUT}}` (the labels
  file it writes) to fill. It names no runner.
- `precision/`: `spot-c27.json`, the parent's labels of the 30 lowest keys, and `labels-c27.json`, the judge's labels
  of all 189 findings, each entry `{key, label, failure_stated, citation, reason}` with `label` `real`, `false` or
  `unsure`.
- `precision.sh <ours-findings> <gentle-findings> <labels> [<repro>]` (C28): joins the labels to the findings by
  `key` (a finding with no label is `not-judged`; a repro file's label of a key replaces the reading label) and prints
  one table, `group metric ours gentle`. The `headline` group comes first: precision with `unsure` left out and a
  `real` finding that states no failure counted false, the `unsure` count, and its `low` and `high` bounds (every
  `unsure` counted false; every `unsure` counted real, except that one stating no failure counts false, as a `real`
  one does). Then `overall`, `failure_stated=true|false`,
  `severity=<s>`, `row=<row>` and `case=<id>`, each with the counts `real`, `false`, `unsure`, `not-judged`,
  `precision` = real / (real + false) and the bounds `low` = real / judged and `high` = (real + unsure) / judged. A
  ratio over no finding prints `null`, a group a runner has no finding in prints `-`. A finding of neither runner, a
  finding key twice over both findings files, another label value, a judged label whose `failure_stated` is not a
  boolean, a key labeled twice or a label whose key is in neither findings file exits 2 with nothing on stdout.

## Running

`BENCH` (default `~/labdrian-sdd-overlay-worktrees/review-bench`) is the bench directory outside the repository: it
holds `repo/`, a separate clone the runners check cases out in, and the outputs `out/` and `scratch/`. `OUT` (default
`$BENCH/out`) selects which runner's summaries `score.sh` reads. The corpus is always the `corpus.json` beside the
scripts.

```sh
tools/review-bench/run-gentle.sh R3
tools/review-bench/score.sh R3
tools/review-bench/run-ours.sh R3
OUT="$BENCH/out/ours" tools/review-bench/score.sh R3
```

`RUN=<k>` (a positive integer; anything else exits 2 before any command runs) keeps several runs of one case apart:
`run-gentle.sh` then writes `$BENCH/out/run<k>/<id>` and `run-ours.sh` `$BENCH/out/ours/run<k>/<id>`, and each run is
scored on its own directory. Unset, both write where they always did. Run the runs of one runner one after another,
never in parallel: both read their prompt bytes from the tail of the one `scratch/shim.log`.

```sh
RUN=2 tools/review-bench/run-ours.sh R3
OUT="$BENCH/out/ours/run2" tools/review-bench/score.sh R3
RUN=2 tools/review-bench/run-gentle.sh R3
OUT="$BENCH/out/run2" tools/review-bench/score.sh R3
```

Freeze a run set's findings before any rerun of its cases:

```sh
RUNNER=ours SCORES=tools/review-bench/scores/ours-c27.json tools/review-bench/findings.sh R34 R35 R36 R37 R38 R39 R40 R41 R42 R43 > tools/review-bench/findings/ours-c27.json
RUNNER=gentle SCORES=tools/review-bench/scores/gentle-c27.json tools/review-bench/findings.sh R34 R35 R36 R37 R38 R39 R40 R41 R42 R43 > tools/review-bench/findings/gentle-c27.json
```

Measure the precision of a frozen run set (C28, `odd/tasks/phase9-c28-review-precision.md`), for a later set `<set>`:

1. Freeze both runners' findings as above, into `findings/ours-<set>.json` and `findings/gentle-<set>.json`.
2. Export each case once, outside the repository: `head/` and `base/` by `git archive` of the corpus `head` and the
   range base in `$BENCH/repo`, and `diff.patch`, under a directory per case. Leave `$BENCH/repo` untouched.
3. Before any judge runs, the parent labels the 30 lowest keys of both findings files together into
   `precision/spot-<set>.json`, and commits them.
4. Per case, write `claims.json` (that case's findings of both runners, by `key`, with only `key`, `location`, `claim`
   and `proof_refs`) and fill `judge-brief.md`; check that no brief or claims file names a runner
   (`rg -nwi 'gentle|ours|runner'`). Launch one read-only `verifier` per case on another model than the reviewers.
   A finding of severity BLOCKER or CRITICAL is also reproduced by the `verifier`, into `precision/repro-<set>.json`.
5. Merge the labels unchanged into `precision/labels-<set>.json` and compare them with the spot labels: with fewer
   than 24 of 30 agreeing, correct the brief once and rerun every judge.
6. Print the table:

```sh
tools/review-bench/precision.sh tools/review-bench/findings/ours-<set>.json tools/review-bench/findings/gentle-<set>.json tools/review-bench/precision/labels-<set>.json
```

## Selection rule

A real case is a commit H whose defect a later commit F on main fixes, with: F's message or diff names the defect it
corrects; the defect's lines lie in a hunk of `git diff H^ H` or a path H created (so a reviewer of H could see it);
`git diff H^ H` is at most 150,000 bytes (`review.DiffLimitBytes`, `engine/review/review.go:80`); the defect is not
pinned as intended by a test at H; H is not already in the corpus. Candidates come from `git log --format='%h %s' main`
filtered to `fix` commits, taken in history order until 23-27 real cases exist, whatever their class; each entry quotes
F's diff for the defect text. Same `base`/`range` convention as R2-R8 (`H^..H`).

## Hold-out

About 10 of the new cases (R9 onward) carry `"holdout": true`: the last 10 the selection rule accepts in history order.
No hold-out defect text, class or diff enters any design artifact (brief template, hunt sentence, analyzer choice); a
change to one of those after the hold-out is recorded voids it. The bar of C25 is measured on the hold-out alone;
numbers over all real cases are evidence only.

C26 (`odd/tasks/phase9-c26-review-contract.md`) grows a second, fresh hold-out: R24 onward, also marked
`"holdout": true`, taken newest-first from the `fix` commits older than the oldest fix C25 walked (`5dfdeba6`). The bars
are separate: the C25 bar is on R14-R23 and the C26 bar is on R24 onward. No defect text, class or diff of R24 onward
enters a design artifact (the schema, the preamble, the diff command, the location pattern, the bench brief); a change
to one of those after the corpus commit is logged and voids that hold-out.

For C27 (`odd/tasks/phase9-c27-review-recall.md`) R1-R33 are development cases: its A/B was scored on R24-R33, so
they no longer hold out anything, and its bar is measured on a fresh hold-out R34 onward, 3 runs per case.

## Scoring rule

1 when a finding of any severity, or a new analyzer line, is located in the defect's file within its lines ±3 and its
claim states the defect's failure; 0.5 when such a located finding states only part of it (as R2 was scored on
2026-10-31); 0 otherwise. The parent judges the claim and quotes it in the score file; an entry of score 0 has an empty
`quote`, meaning no located finding states the failure (every case of a score file is scored, so an empty quote never
means an unscored case). With `RUN=<k>`, an entry also carries `"run": <k>`. Cost: the sum of `runs[].in`
(stdin bytes of every model process, from the shim) over the real cases; the analyzers count 0. Tokens are not used:
`--output-format text` reports none for either side (assumption: bytes stand for tokens equally on both sides, the
same model and the same wrapper).
