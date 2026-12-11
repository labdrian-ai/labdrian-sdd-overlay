# edd-rename

Learned: 2026-12-10

## What and why

The flow of this repository is now called Evidence-Driven Development (EDD), so the folder convention `odd/` becomes `edd/` (edd-rename-1). What the engine stores and reads moves with it: stored reviews from `odd/review-results/` to `edd/review-results/`, stored review receipts from `odd/review-receipts/` to `edd/review-receipts/`. Repositories where trysm is already installed keep only `odd/`, so the engine keeps reading the legacy folders (edd-rename-2).

After this work:

- Every verb that writes a review record (`review record`, `verify`, `exempt`, `sweep`, `record --role sweeper`, `review capture --feature`) writes under `edd/`.
- Every reader (`review check`, `anchor`, `verify`, `roles append`, the stop hook, `CountLenses` and the actuals validator) sees the records of a feature in both `edd/review-results/<feature>/` and `odd/review-results/<feature>/`.
- A repository with only `odd/review-results/` works as before: the stop hook still recognises it as a repository that keeps reviews, and its stored reviews still clear their heads. Its next record is written to `edd/`.

### A mixed repository

A repository may hold both folders, and one feature may have records in both (edd-rename-2):

- The stop hook treats the tree as one that keeps reviews when either `edd/review-results` or `odd/review-results` is a directory; the features are the union of both, each once.
- The records of a feature are the union of the names in both folders. The number of the next record (`<head12>-<n>`) counts both, so a new record never takes a number a legacy one holds.
- A name present in only one folder is read from it. A name present in both is read when both files hold the same bytes (a copy), and refused otherwise, so a record in one folder can never silently override a different one in the other: the head it binds is refused until a person removes one.
- The verifier's verdict of a legacy result is stored in `edd/`, beside nothing; readers find it by name, as above. The lock that guards a blocking verdict is taken on the `edd/` directory of the feature, made when only the legacy one exists.
- A link or a file where `edd`, `edd/review-results`, `odd` or `odd/review-results` should be a directory is refused, as it is today for `odd`.
- The ref of a stored record in a role handoff (`roles append`) may start with `edd/review-results/` or `odd/review-results/`; it names a feature and a file, and the store finds the file as above. New handoffs name `edd/review-results/`, except for a record that sits in the legacy folder, which `review verify` names where it is.
- The third check of a sweep (T3) leaves out the waiting records of both folders.

### Internal names

- The workflow profile `odd` becomes `edd`; `odd` stays a legacy alias with the same content and its own name, so a workflow log that recorded `odd` resolves without drift (edd-rename-4).
- The package `engine/oddtask` (the vocabulary of the builder guard) becomes `engine/workspec`: it reads a work spec of `docs/playbook/works/`, not an ODD task (edd-rename-5).
- `odd/tasks/`, `odd/goals/` and `odd/reports/` stay where they are (edd-rename-3). The test `engine/architecture_odd_tasks_test.go` keeps its name, since it is about `odd/tasks/`.

## Out of scope

- Rewriting history: the older entries of `CHANGELOG.md`, the decisions of other works, the ADRs of `docs/architecture/`, `openspec/` and `odd/tasks/` keep their text.
- Removing the legacy reads: a later work may, once no installed repository keeps `odd/review-results/`.
- The review files' contents: moving them changes no byte, so their digests hold.

## Technology and skills

Go, the existing engine; no dependency, no new skill.

## Check

`go test ./...` passes in `engine` and in `tools/actuals-record-validator`. `trysm review check --feature edd-rename --onto origin/main`, run with the engine of the branch, clears the branch: every commit carries `Risk:`, and every commit whose `Risk:` names an item has its sweep and a stored review.

The change touches stored evidence and a contract installed repositories use (R20): each such commit is read by `reviewer`.

## Units

