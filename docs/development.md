# Working on trysm from a clone

How to run trysm from a clone of its repository instead of the plugin: the `trysm` command and its TUI, the vendor overlay, the deploy targets, releases and the update cycle. The reference of every command is [reference.md](reference.md); what trysm is and how to install the plugin is in the [README](../README.md).

## Quick start — clone, then `trysm tui` from anywhere

The goal: clone the repo, install one global command, and from **any** directory run `trysm tui` to see whether your skills are out of date and update them on the spot.

```bash
# 1. Clone to any directory you like (~/trysm is a sensible default,
#    but the tool resolves its own location — any path works).
git clone https://github.com/labdrian-ai/trysm.git ~/trysm
cd ~/trysm

# 2. Materialize the upstream branch locally.
#    A fresh clone only checks out `main`; sync-check / the TUI need a local `upstream` ref.
git branch --force upstream origin/upstream

# 3. Install the global `trysm` command (symlinks bin/trysm into ~/.local/bin).
bin/trysm install-alias

# 4. Make sure ~/.local/bin is on your PATH. If `trysm` is not found, add this to
#    your ~/.bashrc or ~/.zshrc and reopen the shell:
#      export PATH="$HOME/.local/bin:$PATH"

# 5. Install the playbook, the upstream plugin that owns the rules, the output style and the
#    main-session behaviour (the overlay never copies it). Inside Claude Code:
#      /plugin marketplace add andresfrei/playbook
#      /plugin install playbook@playbook
#    Turn auto-update on for the playbook marketplace in /plugin, so a new version arrives by itself.
```

