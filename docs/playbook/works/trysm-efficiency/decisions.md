# Decisions of trysm-efficiency

| ID | Date | Decision | Who decided | Their words |
|---|---|---|---|---|
| trysm-efficiency-1 | 2026-11-27 | The work measures first and cuts after: unit 1 is a baseline, and the later units attack only what the baseline shows. | labdrian | "Medir primero, luego recortar (Recomendado)" |
| trysm-efficiency-2 | 2026-11-27 | The baseline has three measures: tokens and wall time per session, latency of the hooks and verbs of `labdrian`, and the size of what enters the agent's context (hook and verb output, files loaded at session start). | labdrian | "Tokens y tiempo por sesión (Recomendado), Latencia de hooks (Recomendado), Tamaño de lo que entra al contexto" |
| trysm-efficiency-3 | 2026-11-27 | The baseline tool is a new read-only Go module under `tools/`, not deployed by `labdrian apply` and not a verb of `labdrian`. | labdrian | "Módulo nuevo en `tools/` (Recomendado)" |
| trysm-efficiency-4 | 2026-11-27 | Four families of cuts are candidates after the baseline: output budget with recovery hints, tests selected by change, Explore on haiku with the model chosen at session start, and guards with a shrinking baseline plus an unknowns ledger. A cut outside them is out of the work. | labdrian | "Presupuesto de salida y errores con pista (Recomendado), Tests seleccionados por cambio (Recomendado), Explore en haiku y modelo al inicio, Guardas con baseline y ledger de incógnitas" |
| trysm-efficiency-5 | 2026-11-27 | The spec of trysm-efficiency, units U1 to U3 defined and U4 onward defined after the baseline, is accepted. The first unit is U1. | labdrian | "Acepto (Recomendado)" |
