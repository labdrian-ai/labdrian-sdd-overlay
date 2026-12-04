# U8: what the sources hold (2026-11-28)

Read with `gh api` on the public trees of `morluto/rea` and `andresfrei/playbook`.

## Guards with a baseline that only shrinks: found in rea

- `scripts/verify/counted-baseline.mjs` compares the per-file count of a finding with a recorded count. A file may not exceed its count (`grown` fails). A count below the record is `stale`. With `--shrink-baselines` the record is lowered and a zero entry is dropped, never raised.
- One JSON file per guard in `scripts/verify/baselines/` (nine today), sorted by path; the guard rejects a file in any other form, so a hand edit cannot raise a count unnoticed.
- `scripts/lib/module-layers.baseline.json` does the same for import layers (a "layer baseline ratchet" test pins it).
- The overlay has no such file. Its guards are zero-tolerance: `staticcheck` and `deadcode -test` fail on any line. A baseline pays off only for a check that has existing offenders to allow. Counts today (`git grep`, 2026-11-28): 304 `t.Skip`, 3 `TODO|FIXME`, 1 `//nolint`, 0 `lint:ignore`.

## Ledger of unknowns with a revision: not a process tool

- In rea, `record_unknown`, `update_unknown`, `list_unknowns` and `verify_unknown_resolution` are MCP tools of its reverse-engineering product: an unknown is a fact about an analysed artifact, with evidence. It is not a ledger of what a work does not know.
- `andresfrei/playbook` holds nothing about baselines, ledgers or unknowns (no match in its tree or code search).
- The overlay already keeps open questions as `Open` statements in `decisions.md` and "Open work" in the wiki (R6). A second ledger would duplicate them.

## Verdict

The baseline half exists and can be built. The ledger half is not in the sources as a process tool: nothing to build.
