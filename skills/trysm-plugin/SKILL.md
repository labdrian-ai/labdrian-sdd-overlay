---
name: trysm-plugin
description: "Trigger: trysm plugin, plugin.json, marketplace.json, plugin hooks, CLAUDE_PLUGIN_DATA, plugin validate. Package trysm as a Claude Code plugin."
license: MIT
metadata:
  author: labdrian-ai
  version: "1.0"
---

## Activation Contract

Use when a change touches how trysm ships as a Claude Code plugin: the plugin layout, `.claude-plugin/plugin.json`, `.claude-plugin/marketplace.json`, plugin hooks, the binary download, or plugin validation (trysm-launch-10, -11, -13). Do not use it for the engine's own behaviour.

## Hard Rules

- Read `references/plugin-facts.md` before writing a manifest, a hook, or a marketplace entry; check a fact it marks with a date older than the Claude Code in use against the docs it links.
- Keep every component path relative to the plugin root, starting with `./`, with forward slashes and no `..`; files outside the plugin root are not copied at install.
- Write state only under `${CLAUDE_PLUGIN_DATA}`; `${CLAUDE_PLUGIN_ROOT}` changes on every update.
- Do not set `version` by hand: `release.yml` writes it into `plugin.json` and the tag (trysm-launch-13).
- Declare `playbook@playbook` in `dependencies` and list `playbook` in the marketplace's `allowCrossMarketplaceDependenciesOn`; without the allowlist the plugin installs and then fails to load.
- Quote `${CLAUDE_PLUGIN_ROOT}` and `${CLAUDE_PLUGIN_DATA}` inside shell-form hook commands.
- The plugin ships the core only: skills, agents, the output style, and the engine with its hooks (trysm-launch-11).

## Decision Gates

| Need | Action |
|------|--------|
| A new skill, agent, or output style | Put it in the default folder (`skills/`, `agents/`, `output-styles/`); add no manifest path field |
| Work at session start | A `SessionStart` entry in `hooks/hooks.json`, under the top-level `"hooks"` key |
| The engine binary on the machine | The session-start hook downloads it into `${CLAUDE_PLUGIN_DATA}` and verifies its checksum (trysm-launch-10) |
| A command Claude runs by name | An executable in `bin/` (it goes after the user's PATH) |
| A fact this skill does not hold | Ask the `claude-code-guide` agent, then add the fact with its link and date to `references/plugin-facts.md` |

## Execution Steps

1. Read `references/plugin-facts.md`.
2. Make the change in the plugin layout it describes.
3. Run `claude plugin validate --strict` on the plugin directory, then on the marketplace root.
4. Load it for one session with `claude --plugin-dir <plugin dir>` and check the changed component works.
5. Fix every error and warning before the commit.

## Output Contract

Return the files changed, the `claude plugin validate --strict` result for the plugin and the marketplace, and what the `--plugin-dir` session showed.

## References

- `references/plugin-facts.md`: layout, manifest and marketplace fields, variables, hooks, dependencies, and commands, each with its source.
