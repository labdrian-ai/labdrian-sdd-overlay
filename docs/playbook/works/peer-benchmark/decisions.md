# Decisions of peer-benchmark

| ID | Date | Decision | Who decided | Their words |
|---|---|---|---|---|
| peer-benchmark-1 | 2026-11-29 | "Better at creating software" means quality: fewer defects reach `main`. Speed and cost are not the claim. | labdrian | "Calidad: menos defectos llegan a main (Recommended)" |
| peer-benchmark-2 | 2026-11-29 | Quality is measured by running the same fixed tasks in each system, in a test repository, with one Claude Code configuration per system. | labdrian | "Mismas tareas en un repo de prueba (Recommended)" |
| peer-benchmark-3 | 2026-11-29 | A defect is counted by hidden acceptance tests written before the runs (a failing test is a defect), plus a blind review by another model for what the tests do not cover. | labdrian | "Tests ocultos escritos antes, más una revisión ciega (Recommended)" |
| peer-benchmark-4 | 2026-11-29 | The work measures first and builds improvements only where the numbers justify them; the owner chooses which become units, after the report. | labdrian | "Medir primero, arreglar solo lo que el número justifique (Recommended)" |
| peer-benchmark-5 | 2026-11-29 | The test repository is in Go. The report states that the choice favours the overlay's Go skills. | labdrian | "Go (Recommended)" |
| peer-benchmark-6 | 2026-11-29 | The systems compared are labdrian-overlay and the latest published version of playbook and of gentle-ai, with the versions pinned in the report. | labdrian | "La última publicada de cada uno, fijada en el informe (Recommended)" and, on gentle-ai, "la de gentle tambien la ultima" |
| peer-benchmark-7 | 2026-11-29 | 6 tasks, 3 runs per task and system: 54 runs. | labdrian | "6 tareas, 3 corridas por sistema: 54 en total (Recommended)" |
| peer-benchmark-8 | 2026-11-29 | The spec of peer-benchmark, units U1 to U5 defined and U6 defined after the report, is accepted. The first unit is U1. | labdrian | "Acepto (Recommended)" |
| peer-benchmark-9 | 2026-11-29 | The test repository lives in `~/peer-benchmark/repo` and everything the systems must never see (prompts' acceptance tests, reference solutions, answers) in `~/peer-benchmark/hidden`, both outside this repository. | labdrian | "~/peer-benchmark/{repo,hidden} (Recommended)" |
| peer-benchmark-10 | 2026-11-30 | U2 may reach the network for public downloads only: `github.com` (playbook, gentle-ai release) and the Go module proxy, with no credentials, no GitHub session and no SSH agent. If anything asks for a login, the work stops and asks (R24). | labdrian | "Sí, público sin credenciales (Recommended)" |
| peer-benchmark-11 | 2026-11-30 | The three isolated configurations use the owner's Claude credentials, copied as `.credentials.json` (mode 600) into each configuration's home on this machine. | labdrian | "Copiar .credentials.json (Recommended)" |
| peer-benchmark-12 | 2026-11-30 | Every system runs on the three models `claude-opus-5-5`, `claude-sonnet-5-5` and `claude-haiku-5-5`: 6 tasks x 3 systems x 3 models x 3 runs = 162 runs. Replaces the count of peer-benchmark-7 and closes the model question. | labdrian | "todos en opus sonnet y haiku" |
| peer-benchmark-13 | 2026-11-30 | The overlay runs alone, without the playbook plugin. | labdrian | "el overlay deberia ir solo" |
| peer-benchmark-14 | 2026-11-30 | The script of answers to a system's questions is written by Claude, from the fixed answers of each task. | labdrian | "el script de respuestas lo tenes que elaborar vos" |
| peer-benchmark-15 | 2026-11-30 | A run permits edits and a fixed list of shell commands (go, gofmt, git, grep, rg, sed, cat, ls and similar); permissions are never bypassed. A command outside the list that stops a system counts against that system. | labdrian | "Allowlist de comandos (Recommended)" |
