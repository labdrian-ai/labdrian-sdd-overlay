# Product

- **What:** the harness defined in the first paragraph of the root [README.md](../../README.md), which is written for who installs the plugin; [docs/reference.md](../reference.md) is the manual of every command (audit-2026-11-25-2, trysm-launch-25).
- **For whom:** one developer who works through Claude Code with the playbook plugin `playbook@playbook`; the overlay targets Claude Code only (audit-2026-11-25-2, playbook-v5-convergence-2, playbook-v5-convergence-6).
- **Owner:** labdrian-ai (audit-2026-11-25-2, trysm-launch-26).
- **Flow:** Evidence-Driven Development (EDD). Review results and receipts are stored in `edd/review-results/` and `edd/review-receipts/`, and a repository that still has the `odd/` folders of the same names keeps being read (edd-rename-1, -2).
- **Quality claim:** "better at creating software" means fewer defects reach `main` (peer-benchmark-1), measured by the same fixed tasks run in each system (peer-benchmark-2). Measured on 2026-12-01 against playbook and gentle-ai: no difference on seven tasks, and on the task whose prompt leaves requirements out the overlay counts 9 defects against 22 and 38 once it asks first ([report](works/peer-benchmark/report.md)).
- **Asking first:** before writing code the overlay reads the repository, and when something that changes the result is still undefined it asks and waits; the rule is a line of `instructions/owner-rules.md` (peer-benchmark-32).
- **gentle-ai:** a vendor source, optional at the launch (trysm-launch-6, -30): only `capture`, `bootstrap` and `sync-check` need it, and `doctor` and `install-hooks` do not.

## Where decisions live

The project recorded decisions before the playbook; they stay where they are, and this wiki cites them.

- Active roadmap: [openspec/decisions/standalone-platform-roadmap.md](../../openspec/decisions/standalone-platform-roadmap.md).
- Works, each with a `spec.md` and a `decisions.md` of the owner's words: [works/](works/) (playbook-v5-convergence-5).
- Feature documents written before the playbook, each with an append-only log of decisions: [odd/tasks/](../../odd/tasks/), history that is no longer extended and keeps its path (edd-rename-3).
- Accepted architecture decisions: `docs/architecture/adr-*.md`, and the target architecture in [hexagonal-target.md](../architecture/hexagonal-target.md).
- Role design, written before the roles were cut to builder, sweeper, reviewer and verifier (playbook-v5-convergence-8): [per-role-design-v3.md](../architecture/role-design/per-role-design-v3.md).
- Specs and archived changes of the earlier method: [openspec/](../../openspec/).

New decisions of the playbook go in `docs/playbook/works/<work>/decisions.md`.