| # | Unit | Check | State |
|---|---|---|---|
| U1 | This spec and its decisions. | `check-wiki.sh docs/playbook` prints no problem. | Done: `check-wiki passed: 178 decisions` (2026-12-09) |
| U2 | The review results store writes `edd/review-results/` and reads both folders, with the mixed-repository rules above: store, `Features`, `Lock`, evidence refs, sweep T3. The sections of `review` in `docs/reference.md` and `engine/cmd/usage.go`, and the docs tests that pin them, in the same commit (trysm-launch-25). | New tests, counted: a legacy-only tree is tracked and its result clears `review check`; a new record of a legacy-only feature lands in `edd/` with the next number after the legacy ones; a name in both folders with equal bytes is read, with different bytes is refused; `roles append` takes a ref under either prefix. `go test ./...` passes. | Done: 5d694724, fix rounds c639fea5, 427e8def, 110931af, 2ba7a8ed, 7265c4e4 (2026-12-09) |
| U3 | The review receipts store writes `edd/review-receipts/` and lists the features of both folders. | Tests: `capture --feature` lands in `edd/review-receipts/<f>/`; a feature only under `odd/review-receipts/` is still listed. `go test ./...` passes. | Done: 9ec288e0 (2026-12-09) |
| U4 | The profile `edd`, and `odd` as its legacy alias. | Tests: `Resolve("edd")` and `Resolve("odd")` differ only in `Name`; a workflow recorded with `odd` reports no drift. `go test ./...` passes. | Done: 3ab229ab (2026-12-09) |
| U5 | `engine/oddtask` becomes `engine/workspec` (with `git mv`). | `git grep -c oddtask -- engine` prints nothing; `go test ./...` passes. | Done: cc09df75 (2026-12-09) |
| U6 | `git mv odd/review-results edd/review-results` and `git mv odd/review-receipts edd/review-receipts`; `edd/review-results/README.md` says `edd/` and the legacy read. | `git diff --stat -M HEAD~1` shows only renames, but for the README; `git ls-files odd/review-results odd/review-receipts` prints nothing; the docs tests that read the README pass. | Done: 868a0080 (2026-12-09). Besides the README, the files that name its path and the docs tests that read it changed in the same commit, or `go test` fails; exempted on a verifier report. |
| U7 | README, `CLAUDE.md`, the skills (`skills/` and `plugins/trysm/skills/`), `bin/lib/usage.sh`, `docs/playbook/product.md` and `skills.md`, the actuals validator's text, and a new entry of `CHANGELOG.md`. | `git grep -n 'odd/review-re' -- . ':!odd' ':!edd' ':!docs/architecture' ':!openspec' ':!docs/playbook/works' ':!CHANGELOG.md' ':!*_test.go'` prints only the legacy constants and the lines that name the legacy read; `go test ./...` passes. | Done (2026-12-09). The grep also prints test goldens of legacy trees and `tools/review-bench` history; `CLAUDE.md`, `product.md` and `skills.md` name only `odd/tasks/`, which stays (edd-rename-3). |
| U8 | Backlog of the reviews' SUGGESTIONs, seven items; the owner kept four and discarded three (edd-rename-9). Kept: list and lock messages name both results folders; a mixed-version race in `Union.Create`; a link as the legacy directory of a feature (`Union.Path` against the walk); the program-level profile goldens lack `edd`. Discarded: the `workspec/fsdoc` test fixtures that cite `odd/tasks/f.md` (`odd/tasks/` stays, edd-rename-3); the `workspec` ring entries at the old alphabetical place; the ResultPath rule not seeing a taken-name test through a helper, an alias of `ErrExists` or an import alias of `review`. | Tests, counted: the messages of a failed list or lock say both folders (`FeatureFolders`, `check`, `CountLenses`, the lock of `verify`); `Create` returns `ErrConflict` naming both files when the legacy folder takes the name after the link, and nil when it holds the same bytes; `Path` names the legacy folder when its feature directory is a dangling link or a link to a directory; the `edd` goldens equal the `odd` ones but for the name; a record that fails to store in a legacy-only feature names the edd file. `go test ./...` passes. | Done (2026-12-09), merged in #816: c28a1113, fix round 3775e307 (one WARNING and one SUGGESTION of its first review, which `Create` now answers by saying the file was stored when its second look fails and by looking again after `ErrNotFlushed`) |
| U9 | The three SUGGESTIONs of the whole-work review at close (edd-rename-11): the lens-count refusals of the actuals validator name both results folders; the results README says that a legacy ref is taken and that `CountLenses` reads both folders; the sentence above about new handoffs says which ref a legacy record gets. | A test, counted: three refusals of `review_lens_count` (different, omitted, no stored result) name both folders. `go test ./...` passes in `engine` and in `tools/actuals-record-validator`. | Done (2026-12-09), on `feat/edd-rename-u9` |

U2 to U3 took five fix rounds, beyond the two `skills/role-chain/references/rounds.md` allows. The rule that came out of them (a function that mentions `ErrExists` calls no `review.ResultPath`) stays as it is: the owner discarded its blind spots (edd-rename-9). The one WARNING of the last round's review (`edd/review-results/edd-rename/7265c4e45191-1.json`, F1: no test pins the message of a failed Create in a legacy-only feature) is pinned by `TestRecordThatFailsToStoreInAFeatureWithLegacyResultsOnlyNamesTheEddFile`. One SUGGESTION of the U8 fix round is carried for the owner: the test of `Union.Create` after `ErrNotFlushed` runs only on linux (`edd/review-results/edd-rename/3775e307b201-2.json`, F1); the launch is Linux only (trysm-launch-45), so it is left.

Delivery: a `feat/*` branch, a pull request, a merge commit to `main` with CI green (audit-2026-11-25-3). U1 to U7 were delivered on `feat/edd-rename`, made from `origin/main` (edd-rename-6): pull request #814, merged on 2026-12-09. U8, on `feat/edd-rename-u8`: pull request #816, merged on 2026-12-09.
