# Longterm-Mem MCP Registration Specification

## Purpose

Defines the ownership-tagged MCP registration writer for Claude Code, the only
runtime the overlay targets, and the safe, selective uninstall that reverses it
without disturbing any unrelated entry.

## Requirements

### Requirement: MCP Registration — Claude Code

ID: R-016
Traces to: longterm-mem R-016

WHEN longterm-mem is installed for Claude Code, the overlay SHALL write an
ownership-tagged longterm-mem MCP server entry into Claude Code's
configuration using the existing atomic, backed-up config-merge pattern.
Claude Code is the only runtime `register` and `unregister` accept: any other
`--target` is refused before anything is touched.

#### Scenario: Unrelated entries are preserved

- GIVEN Claude Code's configuration already has unrelated MCP server entries
- WHEN longterm-mem installs
- THEN only a new ownership-tagged longterm-mem entry is added, and all
  pre-existing entries remain byte-identical

#### Scenario: Reinstall is idempotent

- GIVEN an ownership-tagged longterm-mem entry already exists
- WHEN longterm-mem re-installs
- THEN it replaces that entry in place

#### Scenario: Untagged same-named entry is refused, not overwritten

- GIVEN an untagged longterm-mem-named entry exists that longterm-mem did
  not write
- WHEN longterm-mem installs
- THEN it refuses to overwrite it and reports the conflict

#### Scenario: Any other target is refused

- GIVEN `register` or `unregister` is given a `--target` other than `claude`,
  or none
- WHEN the command runs
- THEN it refuses the request before touching any configuration

### Requirement: A Configuration With No MCP Container Is Installed Into, Not Refused

Traces to: longterm-mem R-016

No change-level `ID:` is claimed here, because this rule was discovered during
delivery rather than specified up front, so it has no R-NNN of its own, and
`Traces to:` is the key that resolves a requirement.

WHEN Claude Code's configuration file exists but declares no MCP container at
all — no `mcpServers` key — the overlay SHALL create that container as part of
the same byte-preserving edit that writes the longterm-mem entry, rather than
failing the registration. Every pre-existing byte of the document SHALL survive
unchanged, and the pre-edit backup SHALL be written before the edit lands, as it
is for any other registration write.

This is the config a brand-new machine has, not an exotic one: Claude Code's
`~/.claude.json` carries no `mcpServers` key until something adds one.

#### Scenario: A configuration with no MCP container is installed into

- GIVEN Claude Code's configuration file exists, is valid, and declares no MCP
  container at all, with unrelated settings of its own
- WHEN longterm-mem installs
- THEN the container is created holding only the ownership-tagged longterm-mem
  entry, every unrelated setting remains byte-identical, and the registration
  succeeds

#### Scenario: An empty configuration document is installed into

- GIVEN Claude Code's configuration file exists and is an empty document —
  zero bytes, or holding nothing but whitespace, as much as an explicit empty
  object
- WHEN longterm-mem installs
- THEN the container and the ownership-tagged longterm-mem entry are created and
  the registration succeeds, rather than failing for want of a container to
  write into

### Requirement: Registration Fails Without a Configuration File

Traces to: longterm-mem R-016

No change-level `ID:` is claimed here, for the same reason as the rule above.

WHEN Claude Code's configuration file does not exist, registration SHALL fail
rather than create the file.

#### Scenario: Registration fails when there is no configuration file

- GIVEN Claude Code has no configuration file on disk
- WHEN registration runs
- THEN it fails

### Requirement: A Lost Ownership Record Is Recovered, Not Fatal

Traces to: longterm-mem R-016

No change-level `ID:` is claimed here, for the same reason as the rules
around it.

WHEN the sidecar ownership record for Claude Code is missing but Claude Code's
own configuration holds an entry equivalent to the one longterm-mem would write,
registration SHALL re-derive ownership from that entry, restore the ownership
record, and leave the configuration file untouched. Registration SHALL NOT
report a conflict in that case.

An entry that differs from the one longterm-mem would write SHALL still be
refused and left untouched, whatever its name: ownership is re-derived from the
entry's exact content, never from the fact that something with that name exists.

The ownership record is one small file in the overlay's own state directory.
Without this rule, losing it — a restored backup predating the install, a wiped
state directory, a mistyped state-directory override — makes the entry read as a
third party's, and the only recovery is hand-editing the configuration the
overlay itself wrote.

#### Scenario: Registration recovers from a lost ownership record

- GIVEN Claude Code was registered and the ownership record was then lost, while
  the entry longterm-mem wrote is still in Claude Code's configuration
- WHEN longterm-mem registers again for the same binary
- THEN it succeeds, the ownership record is restored, and Claude Code's
  configuration file is byte-identical to what it was before the run

#### Scenario: An entry that is not ours is still refused after a lost record

- GIVEN the ownership record is missing and the same-named entry in
  Claude Code's configuration differs from the one longterm-mem would write
- WHEN longterm-mem registers
- THEN it refuses, reports the conflict, and leaves that entry byte-identical

### Requirement: Ownership-Tagged Safe Uninstall

ID: R-019
Traces to: longterm-mem R-019

WHEN longterm-mem is uninstalled from Claude Code, the overlay SHALL remove
only the ownership-tagged longterm-mem MCP entry from Claude Code's
configuration.

#### Scenario: Selective removal

- GIVEN Claude Code's configuration has a longterm-mem entry plus other
  unrelated MCP entries
- WHEN uninstall runs
- THEN only the longterm-mem entry is removed and all other entries remain
  untouched

#### Scenario: Untagged entry is preserved and reported, not removed

- GIVEN an untagged longterm-mem-named entry exists that longterm-mem did
  not write
- WHEN uninstall runs
- THEN it leaves that entry in place and reports it as unmanaged rather than
  removing it

#### Scenario: The shared binary is kept while the entry was not removed

- GIVEN uninstall reports Claude Code's entry as unmanaged, or fails to remove it
- WHEN the command completes
- THEN the shared persistent binary is not removed — only an uninstall that
  removed the entry, or an explicit purge, removes it
