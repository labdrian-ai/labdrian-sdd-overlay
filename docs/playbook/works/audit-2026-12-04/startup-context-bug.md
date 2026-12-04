# Bug note for the playbook plugin: `startup-context.sh` ignores `CLAUDE_CONFIG_DIR`

Found by the audit of 2026-12-04 in this repository (skills-approval-gate-6). For the plugin's owner; nothing here changes the plugin.

## What happens

`scripts/startup-context.sh` of `playbook@playbook` (5.7.0, at `~/.local/share/playbook/plugins/playbook/`) builds every user-level path from `home=${HOME:?}` (line 28):

- line 59: `"$home/.claude/settings.json"`
- line 113: `claude_file "$home/.claude/CLAUDE.md" user 0`
- line 116: `"$home/.claude/rules:user"`
- line 139: `memdir=$home/.claude/projects/$folder/memory`
- line 165: `"$home/.claude/output-styles"`
- line 290: `"$home/.claude/plugins/installed_plugins.json"`
- lines 299, 300, 303: `"$home/.claude/skills"`, `"$home/.claude/skills/synced"`, `"$home/.claude/agents"`

A session started with `CLAUDE_CONFIG_DIR=/home/labdrian/.claude-instances/playbook` loads the user level from that directory instead. The table therefore lists `~/.claude/CLAUDE.md` (58 lines), `MEMORY.md` (46 lines, 7973 bytes), 42 user skills and 11 user agents, none of which `/context` shows as loaded. It also misses what the instance does load: `/context` lists `~/.claude-instances/playbook/CLAUDE.md` and the file it imports, `~/.claude-instances/shared/memorycard.md`.

A second, smaller miscount: `tally` (lines 262-264) runs `find "$td" -name SKILL.md -type f` without `-L`. A project skill that is a symlinked directory, such as `.claude/skills/archify -> ../../.agents/skills/archify`, is counted as 0 while `/context` lists it (`archify | Project | ~220`).

## Proposed fix

- Line 28: add `cfg=${CLAUDE_CONFIG_DIR:-$home/.claude}` and use `$cfg` instead of `$home/.claude` in the lines above.
- Lines 262-264: `find -L "$td" ...`, as line 120 already does for rules.
- Test: run the script with `CLAUDE_CONFIG_DIR` set to a fixture directory and check that the user rows read from it.
