---
name: memory-plan
description: "Loads the bound workflow's memory plan as instructions. Trigger: work in a repo bound to a trysm workflow, before memory reads, or after a denied one."
license: MIT
metadata:
  author: labdrian-ai
  version: "2.0"
---

# Memory plan

The memory plan says what memory a workflow may read. The engine computes it from the workflow
log; this skill only loads it. The overlay's hooks already put the same
instructions in the session and in every subagent prompt.

## Load the plan

Run:

```
trysm memory plan --instructions
```

It reads the workflow this repository is bound to and prints the instructions block. Follow every
line of it for the rest of the session. To load another workflow's plan, name it:

```
trysm memory plan --instructions --project <id> --workflow <id>
```

- If it prints that no workflow is bound, there is no plan: nothing here limits memory.
- If it exits with an error, say so in one line and do not guess a plan.

Load it again after a compaction, and whenever the workflow is narrowed (`trysm workflow
narrow`): the plan can only shrink, and the old block may name a source that is now denied.

## What the instructions mean

- **Sources.** Read memory only from the sources the block names. Claude Code's PreToolUse gate
  denies reads from sources outside the plan.
- **Store.** memorycard is the source `memorycard`. A workflow stored while the plan named it `engram`
  still loads, and its plan says `memorycard`. The plan requires no memory store: with none
  installed there is nothing to read, and the work goes on.
- **Project.** A read that names a project (`mem_search`, `mem_context`) names the one the block
  gives.
- **Goal.** Under a goal, give every record you create for it a `topic_key` that begins with
  `goal:<goal id>/`, for example `goal:g-42/architecture/auth`. A record created without the prefix
  is visible to every goal.
- **Writes.** Memory writes (`mem_save`) are not limited by the plan.

## Procedural candidates (T1/T2)

Load `skills/procedural-candidates/SKILL.md` for the operational procedure, including the required read-only `skills candidates` check before creating or updating a candidate. The normative trigger contract is section 5 of `skills/_shared/procedural-candidate-detection.md`:

- **T1**, right after a proactive `mem_save` of type `bugfix`, `pattern`, `discovery` or
  `decision`: check whether the saved occurrence makes a procedural candidate.
- **T2**, at session close, beside `mem_session`: sweep the session for candidates T1 missed.

Follow the operational skill and that section for what counts as a candidate and how it is recorded.
