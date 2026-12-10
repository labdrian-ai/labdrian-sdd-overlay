# Runtime Lifecycle Specification

## Purpose

Define CLI runtime lifecycle behavior for Claude Code, the only runtime the overlay targets, including safe configuration mutation and compatibility boundaries.

## Requirements

### Requirement: Claude Lifecycle Support

The system MUST support Claude runtime `status`, `install`, `update`, and
`uninstall` through the runtime lifecycle command surface. It MUST NOT write a
`SessionEnd` hook entry.
(Previously: it also installed a `SessionEnd` sync-trigger hook family, which
was removed with the verb it ran.)

#### Scenario: Claude install succeeds

- GIVEN Claude settings are writable
- WHEN the user runs runtime install for target `claude`
- THEN the command succeeds
- AND Claude status becomes provably healthy as `supported`

#### Scenario: Claude status is honest

- GIVEN Claude lifecycle state cannot be proven installed and healthy
- WHEN the user runs runtime status for target `claude`
- THEN the command MUST NOT report healthy `supported`

#### Scenario: Claude update refreshes lifecycle state

- GIVEN Claude is already installed by Labdrian
- WHEN the user runs runtime update for target `claude`
- THEN the command succeeds
- AND Claude remains provably healthy as `supported`

#### Scenario: Claude uninstall removes owned lifecycle state

- GIVEN Claude has Labdrian-owned lifecycle entries installed
- WHEN the user runs runtime uninstall for target `claude`
- THEN the command succeeds
- AND subsequent Claude status is not healthy `supported`

#### Scenario: A retired SessionEnd entry is removed

- GIVEN Claude settings hold the `SessionEnd` sync-trigger entry an older
  version wrote, beside `SessionEnd` or `Stop` entries owned by other tools
- WHEN the user runs `install-hooks` or `uninstall-hooks`
- THEN the retired entry is removed
- AND entries owned by other tools remain intact

### Requirement: Claude Config Root Selection

Claude runtime commands MUST use the real Claude Code settings location by default and SHALL use `--config-root` only when explicitly provided.

#### Scenario: Default root uses real settings

- GIVEN no `--config-root` is provided
- WHEN Claude lifecycle action runs
- THEN the action targets the default Claude Code settings location

#### Scenario: Explicit config root isolates operation

- GIVEN `--config-root` points to a sandbox root
- WHEN Claude lifecycle action runs
- THEN the action mutates only that sandbox root

### Requirement: Labdrian-Owned Mutation Boundary

Claude lifecycle commands MUST mutate only Labdrian-owned hooks and settings entries and MUST NOT rewrite unrelated user configuration.

#### Scenario: User settings are preserved

- GIVEN settings contain Labdrian entries and unrelated user entries
- WHEN install, update, or uninstall runs for `claude`
- THEN unrelated user entries remain semantically unchanged

### Requirement: Safe Backup and Rollback

Configuration writes MUST use safe merge and backup semantics, and failures SHALL leave a recoverable previous settings state.

#### Scenario: Backup supports rollback

- GIVEN a writable Claude settings file exists
- WHEN Claude lifecycle mutation succeeds
- THEN a recoverable backup of the prior settings state is available

#### Scenario: Failed mutation preserves prior state

- GIVEN Claude settings cannot be safely written
- WHEN Claude lifecycle mutation is attempted
- THEN the command fails
- AND the previous settings state remains usable

### Requirement: Existing Runtime Behavior Non-Regression

The system MUST preserve legacy Claude hook/settings commands and Claude runtime lifecycle behavior.

#### Scenario: Legacy Claude commands still work

- GIVEN an existing legacy Claude hook/settings command is invoked
- WHEN the command executes
- THEN its documented behavior is preserved

### Requirement: Multi-Contract Runtime Model

The runtime MUST support evaluating multiple managed guidance contracts without assuming that every contract is phase-only. Each contract decision SHALL consider the contract's phase scope and, when declared, explicit context requirements before injecting guidance.

#### Scenario: Multiple contracts are evaluated independently

- GIVEN minimalism and OO quality contracts are configured
- WHEN runtime guidance is evaluated for a supported phase
- THEN each contract receives an independent decision
- AND one contract's inclusion or exclusion does not force another contract's decision

#### Scenario: Unknown or malformed contract data passes through

- GIVEN a contract has malformed metadata or an unsupported context rule
- WHEN runtime guidance is evaluated
- THEN the runtime MUST leave the target prompt unchanged for that contract
- AND other valid contracts remain eligible for evaluation

### Requirement: Explicit OO Context Gate

OO quality guidance MUST NOT be injected from phase scope alone. The runtime SHALL inject OO quality guidance only when the phase matches and trusted work-context metadata explicitly proves OO/domain-heavy TypeScript or NestJS application-code scope.

#### Scenario: Scoped TypeScript domain work receives OO guidance

- GIVEN trusted work-context metadata identifies OO/domain-heavy TypeScript or NestJS application-code work
- AND the current phase is included by the OO quality contract
- WHEN runtime guidance is evaluated
- THEN OO quality guidance is injected exactly once

#### Scenario: Non-domain work passes through in included phases

- GIVEN trusted work-context metadata identifies Go, docs, config, generated artifacts, or non-domain work
- AND the current phase is included by the OO quality contract
- WHEN runtime guidance is evaluated
- THEN OO quality guidance MUST NOT be injected

#### Scenario: Missing context metadata is not enough

- GIVEN no trusted work-context metadata is available
- AND the current phase is included by the OO quality contract
- WHEN runtime guidance is evaluated
- THEN OO quality guidance MUST NOT be injected

#### Scenario: Prompt text is not used as proof

- GIVEN prompt text mentions TypeScript, NestJS, SOLID, or domain modeling
- AND trusted work-context metadata is absent or insufficient
- WHEN runtime guidance is evaluated
- THEN OO quality guidance MUST NOT be injected

### Requirement: Runtime Contract Non-Regression

Adding context-aware OO contract support MUST preserve existing minimalism and Claude lifecycle behavior unless a later spec explicitly changes those contracts.

#### Scenario: Existing phase-only contracts remain stable

- GIVEN a runtime prompt that currently receives minimalism guidance
- WHEN multi-contract evaluation is introduced
- THEN the existing guidance behavior remains unchanged

#### Scenario: Runtime lifecycle commands remain compatible

- GIVEN Claude runtime lifecycle commands are invoked
- WHEN context-aware OO contract support is present
- THEN existing install, update, uninstall, and status behavior remains compatible
