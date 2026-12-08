# Claude Code plugin facts for trysm

Read on 2026-12-04 from the pages below, with Claude Code 2.1.337. Check a fact against its page when the installed Claude Code is newer and the fact matters to the change.

- Plugins: https://code.claude.com/docs/en/plugins
- Reference: https://code.claude.com/docs/en/plugins-reference
- Marketplaces: https://code.claude.com/docs/en/plugin-marketplaces
- Dependencies: https://code.claude.com/docs/en/plugins/dependencies
- Loading and versions: https://code.claude.com/docs/en/plugins/loading

## Layout

- The manifest is `.claude-plugin/plugin.json`; every other component sits at the plugin root, not inside `.claude-plugin/`.
- Default folders: `skills/<name>/SKILL.md`, `agents/`, `commands/`, `hooks/hooks.json`, `output-styles/`, `bin/`, `.mcp.json`.
- A `CLAUDE.md` at the plugin root is not loaded; `claude plugin validate` warns about it.
- The manifest fields `agents`, `commands`, `outputStyles` replace the default scan; `skills` adds to it; `hooks` and `mcpServers` merge with the default files.

## plugin.json

- Required: `name`, kebab-case. Validation warns without `version`, `description`, or `author` (`author.name` required in the object).
- Optional: `displayName`, `homepage`, `repository`, `license` (SPDX), `keywords`, `dependencies`, `userConfig`, `engines`, such as `{ "claude-code": ">=2.1.400" }`, read by Claude Code 2.1.323 and later.
- A `version` pins users: they stay on the cached copy until the string changes. Without it, a `github` or `url` source uses the commit SHA shortened to 12 characters. The manifest `version` wins over the marketplace entry's.

## Variables

| Variable | Value |
|---|---|
| `${CLAUDE_PLUGIN_ROOT}` | `~/.claude/plugins/cache/<marketplace>/<plugin>/<version>/`; changes on every update |
| `${CLAUDE_PLUGIN_DATA}` | `~/.claude/plugins/data/<id>/` (`trysm@trysm` gives `trysm-trysm`); kept across updates, deleted on the last uninstall unless `--keep-data` |
| `${CLAUDE_PROJECT_DIR}` | The project root |

- They resolve in hook `command` and `args`, MCP and LSP `command`, `args`, `env`, and in skill, agent and command bodies; hook processes also get them in their environment.
- They are not in the environment of commands Claude runs with the Bash tool.

## Hooks

- `hooks/hooks.json` wraps the event map in a top-level `"hooks"` key; a file with only the event map fails to load.
- Shell-form commands quote the path: `"command": "sh \"${CLAUDE_PLUGIN_ROOT}/hooks/session-start.sh\""`. Exec form uses `args`.
- The docs' SessionStart pattern installs into the data folder only when the shipped copy changed: `diff -q "${CLAUDE_PLUGIN_ROOT}/package.json" "${CLAUDE_PLUGIN_DATA}/package.json" || (... install ...)`. The engine binary follows it: the hook downloads when the installed binary does not have the sha256 that `.claude-plugin/engine.release`, which each release writes, names for the machine.
- Hooks, MCP and LSP servers keep the old path after an update until `/reload-plugins`.

## bin/

- Executables in `bin/` go on the Bash tool's PATH while the plugin is enabled, after the user's own entries. `chmod +x` them.
- claude.ai and Cowork do not install a plugin with a top-level `bin/`.

## Dependencies

- In `plugin.json`: `"dependencies": ["playbook@playbook"]`, or `{ "name": "playbook", "marketplace": "playbook", "version": "^5.7.0" }`. A version range resolves against git tags named `<plugin>--v<version>`.
- A dependency on another marketplace needs that marketplace's name in `allowCrossMarketplaceDependenciesOn` of the root `marketplace.json` of the marketplace that hosts the plugin. Without it, a dependency declared in `plugin.json` lets the install finish and the plugin then fails to load.

## marketplace.json

