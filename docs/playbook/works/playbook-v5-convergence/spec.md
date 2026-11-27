# playbook-v5-convergence

## What and why

The owner wants the overlay to work like the playbook, which "esta andando fantastico" (playbook-v5-convergence-1). The overlay merged playbook v3.6.0; the playbook is now v5.7.0 (playbook-v5-convergence-4), and the open tasks of `odd/tasks/merge-playbook-into-sdd-overlay.md` rest on files v5 deleted.

After this work:

- The playbook is the upstream plugin `playbook@playbook`, installed in `~/.claude`, never copied (playbook-v5-convergence-2). Its `define`, `close`, `audit` and `release` lead and close every change.
- The overlay targets Claude Code only (playbook-v5-convergence-6).
- Plans live in `docs/playbook/works/<name>/`; `odd/tasks/` is history (playbook-v5-convergence-5).
- The role chain is the `builder` build mode for risky changes, with builder, sweeper, reviewer and verifier only (playbook-v5-convergence-8).
- The engine's review gates ask a review only of a commit whose `Risk:` names an item (playbook-v5-convergence-3).

## Out of scope

- The overlay's other skills (for example `go-testing`, `test-first`, `security-audit`), except those that exist only for a retired role, runtime or the ODD document.
- Changes to the playbook plugin itself.
- The memorycard and longterm-mem layer, except removing deploy targets of retired runtimes.

## Units

Each unit fits one short session and ends with its check passing and `CI=true go test ./... -count=1` green in `engine/`.

