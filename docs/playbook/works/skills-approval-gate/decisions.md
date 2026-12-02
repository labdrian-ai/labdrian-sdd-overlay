# Decisions of skills-approval-gate

| ID | Date | Decision | Who decided | Their words |
|---|---|---|---|---|
| skills-approval-gate-1 | 2026-12-02 | An agent may approve any skill with `skills approve`: new or changed, global or project-scoped, with or without executable files. Offered and not chosen: only re-approving a skill a human approved before, only skills without executables, only project-scoped skills. | labdrian | "Todas" |
| skills-approval-gate-2 | 2026-12-02 | The only condition on an agent is to identify itself: the approve guard lets `skills approve` pass when the approver label starts with `agent:`, so a record tells an agent's approval from a human's, and `skills validate` counts them apart. Offered and not chosen: also a `reviewer` read before each approval; removing the guard with no label. | labdrian | "Solo identificarse (Recommended)" |
| skills-approval-gate-3 | 2026-12-02 | The spec is accepted: three units (the guard, the counts of `skills validate`, the wiki and the delegation line), built on `feat/skills-approval-gate`, which starts from `chore/on-demand-owner-rules`. Offered and not chosen: starting the branch from `main`. | labdrian | "Aceptar (Recommended)" |
