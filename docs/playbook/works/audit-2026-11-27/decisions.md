# Decisions of the audit of 2026-11-27

| ID | Date | Decision | Who decided | Their words |
|---|---|---|---|---|
| audit-2026-11-27-1 | 2026-11-27 | In `skills.md`, `release` is listed as a playbook skill available but not used here, because `Versioning:` is "never" and `release.yml` is the single writer of versions. | labdrian | "skills.md aclara que no se usa (Recomendado)" |
| audit-2026-11-27-2 | 2026-11-27 | Replaces audit-2026-11-25-6. Memorycard keeps sessions, learnings and cross-project memory; decisions and open work live in the wiki and its works (`docs/playbook/works/`); `odd/tasks/` is history. Written as a line in the project's `CLAUDE.md`. | labdrian | "Sí, reemplazarla (Recomendado)" |
| audit-2026-11-27-3 | 2026-11-27 | The Technology table of `technology.md` lists the dependencies of longterm-mem (sqlite, MCP go-sdk, go-toml) and the CI tools (staticcheck, deadcode, shellcheck), each with its version and its reason Open. | labdrian | "Agregar filas (Recomendado)" |
| audit-2026-11-27-4 | 2026-11-27 | Delete the untracked `.pi/` directory (Pi is retired, playbook-v5-convergence-6); `.agents/skills/archify`, which `.claude/skills/archify` links to, stays. | labdrian | "Borrarlo (Recomendado)" |
| audit-2026-11-27-5 | 2026-11-27 | Leave the default instance `~/.claude` as it is, with its `"agent": "foreman"`, `outputStyle` and six retired agents: it is the user's level and may still be in use. `labdrian uninstall-hooks` removes the keys when the owner asks. | labdrian | "Dejarlo y registrarlo (Recomendado)" |
| audit-2026-11-27-6 | 2026-11-27 | Move the lines `Build mode: main` and the `adhd-output` instruction from the deployed block of `~/.claude/CLAUDE.md` into `instructions/owner-rules.md`, so `labdrian apply` keeps them. | labdrian | "Pasarlas a la fuente (Recomendado)" |
| audit-2026-11-27-7 | 2026-11-27 | Keep the instruction of `~/.claude/CLAUDE.md` to follow the `adhd-output` skill as it is, though its file lives under `~/.config/opencode`. | labdrian | "Dejarlo (Recomendado)" |
| audit-2026-11-27-8 | 2026-11-27 | Remove the allow rule `Bash(opencode *)` from the project's `.claude/settings.local.json`; the ODD mirror line of `shared/memorycard.md` stays, as it is the user's level. | labdrian | "Quitar la regla (Recomendado)" |
| audit-2026-11-27-9 | 2026-11-27 | Keep the plugin skills `playbook:presets` and `playbook:release` listed, though `/skill-doctor` reports them as never used (about 130 tokens per turn). | labdrian | "Dejarlas (Recomendado)" |
