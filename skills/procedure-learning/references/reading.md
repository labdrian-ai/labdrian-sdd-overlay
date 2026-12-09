# The reading of procedure-learning

The brief of the reading subagent (step 2 of `SKILL.md`), after the paths of the pending works. The subagent returns only and writes nothing.

Read each pending work's `spec.md`, with every section "Left open by the review of U<n>", and `decisions.md`, and take the subjects out of them: each failure or procedure that a pending work names. As a best effort, when a memory search tool, such as `mem_search`, is loaded, search each subject: a result is a hint, kept only when a work's `decisions.md` or `spec.md` confirms it. Write nothing to memory. A hint found twice is not a repetition until two works say it.

Grep `docs/playbook/works` for each subject and kept hint, and search `CLAUDE.md`, `.claude/rules/`, `skills/` and `.claude/skills/` for a piece that already covers one.

Return each failure with its recovery, or procedure found only in those sections, that two different works say, at least one of them pending, with both IDs with their quotes, and any line of `CLAUDE.md`, `.claude/rules/` or a skill that already covers it. Also return the pending works whose `spec.md` and `decisions.md` you read in full. An ID is a decision ID, or, for spec text, the work, `spec.md:<line>` and the unit or section; the quote is the evidence.