| # | Unit | Check | State |
|---|---|---|---|
| U1 | Close the open works: archive `feat/hermes-runtime-validated` and `feat/review-efficiency` (playbook-v5-convergence-7); keep the text of `skills/role-chain/references/rounds.md` from `feat/review-efficiency` for U4. Mark `merge-playbook-into-sdd-overlay` replaced by this work. | Both branches are tagged `archive/<name>` and listed as closed in `docs/playbook/README.md`; the ODD document of the merge says it is replaced. | Done |
| U2 | Install the playbook as a dependency: `labdrian install-hooks` stops writing `"agent": "foreman"` and `"outputStyle": "labdrian"`; the README's install steps add `/plugin marketplace add andresfrei/playbook` and `/plugin install playbook@playbook`, with auto-update. | A fresh `install-hooks` on a scratch `HOME` writes neither key; `status-hooks` no longer warns about them. | Done |
| U3a | Claude Code only, the shell side: `labdrian apply`, `bin/lib/targets.sh`, `overlay.manifest`, `skills.registry.yaml`, `gadu-generate` and CI stop handling Codex, opencode and Pi; remove `codex/`, `opencode/agents/`, `pi/`. | `bin/lib/targets.sh` defines only the Claude target and `labdrian apply --target` refuses any other; `gadu-generate --check` writes only `agents/`. | Done |
| U3b | Claude Code only, the engine: remove the Codex, opencode and Pi code and tests of `engine/` (`runtime`, `pipkg`, `piguard`, `settings/codexhooks`, `review/codexexec`, `capability` and the rest the unit lists). | `CI=true go test ./... -count=1` green in `engine/`; no Go file of `engine/` names a retired target but for the exemptions of `engine/architecture_retired_targets_test.go` (playbook-v5-convergence-14). | Done |
| U3c1a | Claude Code only, the project tier in the engine: `skills install`, `skills adopt` and `project-register` write only `.claude/skills` (playbook-v5-convergence-15); the two-target tests and goldens are rewritten, and section 10 of `skills/_shared/procedural-candidate-detection.md` names one target. | `CI=true go test ./... -count=1` green in `engine/`; no project skill is written to `.agents/skills`. | Done |
| U3c1b | Claude Code only, longterm-mem: `longterm-mem register` and `unregister` keep only Claude's configuration (the Codex, opencode and Pi writers, goldens and guards go: `internal/register`, `internal/runtimes`, `cmd/longterm-mem/cmd_register.go`, `cmd_unregister.go`, `register_paths.go` and `testdata/register-golden`); the lock reader and the stale check of `internal/skillstale` and `skillstalefs` stop reading `.agents/skills`. | `CI=true go test ./... -count=1` green in `longterm-mem/`; `longterm-mem register --target` refuses any runtime but Claude; no file under `longterm-mem/` names a retired target. | Done |
| U3c2 | Claude Code only, tui and telemetry: the targets screens, goldens and fixtures of `tui/`, and the readers of `telemetry/`. | `go test ./...` green in `tui/` and `telemetry/`; no file under them names a retired target. | Done |
| U3c3 | Claude Code only, the rest: README, CHANGELOG, `tools/`, `skills/`, `bin/`, `.gitignore`, the living specs of `openspec/` (specs of retired targets deleted, the others reworded; `openspec/changes/archive/` is history and stays, playbook-v5-convergence-17), the shared lock fixtures of `contracts/project-lock/` and the tests of `engine/skills` and `longterm-mem/internal/skillstale` that read them (they still list a `.agents/skills` target), the scan list of the skill registry (playbook-v5-convergence-16), and every exemption of `engine/architecture_retired_targets_test.go` that pins text of these files. | No file outside `odd/`, `docs/` and `openspec/changes/archive/` names a retired target but for the shaper exemptions U4 deletes and the four evidence files of playbook-v5-convergence-20; the guard's exemptions for the skill registry and for tests that pin README, CHANGELOG or tool text are deleted; `CI=true go test ./... -count=1` green in `engine/`. | Done |
| U4a | Retire roles, definition side: remove foreman, shaper, estimator, prototyper, polisher, delivery and classifier from `roles/`, `agents/` and `engine/agentgen` (with the license-notice machinery of the classifier); rewrite `role-chain` as the builder mode, taking `rounds.md` from `archive/review-efficiency`; retire the inception family of skills (playbook-v5-convergence-23); `judgment-day` launches `reviewer` for its judges; the stop hook stops asking the Classify step (pulled forward from U5). `engine/roles` and the chain vocabulary move to U4c (playbook-v5-convergence-22), since its consumers are in `engine/cmd`, `engine/review` and `engine/workflow`. | `roles/`, `agents/`, `engine/agentgen` and `skills/` (but for `odd-feature-doc`, retired by U7) name no retired role; `role-chain` passes its lint budget; `CI=true go test ./... -count=1` green in `engine/` but for the approval records the owner re-approves. | Done |
| U4b | Retire the shaper code: delete `engine/shaper` and every Go package and shell command that imports or forwards to it (`engine/cmd`, `engine/settings`, `engine/workflow`, `bin/`, the README), and the clearance guard it installed in `settings.json` (a merge prunes it from an older install). | No Go file imports `engine/shaper`; no file of `engine/` or `bin/` runs a verb of the shaper (`shaper`, `roles match-shaper`, `workflow create --handoff`); the shaper exemptions of `engine/architecture_retired_targets_test.go` are deleted; `CI=true go test ./... -count=1` green in `engine/` but for the approval records the owner re-approves. The text that names the shaper role in the builder guard goes with U7 and the text of `workflow open` and `roles.RoleShaper` with U4c (playbook-v5-convergence-24). | Done |
| U4c | Retire the roles, the rest: the vocabulary and chain of `engine/roles` (builder, sweeper optional, reviewer, verifier terminal; playbook-v5-convergence-22) with their consumers in `engine/cmd`, `engine/review`, `engine/workflow` and `engine/goal`; the retired-role text of `engine/skills` tests, `engine/oddtask`, `tools/`, `openspec/specs`, `bin/lib`, `longterm-mem` `workflow open` and its shaper and estimator records, and whatever else still names a retired role. | No file outside `odd/` and `docs/` names a retired role; tests green. | Pending |
| U5 | Retire the classification loop of PRs #792–#795: the evidence store under `skills/_shared/evidence/`, `review findings`, the Classify step and its stop-hook trigger. | the verb list `labdrian review` prints on an unknown verb names no `findings`; no file outside `odd/` and `docs/` names the evidence store. | Pending |
| U6 | Risk-based gates: `review check` and the stop hook ask nothing of a `Risk: none` commit, and ask sweep, review and verify (no polisher) of a commit whose `Risk:` names an item. | RED then GREEN tests in `engine/review` and `engine/review/app` for both cases; CI's review anchor passes a branch of `Risk: none` commits with no record. | Pending |
| U7 | Plans in works: the builder guard reads `docs/playbook/works/<name>/spec.md` and its unit instead of an ODD task line; retire `odd-feature-doc`. | RED then GREEN tests in `engine/oddtask` or its replacement; a builder launch naming a work and unit passes, one naming none is refused. | Pending |
| U8 | Documentation: README, `docs/playbook/product.md`, `technology.md` and `skills.md` describe Claude Code plus the playbook; `close` recommends the version. | `check-wiki.sh` passes; no shared page contradicts the code (`/playbook:audit wiki`). | Pending |

## Done when

All units are Done, CI is green on the pull request, and a fresh Claude Code session in a project starts with the playbook rules and its wiki, with no foreman.

Delivery: a `feat/*` branch, a pull request, a merge commit to `main` with CI green (audit-2026-11-25-3).
