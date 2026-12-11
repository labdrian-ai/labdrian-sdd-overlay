# Product

- **What:** the harness defined in the first paragraph of the root [README.md](../../README.md), which is written for who installs the plugin; [docs/reference.md](../reference.md) is the manual of every command (audit-2026-11-25-2, trysm-launch-25).
- **For whom:** developers who use Claude Code with the playbook plugin `playbook@playbook`, each working alone; trysm targets Claude Code only (audit-2026-11-25-2, trysm-launch-2, playbook-v5-convergence-2, playbook-v5-convergence-6).
- **Name and place:** trysm, a product of kadiacompany, no longer an overlay nor an improvement of gentle-ai (trysm-launch-7). Its repository is `labdrian-ai/trysm` and moves to kadiacompany later (trysm-launch-8).
- **Install:** the Claude Code plugin `trysm@trysm`, with no clone and no Go, for Linux only (trysm-launch-10, -45). It carries the skills, agents, output style and engine with its hooks; the TUI, telemetry and prespec-malandra stay out (trysm-launch-11, -17). Its hooks judge only its own agents (trysm-launch-48).
- **License:** MIT, "Copyright (c) 2026 labdrian-ai"; third-party skills keep theirs, listed in [NOTICE](../../NOTICE) (trysm-launch-5, -9).
- **Former name:** the former command and variables worked as aliases for one version and are gone (trysm-launch-3); inside a project, what exists under the former name keeps being read there (trysm-launch-21).
- **Owner:** labdrian-ai (audit-2026-11-25-2, trysm-launch-26).
- **Flow:** Evidence-Driven Development (EDD). Review results and receipts are stored in `edd/review-results/` and `edd/review-receipts/`, and a repository that still has the `odd/` folders of the same names keeps being read (edd-rename-1, -2).
- **Quality claim:** "better at creating software" means fewer defects reach `main` (peer-benchmark-1), measured by the same fixed tasks run in each system (peer-benchmark-2). Measured on 2026-12-01 against playbook and gentle-ai: no difference on seven tasks, and on the task whose prompt leaves requirements out the overlay counts 9 defects against 22 and 38 once it asks first ([report](works/peer-benchmark/report.md)). Every system also loaded the owner's global rules in those runs (the report's correction; audit-2026-12-10-4). Measured again on 2026-12-09 with nothing of the owner's: trysm as installed asks before editing in 2 of 9 cells of that task. With the rule in the plugin (2026-12-10) it asks there in 9 of 9 and counts no defect, and it also asks in 8 of 9 cells of the task meant to leave nothing out (trysm-ask-first-4; [report](works/trysm-ask-first/report.md)).
- **Asking first:** before writing code the overlay reads the repository, and when something that changes the result is still undefined it asks and waits; the rule is a line of `instructions/owner-rules.md` (peer-benchmark-32). It reaches the sessions of an installation made from a clone with `trysm apply`, and those of the plugin by a SessionStart hook that prints the line (trysm-ask-first-3).
- **Skill approvals:** an agent approves any skill under an approver label that starts with `agent:`, and `skills validate` counts agent and human approvals apart (skills-approval-gate-1, -2).
- **gentle-ai:** a vendor source, optional at the launch (trysm-launch-6, -30): only `capture`, `bootstrap` and `sync-check` need it, and `doctor` and `install-hooks` do not.

## Where decisions live

The project recorded decisions before the playbook; they stay where they are, and this wiki cites them.

- Roadmap written before the playbook: [openspec/decisions/standalone-platform-roadmap.md](../../openspec/decisions/standalone-platform-roadmap.md), history; what it left open is in [README.md](README.md), "Open work" (audit-2026-12-10-5).
- Works, each with a `spec.md` and a `decisions.md` of the owner's words: [works/](works/) (playbook-v5-convergence-5).
- Feature documents written before the playbook, each with an append-only log of decisions: [odd/tasks/](../../odd/tasks/), history that is no longer extended and keeps its path (edd-rename-3).
- Accepted architecture decisions: `docs/architecture/adr-*.md`, and the target architecture in [hexagonal-target.md](../architecture/hexagonal-target.md).
- Role design, written before the roles were cut to builder, sweeper, reviewer and verifier (playbook-v5-convergence-8): [per-role-design-v3.md](../architecture/role-design/per-role-design-v3.md).
- Specs, archived changes and `config.yaml` of the earlier method: [openspec/](../../openspec/), history. The playbook defines, closes and audits work (audit-2026-12-10-5).

New decisions of the playbook go in `docs/playbook/works/<work>/decisions.md`.
