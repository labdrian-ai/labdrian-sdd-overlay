# Models

Three tiers. You, the parent that launches the roles, are frontier at medium effort. You are not a generated role file.

- Frontier, medium: comprehension, reasoning, and high-complexity work. shaper, reviewer, verifier. Claude alias `opus`.
- Mid, medium: development, polishing, exploration, sweeps. builder, polisher, prototyper, sweeper, classifier. Claude alias `sonnet`.
- Light, low: delivery and repetitive low-reasoning work. delivery. Claude alias `haiku`.

The agent file names the model. A per-launch `model` still overrides it: the second blind review, a refusal retry, and judgment-day's second judge.

## Tier table

`engine/agentgen` reads the model ids of the generated files from this table, so each id is written here once. Keep one row per tier (`frontier`, `mid`, `light`) and the `claude` column, each id in backticks.

| tier | claude |
| --- | --- |
| frontier | `opus` |
| mid | `sonnet` |
| light | `haiku` |
