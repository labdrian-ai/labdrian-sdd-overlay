# trysm-launch

Status: accepted (trysm-launch-16). Next: U4a, on a branch from `main` once the pull request of U3 (`feat/trysm-u3`) is merged (trysm-launch-15); push, pull request and merge are the owner's.

## What and why

labdrian-sdd-overlay launches publicly as **trysm**, a product of kadiacompany, no longer an overlay nor an improvement of gentle-ai (trysm-launch-7). It is for developers who use Claude Code: anyone installs it in one step, without cloning the repository, installing Go, or knowing labdrian (trysm-launch-2). It is the Phase 11 release of the [roadmap](../../../../openspec/decisions/standalone-platform-roadmap.md), launched without the Phase 10 metrics and with the Engram code paths still in (accepted cost, memorycard #6178).

- **Name:** a complete rename with migration: command `trysm`, variables `TRYSM_*`, folder `~/.trysm`; for one version `labdrian` and `LABDRIAN_*` keep working as aliases and `~/.labdrian-overlay` migrates by itself (trysm-launch-3).
- **Repository:** `labdrian-ai/labdrian-sdd-overlay` renamed to `labdrian-ai/trysm`; it moves to kadiacompany later (trysm-launch-8).
- **License:** MIT, "Copyright (c) 2026 labdrian-ai"; third-party skills keep theirs, listed in `NOTICE` (trysm-launch-5, -9).
- **gentle-ai:** optional; with it present, `capture` and `upstream` keep working (trysm-launch-6).
- **Contents:** the core: skills, agents, the output style, and the engine with its hooks (trysm-launch-11).
- **Version:** v4.0.0, written by `release.yml` into the tag and `plugin.json` (trysm-launch-13).

## Technology

- A Claude Code plugin `trysm` in a marketplace of the same repository, with `playbook@playbook` as a dependency (needs `allowCrossMarketplaceDependenciesOn`). Install: `claude plugin marketplace add labdrian-ai/trysm`, `claude plugin install trysm@trysm`. Facts read 2026-12-04 at https://code.claude.com/docs/en/plugins/ (trysm-launch-10).
- The Go binaries built by `release.yml` with `go build` for linux and darwin, amd64 and arm64, attached to the GitHub release; a session-start hook downloads the one for the machine into `${CLAUDE_PLUGIN_DATA}` and checks its checksum. No GoReleaser: monorepo support is Pro-only (https://goreleaser.com/customization/monorepo/, read 2026-12-04).

## Skills

- `trysm-plugin`, a project skill written with `skill-creator`: the plugin's layout, manifest, marketplace and validation commands (trysm-launch-14).

## Out of scope

The TUI, longterm-mem, telemetry and prespec-malandra (trysm-launch-11); Windows; Homebrew and `curl | sh`; a second runtime (playbook-v5-convergence-6); the Phase 10 metrics; deleting the Engram code; the move to kadiacompany.

## Check that says it is done

On Linux (CI) and on macOS (one run by hand), with an empty `CLAUDE_CONFIG_DIR`: install from the marketplace; the hooks are active; one cycle define → build → close on a sample repository; update to the next version; roll back to the previous one; uninstall with no hook, file or setting left. And the owner's labdrian installation migrates to trysm keeping its data (trysm-launch-12).

## Units

Each unit starts after the stacked pull requests #797–#799 are merged.

| Unit | What | Check | Status |
|---|---|---|---|
| U1 | The skill `trysm-plugin`, written with `skill-creator` from the plugin docs and the playbook plugin as a model, approved by `skills approve`. | `skills validate` passes and counts it approved. | Done: `skills/trysm-plugin/`, approved by `agent:claude`; `skills validate` counts 23 skills approved, 1 by an agent |
| U2 | Inventory: which of the 23 skills and the agents ship in the plugin, as a list the owner accepts; `LICENSE` (MIT, labdrian-ai) and `NOTICE` with each third-party skill and its license. | The owner accepts the list; every shipped skill with a `license:` other than the project's is in `NOTICE`. | Done: [inventory.md](inventory.md) accepted (trysm-launch-17), 17 skills, `_shared` and 4 agents; the 11 shipped skills under Apache-2.0 are all in `NOTICE` |
| U3 | The brand in one place: `engine/brand/brand.go` and `bin/lib/brand.sh` hold the name, the env prefix, the data folder and the names installations already hold; `LABDRIAN_*` read as aliases of `TRYSM_*`, `TRYSM_*` first (trysm-launch-19, -20). | Tests: setting `LABDRIAN_OVERLAY_DIR` or `TRYSM_OVERLAY_DIR` gives the same value; `TestNoBrandLiteralOutsideTheBrandFiles` counts, on each run, the string literals of the engine's non-test Go files (import paths aside) and the non-comment lines of `bin/labdrian-overlay` and `bin/lib` that spell `labdrian` or `trysm` outside the two files, and finds none but the account name inside the gentle-ai snapshot path of `manifest_routes.sh`. | Done |
| U4a | Rename, the engine and the shell: command `trysm` with `labdrian` as an alias, `~/.trysm` with the migration of `~/.labdrian-overlay`. | Tests: the migration moves the folder once and keeps its files; `labdrian <verb>` and `trysm <verb>` give the same output. | Pending |
| U4b | Rename, the skills, agents, contracts, docs and README; the README is written for a stranger who installs the plugin; each modified Apache-2.0 skill says in its files that it was changed (trysm-launch-18). | `git grep -i labdrian` outside `openspec/changes/archive`, `odd/`, `docs/playbook/works/` and the alias code finds nothing. | Pending |
| U5 | gentle-ai optional: `doctor` and the install stop requiring it; `capture` and `upstream` run only when it is present. | Tests with and without gentle-ai on PATH; `doctor` exits 0 without it. | Pending |
| U6 | The plugin package and marketplace: `plugin.json` (with the `playbook@playbook` dependency), `marketplace.json`, the hooks through `${CLAUDE_PLUGIN_DATA}`, the shipped skills, agents and output style. | `claude plugin validate` passes in CI. | Pending |
| U7 | Binaries: `release.yml` builds the engine for the four targets with checksums, attaches them to the release, and writes the version into `plugin.json`; the session-start hook downloads and verifies the binary. Release v4.0.0 is cut by the merge of the rename. | A release on a test tag carries the four binaries; the hook on a clean folder downloads the right one and refuses a wrong checksum. | Pending |
| U8 | Migration of an existing labdrian installation: the old hooks and settings are removed, the plugin is installed, the data is kept. | On a copy of the owner's installation (`CLAUDE_CONFIG_DIR` and `~/.labdrian-overlay` copied), the migration leaves the plugin active, no old hook, and the same data. | Pending |
| U9 | The acceptance script of the check above, run in CI on Linux and by hand on macOS. | The script passes on both. | Pending |
| U10 | The launch: the owner renames the repository on GitHub and publishes v4.0.0; the README's install commands work from the new name. | `claude plugin marketplace add labdrian-ai/trysm` and `claude plugin install trysm@trysm` work on a clean folder. | Pending |

## What U4a has to handle

Left open by U3 and its review (records in `odd/review-results/trysm-launch/`):

- longterm-mem and the TUI write `~/.labdrian-overlay` and `bin/labdrian-overlay` by hand (trysm-launch-19).
- The approve guard (`engine/skills/approve_guard.go`) lists `brand.Name` and `brand.ScriptName` as the commands it reads: while `labdrian` is an alias, both old spellings have to stay there, or the alias gets past the guard.
- Each persisted name of `engine/brand/brand.go` needs its own choice: migrate it, or keep reading the old one (trysm-launch-20).
- `brand.TitleName` is quoted in two evidence ids of `engine/capability/declarations.go`: changing it means renaming those two tests.
- A test that reads `bin/` runs from outside the engine module, so `go test` can answer from its cache after a script change: check the script with `-count=1`.

Delivery: one branch `feat/trysm-<unit>` from a freshly merged `main` per unit, one pull request each, merged before the next (trysm-launch-15).
