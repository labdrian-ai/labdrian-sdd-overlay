# trysm-cleanup

Remove what the launch and the earlier method left behind, before telemetry (audit-2026-12-10-5). Four areas (trysm-cleanup-1), plus the removal of Engram (trysm-cleanup-2) and the default vault, which is new behaviour (trysm-cleanup-6).

Measured on 2026-12-10: 143 worktrees besides the main one and 208 local branches; 415 files in `odd/` and `openspec/`; a compiled binary of 20 MB committed at `longterm-mem/cmd/longterm-mem/longterm-mem`.

Delivery: a `feat/*` branch, a pull request, a merge commit to `main` with CI green (audit-2026-11-25-3), one per unit. U1 changes only this machine and has none.

No new technology and no new skill.

## Out of scope

- Telemetry, which comes next.
- The names a project already holds, `.labdrian/` and the author of its procedural skills (trysm-launch-21), and the former names that trysm-launch-3 did not limit to one version.
- The `engram_id` fields that are still in their transition (store-agnostic L35).
- The warnings accepted without a fix, and the suggestions of the reviews (trysm-cleanup-4).
- `edd/`, and any rewrite of the history of git (trysm-cleanup-3).
- What the engine reads in a user's repository, such as `openspec/` and `odd/review-*` (edd-rename-2).
- Pull request #815 and issue #293.

## Units

In this order. U6 to U13 take their detail from `odd/tasks/phase9-store-agnostic-promotion.md` (tasks T9 and T11 to T20, specs S9 and S12 to S16), so U14 comes last.

| Unit | What | Check |
|---|---|---|
| U1 | Remove the worktrees and branches that are clean and in `origin/main`; show the rest, grouped, to the owner (trysm-cleanup-5). | After it, no worktree or branch other than `main` and the current one is both clean and in `origin/main`, and each one left has the owner's answer. |
| U2 | Leftovers: the committed binary, the lines that name a retired runtime, and `overlay <verb>` in the docs. | `git ls-files` lists no compiled binary; no document outside the history writes `overlay <verb>`; each line of code left that names a retired runtime refuses it or cleans up after it. |
| U3 | The aliases that had one version (trysm-launch-3): the command `labdrian` and `bin/labdrian-overlay`, `LABDRIAN_*`, and the move of the former home folder. This machine has only `labdrian` linked, so `trysm install-alias` runs here first. | With a `HOME` and `PATH` of its own, an install leaves no `labdrian` command and a `LABDRIAN_*` variable changes no output; on this machine `command -v trysm` finds it. |
| U4 | Review items on what the plugin ships: the skill registry of a plugin install names contracts the project lacks; `builder` is told to follow `test-first` and cannot load it; shipped files mention engine sources (trysm-launch-50); an installation with both the plugin and the owner rules gets the ask-first line twice. | Each item has a test that fails before and passes after, or a line here that says why it did not hold. |
| U5 | Review items on the guards: the approve guard denies an agent label with a space; the builder guard and contracts do not act on `playbook:builder` (whether they should is Open, asked at this unit); section 12 of `procedural-candidate-detection.md`, only if #815 is closed without a merge. | As U4. |
| U6 | T11: `query` reads memorycard. Its first step, read-only, checks what memorycard's full-text index offers. | The acceptance of S12 (a), (b), (h). |
| U7 | T12: the embedding index and its `doctor` check read memorycard. | The acceptance of S12 (c). |
| U8 | T13 and T14: the MCP `get` tool and `stale` read memorycard. | The acceptance of S12 (d), (e). |
| U9 | T15 and T16: `status` and the adoption of a project name ask memorycard. | The acceptance of S12 (f), (g). |
| U10 | T18: the memory plan names `memorycard`; a stored `engram` is still read. | The acceptance of S14. |
| U11 | T19 and T20: the projection gate and the skills linter. | The acceptance of S15 and S16. |
| U12 | T17: delete `longterm-mem/internal/engram` and `LONGTERM_MEM_ENGRAM_DB`. | `git ls-files longterm-mem/internal/engram` lists 0 files and no import of it is left. |
| U13 | T9: a project with no vault gets `<main checkout>/.longterm-mem/vault`, ignored by git, on the first command that writes. Its first step, read-only, finds how to provision a vault that works. | In a scratch repository and `HOME`, a writing command creates the vault, `git status --short` shows nothing new and `sync` exits 0; a reading command creates nothing; a configured vault still wins. |
| U14 | Tag `archive/pre-cleanup-history`, delete `odd/` and `openspec/`, retire the CI jobs, tools and tests that read them, and fix the links and rules that name them. Issue #761 loses its subject; ask before closing it. | `git ls-files odd openspec` lists 0 files, the tag holds them, CI is green and the wiki check passes. |

## Done when

Every unit meets its check, CI is green on `main`, and the acceptance script passes on the release that follows U14.
