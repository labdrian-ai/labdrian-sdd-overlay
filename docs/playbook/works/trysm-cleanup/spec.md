# trysm-cleanup

Remove what the launch and the earlier method left behind, before telemetry (audit-2026-12-10-5). Four areas (trysm-cleanup-1), plus the removal of Engram from the engine (trysm-cleanup-2) and of longterm-mem (trysm-cleanup-8).

Measured on 2026-12-10: 143 worktrees besides the main one and 208 local branches; 415 files in `odd/` and `openspec/`; a compiled binary of 20 MB committed at `longterm-mem/cmd/longterm-mem/longterm-mem`.

Delivery: a `feat/*` branch, a pull request, a merge commit to `main` with CI green (audit-2026-11-25-3), one per unit. U1 changes only this machine and has none.

No new technology and no new skill.

## Out of scope

- Telemetry, which comes next.
- The names a project already holds, `.labdrian/` and the author of its procedural skills (trysm-launch-21), and the former names that trysm-launch-3 did not limit to one version.
- Running `trysm retire-longterm-mem` on this machine: the owner runs it (remove-longterm-mem-4).
- The warnings accepted without a fix, and the suggestions of the reviews (trysm-cleanup-4).
- `edd/`, and any rewrite of the history of git (trysm-cleanup-3).
- What the engine reads in a user's repository, such as `openspec/` and `odd/review-*` (edd-rename-2).
- Pull request #815 and issue #293.

## Units

In this order. U10 and U11 take their detail from `odd/tasks/phase9-store-agnostic-promotion.md` (tasks T18 to T20, specs S14 to S16), without what served longterm-mem, so U14 comes last.

| Unit | What | Check |
|---|---|---|
| U1 | Remove the worktrees and branches that are clean and in `origin/main`; show the rest, grouped, to the owner (trysm-cleanup-5). | After it, no worktree or branch other than `main` and the current one is both clean and in `origin/main`, and each one left has the owner's answer. |
| U15 | Deliver `feat/remove-longterm-mem` (trysm-cleanup-8): merge `main` into it (on 2026-12-11 it conflicts in `docs/playbook/README.md`, `docs/playbook/technology.md` and `engine/settings/plugin_hooks.go`), review that merge, and open a pull request titled `feat!: remove longterm-mem`. | `git ls-files longterm-mem` lists 0 files on `main`, CI is green and the check of the spec of remove-longterm-mem passes at the merged head. |
| U2 | Leftovers: the lines that name a retired runtime, and `overlay <verb>` in the docs. | `git ls-files` lists no compiled binary; no document outside the history writes `overlay <verb>`; each line of code left that names a retired runtime refuses it or cleans up after it. |
| U3 | The aliases that had one version (trysm-launch-3): the command `labdrian` and `bin/labdrian-overlay`, `LABDRIAN_*`, and the move of the former home folder. This machine has only `labdrian` linked, so `trysm install-alias` runs here first. | With a `HOME` and `PATH` of its own, an install leaves no `labdrian` command and a `LABDRIAN_*` variable changes no output; on this machine `command -v trysm` finds it. |
| U4 | Review items on what the plugin ships: the skill registry of a plugin install names contracts the project lacks; `builder` is told to follow `test-first` and cannot load it; shipped files mention engine sources (trysm-launch-50); an installation with both the plugin and the owner rules gets the ask-first line twice. | Each item has a test that fails before and passes after, or a line here that says why it did not hold. |
| U5 | Review items on the guards: the approve guard denies an agent label with a space; the builder guard and contracts do not act on `playbook:builder` (whether they should is Open, asked at this unit); section 12 of `procedural-candidate-detection.md`, only if #815 is closed without a merge. | As U4. |
| U10 | T18: the memory plan names `memorycard`; a stored `engram` is still read. | The acceptance of S14. |
| U11 | T19 and T20: the projection gate and the skills linter. | The acceptance of S15 and S16. |
| U14 | Tag `archive/pre-cleanup-history`, delete `odd/` and `openspec/`, retire the CI jobs, tools and tests that read them, and fix the links and rules that name them. Issue #761 loses its subject; ask before closing it. | `git ls-files odd openspec` lists 0 files, the tag holds them, CI is green and the wiki check passes. |

## Progress

