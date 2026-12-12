# trysm-launch

Status: accepted (trysm-launch-16) and closed on 2026-12-10. U4a (#803), U4b (#804), U5 (#805), U6 (#806, v3.72.0) and U7 (#807, v4.0.0) are merged; U8 is merged (#808, v4.1.0); U9 is merged (#809, v4.1.1); its cycle by hand passed on Linux on 2026-12-08 after a fix of the script. The launch is Linux only (trysm-launch-45): U9 is done, and U9b, which takes macOS out, is merged (#811, v4.2.0). The owner renamed the repository to `labdrian-ai/trysm` on 2026-12-08, and U10 is merged (#812). U11, what the review at the close found, is built on `feat/trysm-u11`.
Learned: 2026-12-10

## What and why

labdrian-sdd-overlay launches publicly as **trysm**, a product of kadiacompany, no longer an overlay nor an improvement of gentle-ai (trysm-launch-7). It is for developers who use Claude Code: anyone installs it in one step, without cloning the repository, installing Go, or knowing labdrian (trysm-launch-2). It is the Phase 11 release of the roadmap (`openspec/decisions/standalone-platform-roadmap.md`, at the tag `archive/pre-cleanup-history`), launched without the Phase 10 metrics and with the Engram code paths still in (accepted cost, memorycard #6178).

- **Name:** a complete rename with migration: command `trysm`, variables `TRYSM_*`, folder `~/.trysm`; for one version `labdrian` and `LABDRIAN_*` keep working as aliases and `~/.labdrian-overlay` migrates by itself (trysm-launch-3).
- **Repository:** `labdrian-ai/labdrian-sdd-overlay` renamed to `labdrian-ai/trysm`; it moves to kadiacompany later (trysm-launch-8).
- **License:** MIT, "Copyright (c) 2026 labdrian-ai"; third-party skills keep theirs, listed in `NOTICE` (trysm-launch-5, -9).
- **gentle-ai:** optional; with it present, `capture` and `upstream` keep working (trysm-launch-6).
- **Contents:** the core: skills, agents, the output style, and the engine with its hooks (trysm-launch-11).
- **Version:** v4.0.0, written by `release.yml` into the tag and `plugin.json` (trysm-launch-13).

## Technology

- A Claude Code plugin `trysm` in a marketplace of the same repository, with `playbook@playbook` as a dependency (needs `allowCrossMarketplaceDependenciesOn`). Install: `claude plugin marketplace add labdrian-ai/trysm`, `claude plugin install trysm@trysm`. Facts read 2026-12-04 at https://code.claude.com/docs/en/plugins/ (trysm-launch-10).
- The Go binaries built by `release.yml` with `go build` for linux, amd64 and arm64 (trysm-launch-45), attached to the GitHub release; a session-start hook downloads the one for the machine into `${CLAUDE_PLUGIN_DATA}` and checks the checksum the plugin carries. The version is written in a commit of its own on top of the tag, tagged `trysm--vX.Y.Z`, that the branch `stable` follows and the marketplace on `main` takes the plugin from (trysm-launch-37). No GoReleaser: monorepo support is Pro-only (https://goreleaser.com/customization/monorepo/, read 2026-12-04).

## Skills

- `trysm-plugin`, a project skill written with `skill-creator`: the plugin's layout, manifest, marketplace and validation commands (trysm-launch-14).

## Out of scope

The TUI, longterm-mem, telemetry and prespec-malandra (trysm-launch-11); Windows and macOS (trysm-launch-45); Homebrew and `curl | sh`; a second runtime (playbook-v5-convergence-6); the Phase 10 metrics; deleting the Engram code; the move to kadiacompany.

## Check that says it is done

On Linux (CI) and on macOS (one run by hand), with an empty `CLAUDE_CONFIG_DIR`: install from the marketplace; the hooks are active; one cycle define → build → close on a sample repository; update to the next version; roll back to the previous one; uninstall with no hook, file or setting left. And the owner's labdrian installation migrates to trysm keeping its data (trysm-launch-12). CI runs all of it but the cycle, with no login; the cycle runs by hand, on Linux and on macOS, with `.github/scripts/acceptance.sh --cycle` (trysm-launch-41). Exception (trysm-launch-45): Linux only; nothing is run on macOS.

## Units

Each unit starts after the stacked pull requests #797–#799 are merged.

| Unit | What | Check | Status |
|---|---|---|---|
| U1 | The skill `trysm-plugin`, written with `skill-creator` from the plugin docs and the playbook plugin as a model, approved by `skills approve`. | `skills validate` passes and counts it approved. | Done: `skills/trysm-plugin/`, approved by `agent:claude`; `skills validate` counts 23 skills approved, 1 by an agent |
| U2 | Inventory: which of the 23 skills and the agents ship in the plugin, as a list the owner accepts; `LICENSE` (MIT, labdrian-ai) and `NOTICE` with each third-party skill and its license. | The owner accepts the list; every shipped skill with a `license:` other than the project's is in `NOTICE`. | Done: [inventory.md](inventory.md) accepted (trysm-launch-17), 17 skills, `_shared` and 4 agents; the 11 shipped skills under Apache-2.0 are all in `NOTICE` |
| U3 | The brand in one place: `engine/brand/brand.go` and `bin/lib/brand.sh` hold the name, the env prefix, the data folder and the names installations already hold; `LABDRIAN_*` read as aliases of `TRYSM_*`, `TRYSM_*` first (trysm-launch-19, -20). | Tests: setting `LABDRIAN_OVERLAY_DIR` or `TRYSM_OVERLAY_DIR` gives the same value; `TestNoBrandLiteralOutsideTheBrandFiles` counts, on each run, the string literals of the engine's non-test Go files (import paths aside) and the non-comment lines of `bin/labdrian-overlay` and `bin/lib` that spell `labdrian` or `trysm` outside the two files, and finds none but the account name inside the gentle-ai snapshot path of `manifest_routes.sh`. | Done |
| U4a | Rename, the engine and the shell: command `trysm` with `labdrian` as an alias, `~/.trysm` with the migration of `~/.labdrian-overlay`. | Tests: the migration moves the folder once and keeps its files; `labdrian <verb>` and `trysm <verb>` give the same output. | Done: `bin/trysm`, with `bin/labdrian-overlay` a link to it; the data and state directories move once and leave a link (`engine/homemigration`, `migrate-home`; trysm-launch-22), projects keep `.labdrian/` (trysm-launch-21). `go test ./homemigration` (moves once, keeps the files) and `./shelltest` (`TestLabdrianAndTrysmGiveTheSameOutput`, six invocations) pass |
| U4b | Rename, the skills, agents, contracts, docs and README; the README is written for a stranger who installs the plugin; each modified Apache-2.0 skill says in its files that it was changed (trysm-launch-18). | A test counts, on each run, the tracked lines of what a stranger sees (trysm-launch-24: skills, agents, roles, instructions, output style, `README.md`, `docs/reference.md`, `docs/development.md`, the wiki pages, `bin/`, the engine's non-test code) that still spell `labdrian` once `labdrian-ai` and `labdrian-sdd-overlay` are removed, and finds none outside its list of aliases, former names and records, each with its reason. | Done: `engine/architecture_stranger_test.go` (`TestWhatAStrangerSeesSpellsNoFormerName`) counts every line of those files, finds none, and fails for an entry of its table of 23 former names that stays no line; `TestTheStrangerScanSeesALineAndAnEntry` shows it sees a line. `README.md` is 56 lines for who installs the plugin (trysm-launch-25), the reference moved to `docs/reference.md` and the clone, TUI and release cycle to `docs/development.md`. The output style is `output-styles/trysm.md`, and an uninstall removes the key under both names. 14 Apache-2.0 skill files say they were changed and `NOTICE` says where (trysm-launch-18); `author` is `labdrian-ai` (trysm-launch-26); 19 skills are approved again by `agent:claude` (`skills validate` counts 23 approved). The output style key and file move by themselves (trysm-launch-27, -28): `install-hooks` changes `"outputStyle": "labdrian"` to `"trysm"` once `trysm.md` is deployed and `apply` removes `labdrian.md` when it is a copy the product shipped (`TestApplyTargetClaudeRetiresTheStyleFileOfTheFormerName`). `go test -count=1 ./...` passes in `engine`, and in the other modules but `longterm-mem` (below). |
| U5 | gentle-ai optional: `doctor` and the install stop requiring it; `capture` and `upstream` run only when it is present. | Tests with and without gentle-ai on PATH; `doctor` exits 0 without it. | Done (#805): "present" is the `gentle-ai` executable on `PATH`, and the verbs that need it are `capture`, `bootstrap` and `sync-check` (trysm-launch-30). Without it `capture` and `bootstrap` stop with exit 1 and a message before they write anything, `sync-check` says it does not apply and exits 0, `doctor` prints `INFO` and exits 0, and `install-hooks` no longer warns. `engine/shelltest/gentle_ai_optional_test.go` runs each of them with a PATH that has no gentle-ai and with a stub that is one (a gentle-ai installed on the machine changes nothing); four of its tests fail on the code before U5. The review and its fix round are in "Left open by the review of U5" (one warning accepted, trysm-launch-31). The first CI run of the pull request failed in `engine/installer` (30 tests) and `tui/internal/adapters/overlaycli` (7): the owner's machine has gentle-ai on `PATH` and CI has none, so the older tests of `capture`, `bootstrap` and `sync-check` stopped at the new gate, and the local run of `engine` had passed only because of the real gentle-ai. `Enter` of `engine/testhome` and of `tui/internal/testhome` now puts a gentle-ai of the run first on `PATH`, and `Check` requires it, so no test of those modules depends on whether the machine has one; a test that needs it absent builds its own `PATH`, as `engine/shelltest` does. `go test -count=1 ./...` passes in `engine` (78 packages) and `go test -count=1 -tags backend ./...` in `tui`, each with a `PATH` that has no gentle-ai and with the machine's |
| U6 | The plugin package and marketplace: `plugin.json` (with the `playbook@playbook` dependency), `marketplace.json`, the hooks through `${CLAUDE_PLUGIN_DATA}`, the shipped skills, agents and output style. | `claude plugin validate` passes in CI. | Done (#806, v3.72.0): `plugins/trysm/` is generated by `engine plugin-generate` and committed (trysm-launch-33), with `.claude-plugin/marketplace.json`, 17 skills and `_shared`, 4 agents, the output style unforced (trysm-launch-34) and the hooks of the installed families but the longterm-mem sync; the engine binary is `~/.claude/bin/trysm` (trysm-launch-32). The job "Plugin Package" runs `plugin-generate --check` and `claude plugin validate` on the plugin and the marketplace; both passed on the pull request, with two warnings (no `version`, which U7 writes, and `bin/`, which only claude.ai refuses) |
| U7 | Binaries: `release.yml` builds the engine for the four targets with checksums, attaches them to the release, and writes the version into `plugin.json`; the session-start hook downloads and verifies the binary. Release v4.0.0 is cut by the merge of this unit (trysm-launch-35). | A release on a test tag carries the four binaries; the hook on a clean folder downloads the right one and refuses a wrong checksum. | Done (#807, v4.0.0): `.github/scripts/publish-release.sh`, `engine plugin-release` and `engine/plugingen/fetch-engine.sh`. `go test ./plugingen/` shows the hook picks each of the four targets and refuses a wrong checksum, and `./shelltest/` runs the publication against a local origin. The hook downloaded a real engine in a Claude Code session with `--plugin-dir`, from a local server. Reviewed, with one fix round (see "Left open by the review of U7"). The tag `release-test-1` published a prerelease with the four binaries and `checksums.txt` and no branch `stable`; an install from `#trysm--release-test-1` into an empty folder downloaded the linux amd64 engine, and refused it once the plugin expected another checksum. After the merge the release run published v4.0.0 and `stable`, and an install of the marketplace of `main` into an empty folder got 4.0.0 and its engine |
| U8 | Migration of an existing labdrian installation: the old hooks, settings and deployed copies of what the plugin ships are removed, the plugin is installed, and what it does not carry and the data are kept; `apply` stops copying what the plugin ships (trysm-launch-39). | On a copy of the owner's installation (`CLAUDE_CONFIG_DIR` and `~/.labdrian-overlay` copied), the migration leaves the plugin active, no old hook, and the same data. | Done: `trysm migrate-to-plugin` ([reference](../../../reference.md)). On a copy of the owner's installation (the Claude home without credentials or transcripts, `~/.trysm` and the state home, with the paths into the live home rewritten) it leaves `trysm@trysm` 4.0.0 enabled, of the product's hooks only the SessionEnd longterm-mem sync, which the plugin does not carry, 60 deployed copies removed and backed up, none kept as edited, no file of `~/.trysm` or the state home changed besides `state.json`, the logs and the new backup, and the live installation's files identical. `go test -count=1 ./...` passes in `engine` |
| U9 | The acceptance script of the check above, run in CI on Linux and by hand on macOS. | The script passes on both. | Done on Linux; macOS is not checked (trysm-launch-45). `.github/scripts/acceptance.sh` and the workflow "Acceptance" ([development](../../../development.md)). It passes on Linux x86_64 on this machine, with Claude Code 2.1.337 and 2.1.339, on the releases 4.0.0 and 4.1.0. Reviewed, with two fix rounds (see "Left open by the review of U9"). Its first run in CI (#809) found that the published plugin cannot be installed without an SSH key at GitHub, fixed in the same pull request (trysm-launch-43). Merged as #809 (v4.1.1): CI passed on the pull request and again on `main` after the release, updating 4.1.0 to 4.1.1. The first `--cycle` with a real session, on 2026-12-08, failed with "define left no spec.md": the sample had no wiki and its change is small, which `define` and `close` leave without a work. Fixed in #810 (v4.1.2): the sample comes adopted, the second step asks for the spec, and the cleanup removes the backups of `.claude.json`. With the fix `--cycle` passed on Linux x86_64. |
| U9b | Take macOS out of what the launch offers (trysm-launch-45): the darwin binaries of a release, the download hook, the acceptance script, `README.md` and the docs. | A release carries the two Linux binaries; the hook on Darwin downloads nothing and says that trysm runs on Linux only; no line of `README.md` offers macOS. | Done (#811, v4.2.0): `plugingen.Targets` and `publish-release.sh` build `linux-amd64` and `linux-arm64` (`go test ./plugingen/ ./shelltest/`, the latter publishing against a local origin); the hook on Darwin exits 2, downloads nothing and says that trysm runs on Linux only; `grep -ciE "macos\|darwin" README.md` counts 0 lines. The changed `acceptance.sh` passes on Linux x86_64 on the releases 4.1.1 and 4.1.2. The release v4.2.0 carries `checksums.txt` and the two Linux binaries, `stable` is its plugin commit, and Acceptance passed on `main` |
| U10 | The launch: the owner renames the repository on GitHub and publishes v4.0.0; the README's install commands work from the new name. | `claude plugin marketplace add labdrian-ai/trysm` and `claude plugin install trysm@trysm` work on a clean folder. | Built on `feat/trysm-u10`: the repository is `labdrian-ai/trysm` and the URLs a user uses name it (trysm-launch-47). On 2026-12-08 the three commands of `README.md`, in an empty Claude home with no SSH key, installed trysm 4.2.0 with playbook and the engine downloaded. v4.0.0 had been published by U7 (trysm-launch-35) |
| U11 | What the review at the close found: the plugin's hooks judge only `trysm:` agents (trysm-launch-48); the reviewer's lens rows ship inside the skill `role-chain`, which the plugin carried without them; the docs say what `apply` copies where the plugin is enabled. | Tests: through the plugin's hooks a launch of `builder` with no unit is not denied and its prompt is unchanged, and one of `trysm:builder` is judged; through an install's hooks `builder` is still judged; the files the generator writes hold the rows. `plugin-generate --check`, `skills validate` and `go test ./...` in `engine` pass. | Done: `gate-task` and `roles builder-guard` take `--plugin`, which only the plugin's hooks pass; the rows are `skills/role-chain/references/reviewer-rows.json`; `role-chain` is approved again by `agent:claude`. Reviewed, with one fix of a warning (see "Left open by the review at the close") |

## What U6 to U8 have to handle

Left open by U9:

- Until #809, the marketplace on `main` wrote the plugin's repository as `owner/name`, which Claude Code clones over SSH: an install failed for whoever had no key at GitHub. The releases' tags were not affected, their source being relative. The checks of U7 and U8 passed on a machine that has a key.
- After an uninstall, a project keeps the `.atl/` with its skill registry (a plugin runs nothing when it is removed), and Claude Code keeps its cached copy of the plugin, marked `.orphaned_at`, until its own cleanup. The script counts neither as left, an exception the owner accepted for `.atl/` (trysm-launch-42); `README.md` says both.
- On macOS nothing was run, and the launch does not offer it (trysm-launch-45).

Left open by U8:

- The owner's `~/.claude` was migrated on 2026-12-07, after v4.1.0 ("Migrar, con estilo (Recomendado)"): `trysm@trysm` 4.1.0 and `playbook@playbook` enabled, 60 copies removed, `doctor` OK, no data file changed besides `state.json` and the sync log. Not verified there: the first session of the plugin, which downloads the engine. A copy of the former engine and style, which the command does not back up, is in `~/.trysm/backups/pre-migration-manual-20261207T232134Z/`.
- `~/.claude-instances/playbook` was not migrated; its `output-styles/labdrian.md`, a link into `~/.claude` before, is now a file of its own.
- `status` reports `trysm-plugin` as missing there: the skill is newer than the last `apply` (v3.65.0).
- The codegraph hook there reads `exec codegraph prompt-hook`, which `install-hooks` does not wrap and `status-hooks` calls no codegraph entry; the migration left it as it was.
- Files that earlier versions deployed and the manifest no longer lists stay: the retired agents `classifier`, `delivery`, `foreman`, `polisher`, `prototyper` and `shaper`, retired skills, and loose reference files.
- `engine runtime status --target claude` still asks `settings.json` for every hook, so it does not count those the plugin runs.

Left open by U7:

- In a project with no `.atl/`, the two `propagate` hooks run beside `registry refresh`, which makes the folder, and fail once (exit 0; the next prompt succeeds). It is not new with U7; it was seen in the plugin session.
- Not run: macOS (U9), and an update and a rollback between two published releases (U9).
- The trial left on GitHub the tags `release-test-1` and `trysm--release-test-1` and its prerelease.

Left open by U6:

- The install takes three commands, not the two of trysm-launch-10, of "Technology" and of U10's check: `claude plugin marketplace add andresfrei/playbook` comes first. Without it `trysm@trysm` installs and does not load; with it the dependency installs by itself. `README.md` says all three; U9 and U10 have to run them.
- Where an existing installation also enables the plugin, `settings.json` and the plugin's `hooks.json` run the same hooks twice; U8 removes the former (trysm-launch-36).
- The engine and the command are both named `trysm`. The plugin's `bin/trysm` is the engine and goes after the user's `PATH`, so a machine with only the plugin has no command of `bin/`. The shipped skills run engine verbs and `skill-registry refresh`, which the plugin translates; `_shared/pre-sdd-contracts.md` names `validate-entry-contract`, which is the command's, and no shipped skill loads that file.
- The hooks `install-hooks` writes for the minimalism and design contracts redirect with `&>`, which a plain `sh` reads as running in the background. It is so since before U6; the plugin's hooks spell it the POSIX way.
- The owner's installation was not switched when U6 merged (it ran `~/.claude/bin/gentle-ai-overlay`): update the local `main`, then `labdrian apply` and `labdrian install-hooks`, in that order.
- Not run: a plugin agent launched in a session, and the agents' memorycard and codegraph tools where those are absent.

Left open by U5:

- `sync-check` without gentle-ai prints one line and no `VERDICT` line, and the verdicts that do not depend on gentle-ai go with it (`OVERLAY_NOT_DEPLOYED`, `REPO_BEHIND_ORIGIN`, `DIGEST_MATCH`), because the decision was to skip the whole report (trysm-launch-30). The TUI reads those lines and is out of the launch (trysm-launch-11), so it shows no sync state on a machine without gentle-ai; the plugin does not use `sync-check`.
- `apply` still merges the branch `upstream` into `main` with or without gentle-ai; the plugin (U6) is what replaces that path.

Left open by U4b:

- The modules out of the launch still spell the former name: `longterm-mem` (its copy of the names of the data directory, and goldens), `tui` (it looks for and runs `bin/labdrian-overlay`, so it works through the alias; it has to name `bin/trysm` before the alias goes), `tools/`, `telemetry` and `prespec-malandra`. The check of U4b does not count them (trysm-launch-24).
- The engine binary is `~/.claude/bin/trysm` since U6 (trysm-launch-32); the command `trysm` is a link in `~/.local/bin` made by `install-alias`, so the two do not share a directory. A build on a machine that has `~/.claude/bin/gentle-ai-overlay` leaves that path linked to the new binary; U8 removes it.
- The aliases the programs still read stay in `engine/brand/brand.go` and `bin/lib/brand.sh`, with the paths of a gentle-ai backup (`files/home/labdrian/`) and the id of two schemas (`https://labdrian.ai/schemas/`); the table of `engine/architecture_stranger_test.go` lists each with its reason, and U8 or the release that drops the aliases removes them together.
- `go test ./...` in `longterm-mem` fails two tests on Go 1.27.3 (`TestGoldenPinsTheJSONErrorsOfTheToolchain`, `TestPromoteAddressMapGolden`): its goldens quote the error text of an earlier Go, as they did before U4b; CI, which pins the Go of its `go.mod`, passes.

After the merge, on a machine that has an installation: the first command from the updated checkout moves `~/.labdrian-overlay` and the state directory; `trysm` is on `PATH` after `labdrian install-alias`; `trysm longterm-mem install` writes the new path into the MCP entry; `trysm apply` deploys `trysm.md`, `trysm install-hooks` changes `"outputStyle": "labdrian"` in `~/.claude/settings.json` to `"trysm"`, and the next `trysm apply` removes `~/.claude/output-styles/labdrian.md` (an edited copy stays). Run `apply` before `install-hooks`: the key changes only once `trysm.md` is deployed. An engine built before U4a refuses the link left in the state home, so it has to be rebuilt, which the script does by itself.

## Left open by the review of U4a

Records in `odd/review-results/trysm-launch/`, cited as `<record> <finding>`.

Warnings not fixed, accepted by the owner (trysm-launch-23):

- A project shared between builds (`ccc819da2a14-3` F1, F2): a build from before U4a that writes in a project whose lock is under `.trysm/` makes a second lock under `.labdrian/`. Newer verbs then refuse the project, naming both, and the read gate warns and lets the read pass, as for any lock it cannot read. It follows from trysm-launch-21.
- Going back to a build from before U4a (`e897a0b8caf0-2` F5, `6b87f6ed8ca8-2` F2): it refuses the link left in the state home until the directory is renamed back, and it writes a second owner rules block in `CLAUDE.md`.
- The move is a rename and then a link (`e897a0b8caf0-2` F4, `33f37fce2245-2` F1): something that makes the old directory again between the two, and writes into it, stops the rename back; both directories are kept and the error says where each is.
- While a directory exists under both names, every command and hook repeats the warning (`e897a0b8caf0-2` F2).
- A checkout that cannot hold symbolic links loses the alias `bin/labdrian-overlay` (`43e526c1ced3-2` F2); Windows is out of scope.

Suggestions:

- No command-level test starts from a `CLAUDE.md` with the former owner rules markers (`6b87f6ed8ca8-2` F4), and the doc comment of `MarkedBlock.Remove` speaks of one block (F5).
- longterm-mem copies `LocateProjectLock`, and only the two paths are held to agree (`ccc819da2a14-3` F6).
- A revision whose first target cannot be read takes the new author (`ccc819da2a14-3` F5); the place of a lock is probed before it is read (F7).
- `longterm-mem install` over an entry with the former path has no test in the longterm-mem module (`e897a0b8caf0-2` F6).
- The alias test compares outputs after replacing the literal home only (`33f37fce2245-2` F3).

Delivery: one branch `feat/trysm-<unit>` from a freshly merged `main` per unit, one pull request each, merged before the next (trysm-launch-15).

## Left open by the review of U5

Records in `odd/review-results/trysm-launch/`, cited as `<record> <finding>`. The commit that declares a risk is the code of U5 (`2376a5eed080`, Risk 3), and its fix round is `2ea4680f7a0f`; the other commits declare `Risk: none`.

Fixed: `sync-check --target bogus` exited 0 with no gentle-ai, because the check for gentle-ai came before the check of the target (`2376a5eed080-3` F1, `2376a5eed080-2` F2); the target is resolved first, and `TestSyncCheckStillRefusesAnUnknownTargetWithoutGentleAI` and `TestSyncCheckDoesNotApplyToEachValidTargetWithoutGentleAI` pin it. The fix round found two warnings that were not findings (`2ea4680f7a0f-2` F1, F2): they asked whether `resolve_targets` fails on the default target or has effects, and it does neither (it reads only the list of targets; `sync-check`, with `--target claude` and with `--target all`, ends 0 with nothing on stderr).

Warning not fixed, accepted by the owner (trysm-launch-31):

- `2376a5eed080-2` F1: without gentle-ai `sync-check` prints one line and no report, so the verdicts that do not depend on gentle-ai are not printed, and `--fetch` and `--check-origin` do nothing (see "What U6 to U8 have to handle").

Suggestions:

- No test shows that `bootstrap` still runs with gentle-ai on `PATH`; only `capture` is run past the check (`2376a5eed080-2` F3).
- `TestInstallHooksSaysNothingAboutGentleAI` does not skip without go, and searches the whole output for the word (`2376a5eed080-2` F4, `2376a5eed080-3` F2).
- `pathWithoutGentleAI` keeps an empty or relative `PATH` entry that holds gentle-ai as it is, and builds a link for each file of a large directory on every call (`2376a5eed080-2` F5).
- `trysm doctor` prints a fourth word, `INFO`; no consumer of its lines was found in `tui`, `tools`, `telemetry` or `longterm-mem` (`2376a5eed080-2` F6).
- The usage text of `doctor` says `INFO` for an absent gentle-ai and not `PASS` for a present one, as `docs/reference.md` does (`2376a5eed080-3` F3).

## Left open by the review of U4b

Records in `odd/review-results/trysm-launch/`, cited as `<record> <finding>`. Only the commits that declare a risk had a review: the rename of the output style (`6bfbcb36bc9a`, Risk 1,3), the migration of the key and the file that fixed its warning (`7dff88705d85`, Risk 1,3,5) and the two fix rounds of that migration (`b1cfef08b08c`, `148c78f60a9d`, Risk 1,3,5). The other commits declare `Risk: none` and are links of the chain.

Fixed: the warning of the first review (`6bfbcb36bc9a-3` F1, the owner's key and file not moved; trysm-launch-27, -28). Its reviewer said status reports the key as owned; no code outside the tests reads `settings.OutputStyle`, so that part did not hold. The migration was reviewed in two rounds: the findings that were real are fixed (`7dff88705d85-2` F2, F5 to F10, `7dff88705d85-3` F1 and F2, which found that a trailing slash in `--dir` removed a file a key still named, `b1cfef08b08c-2` F1, F2, F3, F6), and the two fix rounds are spent.

Warnings not fixed, accepted by the owner (trysm-launch-29):

- `7dff88705d85-2` F1: `trysm install-hooks` counts a link named `trysm.md` as the deployed style, because it follows the link (`os.Stat`); a link to a regular file counts, one to nothing does not. Claude Code loads a style through a link, so this is the behaviour wanted, and `TestInstallCountsALinkedCurrentStyleAsDeployedAndADanglingOneAsNot` pins it.
- `7dff88705d85-2` F3: `apply` reads only the `settings.json` of the Claude home. A project's own `.claude/settings.json` that still sets `"outputStyle": "labdrian"` is not read, and a session there loads no style once the file is gone; `docs/reference.md` says so.

Suggestions:

- The claim of the Installation capability changed with the names, and no test pins its text (`6bfbcb36bc9a-3` F2).
- `TestOutputStyleNameIsTheValueTheSettingsKeyWrites` spells `trysm` and not `brand.OutputStyleName` (`6bfbcb36bc9a-3` F3), and `TestClaudeUninstallRemovesTheOutputStyleKeyOnlyWhenItIsTrysm` loops over three cases without `t.Run` (F4).
- Between the `Lstat` and the `ReadFile` of the former style file a link could replace it; the worst case removes the link (`7dff88705d85-2` F4).
- `filepath.Abs` cleans `link/..` lexically, for a path `apply` never passes (`b1cfef08b08c-2` F4), and the notice for a `trysm.md` that is a directory says to run `apply`, which cannot fix it (F5).

## Left open by the review of U6

Records in `odd/review-results/trysm-launch/`, cited as `<record> <finding>`. The commits that declare a risk are the hook entries of the former name (`0baf252eab10`, Risk 1,3), the rename of the binary (`cd734ffe4e3b`, Risk 2,3,5), the plugin's agent names (`2afd7120cbc8`, Risk 2,3), the generator (`e7d1ef55b431`, Risk 3,5), the CI job (`7da4abc377db`, Risk 5) and the one fix round (`ef24f96e4d3e`, Risk 1,2,3,5).

Fixed (`ef24f96e4d3e`, whose message lists the finding ids): without Go, or with a failed build, a machine from before the rename keeps running its engine; the link over it is made by a rename; the former path of a hook command keeps its spelling; the prefix `trysm:` alone is not a role; the plugin keeps the execute bit, which the two validators of `security-audit` had lost; the generator never writes through a link.

Not reproduced: that Claude Code removed `/output-style` (`7da4abc377db-2` F1; verdict stored). The other warnings not listed below were checked and did not hold, among them that a hook is quoted wrongly under `sh` (all 23 run with the engine absent and reach it when present) and that shipped skills name paths under the home (none does).

Warnings not fixed, accepted by the owner (trysm-launch-36):

- Hooks run twice where an installation also enables the plugin, until U8 (`e7d1ef55b431-2` F4, `e7d1ef55b431-3` F5).
- The engine and the command are both named `trysm` (`e7d1ef55b431-3` F6).
- After the rename `status-hooks` reports FAIL for the hooks until `install-hooks`, and says why (`ef24f96e4d3e-2` F3).
- Former entries are matched by their text, so a home spelled differently between two installs keeps them (`ef24f96e4d3e-2` F1); the former name is looked for beside any binary named `trysm` (`0baf252eab10-3` F1); the generator takes the execute bit from the checkout (`ef24f96e4d3e-2` F6).

Suggestions:

- Tests missing: `Merge` with a path of another name, and the edge inputs of the former path (`0baf252eab10-3` F6); the hooks run under `sh` with the engine absent and with spaces in the plugin paths (`e7d1ef55b431-2` F7, `e7d1ef55b431-3` F12); a plugin builder through `gate-task`, `Trysm:builder` (`2afd7120cbc8-3` F4).
- The generator copies untracked files of the shipped folders (`e7d1ef55b431-2` F6), removes before it writes (`e7d1ef55b431-3` F10), and its stale message names a command that does not exist (`e7d1ef55b431-2` F5).
- `plugins/trysm/bin/trysm` spells the data folder by hand (`e7d1ef55b431-3` F8) and passes a second `--cwd` after its own (F9); the rewrite of a contract path tolerates unbalanced quotes (F4) and edits the maps the families build (F11).
- The CI job accepts any warning of `claude plugin validate`, not only the two expected (`7da4abc377db-3` F2); `README.md` does not say how to remove `playbook` and its marketplace (F6).
- `gentle_ai_optional_test.go` strips `trysm` where it should strip the former name (`cd734ffe4e3b-3` F8); the scan of `status` callers does not see a bare `trysm status` (F9); the approve guard covers the binary through `brand.Name` (F7).
- A third plugin named `trysm` would have its agents treated as ours (`ef24f96e4d3e-2` F7); the warning of `status-hooks` matches the former name anywhere in `settings.json` (F8).

## Left open by the review of U9

Records in `odd/review-results/trysm-launch/`, cited as `<record> <finding>`. The commits that declare a risk are the check (`b9d0c6c603cc`) and its two fix rounds (`97f7261b04da`, whose review is of the check and the first round, `c01f7ddda287`), each Risk 2,5,6.

Fixed: the check passed when no session ran and never read the hooks of the first one (`b9d0c6c603cc-2` F1 and F2, critical, both reproduced with a stand-in for `claude`; `b9d0c6c603cc-3` F1, F2); what it expects came from the install and not from the release (F6); a login could stay on disk or in the Keychain, the script's git ran with the caller's configuration, and its commands differed from `README.md`'s (`b9d0c6c603cc-2` F3 to F11, `b9d0c6c603cc-3` F3 to F5); the sessions used the machine's temporary directory and the directories of its git and node, the engine was not checked after the first session, and the cycle ran on the previous release (`97f7261b04da-3` F1 to F3, F5, F9).

Did not hold: that a release can be accepted before it is published (`b9d0c6c603cc-3` F12: one workflow does both); that CI's pinned Claude Code was never tried (`97f7261b04da-3` F4: 2.1.337 passes); that the first session can end before the engine is downloaded (`c01f7ddda287-2` F1: the hook is not asynchronous); that `--cycle` shares the Keychain entry of your own login (F6: it is keyed to `CLAUDE_CONFIG_DIR`, https://code.claude.com/docs/en/authentication, read 2026-12-08).

Warnings not fixed, accepted by the owner (trysm-launch-42):

- The PATH of the sessions holds only `claude`, `git`, `node` and the system directories, so a tool a hook needs that lives elsewhere is not found (`c01f7ddda287-2` F2); none on Linux, macOS not run.
- With `ACCEPT_REPO` set the script still reads `.claude-plugin/marketplace.json` (F3).
- No real `--cycle` was run: something a real session leaves could fail the uninstall check of that box (F4). Its login is logged out before that check. It did not happen in the real `--cycle` run on Linux on 2026-12-08.

Suggestions:

- The git Claude Code runs reads the machine's `/etc/gitconfig` (`97f7261b04da-3` F6); a change to `README.md`'s commands does not run the check (F7); playbook is taken at its newest (F8); the uninstall check does not read `.claude.json` or a project's settings (F10); a failed logout on macOS leaves its Keychain entry (F11).
- The temporary directory of a session is deep, and macOS limits the path of a socket (`c01f7ddda287-2` F5).

The fix of the install without SSH (`1d94c2e3cdbd`, Risk 3,5) had one fix round (`76e8e36dc258`, Risk 5): a pull request from a fork is skipped, because its marketplace was never the one tried (`1d94c2e3cdbd-3` F2, `1d94c2e3cdbd-2` F1). Did not hold: that a rollback needs SSH (`1d94c2e3cdbd-3` F1: a release's source is relative); that the skip lets through what a required check would stop (`76e8e36dc258-2` F1: the only required check is "Merge Lands A Reviewed Tree"). Suggestions: the test asks for `https://` and the script for a URL of github.com (`1d94c2e3cdbd-3` F3); a branch whose name holds `#` is not refused (F4); `ACCEPT_REF` trusts the condition of the job (`76e8e36dc258-2` F2).

The fix of the cycle (`dd010f951762`, Risk 2,5,6) had two reviews; the one of the risk line (`dd010f951762-2`) found nothing. Warnings not fixed, accepted by the owner (trysm-launch-44):

- On macOS a failed logout could leave the login in the Keychain, which no file name matches (`dd010f951762-3` F1; as `97f7261b04da-3` F11, not run on macOS).
- The kept directory of a failed `--cycle` holds the session's transcript, which names the account: its e-mail and id, no token or key (`dd010f951762-3` F2, checked on the directory of the failed run; it was so before this fix). The directory is readable by its owner only, and the transcript is what a failure is read from.

Suggestion: the cycle passes only because the person asks `define` for a spec of a small change; a sample change large enough to need a work would try `define` as it behaves on its own (`dd010f951762-3` F3).

## Left open by U10

Records in `odd/review-results/trysm-launch/`, cited as `<record> <finding>`. The commit that declares a risk is `ab165f5a7278` (Risk 3,5).

Did not hold: that `migrate-to-plugin` could add a second marketplace over one of the former name (`ab165f5a7278-3` F1: it finds a marketplace by its name and keeps its source); that `docs/development.md` still names the former directory (F4).

Suggestions: the test of `README.md` asks for the whole line (`ab165f5a7278-3` F2) and for the value of `brand.Repository` (F3).

Not changed: a clone's `origin` can keep the former name, which GitHub redirects. memorycard names a project after its remote, so changing it moves the owner's memories to a project `trysm`; the owner's was left as it was.

## Left open by the review of U9b

Records in `odd/review-results/trysm-launch/`, cited as `<record> <finding>`. The commits that declare a risk are the unit (`8022cf6b18c4`) and its one fix round (`3d960a935033`), each Risk 3,5.

Fixed (`3d960a935033`): the unit had also removed the `shasum` fallback of the download hook, which left a Linux without `sha256sum` with no engine (`8022cf6b18c4-2` F2, `8022cf6b18c4-3` F2).

Did not hold: that the restored test of the fallback fails where there is no `shasum` (`3d960a935033-2` F1: it skips there, as before U9b); that no test covers a machine with neither tool (F2: `TestFetchEngineSaysWhyWhenNothingCanHash`).

Warning not fixed, accepted by the owner (trysm-launch-46):

- A macOS machine that installed v4.0.0 to v4.1.2 keeps that engine after an update, and the newer plugin's hooks run it, while the hook says that trysm runs on Linux only (`8022cf6b18c4-2` F1, `8022cf6b18c4-3` F1). No such install is known: read 2026-12-08, each darwin binary of a release has at most one download, as `linux-arm64` has, and those of v4.1.2 none.

Suggestion: the reference no longer says how to recompute a skill's digest on macOS, for who runs the engine from a clone there (`8022cf6b18c4-3` F3).

## Left open by the review of U8

Records in `odd/review-results/trysm-launch/`, cited as `<record> <finding>`. The warnings not fixed are accepted (trysm-launch-40). The commits that declare a risk are the unit (`9e64632c615b`) and its two fix rounds (`caeb2cda0d7c`, `e918fa1c0b3c`, whose review is of the whole unit), each Risk 1,3,5.

Fixed: a deployed file was judged ours when any ref held it, a stash or an unmerged branch included (`9e64632c615b-3` F1, critical, reproduced by a failing test; `9e64632c615b-2` F4; `caeb2cda0d7c-3` F1 for the checked-out branch); a `settings.json` that enables the plugin was taken as the plugin being installed (`9e64632c615b-3` F2); drift from before the migration was recorded as deployed (F4); a run that changed nothing kept a backup (F5); `restore` did not say what it leaves out (F6).

Did not hold: that `apply` or `manifest routes` speak of targets other than `claude` (`9e64632c615b-2` F1, F6: there is one); that the codegraph prompt hook is not wrapped beside the plugin (`9e64632c615b-2` F2, `e918fa1c0b3c-2` F1: it is wrapped after both paths, tried with the engine); a compile doubt (`9e64632c615b-2` F7); that a failed backup copy is followed by the removal (F11, `e918fa1c0b3c-2` F3: `set -e`); that `apply` would copy again to cure a reported drift (`caeb2cda0d7c-3` F3); that `restore` reads the wrong home (F5); that the notice of the style is chosen by its file (`e918fa1c0b3c-2` F6).

Warnings not fixed:

- The engine under its former name is removed after looking at the `settings.json` of the migrated home and of `~/.claude` only (`9e64632c615b-2` F3, `9e64632c615b-3` F3). It is not backed up, and a run that removes it and nothing else says that no file was removed (`e918fa1c0b3c-2` F2).
- With a stale engine and no Go, `capture` and `bootstrap` refuse the new flag and `apply` copies again (`9e64632c615b-2` F5).
- `status-hooks` trusts `enabledPlugins` and does not look whether the plugin is installed (`9e64632c615b-2` F8).
- A rerun needs `claude` on `PATH`, and a run that fails leaves its backup (`caeb2cda0d7c-3` F2, `e918fa1c0b3c-2` F4).

Suggestions:

- The test of `Carries` against the plugin's files checks one direction (`9e64632c615b-2` F9); a marketplace is found by its name alone (F12); `HOME` with a trailing slash reads as another home (F13); a mistyped `CLAUDE_CONFIG_DIR` makes a new home (F14).
- In a shallow clone, or for a file that moved in the repository, a copy is kept as edited (`9e64632c615b-3` F8, `e918fa1c0b3c-2` F5).
- A plugin installed by hand before the migration leaves a drift reported until the next `apply` (`e918fa1c0b3c-2` F7).
- No test covers a stashed edit (`caeb2cda0d7c-3` F7); `main` is the only name looked for (F6).

## Left open by the review of U7

Records in `odd/review-results/trysm-launch/`, cited as `<record> <finding>`. The commits that declare a risk are the publication and the download (`7a8ccc7b5fec`, Risk 1,2,3,5) and its one fix round (`666d346f5a0f`, Risk 2,4,5).

Fixed (`666d346f`): every failure of the install exits 2, so the user sees why; the installed engine is judged by its own sha256, with no record beside it; a trial tag has a concurrency group of its own (`7a8ccc7b5fec-2` F2, `7a8ccc7b5fec-3` F1 to F3).

Did not hold: that the publish step can get no tag (`7a8ccc7b5fec-2` F1: the step that computes the version always tags or fails); that an older release could look newest for lack of tags (F3: the checkout has `fetch-depth: 0`); that a trial and a release running at once can write the same name (`666d346f5a0f-2` F1: a trial computes no version and writes only names of its own tag).

Warnings not fixed, accepted by the owner (trysm-launch-38):

- No install works between the merge and the end of the first publication, and a failed one leaves it so until the run is run again (`7a8ccc7b5fec-2` F4).
- In the first session after an install, the plugin's other SessionStart hook finds no engine (F5); the hooks of later events do, as `docs/reference.md` says.
- A publication that failed and was never run again is left with binaries and no plugin commit once a newer release is published, so nobody can roll back to it (F6).

Suggestions:

- `WriteRelease` writes three files one after the other (`7a8ccc7b5fec-2` F7); the two scripts spell `trysm` beside `brand` (F8); the test of the marketplace asks only for a non-empty `url` (F9); no test covers the expressions of the workflow (F10).
- A `v*` tag that is not `vX.Y.Z`, such as `v4.0.0-rc1`, would sort as newest and hold `stable` back (`7a8ccc7b5fec-3` F4).
- The engine is hashed at each session start (`666d346f5a0f-2` F2); a failed hash always blames a missing tool (F3); no test makes `mktemp`, `chmod` or `mv` fail (F4).

## Left open by the review at the close

The check of the work was run again on 2026-12-10: `.github/scripts/acceptance.sh` passes on Linux x86_64 on the releases 4.3.1 and 4.3.2. `--cycle` was not run again; it passed on 2026-12-08, before the launch.

A reviewer read the code of the whole work. Fixed in U11: the plugin shipped `role-chain` without the reviewer's rows it told the parent to copy; the plugin's hooks also caught a user's own `builder` (trysm-launch-48); `docs/development.md` and [skills.md](../../skills.md) said `apply` copies what the plugin carries.

Not fixed:

- In a project of a plugin install, `.atl/skill-registry.md` names the two contracts as `skills/_shared/...`, which that project does not hold; the builder still gets the right path from `gate-task`.
- `docs/reference.md` and two examples of `docs/development.md` write the command as `overlay <verb>`; it is `trysm`.
- The shipped `builder` is told to follow the skill `test-first`, has no tool to load a skill, and in a plugin install does not know where its file is. No plugin agent has been run in a session to see what it does.
- Shipped files mention an engine source in passing: `_shared/anti-generic-design.md` and the `skill-style-guide.md` of `skill-creator` and `skill-improver`, against the rule of trysm-launch-50; none asks an agent to read it.

Records of U11 in `edd/review-results/trysm-launch/`, cited as `<record> <finding>`. The commits that declare a risk are the rows (`8f64bb950906`, Risk 3,5) and the hooks (`0b4d5d23dbda`, Risk 2,3,5); one fix of a test and a comment answers `0b4d5d23dbda-3` F2 and `8f64bb950906-3` F1.

Did not hold: that the memory instructions stop reaching an agent with no prefix (`0b4d5d23dbda-3` F1: `gate.Rewrite` appends them whatever the type); that the docs test cannot see a flag written between backticks (F3: the section is read without them); that nothing ties the plugin's copy of the rows to the skill's (`8f64bb950906-4` F2: `plugin-generate --check` and the test of the committed plugin).

Warning not fixed, accepted by the owner (trysm-launch-49):

- An engine from before U11 refuses `roles builder-guard --plugin`, and the hook swallows that, so `trysm:builder` is not guarded while that engine is the installed one: when the download of the newer one fails, which the session start says (`0b4d5d23dbda-2` F1, `0b4d5d23dbda-3` F4). `gate-task` ignores the flag it does not know.

Suggestions: a verb that starts with `gate-task` would get the flag in the middle of its name (`0b4d5d23dbda-3` F5); `--plugin` written twice is refused with a message that does not say so (F6); the usage text names the rows by their path in this repository (`8f64bb950906-4` F3).

