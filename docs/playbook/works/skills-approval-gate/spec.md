# skills-approval-gate

Learned: 2026-12-10

## What and why

Today the approve guard denies every `skills approve` an agent runs, so each change to a skill stops until the owner runs the command by hand. The owner wants the agent to approve (playbook-v5-convergence-13): "quiero que lo puedas aprobar vos".

After this work an agent may approve any skill (skills-approval-gate-1), on one condition: its approver label starts with `agent:`, such as `agent:claude` (skills-approval-gate-2). The record then says who approved, and `skills validate` counts agent approvals apart from human ones.

What does not change:

- The record and its guarantee: it matches the exact files of the skill beside it. The record version stays 2; the prefix `agent:` of the label is the only mark.
- `skills approve` stays the only writer of a record: the guard still denies an agent writing `.approval.json` with a file tool, so the hard lint always runs.
- The guard stays a speed bump, not a security boundary. A human may type any label, `agent:` included; the engine cannot tell who typed.
- Existing records stay valid and count as human.

## Out of scope

- Proving who approved (signatures, keys).
- A review step before an agent approves (not chosen, skills-approval-gate-2).
- Limits by kind of skill (not chosen, skills-approval-gate-1).
- Rewriting the lint-baseline skills.

## Technology and skills

Go, the existing engine; no dependency, no new skill.

## Check

`go test ./...` passes in `engine`. With the rebuilt binary, in a Claude Code session: `labdrian skills approve --id <id> --approver agent:claude` is not denied and writes a valid record; the same command with `--approver labdrian` is denied, and the reason names the `agent:` form; a file-tool write of `.approval.json` is denied.

The change touches a guard (R20): `reviewer` reads it before delivery.

## Units

| # | Unit | Check | State |
|---|---|---|---|
| U1 | The approve guard allows a Bash `skills approve` whose `--approver` value starts with `agent:` (`--approver agent:x`, `--approver=agent:x`, quoted or not) and denies every other one; the deny reason gives the agent the form to use and still gives the human their command. File-tool writes of `.approval.json` stay denied. The README sections of the guard and of `skills approve`, and the docs tests that pin them, change in the same commit. | Guard tests: each allowed spelling passes; a human label, a missing label, and `agent:` appearing only outside the `--approver` value are denied; the existing file-tool cases still deny. Docs tests pass. | Done |
| U2 | `skills validate` prints, in its summary line, how many of the approved skills carry an agent approval (label starts with `agent:`) and how many a human one. README and its docs test in the same commit. | Tests over fixtures with both kinds of record: the two counts add up to the approved count. | Done |
| U3 | The wiki and the rules say the new gate: `docs/playbook/README.md` drops "an agent never runs `skills approve`"; `product.md` and `skills.md` are corrected where they state the human-only gate; the project's `CLAUDE.md` gains the line "An agent approves a skill with `labdrian skills approve --id <id> --approver agent:<name>`, after reading every file of the skill; do not ask (skills-approval-gate-1, -2)". | `check-wiki` passes; `grep -rn "never runs" docs/playbook/*.md` prints nothing. | Done |

Delivery: a `feat/*` branch, a pull request, a merge commit to `main` with CI green (audit-2026-11-25-3). The branch `feat/skills-approval-gate` starts from `chore/on-demand-owner-rules`, which holds this spec and is not merged yet.

## Left open

- Section 12 of `skills/_shared/procedural-candidate-detection.md` still says the approval is typed by a human and that the guard denies every agent `approve`. It was not edited: the open pull request #815 deletes the file. If #815 is closed without a merge, the section has to say what skills-approval-gate-1 and -2 say.
- Found by the review at close (2026-12-10), both reproduced against the guard and left unfixed (trysm-launch-49):
  - WARNING: an agent label with a space, `--approver "agent:claude sonnet"`, is denied, against U1's "quoted or not". `approveGuardWords` splits on white space (`engine/skills/approve_guard.go`). It fails closed, and a label without spaces passes. Fixed in U5 of trysm-cleanup.
  - SUGGESTION: `--approver agent:c --manifest "m;grep" --approver alice` is allowed, and the record says `alice`: the segment cut at the quoted `;` starts with `grep`, so the search exemption skips it before the stray `--approver` check.
- SUGGESTION, older than this work: the deny reasons tell the person to review `skills/<id>/SKILL.md`, while the record covers every file of the skill.

