# remove-longterm-mem

## What and why

trysm drops longterm-mem entirely: the Go module `longterm-mem/` with its committed binary, its MCP server, the `trysm longterm-mem` verb, the SessionEnd sync hook, the memory plan source of the same name, its CI job and its living specs (remove-longterm-mem-1).

Why. Memory has two homes now. memorycard holds episodic memory: sessions, learnings, what happened. The playbook works and the wiki (`docs/playbook/`) hold decisions and open work (the memory split of `CLAUDE.md`). longterm-mem fits neither:

- It reads the frozen Engram, which is read-only history since memorycard-engram-replacement-7 (2026-11-04), and memorycard only through an adapter of its own.
- It maintains a vault, a folder of markdown pages made by copying observations byte for byte. `openspec/decisions/vault-value.md` measured it: "No — not as a store", and while it was queried on every call it took ranks 1 to 5 of every answer with upstream documentation. Nobody reads the vault today (the brief of this work).
- It opens memorycard's SQLite file directly (`longterm-mem/internal/memorycard/store.go`, `sql.Open("sqlite", ...)`), against memorycard's own rule (the brief of this work).
- trysm-launch-11 already left it out of the plugin of the launch, so it is code that no installation of the plugin runs.

### After this work

- No file of the repository except the allowlist below names longterm-mem. `longterm-mem/` is gone from the tree, and the Go modules of `technology.md` are thirteen.
- `trysm longterm-mem install|status|uninstall|sync-trigger` and `engine sync-trigger`, `engine installed-targets` and `engine runtime --component longterm-mem` are gone. `trysm apply` no longer builds or registers an MCP server, and `overlay.manifest` has no `mcp` route row.
- The hooks the plugin and `install-hooks` write no longer have the `longterm-mem__query` and `longterm-mem__get` PreToolUse matchers, and `merge-settings` no longer installs the SessionEnd sync entry.
- The memory plan of every profile reads from `engram` and `procedural-skills` only. `engram` stays the name of the episodic source and covers memorycard's reads (`mem_search`, `mem_context`, `mem_get`), as it does today (remove-longterm-mem-8).
- The skill `knowledge-ingestion` is removed with its contract and its living spec; the skill `memory-plan` is rewritten to speak of memorycard (remove-longterm-mem-7).
- `trysm retire-longterm-mem` is the migration of an existing installation (below).
- `CHANGELOG.md` has a breaking-change entry.

### The migration

`trysm retire-longterm-mem [--dry-run]` runs `engine retire-longterm-mem`, a Go verb with its own tests (remove-longterm-mem-6). It is written and tested here with temporary homes only; the owner runs it on the homelab later, after the merge (remove-longterm-mem-4). Run with `--dry-run` it prints what it would do and changes nothing. It does, in this order, for the Claude Code home (`CLAUDE_CONFIG_DIR`, else `~/.claude`) and the data directory (`~/.trysm`):

1. Archives each vault of `~/.trysm/vaults.json` as `~/.trysm/archive/longterm-mem/vaults/<project>.tar.gz`. The vault directory itself stays where it is, untouched; a link inside it is stored as a link, never followed; a vault whose directory is missing is reported, not an error. A manifest, `~/.trysm/archive/longterm-mem/MANIFEST.json`, lists each archive with its project, source path, size and sha256. An archive file that the manifest has no entry for (a run that stopped between the archive and the manifest leaves one) is set aside as `<name>.unrecorded-<n>`, never read as the archive, and the vault is archived again.
2. Moves, never deletes, what longterm-mem kept under the data directory (`vaults.json`, `~/.trysm/longterm-mem/` with its install state and installed-targets record, `~/.trysm/longterm-mem-registration.json` and the lock file `~/.trysm/.installed-targets.flock` that the installed-targets record was written under) under `~/.trysm/archive/longterm-mem/state/`. It refuses to write over a file that is there.
3. Removes the `mcpServers["longterm-mem"]` entry of `~/.claude.json` when it is ours: type `stdio`, command the binary of the data directory (or of the directory it was called before the rename), args `["mcp"]`. An entry that is not exactly that is left alone and reported, as longterm-mem's own `unregister` treated a foreign one, and the binary it runs stays too. The file is the one of the home directory, where longterm-mem's `register` always wrote (its `register_paths.go`), whatever `CLAUDE_CONFIG_DIR` says; it is copied first under `~/.trysm/archive/longterm-mem/backups/`, a key written twice in it stops the run, and a file that changed while the run edited it is not written over.
4. Removes from `settings.json` the SessionEnd hook command that runs `sync-trigger --event session-end`, and nothing else of the file (a hook entry that held only that command goes with it, and an emptied list too; a hook item that is not an object stays), after the same kind of copy.
5. Removes the binary `~/.trysm/bin/longterm-mem` (and the one of the former data directory, counted once when the former directory is a link to the data directory), unless an entry that stays still runs it. It is a build product, not data.

