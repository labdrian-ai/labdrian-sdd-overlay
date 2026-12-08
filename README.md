# trysm

A harness for software engineering with Claude Code. One person drives a goal from the idea to a merged, reviewed change; role agents do the work, a work's spec holds the requirements, and hooks enforce the rules mechanically instead of trusting a prompt.

## What you get

- **Role agents with one job each.** Four execution roles (builder, sweeper, reviewer, verifier) come from one source, `roles/<role>/body.md`. The main session defines the work; the builder implements one unit of an accepted spec; the reviewer and the verifier check. See [How work flows](#how-work-flows).
- **Plans in works.** Every substantial change lives in `docs/playbook/works/<work>/`: a `spec.md` with its units and a `decisions.md` with the owner's words.
- **A review for each commit.** `trysm review bind`, `record`, `exempt` and `check` review each commit on its own and store every result under `odd/review-results/`, and a Stop hook asks for the next commit no review covers. A commit's `Risk:` line decides whether a second, blind reviewer and an independent verifier run.
- **Mechanical guards in hooks.** The builder guard denies a builder launch that cites no unit of a work spec; gate-task injects the minimalism, OO-quality and anti-generic-design contracts into the agents that write code; the approve guard lets an agent approve a skill only under an `agent:` approver label, so the record says who approved.

## Install

You need Claude Code on Linux (amd64 or arm64). trysm is a Claude Code plugin that depends on the playbook plugin (`playbook@playbook`).

```bash
claude plugin marketplace add andresfrei/playbook   # where the dependency is
claude plugin marketplace add labdrian-ai/trysm
claude plugin install trysm@trysm                   # installs playbook too
```

Without the playbook marketplace trysm installs but does not load.

These commands work once the repository takes the name `labdrian-ai/trysm`, the last step of the launch. Until then, run trysm from a clone: [docs/development.md](docs/development.md).

The first session after an install or an update downloads the engine, which the hooks run, for your machine's architecture and checks its sha256.

To update:

```bash
claude plugin update trysm@trysm      # applies in the next session, or after /reload-plugins
```

To remove it:

```bash
claude plugin uninstall trysm --prune        # and the playbook it installed
claude plugin marketplace remove trysm
claude plugin marketplace remove playbook    # only if you added it for trysm: it removes playbook
```

The `.atl/` folder with the skill registry stays in each project you used it in; delete it by hand. Claude Code keeps its cached copy of the plugin until its own cleanup.

To go back to an earlier release, such as v4.0.0, add the marketplace at its tag. It stays on that release until you add `labdrian-ai/trysm` again the same way.

```bash
claude plugin uninstall trysm
claude plugin marketplace remove trysm
claude plugin marketplace add labdrian-ai/trysm#trysm--v4.0.0
claude plugin install trysm@trysm
```

The plugin brings an output style that stays off until you pick it: run `/output-style` and choose `trysm:trysm`.

## Use it

Define a change with the playbook skill `/playbook:define`, build it, and close it with `/playbook:close`. A risky unit goes through the role chain below, which you turn on with the line `Build mode: builder` in `~/.claude/CLAUDE.md` or in `CLAUDE.local.md`.

## How work flows

A risky unit of an accepted spec runs through the role chain (`skills/role-chain/SKILL.md`), the `builder` build mode:

```
builder → [sweeper] → reviewer → verifier
```

1. **Builder** implements one unit test-first (RED, GREEN, refactor) from a brief, commits it with a `Risk:` line, and records its evidence. The main session verifies it with the tests and the diff.
2. **Sweeper** (optional) removes what the commit left dead: removed names still mentioned, new analyzer findings, untracked files.
3. **Reviewer** reads one commit in a detached worktree (`trysm review bind`) and returns findings as JSON, which `trysm review record` stores. A commit whose `Risk:` line names a high-risk item gets a second, blind reviewer on another model and an independent **verifier** that reproduces the checks in a scratch copy. Docs-only commits are exempted with `trysm review exempt`, and `trysm review check` says whether every commit of a branch is covered. A reviewer may send the work back to the builder (rework).
4. **Verifier** checks the approved change against its spec and ends the chain; push, pull request and merge stay the owner's decisions.

Every finding is resolved: a warning is fixed before delivery, a suggestion is carried to the next batch, and a fix that needs design goes back to the owner.

## More

- [docs/reference.md](docs/reference.md): every command and hook.
- [docs/development.md](docs/development.md): run trysm from a clone, its TUI, the vendor overlay, releases and the update cycle.

## License

trysm is released under the MIT license ([LICENSE](LICENSE)). Some skills keep the license they came with or come from third parties; [NOTICE](NOTICE) lists each one.
