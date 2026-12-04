# Runtime Lifecycle Specification

## Purpose

Define CLI runtime lifecycle behavior for Claude Code, the only runtime the overlay targets, including safe configuration mutation and compatibility boundaries.

## Requirements

### Requirement: Claude Lifecycle Support

The system MUST support Claude runtime `status`, `install`, `update`, and
`uninstall` through the runtime lifecycle command surface, including the
`SessionEnd` sync-trigger hook family alongside existing owned hook state.
(Previously: covered only status/install/update/uninstall without naming the
`SessionEnd` family.)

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

#### Scenario: Claude install includes the SessionEnd sync-trigger family

- GIVEN Claude settings are writable
- WHEN the user runs runtime install for target `claude`
- THEN the `SessionEnd` sync-trigger hook entry is installed
- AND Claude status reports it as part of owned lifecycle state

#### Scenario: Claude status reports the SessionEnd family honestly

- GIVEN the `SessionEnd` sync-trigger entry may or may not be installed
- WHEN the user runs runtime status for target `claude`
- THEN status reflects the entry's actual installed/missing state rather
  than assuming it from other hook families

#### Scenario: Claude uninstall removes the SessionEnd sync-trigger entry

- GIVEN the `SessionEnd` sync-trigger entry is installed alongside
  pre-existing `SessionEnd`/`Stop` entries owned by other tools
- WHEN the user runs runtime uninstall for target `claude`
- THEN only the owned `SessionEnd` sync-trigger entry is removed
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

### Requirement: longterm-mem Component Registration

Traces to: longterm-mem R-014

The runtime lifecycle command surface MUST support a `longterm-mem`
component for `install`, `status`, and `uninstall` — recording its
registration and reporting an honest status (`supported`, `partial`,
`unsupported`, or `restart_required`) for Claude Code — without offering
`update` or `rollback` for that component.

#### Scenario: Install records registration and reports Claude Code status

- GIVEN the overlay entrypoint has built and copied the longterm-mem binary
- WHEN it invokes the runtime lifecycle install action for the
  `longterm-mem` component
- THEN the registration is recorded and a status is reported for Claude Code

#### Scenario: Status and uninstall report without requiring a build

- GIVEN the `longterm-mem` component is already registered
- WHEN the runtime lifecycle status or uninstall action runs for it
- THEN it reports or removes the registration directly, without any build
  step

#### Scenario: No update or rollback surface is offered

- GIVEN the `longterm-mem` component is registered
- WHEN the runtime lifecycle command surface is inspected for available
  actions on that component
- THEN no `update` or `rollback` action is offered for it

#### Scenario: The binary path follows the state directory it was given

- GIVEN the overlay entrypoint is run with an overridden state directory
- AND it has deployed the longterm-mem binary under that state directory,
  and registered the MCP entry naming that same deployed path
- WHEN the runtime lifecycle status or install action runs for the
  `longterm-mem` component with that state directory
- THEN it resolves the binary under the state directory it was given, not
  under the default one
- AND the deployed binary is reported as present, and an entry naming it is
  recognised as one this overlay owns

#### Scenario: A state directory that is not already normalized still agrees

- GIVEN the overlay entrypoint is run with an overridden state directory whose
  path is not lexically normalized — a trailing separator, a duplicated
  separator, a `.` element, or a `..` segment
- AND it has deployed the longterm-mem binary under that state directory,
  and registered the MCP entry naming that same deployed path
- WHEN the runtime lifecycle status or install action runs for the
  `longterm-mem` component with that state directory
- THEN the path written into the MCP entry and the path the component
  derives from the state directory are the SAME string, because ownership is
  decided by comparing entries byte for byte
- AND the entry the overlay itself just wrote is recognised as owned, not
  reported as an entry without a record

### Requirement: longterm-mem Status Reports Observed State, Not Assumed Intent

Traces to: longterm-mem R-014

No change-level `ID:` is claimed here on purpose. This rule was discovered
during delivery — the component's own "honest status" clause above turned out
to be violated by the status matrix it was implemented with — so it has no
R-NNN of its own. `Traces to:` is the key that resolves it.

Claude Code not being installed on the machine, and Claude Code being installed
but never registered with `longterm-mem`, are both OBSERVED states with no
defect in them. The component MUST NOT report either as `partial`, and MUST NOT
let either drag the status below `supported`. It MUST still name the two apart
in its reporting, since "Claude Code is not here" and "Claude Code is here and
unregistered" are different facts about the machine.

