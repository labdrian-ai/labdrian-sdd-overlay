# Models

Three tiers. You, the main session that launches the roles, are frontier at medium effort. You are not a generated role file.

- Frontier, medium: comprehension, reasoning, and high-complexity work. reviewer, verifier. Claude alias `opus`.
- Mid, medium: development and sweeps. builder, sweeper. Claude alias `sonnet`.
- Light, low: repetitive low-reasoning work. No role uses it today. Claude alias `haiku`.

The agent file names the model. A per-launch `model` still overrides it: the second blind review, a refusal retry, and judgment-day's second judge.

## Tier table

`trysm gadu-generate` reads the model ids of the generated agent files from this table, so each id is written here once. Keep one row per tier (`frontier`, `mid`, `light`) and the `claude` column, each id in backticks.

| tier | claude |
| --- | --- |
| frontier | `opus` |
| mid | `sonnet` |
| light | `haiku` |