It is idempotent: a second run finds nothing to do and says so, and an archive that exists and reads back with the recorded sha256 is not made again (one that does not read back is never written over, and the run stops). A step that fails stops the run before the next one, so the registry is moved only after every vault of it is archived, and the entries are removed only after the archive is whole. Each step is a separate file operation that git does not track, so the only undo is the archive itself, which is why nothing in it is ever deleted.

### What keeps the word

The check below allows these, and a test pins the list so that nothing else brings the name back (the branch `feat/procedural-memory` adds a skill whose memory hint is memorycard and must not reintroduce it):

- History: `edd/`, `odd/`, `openspec/changes/archive/`, `docs/architecture/`, the decisions and specs of the other works under `docs/playbook/works/`, the older entries of `CHANGELOG.md`, and the recorded data of `tools/review-bench/` and `tools/archive-anchor-gate/` and `tools/entry-contract-validator/` that cite an archived change by its path (remove-longterm-mem-9).
- The migration (`engine/retirelongterm` and the verb that runs it, with its docs and tests).
- `.longterm-mem-project`, the name of the file that declares a repository's project identity in `identity/resolve`: repositories in the field hold it, and renaming it would change the project name the memory gate and memorycard read without a word (remove-longterm-mem-10).
- The value `longterm-mem` as a memory source in a recorded workflow log, goal record or memory directive: it still parses, so a workflow created before this work goes on (remove-longterm-mem-5).

### Statements this work replaces

Recorded text that depends on longterm-mem, and what stands now (remove-longterm-mem-11): `trysm-launch-39` said `migrate-to-plugin` keeps longterm-mem, and the echo of `bin/lib/plugin_migration.sh` says so; `trysm-launch-19` and `-21` name longterm-mem's data-directory copy and registration signature; `audit-2026-11-27-3` lists longterm-mem's dependencies in `technology.md`; the spec of `trysm-launch` has after-merge steps (`trysm longterm-mem install`) and open items (its goldens on Go 1.27.3, `LocateProjectLock`, the install over an entry with the former path) that no longer exist. `trysm-launch-11` stands: longterm-mem was out of the launch and is now out of the product. The older works keep their text, since a decision is not edited after it is recorded; `close` marks them.

### Coordination

The branch `feat/procedural-memory` (worktree `~/trysm-procedural`) adds a procedure-learning skill whose memory hint is memorycard. It is not touched here. After this work lands on `main` it needs a merge of `main`, and the files both change (`skills.registry.yaml`, `overlay.manifest`, `engine/plugingen/plugingen.go`, `engine/skills/approval_write.go`, the memory-plan skill and the engine tests that list skills) may conflict; the conflict is settled by keeping this work's removals.

## Out of scope

- Running the migration, `apply` or the installer on any machine (remove-longterm-mem-4).
- Rewriting history: the archive of `openspec/changes/`, `edd/`, `odd/`, the ADRs and the records of other works keep their text.
- Deleting the Engram code or renaming the source `engram` to `memorycard`: a separate work.
- Renaming `.longterm-mem-project`: a later work may add a new name and read both.
- A replacement for the vault or for knowledge ingestion.
- Push, pull request, merge, tag, release or deploy: the owner's (R14).

## Technology and skills

Go and the existing shell CLI; no new dependency, no new skill. The skills this work changes are approved again under `agent:claude` after reading every file of each (remove-longterm-mem-3).

## Check

Counted at the head of the branch, with the engine built from it (`cd engine && go build -o /tmp/trysm-ltm/trysm ./cmd`):