- Location: `.claude-plugin/marketplace.json` at the marketplace root; relative sources resolve from the root.
- Required: `name`, `owner.name`, `plugins[]`, each with `name` and `source`. The entry name must equal the manifest name.
- `source` for a plugin in the same commit as the marketplace: `"./plugins/trysm"` (starts with `./`, no `..`), as in a release commit; the marketplace on `main` uses `git-subdir` (see "This repository's release"). Other forms: `github`, `url`, `git-subdir`, `npm`, `archive`.
- `strict` (default `true`): entry fields add to `plugin.json`; with `strict: false`, a component field in both fails with `conflicting manifests`.

## Commands

| Command | Use |
|---|---|
| `claude plugin validate <path> [--strict] [--json]` | Exit 0 passed, 1 failed (or warnings under `--strict`), 2 error; runs on a plugin or a marketplace root |
| `claude --plugin-dir <dir>` | Load a plugin for one session without installing; repeatable |
| `claude plugin marketplace add <owner/repo or path>` | Add a marketplace |
| `claude plugin install <name>@<marketplace>` | Install, user scope by default |
| `claude plugin update <name>@<marketplace>` | Update; applies next session or after `/reload-plugins` |
| `claude plugin uninstall <name> [--keep-data]` | Uninstall |

## This repository

Read or run on 2026-12-07 with Claude Code 2.1.337.

- The plugin root is `plugins/trysm/`, written by `engine/plugingen` (trysm-launch-33); the marketplace root is the repository root.
- A plugin output style with `force-for-plugin: true` overrides the user's `outputStyle` while the plugin is enabled (https://code.claude.com/docs/en/output-styles); trysm ships without it (trysm-launch-34), so it is picked as `trysm:trysm`.
- A plugin's agents and skills are listed as `trysm:<name>`, beside the playbook's `playbook:builder` and `playbook:reviewer` (seen in the `init` message of `claude -p --plugin-dir`).
- With the playbook marketplace not added, `claude plugin install trysm@trysm` succeeds with a warning and the plugin fails to load; with `andresfrei/playbook` added first, the install brings the dependency.
- With `--plugin-dir` there is no data folder beside the plugin, so `bin/trysm` says the engine is missing.

## Versions, update and rollback

Read on 2026-12-07 (https://code.claude.com/docs/en/plugins/loading, https://code.claude.com/docs/en/plugins/cli-reference) and run with Claude Code 2.1.337 on a repository served over local HTTP.

- The version that detects an update is the manifest's `version`; new commits with the same version do not reach users.
- `claude plugin marketplace add <repo>#<ref>` pins the marketplace to a branch or tag, and a relative source follows it. No documented flag installs a given version of a plugin, so a rollback uninstalls, removes the marketplace and adds it at an earlier tag.
- `claude plugin update` alone brings a new version of a `git-subdir` source; no `marketplace update` is needed first.
- A marketplace may take its own plugin by `git-subdir` from another branch of the same repository. Write its `url` as `https://`: `owner/repo` is cloned over SSH and fails for whoever has no key at GitHub (seen 2026-12-08, Claude Code 2.1.337 and 2.1.339; `ssh` reads the account's keys whatever `HOME` says, so try it with `GIT_SSH_COMMAND=false`).
- The hooks of one event run at the same time, so a SessionStart hook cannot count on what another one installs (https://code.claude.com/docs/en/hooks); exit 2 shows its stderr to the user.

## This repository's release

`main` is protected, so a release is a commit on top of its tag, tagged `trysm--vX.Y.Z`, that the branch `stable` follows (trysm-launch-37): `.github/scripts/publish-release.sh` makes it with `engine plugin-release`. The marketplace on `main` takes the plugin from `stable`; do not make its source relative. A tag `release-test-<n>` tries the whole publication and moves no branch.

## Gotchas

- Marketplace plugins are copied into the cache; a script that reads `../` outside the plugin root finds nothing.
- A symlink that leads outside the plugin is rejected, except between plugins of one marketplace.
- Paths with a backslash are rejected on macOS and Linux.