**Prerequisite:** the TUI runs `go run .`, so you need **Go installed** (`brew install go` or https://go.dev/dl).

Now, from any directory:

```bash
trysm tui     # see per-target drift / gentle-ai sync state, and apply updates
```

The TUI shows whether each target is in sync with gentle-ai and lets you re-capture and re-apply your overlay without leaving the dashboard. Prefer the CLI? See [Usage](#usage) below.

## The vendor overlay

`gentle-ai sync` and `upgrade` overwrite `~/.claude/skills/` with pristine vendor files. Two long-lived git branches keep the vendor baseline and the local changes apart, and `trysm apply` merges and deploys them with one command.

- **`upstream` branch**: pristine vendor baseline extracted from gentle-ai upgrade backups
- **`main` branch**: everything this project adds, merged on top of each new upstream

## Deploy targets

| Target | Path |
|--------|------|
| `claude` | `~/.claude/skills` |

Use `--target <name>` on `apply`, `status`, `capture`, and `sync-check`. Default for `apply`/`status`/`sync-check` is `all`, which expands to the targets `trysm targets` prints (Claude Code alone today). Default for `capture` is `claude`.

The `agent` route (see [Tracked files](#tracked-files-overlaymanifest)) additionally deploys to `~/.claude/agents` (claude target only).

## Tracked files (overlay.manifest)

`overlay.manifest` lists every tracked file, one per row: 116 rows today, 45 `managed` and 71 `custom`. They cover skills, the shared contracts, the agents of Claude Code (`agent` route, 5 rows: the four roles and `Explore`) and engine source files. Read the file itself for the current list; the engine's `manifest routes` verb (see the [CLI reference](reference.md)) decides the route of each row.

**managed**: tracked on both `upstream` and `main`. Gets merged when upstream updates.
**custom**: only on `main`. Never on upstream. Added as a customization with no vendor counterpart.
**external**: `source.type: external` — records provenance metadata only (`repo` = origin URL, `ref` = vendored commit/ref). The overlay **never fetches, clones, or executes any remote resource**. Vendoring is a human responsibility; `--repo`/`--ref` are inert labels for a file you have already reviewed and committed locally.

**`route` column (optional third column):** each manifest row may end with `skill` or `agent` (default: `skill` when omitted). Bare two-column rows are unchanged. The `agent` route tells the installer to source from `agents/<path>` and deploy to `~/.claude/agents` instead of any skills directory. The `output-style` route sources from `output-styles/<path>` and deploys to `~/.claude/output-styles` (claude target only; it is the directory beside `~/.claude/agents`, derived from it), so `output-styles/trysm.md` is the row `trysm.md`. Non-deployable rows (engine source files, root-level files) are recognized by the installer and skipped silently. The route of every row is decided by the engine, not by the script: `apply`, `status`, `sync-check`, `capture`, `restore` and `bootstrap` ask `engine manifest routes` (see the [CLI reference](reference.md)) for it, and the script builds the engine binary on first use when it is missing or older than its source (Go is already a prerequisite). A manifest the engine refuses (it cannot be read, or a row cannot be placed) stops the command before any row is copied, said or restored.

## Usage

`trysm` is the command: the script `bin/trysm`, linked into `~/.local/bin` by `bin/trysm install-alias`. All commands below work as `trysm <command>` or `bin/trysm <command>` from the repo root. The command was called `labdrian`: for one version that name keeps working as an alias of the same script, both the link an earlier `install-alias` made and the path `bin/labdrian-overlay`, which is a link to `bin/trysm`, and both give the same output. (The pristine `bin/overlay` is a vendored copy of gentle-ai upstream — trysm never edits it, so it never conflicts on sync.)

**The engine binary changed name too.** It is `~/.claude/bin/trysm` (it was `~/.claude/bin/gentle-ai-overlay`). The first command that needs the engine builds it under the new name and leaves the old path linked to it for one version, so the hooks already in `settings.json` keep working; `trysm install-hooks` rewrites them to the new path. Where the new engine cannot be built (no Go, or a failed build), the commands keep running the one under the former name and say so on stderr.

**The directories under your home changed name too.** The data directory is `~/.trysm` (it was `~/.labdrian-overlay`) and the directory under the state home is `$XDG_STATE_HOME/trysm`, default `~/.local/state/trysm` (it was `labdrian` there). The first command after the update moves each of them, once, and says so on stderr; asking for the usage moves nothing. For one version the old path stays as a link to the new directory, so what has it written, such as the longterm-mem MCP entry, keeps working. The engine does the move (`engine migrate-home`, which every engine subcommand, hooks included, also does before it runs), and the script asks it to before any command of its own. When a directory exists under both names, neither is touched and a warning says so; when a move fails, the script stops without running the command, and a hook says so and runs. The MCP entry that longterm-mem wrote names the old path and stays that way: longterm-mem is gone from trysm, and `trysm retire-longterm-mem` removes the entry.

`bin/trysm` is an entry point and the code is in the modules of `bin/lib/`, one concern each (`targets.sh`, `manifest_routes.sh`, `deploy_state.sh`, `apply.sh`, `doctor.sh`, ...). The entry point finds its own real location (a symlink, such as the one `install-alias` makes, or another directory changes nothing), sources the modules in the order of its `_modules` list, which is an order of dependency, and dispatches the command. The script is the entry point and `bin/lib/` together: copy or package them together, and a clone that is missing a module stops with an error that names it. They ship as git ships the rest of the clone, so `self-update` and `apply` bring them.

### Launch

```bash
trysm tui          # recommended: full TUI dashboard
```

The TUI wraps the CLI — everything below is also available as individual commands. The
dashboard surfaces per-target drift for **agent files** (e.g. the role agents in
`~/.claude/agents`) as a dedicated Agents sub-section alongside skills. Read-only skills
registry actions (`skills validate`, `list`, `status`) are available directly from the
action menu without leaving the dashboard. `skills validate` also cross-checks the
`skills/` directory itself against `overlay.manifest` and exits non-zero on any
divergence. The dashboard also shows each target's recorded release version and
digest-match status, and offers a confirmed "Restaurar respaldo" (restore) action —
gated on a backup actually existing for the selected target(s) — routed through the
same confirm→run→result pattern as apply/self-update.

The target list on the first screen is not kept by the TUI: it is read from
`trysm targets` at launch, so it is always what `--target all` acts on (today that
is `claude` alone). The TUI sends `--target all` only when you leave every listed target
selected, and re-checks the list with the backend right before it does; with any target
unticked it runs the action once per ticked target instead. Capture and restore are
per-file operations that the backend refuses for a `package` target, so they
run on the selected `copy` targets only. If the list cannot be read the screen says so and
offers no target action. Likewise the backup that "Restaurar respaldo" offers is read with
`restore --target <t> --list`, so it follows the backend's `STATE_DIR`; a target whose
backups the backend cannot confirm is not offered a restore.

### Action map

| Command | Mode | What it does |
|---------|------|--------------|
| `status [--target <name>\|all] [--full]` | read-only | A one-line summary of `upstream..main`, its file list cut to 50 lines (`--full` prints all), then per-file drift between repo and each live target |
| `sync-check` | read-only | **The compass** — tells you exactly what to do (see verdicts below); VERDICT lines also carry release version and digest-match per target. Without gentle-ai on `PATH` it says it does not apply and exits 0. |
| `apply [--target claude\|all]` | **modifies** | Merge upstream→main, then deploy overlay to target(s). Shows confirmation before mutating. Backs up each target's currently-deployed managed files first. For claude it then removes `~/.claude/output-styles/labdrian.md` when it is a copy this product shipped and `settings.json` no longer names that style. |
| `capture [--target claude]` | **modifies** | Pull a gentle-ai update into the `upstream` branch. Single target only. Needs gentle-ai on `PATH`; without it, it stops with exit 1. |
| `self-update` | **modifies** | Fast-forward local `main` (never the current branch) to the latest published release tag — never past it, even if `origin/main` carries untagged commits beyond it. Falls back to raw `origin/main` HEAD convergence before any release tag exists. Refuses on a dirty tracked tree, local-ahead main, or no `origin` remote. |
| `update` | read-only | Report the latest published release version and each target's recorded version (up-to-date / behind / never deployed). Never mutates anything. |
| `restore --target claude [--list] [--backup TIMESTAMP]` | **modifies** | Roll a single target back to one of its retained backups (up to 3, auto-pruned; default: most recent). Refuses `--target all`. `--list` shows retained backups without changing anything. |
| `targets` | read-only | Print the target catalog, one target per line as `<name><TAB><kind>` (`copy` or `package`), in the order `--target all` expands to. The TUI reads it instead of keeping its own list. |
| `version [--fetch]` (also: `--version`) | read-only | Print this clone's current release version and each target's recorded deployed version, from the tags already in the clone; `--fetch` refreshes them from origin first. |
| `install-hooks` | **modifies** | Build the Go engine binary + wire `UserPromptSubmit`/`PreToolUse`/`Agent` hooks, including the workflow projection family, the skills approve guard, the review stop-hook on `Stop`, the builder guard on the `Agent` tool, the registry refresh on `UserPromptSubmit` (runs `registry refresh` so the skills table of the project's registry is current when a prompt is sent; its exit is forced to 0 and it skips a registry whose lock is taken) into `~/.claude/settings.json` (backs up to `.bak` first). It writes no `"agent"` key and no `"outputStyle"` key: the playbook plugin owns the main-session behaviour and the output style. It changes an `"outputStyle"` key that holds `"labdrian"`, the style an older install wrote, to `"trysm"` once `~/.claude/output-styles/trysm.md` is deployed, so run `apply` first; any other value is yours and stays. A `UserPromptSubmit` hook whose command is exactly `codegraph prompt-hook` (written by the codegraph installer) is replaced, in place, by a wrapper that skips task notifications and runs codegraph unchanged for every other prompt (a bare entry beside a wrapper is removed, the other fields of the entry are kept, and the install prints a notice on stderr); a codegraph reinstall writes the bare command back, so re-run `install-hooks`. Run once to activate scoping; re-run it after an upgrade that adds a hook family, then restart Claude Code to load the hooks. |
| `uninstall-hooks` | **modifies** | Remove the overlay hook entries (the minimalism and design pairs, the SessionEnd sync-trigger entry an older install wrote, the review-receipt and shaper guard entries, the workflow projection hooks, the approve guard entries, the review stop-hook, the builder guard, and the registry refresh, and the `"agent"` and `"outputStyle"` keys an older install wrote, only while they hold exactly `foreman`, and `trysm` or its former name `labdrian`) from `~/.claude/settings.json`, including entries left by contracts retired in earlier versions. The wrapped codegraph prompt hook is written back as the bare `codegraph prompt-hook` command, in place. Foreign entries and keys are preserved. |
| `status-hooks` | read-only | Check engine binary, hooks wired, contracts readable. A missing or drifted review stop-hook, builder guard or registry refresh is a warning, and so is a codegraph prompt hook that is back to the bare `codegraph prompt-hook` command (wrapped, or no such entry, is ok) until `install-hooks` is re-run or the key is fixed. Exit 0 healthy, 1 failed, 2 warnings alone. |
| `doctor [--fix]` | read-only | Host-toolchain preflight: go, gentle-ai (optional: INFO when absent), discovery tools (bat/rg/fd/sd/eza), engine binary, the skill registry of the project (judged by the engine, with the check `status` makes: absent is fine, empty or unreadable fails, one without a scoped block warns) — plus a per-target version/digest consistency row (WARN only, never fails the exit code). `--fix` best-effort installs missing discovery tools via Homebrew. |
| `validate-entry-contract --schema PATH --instance PATH` | read-only | Validate a pre-SDD entry candidate against the version-matched schema and deterministic cross-field rules. |
| `install-alias [name]` | **modifies** | Symlink `trysm` (or a custom name) into `~/.local/bin`. Run once per machine. |

### The 3 workflows

**1. Day-to-day — nothing to do.**
The hooks run in the background: `UserPromptSubmit` (propagate) keeps skill registries fresh across sessions; `PreToolUse`/`Agent` (gate-task) injects the minimalism and anti-generic-design contracts into the agents their frontmatter names (`shaper`, `builder`) automatically, and, while a workflow is bound to the repository, appends the memory instructions of that workflow to every sub-agent's prompt through the minimalism entry alone (C23 M6), the block `SessionStart` puts into the session itself. The builder guard checks every builder launch, and the review stop-hook asks for the next commit that no review covers (see [How work flows](#how-work-flows)).

**2. gentle-ai released an update.**
```bash
trysm sync-check                         # UPSTREAM_CHANGED detected
trysm capture --target claude            # pull new vendor files into upstream
trysm apply                              # re-merge your customizations + redeploy
trysm skills validate                    # exit 1 lists the global skills the merge changed: approve each one (see "Normal update cycle")
trysm sync-check                         # confirm: healthy
```

**3. You edited a skill.**
```bash
# edit skills/<path>.md in your editor
trysm apply                              # redeploy to all targets
trysm sync-check                         # confirm in-sync
```

Where `~/.claude/settings.json` enables the plugin `trysm@trysm`, `apply` and `sync-check` leave out what the plugin carries (its skills, `_shared`, agents and output style): a change to one of those reaches your sessions with the next release and `claude plugin update`, not with `apply` (trysm-launch-39).

The pre-SDD bundle is tracked as three assets: `_shared/pre-sdd-contracts.md`, `_shared/entry-contract.schema.json`, and `_shared/actuals-record.schema.json`. The skill that wrote the entry contract is retired, so version `2.1.0` covers the contract assets only, and the isolated validator in `tools/entry-contract-validator` (its dependency is intentionally not added to `engine/go.mod`) checks the archived contracts. The version is a compatibility set, not an exact-match lock: `2.1.0` still validates contracts written by the `2.0.0` bundle.

`trysm apply` propagates the tracked assets to Claude Code, leaving out what the plugin carries where it is enabled. Restart any already-running client after deployment so it reloads the updated skill and shared contracts. Validate a candidate without deploying anything:

```bash
trysm validate-entry-contract \
  --schema skills/_shared/entry-contract.schema.json \
  --instance /path/to/entry-candidate.json
```

**4. One-time hooks setup (run once per machine).**
```bash
trysm install-hooks                      # build engine, wire hooks into settings.json
trysm status-hooks                       # all green?
```

### The compass — sync-check verdicts

`sync-check` compares three things per target: live file vs. `main` (overlay) and live file vs. `upstream` (vendor baseline).

| Verdict | Meaning | Action |
|---------|---------|--------|
| `UPSTREAM_CHANGED` | gentle-ai updated a file; overlay not yet re-captured | `capture` → `apply` |
| `OVERLAY_NOT_DEPLOYED` | your customization exists in the repo but isn't live | `apply` |
| healthy (no flags) | everything in sync | nothing to do |

Each VERDICT line also carries `REPO_BEHIND_ORIGIN`, `REPO_BEHIND_RELEASE`, `RECORDED_VERSION`, and `DIGEST_MATCH` — see [Releases](#releases) below.

```
VERDICT:claude:UPSTREAM_CHANGED=5 OVERLAY_NOT_DEPLOYED=0 REPO_BEHIND_ORIGIN=0 REPO_BEHIND_RELEASE=0 RECORDED_VERSION=v3.14.1 DIGEST_MATCH=no
ACTION:claude: gentle-ai sync detected: run 'overlay capture --target claude' then 'overlay apply'
```

> **Convention:** commands that **read only** are always safe to run. Commands marked **modifies** show a confirmation first and, for hook operations, write a `.bak` backup before touching `~/.claude/settings.json`.

## Releases

The upstream/main model above is what makes your customizations survive a `gentle-ai` sync — that's unchanged. On top of it, the overlay repo itself now ships **named releases**: CI cuts an annotated semver tag (`vX.Y.Z`) on every push to `main` (conventional-commit bump — `feat:` → minor, `!`/`BREAKING CHANGE:` → major, else patch; skips if `HEAD` is already tagged; bootstraps `v1.0.0` on the very first tag), the same model `gentle-ai` itself uses for its own releases.

After the tag, the workflow runs `.github/scripts/publish-release.sh`, which publishes what the plugin installs. It attaches to the GitHub release of the tag the engine's binaries, `trysm-linux-amd64` and `trysm-linux-arm64`, and `checksums.txt`. Then it commits, on top of the tag and outside `main`, which is protected, the version into `plugins/trysm/.claude-plugin/plugin.json`, a marketplace source that takes the plugin from that commit, and `engine.release` with where the binaries are and their sha256; it tags that commit `trysm--vX.Y.Z` and moves the branch `stable` to it, only for the newest release. The marketplace on `main` takes the plugin from `stable`. A run again for the same tag does what is missing and changes nothing published.

To try the publication without releasing, push a tag `release-test-<n>`: the same steps run on that commit, as a prerelease, and `stable` does not move. `claude plugin marketplace add <repository>#trysm--release-test-<n>` installs it.

| Command | What it tells you |
|---------|--------------------|
| `overlay version [--fetch]` (or `--version`) | This clone's release version — what `apply` would deploy right now — plus each target's recorded deployed version. It reads the tags already in the clone and waits for no network; `--fetch` refreshes the release tags from origin first |
| `overlay update` | Read-only: the latest **published** release vs. each target's recorded status (up-to-date / behind / never deployed) |
| `overlay self-update` | Converges local `main` to the latest **published release tag** — not raw `origin/main` HEAD |

Every `overlay apply` automatically backs up each target's currently-deployed managed files before overwriting them (retains the last 3 per target, auto-pruning older ones). `overlay restore --target claude [--list] [--backup TIMESTAMP]` rolls that target back to one of them.

## Acceptance check

`.github/scripts/acceptance.sh` does, on the releases already published, what the [README](../README.md) tells a user to do: install from GitHub and uninstall; then install the release before the newest one, update, roll back and uninstall, with a local mirror standing in for GitHub so that `stable` can be moved. It counts, for each version it installs, that every skill and agent of the plugin is listed in a session, that no hook fails and that the engine is the one the version carries; and after an uninstall, that no setting, marketplace, hook or data of trysm is left. It needs no login, and `claude` cannot use SSH in it, since whoever installs may have no key. CI runs it on Linux after each release, and on a pull request that changes it or the marketplace (`.github/workflows/acceptance.yml`); `ACCEPT_REF=<branch>` takes the marketplace from that branch.

By hand, on Linux, from a clone:

```bash
.github/scripts/acceptance.sh            # the same as CI
.github/scripts/acceptance.sh --cycle    # also one define, build and close on the newest release, in a session where you log in
```

It writes only under a new temporary directory, which it removes when it passes. Where `claude` on `PATH` is a wrapper that looks under `HOME`, set `CLAUDE_BIN` to the executable itself.

## Normal update cycle (per target)

After every `gentle-ai sync` or `gentle-ai upgrade`:

```bash
# 1. Refresh upstream with new vendor files
overlay capture --from-backup ~/.gentle-ai/backups/<new-backup>/snapshot.tar.gz
# (or: overlay capture --target claude   — to pull from ~/.claude/skills/ directly)

# 2. Merge upstream into main and deploy to all targets
overlay apply

# 3. Check the approvals of the global skills the merge may have changed
overlay skills validate

# 4. Check drift at any time
overlay status
overlay status --target claude
```

If there are merge conflicts, `overlay apply` exits 1 and tells you exactly which files to resolve.

**After the merge, review the skills it changed (step 3).** A global skill's approval record binds the exact bytes of every file of the skill (`SKILL.md` and whatever sits beside it, scripts and references at any depth included) and whether each is executable by its owner, so a merge that changes, adds or removes any of those files, or sets or clears that bit (core skills included), makes `skills validate` exit 1 and report `APPROVAL_STALE` (the skill has a record that no longer matches) or `APPROVAL_MISSING` (it has none). For every global skill it reports, review the change (for example `git diff` of `skills/<id>/`), and only then run, in a terminal:

```bash
trysm skills approve --id <id> --approver <name>
```

An agent may do this for you, after reading every file of the skill, only with an approver label that starts with `agent:`, such as `trysm skills approve --id <id> --approver agent:claude`; the approve guard denies any other label (a speed bump, not a security boundary: a person may type any label). A lint-baseline skill (one of the 28 global skills that predate the lint budget) whose only hard-lint findings are its size or its description (`body-hard-budget`, `description-max`, `description-one-line`) is approved with `warning:` lines on stderr instead of being refused; any other hard finding, such as a missing front matter, refuses it like any skill. The lint baseline excuses a skill from that lint only: no skill is excused from approval. Run `skills validate` again until it exits 0. Until you do, the merged skills are deployed but not approved, and `skills validate` keeps exiting 1.

## sync-check — validating gentle-ai sync state

`sync-check` compares three things per target:

- **UPSTREAM_CHANGED**: the live file at the target differs from the upstream (vendor) baseline. This means gentle-ai updated the file but your overlay has not been re-captured/re-applied yet.
- **OVERLAY_NOT_DEPLOYED**: the repo's `main` version of the file differs from (or is missing at) the live target. This means `overlay apply` hasn't been run for this target.

```bash
overlay sync-check                    # check every target
overlay sync-check --target claude    # check only ~/.claude/skills
overlay sync-check --check-origin     # also fetch origin for a live REPO_BEHIND_ORIGIN/REPO_BEHIND_RELEASE count
```

Each target section ends with a `VERDICT` line and an `ACTION` recommendation. The VERDICT line also
reports `REPO_BEHIND_ORIGIN`, `REPO_BEHIND_RELEASE`, `RECORDED_VERSION`, and `DIGEST_MATCH` — see
[Releases](#releases):

```
VERDICT:claude:UPSTREAM_CHANGED=5 OVERLAY_NOT_DEPLOYED=0 REPO_BEHIND_ORIGIN=0 REPO_BEHIND_RELEASE=0 RECORDED_VERSION=v3.14.1 DIGEST_MATCH=no
ACTION:claude: gentle-ai sync detected: run 'overlay capture --target claude' then 'overlay apply'
```

## One-time bootstrap

> **Note:** This is only for *creating* the overlay from scratch (seeding `upstream`/`main` from a backup tarball). If you cloned the repo, the branches already exist — skip this and use [Quick start](#quick-start--clone-then-trysm-tui-from-anywhere) instead.

```bash
# Clone or copy this repo anywhere, then cd into it:
cd trysm   # the directory you cloned into
chmod +x bin/trysm
bin/trysm bootstrap
```

Bootstrap will:
1. Init the git repo
2. Extract managed files from the backup tarball onto `upstream`
3. Create `main` from `upstream`, then layer in your current customized files from `~/.claude/skills/`

## Adding a new tracked skill

1. Add a line to `overlay.manifest`:
   - `<relative-path> managed` — if it has a vendor counterpart
   - `<relative-path> custom` — if it's purely your own addition
2. If managed: run `overlay capture --from-backup <tarball>` so upstream gets the vendor copy
3. Copy your customized version into `skills/<path>` and commit on `main`
4. Run `overlay apply` to deploy to all targets (or `--target <name>` for one)

**To add an agent instead**: place the file under `agents/`, add a manifest row `agents/<NAME>.md  custom  agent`, and run `overlay apply`. The agent deploys to `~/.claude/agents` only (Claude Code); no skill path is touched.

## Role agents — one source, Claude Code

Each of the four roles (builder, sweeper, reviewer, verifier) has one source, `roles/<role>/body.md`: the core prefix every role starts with and a delta of a few lines. `engine/agentgen` holds one table of what differs between the roles (the tools, the model tier and the description of each role) and writes the file of each role from the source and the table. `overlay gadu-generate [--check]` runs it, forwarding to the engine with `OVERLAY_DIR` set to the repository root (the verb keeps the name it had when the same run also wrote the GADU operator, which these agents replaced). It writes `agents/<role>.md` (deployed to `~/.claude/agents`): `name`, `description`, `model`, `tools`.

The model of a role comes from one of three tiers. Frontier + medium is comprehension and high-complexity work: reviewer and verifier (Claude alias `opus`). Mid + medium is development and sweeps: builder and sweeper (Claude `sonnet`). The parent that launches the roles is frontier at medium effort and is not one of these files (`skills/role-chain`). Pass medium for the parent only when that spawn already accepts an effort flag; `review launch` passes `--model` and no effort flag.

`apply` deploys them through the `agent` rows of `overlay.manifest` to `~/.claude/agents`, except where the plugin is enabled, which carries them as `trysm:<role>` (tagged `custom`, like every agent file this overlay writes itself, so a `capture` never reads them back from a deployed copy).

A role with no memorycard tool in its Claude list (today the reviewer) loses the one line of the core prefix that sends a role to memorycard topics. The role file never carries a generated header: its edit surface is the source, and `gadu-generate --check` fails (locally and in the engine job of CI) when a committed file differs from what the generator writes, or a role source is missing or cannot be projected. Edit `roles/<role>/body.md` or the table in `engine/agentgen/roles.go`, then regenerate.