- U1 done on 2026-12-11: of 143 extra worktrees and 209 local branches, 2 and 4 are left (`main`, the work's branch, `feat/remove-longterm-mem`, `feat/procedural-memory`). Kept on this machine only: `.git/trysm-cleanup-u1-removed.txt` (what each was), `.git/trysm-cleanup-u1*.bundle` (the commits no ref holds), `.git/trysm-cleanup-u1-dirty.tar.gz` (uncommitted files) and the `archive/*` tags, which are not on the remote.
- U15 built on 2026-12-11: `main` and this wiki merged into `feat/remove-longterm-mem` and delivered by its pull request. The merge conflicted in the three files the unit names; the resolution adds no behaviour that either side lacked (`plugins/trysm/hooks/hooks.json` of the merge is that of `main` less the 4 entries of the retired tools), so its commit says `Risk: none` and the engine holds no review record of it. `reviewer` read the resolution: no CRITICAL; its WARNING (the manifest row counts of `docs/development.md`) and its two wiki suggestions are corrected in the merge.
- U15 done on 2026-12-11: merged as #825 (`bc3cd9f5`) and released as v5.0.0; `main` holds 0 files under `longterm-mem/`, its tree is the one that was checked, and CI, Release Tagging and Acceptance passed on the merge. The merged worktree and branches are removed. With the owner's yes, the mentions of `promote` and of longterm-mem left `~/.claude-instances/shared/memorycard.md`.
- Left of U15, for the owner: this machine still has the MCP entry, the vaults, the binary and the SessionEnd hook until `trysm retire-longterm-mem` runs (remove-longterm-mem-4); `trysm retire-longterm-mem --dry-run` comes first (U3 linked `trysm` here).
- U2 built on 2026-12-11: the 57 uses of `overlay <verb>` in `docs/reference.md` and `docs/development.md` say `trysm`, and `engine/architecture_command_spelling_test.go` refuses a new one; `openspec/` counts as history for it (trysm-cleanup-1) and goes in U14. The guard of retired targets reads `hermes` and `CODEX_HOME` too, and no code names either. No compiled binary was left (U15 removed it). Not code, so left: the data of `tools/archive-anchor-gate/testdata` and `tools/review-bench`, and the design documents `docs/architecture/hexagonal-target.md` and `role-design/`.
- U2 done on 2026-12-11: merged as #826 (`cd54a220`) and released as v5.0.1; CI, Release Tagging and Acceptance passed on the merge. Next: U3.
- U3 built on 2026-12-11: `labdrian`, `bin/labdrian-overlay`, `LABDRIAN_*` and the move of the data and state directories (`engine migrate-home`, trysm-launch-22) are gone. The approve guard goes on taking `labdrian` and `labdrian-overlay` for an entry point: both reviews of the removal showed that a script under them can still be on disk, in an older checkout or a link made by hand. Kept, as no decision limits them: the former output style, the owner rules markers, a project's `.labdrian/` and procedural author, the engine binary `gentle-ai-overlay`, and the former data directory path that `retire-longterm-mem` recognises. Left, as they are no alias: the TUI's `labdrian` wordmark, the design documents under `docs/architecture/`, and the links an installation holds at the former directories. `trysm` was linked on this machine first. The check passed on a clone with a `HOME` and `PATH` of its own: after `install-alias` and `install-hooks` there is no `labdrian` file or command, and `LABDRIAN_*` changes no output of `targets`, `status-hooks`, `version`, `status`, `doctor` or the engine's owner rules status. `reviewer` read both commits: no CRITICAL; its 3 warnings and 4 suggestions are fixed. The commit that removes is a breaking change, so the merge tags a new major version. The anchor check of the pull request also asks the commit that declares risk for its stored review (`edd/review-results/trysm-cleanup/`): a sweep (25 candidates, all `live`), and two launches, `recall,readability` on opus and the blind `risk-line` on sonnet, with no CRITICAL; their finding F1 (the guard, a warning that the second launch repeated) is fixed by a commit with a `Review-Fix:` trailer, and the fix round has its own sweep and launch.
- Left open by the review of U3, accepted without a fix (trysm-launch-49): the engine under its former name, which `apply` falls back to when Go is missing or the build fails, reads only `LABDRIAN_OVERLAY_DIR`, so a caller who exported that variable for another checkout makes it write the owner rules from there (`8416a7e43136-3` F2); and the first half of `TestAnInstallLeavesNoCommandOfTheFormerName` passes before the removal too, its second half is what fails (`8416a7e43136-3` F6).
- U3 done on 2026-12-11: merged as #827 (`68606785`) and released as v6.0.0; CI, Release Tagging and Acceptance passed on the merge. On this machine `command -v trysm` finds `~/.local/bin/trysm` and the broken `labdrian` link is removed. Next: U4.

## Done when

Every unit meets its check, CI is green on `main`, and the acceptance script passes on the release that follows U14.