- `go test ./...` passes in `engine` and in every remaining Go module (`tui`, `identity`, `telemetry`, `archguard`, the eight under `tools/`); `gofmt -l` and `go vet` print nothing.
- `git grep -il longterm -- . ':!edd' ':!odd' ':!openspec/changes/archive' ':!docs/architecture'` lists only the allowlist above; a test in `engine` fails when a tracked file outside it names the word.
- `sh <check-wiki.sh 5.10.0> docs/playbook` passes; `shellcheck` prints nothing on each changed shell file; `trysm skills validate --source-root skills` passes; `trysm plugin-generate --check` (with `OVERLAY_DIR=$PWD`) reports no drift.
- `trysm review check --feature remove-longterm-mem --base origin/main` exits 0: every commit carries `Risk:`, and every commit whose `Risk:` names an item has its sweep and its stored review.
- The migration's tests run on temporary homes only: each counts what it changed (entries removed, hook entries removed, archives made, files moved, binary removed) before and after, and a second run changes nothing.

The change touches an installed MCP server, hook entries, a CLI others use and CI (R20): each commit that names a risk item is read by `reviewer` in isolation.

## Units

| # | Unit | Check | State |
|---|---|---|---|
| U1 | This spec, its decisions and the wiki's open work. | `check-wiki.sh docs/playbook` prints no problem. | Done (2026-12-09), with a gap: `sh check-wiki.sh` was denied in this session ("This command requires approval", for the 5.10.0 copy, the installed 5.7.0 script and a copy in `/tmp`), so the check was made by hand on 12 decision rows with words, unique ids and no link in the spec; the script is for the owner to run. |
| U2 | The migration: package `engine/retirelongterm`, the engine verb `retire-longterm-mem`, the shell verb `trysm retire-longterm-mem`, its section in `docs/reference.md` and the docs test that pins it (trysm-launch-25). | Tests on temporary homes, counted: an entry that is ours is removed and a foreign one stays; the SessionEnd entry is removed and every other hook stays; each vault of a registry of 2 is archived and its directory is still there; the registry and state are moved, the binary removed; a second run reports nothing to do; `--dry-run` changes nothing; a failing archive stops before the registry is moved. Seen failing before the code. | Done (2026-12-09): 17 tests in `engine/retirelongterm` and 6 in `engine/cmd`, which pin the usage text and `docs/reference.md`. The verb is not run on this machine. |
| U3 | The outside of the product: `trysm longterm-mem` and its `sync-trigger`, `bin/lib/longterm_mem.sh`, the D13 step of `apply`, the `longterm-mem/go.mod custom mcp` manifest row, the `trysm` usage text, the TUI's three Memory actions and its goldens, the echo of `migrate-to-plugin`, and the tests that drove the script's longterm-mem verb (`engine/installer/longterm_*`, its golden, the longterm-mem cases of `engine/shelltest/overlay_longterm_mem_test.sh`, the binary-path test), which go with it and not with U6. The 25 cases of that harness that test code which stays (the engine binary that rebuilds itself, `doctor`, `status-hooks`, the guard against messages that name a command called `overlay`, `self-update`) are kept in `engine/shelltest/overlay_shell_cases_test.sh` with their Go driver. | `bash -n bin/trysm`; `go test ./...` in `engine` and `tui`; `trysm longterm-mem` answers an unknown command; `git grep -c 'longterm' -- bin overlay.manifest tui` prints only the migration, the SessionEnd echo of `hooks.sh` (U5), the route comments of `manifest_routes.sh` (U6) and the tests that say the menu has no such row. | Done (2026-12-09), in three commits: the TUI (`216d2a5d`, with the comment fixes of its review), the script, the manifest and the tests (`d4d51b44`), and the 25 shell cases of code that stays, which that commit had deleted with the harness and the review of it found (restored; seen failing under a mutation of `ensure_engine_binary`). |
| U4 | The memory plan without the source: the profiles' default sources, the PreToolUse matchers and gate rows, the plan instructions, the session availability probe, the presence capability, with a recorded log that holds the value still parsing (remove-longterm-mem-5). `plugins/trysm/hooks/hooks.json` is regenerated, not edited. | New tests, seen failing: no catalog profile lists `longterm-mem`; a `mcp__longterm-mem__query` call is not a memory read; the hook matchers of `install-hooks` and the plugin hold no `longterm-mem`; a log, a goal v3 and a directive that list the value still load; `plugin-generate --check` is clean; `go test ./...` passes in `engine`. | Done (2026-12-09), commit `9e863dfe`: 93 files, the value still loads from a log, a goal v3 and a directive; a directive that names it is refused at `create`/`narrow` and an older install's matchers show as drifted until `install-hooks` (decision -15). Four of its new tests were written after the change and never seen failing: the plugin hooks, the older-install status, the PreToolUse call of the retired tool and the retired directive. Its diff is over the limit of one launch, so its reviewer was run by hand as in decision -14. |
| U5 | The SessionEnd sync trigger: `engine/synctrigger`, the verb `sync-trigger`, `syncTriggerFamily` and its status check, in `merge-settings`, `uninstall-hooks` and the plugin hooks. | Tests: `merge-settings` writes no SessionEnd entry; `uninstall-hooks` and the plugin path no longer name the family; the migration of U2 still removes the entry it finds; `go test ./...` in `engine`. | Done (2026-12-09), commit `13e1f1e1`: the engine suite, gofmt, vet, shellcheck of `bin/lib/hooks.sh` and `plugin-generate --check` pass. The sweep found one orphaned test helper (`extractCommand`), which the commit drops: it was amended before its sweep was stored, and the first sweep file, never committed, was deleted. Its diff (337 KB) is over the limit of one launch, so its reviewer was run by hand as in decision -14; it left one WARNING, not acted on (decision -17). The tests of the unit were not seen failing first: it was found built and uncommitted. |
| U6 | The runtime component: `engine/runtime/longtermmem*`, the ownership record and its `installed-targets` verb, the `--component longterm-mem` option, the `runtime probe` entry, the route domain of `longterm-mem/**` rows and the `mcp` route in `engine/skills`, `brand.ManagedBy`, and the tests and goldens of those. | `engine runtime --component longterm-mem` is a usage error; `manifest routes` knows skill, agent and the other routes but no `mcp`; `go test ./...` in `engine`; `deadcode` finds none left. | Open |
| U7 | The module and its CI: `git rm -r longterm-mem/` (the 20 MB binary included), the job `test-longterm-mem` of `ci.yml` and the notes that cite it, the entries of `tools/test-changed/plan.go` and its test, `tools/lint/README.md`. | `git ls-files longterm-mem` prints nothing; `go test ./...` in `tools/test-changed`; the CI file parses and no job names the module; the repository is smaller by the size of the module. | Open |
| U8 | The skills: `knowledge-ingestion` removed with `_shared/ingested-observation-contract.md`, its registry and manifest rows and its test; `memory-plan` rewritten; both approvals handled; `plugins/trysm/` regenerated. | `trysm skills validate --source-root skills` passes; `plugin-generate --check` is clean; the approval of `memory-plan` is `agent:claude` after reading every file of it; `go test ./...` in `engine`. | Open |
| U9 | The living specs and the docs: the nine `longterm-mem-*` specs and `knowledge-ingestion` deleted from `openspec/specs/`, the others reworded; `README.md`, `docs/reference.md`, `docs/development.md`, `docs/playbook/technology.md` and `openspec/config.yaml`; the entry of `CHANGELOG.md`; the guard test of the allowlist. | The grep of the Check lists only the allowlist; the guard test is seen failing on a planted mention before it passes; `go test ./...` in `engine`. | Open |
| U10 | The gates, the reviews of the commits with a risk, and the wiki's open work. | Every gate of the Check. | Open |

Delivery: a `feat/*` branch, a pull request, a merge commit to `main` with CI green (the Delivery default of `technology.md`). The branch is `feat/remove-longterm-mem`, made from `origin/main` at `4da09196` (remove-longterm-mem-12); push, pull request and merge are the owner's. For the release workflow to read the merge as breaking, the pull request title must be a conventional commit with `!` (`feat!: remove longterm-mem`), since the merge commit's body is the title, or a commit body must have a line that starts `BREAKING CHANGE:`. The release workflow reads the subject of every commit since the last tag (`git log <tag>..HEAD`), and one commit of this branch, the TUI's (`feat(tui)!:`), carries the `!`: once the branch is merged the next release reads as a major bump, which is what removing a verb, an MCP server and a hook is (remove-longterm-mem-13). The owner may still set the bump otherwise at release time.
