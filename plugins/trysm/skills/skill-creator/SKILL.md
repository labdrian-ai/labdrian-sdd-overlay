---
name: skill-creator
description: "Trigger: new skills, agent instructions, documenting AI usage patterns. Create LLM-first skills with valid frontmatter."
license: Apache-2.0
metadata:
  author: labdrian-ai
  version: "1.0"
---

<!-- Changed by labdrian-ai from its Apache-2.0 original; see NOTICE. -->

## Activation Contract

Create a skill when:
- A pattern is used repeatedly and AI needs guidance
- Project-specific conventions differ from generic best practices
- Complex workflows need step-by-step instructions
- Decision trees help AI choose the right approach

Do not create a skill when the pattern is trivial, one-off, or better served by normal documentation.

## Hard Rules

- Follow `references/skill-style-guide.md` as the normative source before creating or updating skills.
- Run `trysm skills lint <path>` on the new or updated `SKILL.md`; a hard error blocks the skill, and a warning should be resolved before finishing. If the `trysm` binary is unavailable, apply the rule table in `references/skill-style-guide.md` (the generated block) manually instead.
- A skill is a runtime instruction contract for an LLM, not human documentation.
- Do not add a `Keywords` section; preserve essential trigger words in `description`.
- References must point to local files.
- Keep the skill body concise: target 180–450 tokens; `trysm skills lint` enforces the recommended and hard token maximums.

## Decision Gates

| Need | Action |
|------|--------|
| Code templates, schemas, fixtures, generated examples | Put them in `assets/` |
| Conceptual detail, edge cases, existing docs | Put local links in `references/` |
| Long explanation in `SKILL.md` | Move it to a supporting file |
| Multiple meaningful paths | Add a compact decision table |

## Execution Steps

1. Read `references/skill-style-guide.md` and apply it before the inline fallback rules.
2. Confirm the skill does not already exist and the pattern is reusable.
3. Create or update `skills/{skill-name}/SKILL.md` using this required structure:

```
skills/{skill-name}/
├── SKILL.md              # Required - main skill file
├── assets/               # Optional - templates, schemas, examples
│   ├── template.py
│   └── schema.json
└── references/           # Optional - links to local docs
    └── docs.md           # Points to docs/developer-guide/*.mdx
```
4. Use this frontmatter shape:

```markdown
---
name: {skill-name}
description: "Trigger: {essential trigger words users or agents will say}. {What this skill does}."
license: Apache-2.0
metadata:
  author: "{your-github-username}"
  version: "1.0"
---
```
5. Write sections in this order: Activation Contract, Hard Rules, Decision Gates, Execution Steps, Output Contract, References.
6. Register the skill in `AGENTS.md` when it is a project skill.
7. Run `trysm skills lint <path>` and fix any hard error before finishing.

## Inline Fallback Rules

- `description` MUST be one physical line, quoted, YAML-safe, and include essential trigger words first.
- `description` length and body token budget are machine-checked by `trysm skills lint`; see `references/skill-style-guide.md` for the exact bounds.
- Frontmatter MUST include `name`, `description`, `license`, `metadata.author`, and `metadata.version`.
- Use imperative instructions, not tutorials or background prose.
- Put supporting material in `assets/` or `references/`, not the main skill body.

Good:

```yaml
description: "Trigger: Jira task, ticket, issue, task creation. Create Jira tasks in the team format."
```

Bad:

```yaml
description: >
  Create Jira tasks in the team format.
  Trigger: Jira task, ticket, issue, or task creation.
Keywords: jira, task
```

## Output Contract

Return:
- Files created or modified.
- Whether the style guide or inline fallback rules were used.
- The `trysm skills lint` result (hard errors and warnings, if any).
- Any AGENTS.md registration change.
- Any supporting files added under `assets/` or `references/`.

## References

- `references/skill-style-guide.md` — normative LLM-first skill style guide, including the machine-checked lint rule table.
