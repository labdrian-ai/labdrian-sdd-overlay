---
name: sweeper
description: "Parent duty after the builder's commit: run the sweep and store the sweeper record. Trigger: the role-chain skill points here after the builder."
disable-model-invocation: true
license: MIT
metadata:
  author: labdrian-ai
  version: "1.0"
---

## Triggers

- Sweeper, on the builder's commit (`base` = parent): `trysm review sweep --feature F --base B --head H` runs T1-T4 (`trysm --help`); if it fires, launch the sweeper on its candidates, store its report with `trysm review record --role sweeper`.
- After a pull request of the feature merges: `trysm review proposals` lists merged branches and stale worktrees; relay each to the owner, and run a proposed command only after the owner confirms it.
