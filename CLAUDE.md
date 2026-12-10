# labdrian-sdd-overlay

- Memory split (audit-2026-11-27-2): memorycard holds sessions, learnings, and memory across projects; decisions and open work live in `docs/playbook/` and the works of `docs/playbook/works/` (`odd/tasks/` is history), never only in memorycard.
- A change to the behaviour of a `trysm` verb or hook updates its section of `docs/reference.md`, and the docs test that pins it, in the same commit (trysm-launch-25).
- The check of a unit names what is counted and when, such as "questions before the first edit", so its result needs no second reading (peer-benchmark-35).
- Do not ask before copying the owner's `.credentials.json` (mode 600) into a home under `~/peer-benchmark/home/` when its login expired (peer-benchmark-11, -21).
- A work that claims an improvement measures first: its first unit is a baseline or a benchmark, and later units build only what the numbers justify; do not ask (peer-benchmark-4, trysm-efficiency-1).
- An owner rule is written in `instructions/owner-rules.md` and reaches `~/.claude/CLAUDE.md` through `trysm apply`, never by hand inside the deployed block (audit-2026-11-27-6, audit-2026-12-01-4).
- An agent approves a skill with `trysm skills approve --id <id> --approver agent:<name>`, after reading every file of the skill; do not ask (skills-approval-gate-1, -2).
- Every commit ends with a `Risk:` trailer (`Risk: none` or its risk items): the required check "Merge Lands A Reviewed Tree" (`review anchor --merge HEAD`) rejects a chain with a commit that lacks it (skills-approval-gate-15).
- A check of what a user installs or runs uses a `PATH` and a `HOME` of its own, with `GIT_SSH_COMMAND=false`: ssh reads the account's keys whatever `HOME` says (trysm-launch-50).
- When a unit's review leaves no CRITICAL, do not ask: record the unfixed warnings in the work's `spec.md`, push the branch and open the pull request; ask only for the merge (trysm-launch-49).
- A unit that changes a rule searches the whole tree for the old wording, not only the wiki, leaving out the history in `odd/`, `edd/`, `docs/playbook/works/`, `openspec/changes/archive/`, `docs/architecture/adr-*` and `CHANGELOG.md`; its check names that search (skills-approval-gate-16, playbook-v5-convergence-17, trysm-launch-24).
- In a rename, what is new takes the new name and the old one is still read wherever an installation or a repository may hold it; do not ask, except for how long it is read (edd-rename-2, -4, trysm-launch-3, -21).
- When a wiki page states a fact that the code or the installation shows to be false, such as a count, a name, a version or what ships, correct the page and do not ask; ask when the page states a behaviour the product promises (audit-2026-12-01-1, -3, skills-approval-gate-4).
- In an audit, hide from this project a claude.ai synced skill that `/skill-doctor` reports as loaded but never used (`user-invocable-only` in `.claude/settings.local.json`); do not ask (audit-2026-11-25-12, audit-2026-12-01-7, skills-approval-gate-7).
- An audit keeps in a `CLAUDE.md` a line that applies only sometimes, while the file is under 200 lines; do not ask (audit-2026-12-01-6, skills-approval-gate-9, -10, audit-2026-12-10-10).
- An audit leaves as it is an installed copy at the user's level that is behind its source, records it, and does not ask; a user-level text that a session loads and that contradicts a current rule is still asked (audit-2026-11-27-5, skills-approval-gate-13, audit-2026-12-10-8).
- An audit leaves an MCP server or connector that needs authentication as it is; do not ask (audit-2026-11-25-8, skills-approval-gate-14).
- A skill the product ships may be stricter than this repository's rules: the strict default is for who installs it, and here the project's rule wins; an audit leaves it and does not ask (skills-approval-gate-12, audit-2026-12-10-9).
