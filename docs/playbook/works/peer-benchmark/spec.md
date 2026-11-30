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
- Three configurations of Claude Code, one per system: this overlay with its hooks installed, playbook and gentle-ai at the latest published version, pinned (peer-benchmark-6).
- 6 tasks x 3 systems x 3 runs = 54 runs (peer-benchmark-7).
- A defect is a hidden test that fails, or a finding of a blind review by a different model that does not know which system wrote the diff (peer-benchmark-3).

## Open

- The model and effort used by the three systems: the proposal is the same model for all, fixed in U2.
- How the runs answer the questions a system asks the owner (playbook and gentle-ai interview before they build): the proposal is a fixed script of answers per task, written in U1. Decided in U3.
- How the three configurations get the owner's Claude credentials, which are not in the isolated homes: decided in U3 (R24).
- The overlay is pinned to playbook 5.7.0, the version it converged with, while playbook runs 5.8.3; whether the overlay also runs on 5.8.3 is proposed, not decided.
- Whether the report also shows tokens and time as a side number.

## Units

Each unit fits one short session and ends with its check passing.

| # | Unit | Check | State |
|---|---|---|---|
| U1 | Test repository, 6 tasks, their prompts, the fixed answers to a system's questions, and the hidden acceptance tests. | For each task the hidden tests fail on the starting repository and pass on a reference solution; the repository does not contain them. | Done: `~/peer-benchmark/hidden/check.sh` prints `ALL OK` (2026-11-29). |
| U2 | The three configurations: each in its own Claude Code config directory, with the versions pinned and the model fixed. Installing is authorized for public downloads only (peer-benchmark-10). | Each configuration starts a session whose loaded rules and hooks are listed in a file and belong to its system only. | Built, check partly: `~/peer-benchmark/pins.md` holds the pins; `tools/check-config.sh` prints `ALL OK` (each listing names its own system only); a session start waits for credentials (peer-benchmark-10, 2026-11-30). |
| U3 | The runner: one command runs a task in a fresh copy of the repository under a configuration and stores the diff and the session transcript. | One task in each system produces a diff and a transcript; a second run of the same command starts from a clean copy. | Pending |
| U4 | The judge: runs the hidden tests on a result and sends the diff, with the system name removed, to a blind review by another model. | A diff with a known defect is counted as one defect, a correct diff as none, and the review output has no system name. | Pending |
| U5 | Run the 54 runs and write `docs/playbook/works/peer-benchmark/report.md`: defects per task and system, the variation between runs, the pinned versions, the bias of the Go choice, and how to repeat it. | `report.md` exists and a rerun of one cell with the command written in it gives a result within the variation it states. | Pending |
| U6 | Improvements the report justifies. Defined with the owner after U5, one unit each (peer-benchmark-4). | A unit's own check, with the same benchmark cell before and after. | Defined after U5 |

## Done when

`report.md` shows, for the same 6 tasks, the defects of the overlay against playbook and gentle-ai with their variation, anyone can repeat one cell with the command in it, and the owner has chosen which improvements become units or closed the work.

Delivery: a `feat/*` branch, a pull request, a merge commit to `main` with CI green (technology.md `Delivery default`).