Whether the operator wanted longterm-mem registered is the caller's knowledge,
not the engine's; the component MUST NOT infer intent from the absence of a
registration.

Whether Claude Code is installed MUST be decided by its own configuration file
existing on disk. It MUST NOT be inferred from whether the component could
resolve a configuration root, which is a machine-wide fact, and a configuration
file that exists but cannot be read or parsed MUST NOT be reported as an absent
runtime.

#### Scenario: An absent runtime does not fail the component's status

- GIVEN the `longterm-mem` component is installed
- AND Claude Code has no configuration file on disk
- WHEN the runtime lifecycle status action runs for the `longterm-mem`
  component
- THEN the status is healthy `supported`
- AND Claude Code is reported as not installed rather than as a defect

#### Scenario: An installed but unregistered runtime is reported apart from an absent one

- GIVEN Claude Code's configuration file exists on disk and carries no
  `longterm-mem` entry
- WHEN the runtime lifecycle status action runs for the `longterm-mem`
  component
- THEN Claude Code is reported as not registered
- AND its reported reason differs from the one used when Claude Code is not
  installed at all

#### Scenario: An unreadable configuration file is not reported as an absent runtime

- GIVEN Claude Code's configuration file exists on disk but cannot be parsed
- WHEN the runtime lifecycle status action runs for the `longterm-mem`
  component
- THEN Claude Code MUST NOT be reported as not installed

### Requirement: longterm-mem Records Only MCP Entries It Owns

Traces to: longterm-mem R-014, R-016

No change-level `ID:` is claimed here either, for the reason given above.

The `longterm-mem` component's registration record MUST only ever record
Claude Code when its MCP entry was actually observed AND is one this overlay
wrote. It MUST NOT record Claude Code when the entry is absent, and it MUST NOT
record an entry it cannot prove it wrote.

An entry the component does not own MUST still be observed as PRESENT and
reported as an unmanaged entry. Reporting it as though nothing were registered
would hide a third party's configuration behind a healthy status.

This keeps the engine record from contradicting the module-owned `register`
step, which refuses to write over a same-named entry it does not own. It also
preserves drift detection in the other direction: a record written from a
genuinely observed entry MUST still report a defect once that entry later
disappears.

#### Scenario: An MCP entry the component does not own is never recorded

- GIVEN Claude Code's configuration file carries a `longterm-mem` MCP entry
  this overlay did not write
- WHEN the runtime lifecycle install action runs for the `longterm-mem`
  component
- THEN no registration record is written for Claude Code
- AND Claude Code is reported as carrying an unmanaged entry, not as
  unregistered and not as healthy `supported`

#### Scenario: A recorded entry that later disappears is still reported as a defect

- GIVEN the `longterm-mem` component recorded Claude Code from an entry it owned
- AND that entry is later removed from Claude Code's own configuration
- WHEN the runtime lifecycle status action runs for the `longterm-mem`
  component
- THEN Claude Code is reported as `partial` with a record but no entry

### Requirement: longterm-mem Uninstall Reports Its Own Verdict

Traces to: longterm-mem R-014

No change-level `ID:` is claimed here either, for the reason given above.

The `longterm-mem` component's uninstall action MUST report success when the
registration record it owns was removed, or was already absent — both mean the
requested end state holds. It MUST report failure only when the state directory
cannot be resolved or the removal itself failed.

Uninstall MUST NOT derive its result from the install-health status matrix. That
matrix answers "is this component installed and healthy", whose healthy outcome
describes a live installation, so deriving uninstall's result from it makes a
flawless uninstall structurally incapable of reporting success.

Uninstall MAY report an observation of what Claude Code's own
configuration still holds. Those observations are information about the machine,
not part of the verdict: removing an MCP entry from a runtime's own
configuration belongs to the module-owned `unregister` step, never to this
component.

This constrains only uninstall's own result. What a SUBSEQUENT status reports
remains governed by the status requirements above.

#### Scenario: Uninstall reports success when it removed what it owns

- GIVEN the `longterm-mem` component has a registration record
- WHEN the runtime lifecycle uninstall action runs for it
- THEN the registration record is removed
- AND the action reports healthy `supported`

#### Scenario: Uninstall reports success when there was nothing to remove

- GIVEN the `longterm-mem` component has no registration record
- WHEN the runtime lifecycle uninstall action runs for it
- THEN the action reports healthy `supported`

#### Scenario: Uninstall reports failure when the removal could not be performed

- GIVEN the `longterm-mem` component's state directory cannot be resolved
- WHEN the runtime lifecycle uninstall action runs for it
- THEN the action reports `unsupported`
