# trysm CLI reference

```
trysm bootstrap
    One-time setup: init repo, seed upstream, create main. Needs gentle-ai on PATH:
    without it, it stops with exit 1 before it writes anything.

trysm capture [--target claude] [--from-backup <tarball>]
    Refresh upstream from target (default: claude).
    --from-backup reads from a specific backup tarball instead of live files.
    Needs gentle-ai on PATH: without it, it stops with exit 1 and says so.

trysm apply [--target claude|all]
    Merge upstream into main and deploy to target(s) (default: all). Backs up each
    target's currently-deployed managed files first (retains last 3, auto-pruned),
    then records the deployed release version + content digest per target.
    Where ~/.claude/settings.json enables the plugin trysm@trysm, the skills, agents and output style the
    plugin carries are not copied (see migrate-to-plugin), and apply says so.

trysm self-update
    Fast-forward ONLY local main (never the current branch), then return to the
    branch you were on. Converges to the latest published release tag (never past
    it, even when origin/main carries untagged commits beyond that tag); before the
    first release tag exists, falls back to legacy origin/main-HEAD convergence.
    Refuses (exit 1) on a dirty tracked tree, a local main ahead of origin/main, or
    no 'origin' remote. Untracked files never block it.

trysm update
    Read-only: report the latest published release and each target's recorded
    version (up-to-date/behind/never deployed). Refreshes only cached tags/remote
    refs -- never a branch head, the working tree, target files, or state.

trysm restore --target claude [--list] [--backup TIMESTAMP]
    DESTRUCTIVE: rolls a single target back from one of its retained backups (up to
    3, auto-pruned; default: most recent). Refuses --target all. --list shows
    retained backups (timestamp, version) without changing anything. Where the plugin is enabled, what it
    carries is not restored, and restore says so. --backup
    TIMESTAMP picks a specific one. Exits non-zero without touching any file when
    the target has no backups. Performs zero git operations.

trysm targets
    Read-only: print the target catalog, one target per line as <name><TAB><kind>
    (kind: copy or package), in the order --target all expands to. Takes no
    arguments. Front-ends read this list instead of keeping their own, so they
    never act on a target they did not show.

trysm version [--fetch] (also: --version)
    Read-only: print this clone's current release version (from local main) and
    each target's recorded deployed version, naming any that are behind. It uses
    the tags already in the clone and does not touch the network; --fetch
    fetches the release tags from origin first.
    Never-deployed targets are reported honestly, never fabricated.

trysm status [--target claude|all] [--full]
    Show branch, a summary of upstream..main with its file list cut to 50 lines
    (--full: no cut), and per-file drift per target (default: all). Each error names
    the usage or command that recovers from it.

trysm sync-check [--target claude|all] [--check-origin|--fetch]
    Without gentle-ai on PATH there is no sync to validate: it prints that it does not
    apply, with no VERDICT line, and exits 0. With it:
    Validate gentle-ai sync state: UPSTREAM_CHANGED and OVERLAY_NOT_DEPLOYED per
    target (default: all). Also reports REPO_BEHIND_ORIGIN, REPO_BEHIND_RELEASE,
    RECORDED_VERSION, and DIGEST_MATCH on each VERDICT line. Default is a
    cached-ref comparison (no network call); --check-origin (alias --fetch) runs
    'git fetch origin' first for a live count.

trysm install-hooks
    Build the Go engine binary and wire the overlay's hook families into
    ~/.claude/settings.json: the deterministic-scoping pairs (minimalism-contract and
    anti-generic-design), the review-receipt guard, the workflow
    projection hooks, the skills approve guard, the review stop-hook on Stop, and the
    builder guard on the Agent tool (each described below). It writes no SessionEnd entry. An install
    made before this one holds a SessionEnd entry that runs sync-trigger, a verb that is gone: install-hooks
    removes the SessionEnd entry that an older version wrote to run sync-trigger, and no other SessionEnd entry is
    touched. It writes no "agent" key and no
    "outputStyle" key: the playbook plugin owns them. It does change an "outputStyle" key that holds
    "labdrian", the style an older install wrote, to "trysm", once ~/.claude/output-styles/trysm.md is deployed
    (run apply first); any other value is the owner's and stays. Backs up settings.json to
    settings.json.bak before modifying. Run once to activate; inert until then.
    Re-run it after an upgrade that adds a hook family, then restart Claude Code, which
    loads hooks only when it starts.
    A UserPromptSubmit hook whose command is exactly "codegraph prompt-hook" (written by the codegraph
    installer, not by the overlay) is replaced, in place, by a wrapper that skips task notifications and
    runs codegraph unchanged for every other prompt; a bare entry beside a wrapper is removed, every other
    field of the entry is kept, and the install prints a notice on stderr when it replaced one. A codegraph
    reinstall writes the bare command back: run install-hooks again.
    Where settings.json enables the plugin trysm@trysm, the plugin runs the hooks: install-hooks removes
    the entries the plugin runs too, keeps the codegraph wrapper, and
    sets an "outputStyle" of ours to "trysm:trysm"; it writes no hooks of its own there, since the plugin carries them all.

trysm migrate-to-plugin
    Turn an installation made by apply and install-hooks into one of the plugin, in the Claude Code home of
    CLAUDE_CONFIG_DIR (default ~/.claude). It installs the plugin with the claude CLI (adding the
    marketplaces the home does not declare), and only when settings.json then enables it: runs the merge of
    install-hooks, and removes the deployed copies of what the plugin carries (its skills, _shared, agents
    and output style) and the engine under its former name once no settings.json names it. A file is
    removed only when a commit of main, local or of origin, holds it byte for byte at the same path (of what is
    checked out, where there is no main), so an edited file, and one reached through a link, stays and is named. What the plugin does not carry stays: its
    other skills and agents, the owner rules and the data. settings.json as it was and every
    removed file are copied under ~/.trysm/backups/plugin-migration/; a run that removes no file and leaves
    settings.json as it was keeps no backup, as running it again does.
    Other Claude Code homes are not touched: run it again with CLAUDE_CONFIG_DIR set for each. To go back,
    `claude plugin uninstall trysm@trysm`, then apply and install-hooks, and set "outputStyle" back by hand.

trysm retire-longterm-mem [--dry-run]
    Take longterm-mem off an installation that has it (remove-longterm-mem-6). It runs `engine retire-longterm-mem`
    with the settings.json of CLAUDE_CONFIG_DIR (default ~/.claude) and the data directory ~/.trysm, in this order, and
    stops at the first step that fails, which leaves an installation that still works: it archives each vault of
    ~/.trysm/vaults.json as a tar.gz under ~/.trysm/archive/longterm-mem/vaults/ and leaves the vault where it is (a link
    inside a vault is stored as a link, never followed; a vault whose directory is missing is said, not a failure; an
    archive that is there already is read back against the sha256 of ~/.trysm/archive/longterm-mem/MANIFEST.json and
    never written over, and one the manifest has no entry for, which a run that stopped between the archive and the
    manifest leaves, is not read as the archive: the verb sets an archive the manifest has no entry for aside as
    <name>.unrecorded-<n> and archives the vault again); it moves vaults.json, ~/.trysm/longterm-mem/ (the install
    state, the record of the runtimes it was installed for), ~/.trysm/longterm-mem-registration.json and the lock file
    ~/.trysm/.installed-targets.flock under ~/.trysm/archive/longterm-mem/state/, and refuses to write over a file that is
    there; it removes the longterm-mem entry of ~/.claude.json only when it is exactly the one this product registered
    (type stdio, args mcp, command the binary under ~/.trysm or under the directory it was called before the rename;
    any other entry of that name stays, with its reason, and a mcpServers that is not an object is said and left as it
    is), the entry being the one in the ~/.claude.json of the home directory, where longterm-mem registered it, whatever
    CLAUDE_CONFIG_DIR says; a mcpServers key, or a longterm-mem key inside it, written twice in ~/.claude.json stops the
    run, and a ~/.claude.json that is not the same when it is read again just before its replacement is not written
    over (a change in the instant between that read and the replacement is not seen, so close Claude Code first). It removes the SessionEnd hook command that runs sync-trigger from settings.json (a hook
    item that is not an object stays), each file copied first under ~/.trysm/archive/longterm-mem/backups/; and it
    removes the binary ~/.trysm/bin/longterm-mem, and the one of the former directory, but it keeps the file that the command
    of an entry named longterm-mem which stays reaches, whatever way it spells the path; a command named longterm-mem
    that is not an absolute path keeps the binary too, and the report says so. Last, it moves
    skills/knowledge-ingestion/SKILL.md and skills/_shared/ingested-observation-contract.md of the Claude Code home into
    ~/.trysm/archive/longterm-mem/skills/: `apply` copies files and never removes one, so an older install keeps them.
    A file of one of those names that does not name longterm-mem stays, and so does one that is a link or is reached
    through a linked directory under the Claude Code home (the report says why, and the file is the owner's to move); anything at the archive's name
    but the same bytes stops the run, and the directory of the skill goes only when it is empty. A Claude Code home
    other than the one of CLAUDE_CONFIG_DIR keeps its copies until the verb is run with it. Nothing is deleted but the
    binary, which is a build product, and that empty directory: the only way back is the archive. --dry-run says each step it would take and changes nothing. A second run finds nothing to do and says so.
    Close Claude Code first: it rewrites ~/.claude.json while it runs. No other command runs it.

trysm uninstall-hooks
    Remove every overlay hook entry (each family install-hooks wires, projection, approve
    guard, review stop-hook and builder guard included, and the "agent" and "outputStyle" keys
    an older install wrote, only while they hold exactly "foreman", and "trysm" or its former name "labdrian") from
    ~/.claude/settings.json, including entries left
    by contracts retired in earlier versions and the SessionEnd entry that an older version wrote to run sync-trigger,
    leaving all other keys and hooks intact (a SessionEnd entry that is not that one stays; on Stop,
    only the review stop-hook entry is removed). The wrapped codegraph prompt hook is written back as the bare
    "codegraph prompt-hook" command, in place.

trysm status-hooks
    Check overlay installation health: binary present, hooks wired, contracts readable.
    If the engine binary is missing, exits non-zero and directs users to run `trysm install-hooks`.
    Where settings.json enables the plugin trysm@trysm, the hooks and the contract the plugin carries are not
    looked for: one check says so, and warns while settings.json still holds a hook the plugin runs too.
    On a machine that holds the engine only under its former name (gentle-ai-overlay) it runs that one,
    and when settings.json still names the former path beside the new engine it says so on stderr.
    Exits 0 if all OK, 1 if any check fails, 2 for warnings alone. Safe to run at any time.
    The review stop-hook is checked like the families added after the first two: a missing or
    drifted entry is a warning, with the install-hooks remedy and a note to restart Claude Code.
    The builder guard is checked the same way, and even installed it is a speed bump.
    The codegraph prompt hook is checked too: a warning when the bare "codegraph prompt-hook" command is back
    (install-hooks wraps it again); wrapped, or no such entry, is ok.
    It looks for no SessionEnd entry, since none is installed; it reports the SessionEnd entry that an older
    version wrote to run sync-trigger as one more line, a warning that says to run install-hooks, which takes
    the entry out, and says nothing when there is none.

trysm doctor [--fix]
    Read-only host-toolchain preflight: checks go (required), gentle-ai (optional: PASS when
    it is on PATH, INFO when it is not, never WARN or FAIL), bat/rg/fd/sd/eza,
    the engine binary, the skill registry of the project (judged by the engine, the check
    `status --only registry` makes: absent passes, empty or unreadable fails, one without
    a scoped block warns; with no engine, or one too old to know the question, it warns that it was not checked, and an
    engine that ran and ended with a code it does not give for a report fails doctor), and a per-target release
    version/digest consistency row. Prints PASS/WARN/FAIL/INFO per check; exits non-zero
    only on a hard FAIL (the version/digest row is WARN-only, never fails the exit
    code). --fix: after the checks, attempt to install any missing discovery tools
    (bat rg fd sd eza) via Homebrew (best-effort, non-fatal), then re-check and
    report the result.

trysm tui
    Launch the Go/Bubbletea TUI front-end (target selection + gentle-ai sync dashboard).

trysm install-alias [name]
    Symlink a `trysm` command into ~/.local/bin (run once per machine), then `trysm tui`.

trysm gadu-generate [--check]
    Forward to the engine `gadu-generate` command with OVERLAY_DIR set to this repo root.
    Regenerates (or checks), for each of the eight roles
    - agents/<role>.md
    from roles/<role>/body.md and the table of engine/agentgen/roles.go.
    The verb keeps the name it had when the same run also wrote the GADU operator.

trysm validate-entry-contract --schema PATH --instance PATH [--exists-root PATH]
    Build and run the isolated v2 entry-contract validator from a temporary binary.
    Relative paths resolve from the caller's working directory. Exit codes 2-7 are
    preserved; no installed skill root is modified. Exit 7 means the instance
    declares no contract_version at all: a pre-v2 legacy contract that was not
    validated, as distinct from a corrupt one. Optional --exists-root stats every
    declared openspec_path under that root; it is off by default and is an
    inception-time check for a live change directory, never for archived history.

trysm deterministic-checks <normalize|check> [--top-n N] [--out-dir DIR]
    Build tools/deterministic-check-runner and run it from a temporary binary, in the caller's directory, on the Go
    modules under it. The set is fixed: gofmt, go vet, staticcheck and deadcode, and deadcode does not block.
    `check` changes nothing in the repository: it prints one row per check, with at most --top-n finding excerpts
    (default 5), and writes the full logs to --out-dir (default the system's temporary directory), which must be
    outside the repository. `normalize` applies the fixers (gofmt -w) and is the only subcommand that changes files.
    Exit 0 passed, 1 verification failed, 2 invalid usage, 3 the tooling failed or could not be built.

trysm archive-reconcile [--repo PATH] [--known-gaps PATH]
    Build tools/archive-reconcile and run it from a temporary binary. It reads openspec/changes/ of --repo (default
    the caller's directory) and reports each change whose tasks.md checkboxes are all checked and that was never
    archived, saying whether its delta capabilities were promoted into openspec/specs/. A change with no checkbox to
    read is reported as undetermined, never skipped. --known-gaps names a ledger, one change directory name per line
    ('#' starts a comment): a listed change that is stranded or undetermined does not fail the run, and a listed
    change that is neither fails it as a stale waiver.
    Exit 0 no unwaived stranded change, 1 at least one, 2 invalid usage, 3 no complete verdict, a stale waiver, or
    the guard could not be built.

trysm skills <verb>
    Manage the skills registry (skills.registry.yaml) and overlay.manifest.
    list         [--registry <path>]                                               print sorted registry entries (id, source type, update strategy, targets)
    status       [--registry <path>]                                               print count summary (total / core / custom)
    candidates   [--project-root <abs>] [--status <status>]... [--kind <kind>] [--drafts] [--json]
                 read-only memorycard candidate and draft listing with reconciliation anomalies; source failures exit 2
    validate     [--registry <path>] [--manifest <path>] --source-root <path>      cross-check registry vs manifest and skills/ on disk vs manifest, and that every global skill has a valid approval record of all its files (see "What the approval digest covers"); none is excused, and the summary line counts the skills approved, and how many of them an agent approved (approver label starts with `agent:`) and how many a human; exit 1 on any divergence
    install      [--registry <path>] [--source-root <path>] [--project-id <id>]   install the project-scoped skills admitted for the project into <cwd>/.claude/skills/, replacing only what it installed and left unmodified (see below)
    adopt        [--registry <path>] [--source-root <path>] [--project-id <id>]   record skill directories already in the project as installed by `skills install`, only when they are exactly the current source
    uninstall    [--dry-run] <id>                                                  remove from <cwd> a skill `skills install` put there, and its install record (see below); --dry-run prints the removal plan
    add          <id> [--registry <path>] [--manifest <path>] [--source-root <path>] [--repo <url>] [--ref <sha>]  register a skill (custom or external); refused, with nothing written, unless skills/<id>/.approval.json approves every file of the skill as it is (see approve)
    remove       <id> [--registry <path>] [--manifest <path>]                      unregister a skill from registry and manifest
    sync-manifest [--registry <path>] [--manifest <path>]                          regenerate */SKILL.md rows from registry; preserves all non-skill lines
    approve      --id <id> --approver <label> --source-root <path>                 record an approval of every file of skills/<id>/ in skills/<id>/.approval.json, bound to one digest of all of them
                 The engine cannot prove who ran approve (an approver label that starts with `agent:` marks an agent's approval; a person may type it too): the record only proves it matches the files of the skill beside it. The digest, and how to recompute
                 it with sha256sum, are described below ("What the approval digest covers").
                 A skill that fails the hard lint is refused, except a lint-baseline skill (one of the 28 global skills that predate the lint budget and will be
                 rewritten in a later feature): for those, approve prints each hard finding as a `warning: [lint:<rule>] ... (baseline skill: approved with lint findings)`
                 line on stderr, still records the approval, and exits 0, so an upstream merge that changes one of them can be approved. Only the
                 legacy rules warn (body-hard-budget, description-max, description-one-line); any other hard finding, such as a missing front matter, refuses a
                 baseline skill too. `add` is unchanged: it still refuses a hard lint finding for every skill. The list exempts a skill from that lint only, never from approval.
                 A PreToolUse hook, installed by install-hooks, denies the agent running approve with an approver label that does not start with `agent:`, and writing the record by hand (see
                 `skills guard-hook` below). It is a speed bump, not a security boundary; a person runs approve in a terminal with any label.
    lint         <path> | --rules                                                  lint a SKILL.md file against the authoritative rule table, or print the table; exit 1 on any hard finding (warnings never block)
    project-register --project-root <abs> --candidate <key> [--dry-run] [--registry <path>] <draft-file>
                 register an agent-owned, project-tier procedural skill: write <root>/.claude/skills and the project lock; --dry-run prints the plan and writes nothing
    project-revise   --project-root <abs> --candidate <key> [--dry-run] [--registry <path>] <draft-file>
                 revise an agent-owned project skill the same way
    project-status   --project-root <abs> [--registry <path>] [<id>]
                 report project-tier ownership and global supersession from the project lock, then each install record as "<id> installed files:<n>" (read-only)
    project-retire   --project-root <abs> [--dry-run] [--reason <text>] [--absorbed-into <id>] [--registry <path>] <id>
                 retire an agent-owned project skill; an explicit decision that nothing in the engine takes for you, not even the retirement detector; --dry-run prints the removal plan
    The project tier stays autonomous: project-register, project-revise, and project-retire need no approval record.
    What the approval digest covers. A record of version 2 holds one SHA-256, in the `sha256` field, over every file of the skill, not over SKILL.md alone:
    the lines "<sha256 hex of the file's bytes> <x or ->  <path>" (the line sha256sum writes, with a space and one character added after the digest: x when the
    owner execute bit of the file is set, - when it is not; then two spaces, the path, and a newline ending each line), one per regular file of
    skills/<id>/ at any depth (a script or a reference beside SKILL.md included), except skills/<id>/.approval.json itself (a file of that name in a
    subdirectory is covered), with <path> relative to the skill directory, in slash form, sorted bytewise. Adding, removing, renaming or changing any of
    those files, or setting or clearing the owner execute bit of one (chmod u+x, chmod u-x: the bit git versions, as 100755 against 100644), makes the
    record stale (validate reports APPROVAL_STALE, naming the digest in the record and the current one); the other permission bits (group, others, write)
    and empty directories are not covered, so a checkout under another umask leaves an approval holding. A symbolic link, or any entry that is not a
    regular file or a directory (a pipe, a socket, a device), cannot be covered:
    the skill is APPROVAL_UNVERIFIABLE, whatever its record says, until the entry is replaced with a regular file or removed; so is a file whose name holds
    a line break or a backslash, which sha256sum would escape in its list. A record of version 1, written
    before this digest existed, covered SKILL.md alone: it is APPROVAL_STALE, saying so, and `approve` again writes a record of version 2; any other
    version stays APPROVAL_MALFORMED. approve, add, and validate compute the digest with the same function. The `sha256` field of the record is this digest
    (JSON has no comments, so this is where it is explained). To recompute it by hand and compare it with the record, from the root of the repository
    (find -perm -100 is true for a file whose owner execute bit is set):
        (cd skills/<id> && find . -type f ! -path ./.approval.json | sed 's|^\./||' | LC_ALL=C sort |
         while IFS= read -r f; do
           if [ -n "$(find "./$f" -perm -100)" ]; then m=x; else m=-; fi
           echo "$(sha256sum < "$f" | cut -c1-64) $m  $f"
         done | sha256sum)
    A vendored skill (`add --repo <url> --ref <sha>`) is covered the same way, companion files included. The overlay never fetches, so --repo and --ref are
    labels and the engine cannot compare the files with upstream: what the approval pins is the files as they were vendored, adaptations included
    (security-audit, for one, moves the upstream SKILL.md body to WORKFLOW.md to fit the lint budget, and its SKILL.md says so). A later change to WORKFLOW.md
    or to any companion makes the approval stale; that an adaptation is only what the SKILL.md says it is stays a comparison of the files with a checkout of
    the commit the SKILL.md names, which a person makes.
    Because it covers the exact bytes of every file, a tree-wide rewrite of line endings or whitespace (for example a git attribute change such as
    `text=auto eol=crlf`, or an editor that normalizes whitespace on save) changes every skill at once: each global skill then needs `approve` again
    (validate reports APPROVAL_STALE). That is the intended guarantee (exact bytes), not a bug; do such a rewrite deliberately, and approve the skills afterwards.
    The owner execute bit is covered too, so a checkout on a file system that does not keep it (FAT, or a CIFS mount) cannot verify a skill that has an
    executable file: validate there reports APPROVAL_STALE, and the approval is verified where the bit is kept.
    What install owns. install records every file it writes, with its SHA-256, in the project lock
    (.trysm/procedural-skills.lock.json, in an "installs" array beside the procedural skills; an older program that
    reads a lock with installs refuses it instead of misreading it). A project that took its first lock under the
    former name keeps it at .labdrian/procedural-skills.lock.json: every verb reads and writes it where it is, and a
    revised procedural skill keeps the author it was made under, so no working tree is moved or rewritten for the new
    name. A project with a lock at both places is refused, naming both. An older program does not look at .trysm/. On the next run it replaces only the files that
    still match their record: what the source changed, added, or dropped, and what a person deleted. It never overwrites
    anything else, and it refuses, naming the path, in these cases: a hand-edited file of a skill it installed; a skill
    directory it did not install, including every install made before it kept records (a foreign directory); a file the
    source now wants to write where an unrecorded file already is; and a destination that leaves the project. A file you keep beside an installed skill is left alone. Every
    refusal is reported and then nothing is written, for any skill: all or nothing per invocation. A second install with
    no source change writes nothing and prints "unchanged: <id>" (otherwise "installed: <id>" or "updated: <id>").
    Nothing is adopted silently: a foreign directory stays foreign until `skills adopt` records it, and adopt does so only
    when the directory is exactly the current source (same files, same bytes, nothing else), naming each file that
    differs when it is not. adopt only records; it writes no skill file. The approval record and a writer's temporary file are never copied by install.
    What uninstall removes. `skills uninstall <id>` removes every file the install record of
    <id> lists, then the record; the lock file stays, even with no record left, so a revert can restore it. It is
    install's rule the other way, all or nothing: a hand-edited recorded file (named), an id with no install record, or a
    procedural skill (project-retire removes those) refuses it, and nothing is removed. A recorded file already gone is
    nothing to remove; a file the record does not list is left, with the directory that holds it ("note: kept <dir>: it
    holds files skills install did not write"); a directory that cannot be read or removed is kept with its cause ("note:
    kept <dir>: it could not be removed (<error>); ..."). It reads no registry and no source, and prints "removed: <path>"
    for each file and then "uninstalled: <id>"; --dry-run prints "plan: remove <path>" for each file and "plan: update
    <lock> ...". project-status lists each install record as "<id> installed files:<n>".
    Locking: add, remove, sync-manifest, and approve hold an exclusive lock, and validate and install a shared one, on
    .skills.registry.yaml.lock beside the registry (created by the first write, never removed, git-ignored). Shared holders
    never create it, so validate and install work on a read-only overlay; validate, which reads files that must agree,
    reads again under a real lock when the first writer ever creates the lock file while it reads. A writer refuses, with
    nothing locked, when the registry it would lock does not exist, so a raw call made from another directory leaves no
    lock file behind. A lock that stays taken for 2 seconds means another skills command is in progress: the verb changes
    nothing and reports it with exit 2 (retry). Exit 1 is unchanged: the verb ran or was refused, or the lock could not be
    created at all, which retrying will not fix.
    Project lock: project-register, project-revise, project-retire, install, adopt and uninstall also take an exclusive lock on the
    project root directory itself (--project-root, or the working directory for install, adopt and uninstall, read once before any
    lock), so no file is created in the project and nothing needs git-ignoring; a busy one is exit 2 like the overlay
    lock. A filesystem that cannot lock a directory refuses the verb (exit 1, nothing written); the lock is never skipped
    or replaced by a file in the project, and install and adopt refuse, with nothing locked, when the working directory
    cannot be resolved. A verb that holds both takes the overlay lock first, then the project lock, and releases them in
    reverse, so install and adopt can wait up to twice the lock bound (2 seconds each) when both are busy. project-status
    takes a shared lock on the project, so it never reports a project between a writer's renames.

trysm roles <verb>
    Forward reusable-role handoff verbs to the engine unchanged. Roles are data only: a closed
    vocabulary (builder, sweeper, reviewer, verifier, with the sweeper optional and the verifier terminal) and a typed RoleHandoff record chained by SHA-256 to
    the previous record. A v2 record may carry an optional `memory_directive` (a MemoryDirective
    v1 object) that narrows what the next role reads; a chain may move from v1 to v2, never
    back. No verb launches an agent, dispatches work, or grants execution authority.
    validate --file <path>                                                       read-only: strictly parse and validate one RoleHandoff record
    next    --project <id> --goal <id> --chain <id>                              read-only: allowed next roles from the chain's current position
    resume  --project <id> --goal <id> --chain <id>                              read-only: current role, whether it is interrupted, and why
    append  --project <id> --goal <id> --chain <id> --stdin                      append one record read only from stdin; refused on identity mismatch,
                                                                                  a broken hash chain, a seq gap, an invalid role transition, or a
                                                                                  completed review-report whose review-diff or review-result evidence is
                                                                                  missing or differs from the files `review record` and `review verify` stored,
                                                                                  or a completed review-exemption whose review-diff or review-exemption
                                                                                  evidence is missing or differs from the file `review exempt` stored (or
                                                                                  whose exemption no longer holds); the ref of a stored record may start
                                                                                  with edd/review-results/ or the legacy odd/review-results/, and the
                                                                                  store finds the file in either folder
    builder-guard                                                                not run by a person: the Claude Code PreToolUse hook on the Agent tool that
                                                                                  `install-hooks` wires (the builder guard, described below as
                                                                                  `engine roles builder-guard`). It denies launching the builder
                                                                                  when its prompt cites no unit of a work spec. Exit 0 always, 1 usage error

trysm review <verb>
    Forward review binding, storage, exemption, delivery-check and launch verbs to the engine unchanged. `launch` is the one
    verb that starts a reviewer, on Claude Code with no tool; no other verb launches an agent or dispatches work: a reviewer's or a
    verifier's reply is a file somebody else produced. What is stored
    where, and the exact git command whose output `diff_sha256` is the digest of, are in
    edd/review-results/README.md.
    bind   --base <rev> --head <rev> [--cwd <repo>]
        Resolve both revisions to full commit names and print one JSON object: base, head, diff_sha256 (the
        sha256 of the canonical diff of base and head: git diff-tree under fixed flags and a fixed environment,
        so that record and the delivery check recompute the same digest), paths (one entry per changed path,
        a rename being a removal and a creation), worktree, worktree_created, diff_bytes, diff_limit_bytes and
        over_limit. Make the detached worktree of head at <repo-parent>/<repo-name>-worktrees/review-<head12>,
        beside the main checkout of the repository and never inside it (git's hooks do not run), or reuse one
        already at head; a worktree of another commit, or a path that is not a worktree of this repository,
        is refused and left as it is. A diff over 150000 bytes is bound all the same: over_limit is true and
        note says the parent launches one review per commit; a range whose base is its head covers no commit
        and is refused, by record and exempt too. Needs git 2.40 or later. Exit 0 bound, 1 usage
        error, refusal or a binding that could not be written.
    record --feature <name> --base <rev> --head <rev> --rows <id,id> [--result <file>|-] [--cwd <repo>]
        Compute the binding again from git (the reply is never trusted for it), hold the reply (read from
        --result, or from stdin) to it with the rules of the reviewer's contract (an echo that differs, an
        inspection that is not completed, paths that differ, a finding id that is missing or repeats, a
        severity, evidence class or disposition outside its enumeration, a BLOCKER or CRITICAL with no proof
        reference, a finding location that is not `path:line` or `path:start-end`, a reply above 1 MiB), and store it with the binding and the lens rows the reviewer was
        sent (--rows, required: the ids of the rows of skills/role-chain/references/reviewer-rows.json, default, readability,
        risk-line, hunt and recall, separated by commas with no space and none written twice; the lens count of a change is the
        number of rows its stored results record) as
        edd/review-results/<feature>/<head12>-<n>.json. <feature> is one safe path segment, <n> one more than
        the highest stored for that head (from 1); the file is published whole and never over an existing one,
        and no input leads outside edd/review-results/ (a symbolic link on the way is refused). The engine still
        reads the legacy odd/review-results/ and writes nothing there: the records of a feature are the union of
        the names of both folders (so <n> counts both), and a name in both folders is read only when the two files
        hold the same bytes. A name the legacy folder takes while a record is being written (an
        installation from before the rename does not know edd) fails the verb, naming both files, and the
        head stays refused until a person removes one. stdout is the
        RoleHandoff skeleton for `roles append --stdin` (payload_kind review-report, payload_sha256 of the
        stored file, evidence review-diff and review-result); stderr says where the result is stored. The
        parent of the chain fills project_id, goal_id, chain_id, seq, prev_sha256, to_role and
        context.summary, and `roles validate` refuses the skeleton until it does. A reply that breaks a rule
        writes nothing and the error names the rule. Exit 0 stored, 2 reply refused, 1 usage error, rows
        that are not rows of the canonical file or any other failure.
    verify --feature <name> --stored <result> [--verdicts <file>|-] [--cwd <repo>]
        Hold the verifier's reply (read from --verdicts, or from stdin) to the stored result called <result>
        (<head12>-<n>.json in the directory of the feature) with the rules of the verifier's contract: one
        verdict for each finding id of the result, no id the result lacks or twice, each result and
        base_result reproduced, not-reproduced or not-run, an output always and a command whenever a check
        ran, a reply above 1 MiB. Decide from the two whether the review blocks (a BLOCKER or CRITICAL the
        diff caused that the verifier reproduced on head; a check that did not run is unverified, never
        clear; a WARNING is fixed before delivery, a SUGGESTION or a finding of the base is carried), and
        store the reply beside the result as edd/review-results/<feature>/<head12>-<n>.verifier.json (also for the
        verdict of a result of the legacy folder), never over an existing file. The candidate is the one stored with the result. stdout is the skeleton of
        `record` for the same result with the evidence verifier-report added and to_role filled (builder
        when the review blocks, verifier when it is clear, none when a check did not run); stderr says
        where the verdict is stored and what was decided. A candidate is corrected at most once: a verdict
        that blocks another head of a base whose review a stored verdict already blocked is refused and
        stores nothing. A reply that breaks a rule writes nothing and the error names the rule. Exit 0
        stored, 2 reply refused, 1 usage error, a spent correction round or any other failure.
    check  --feature <name> [--head <rev>] [--base <rev> | --onto <rev>] [--cwd <repo>]
        Decide whether the head being delivered (--head, default HEAD) was reviewed, or exempted from review,
        and nothing the engine stored keeps it from delivery. It reads edd/review-results/<feature>/ and the legacy
        odd/review-results/<feature>/ together: a name in both folders is read only when the two files hold the same
        bytes, and the head it binds is refused otherwise. Each result stored for that head is held to its
        binding again, the candidate is recomputed from git for the base the result names and that head and
        the stored binding (base, head, diff_sha256, paths) must equal it, and the findings and the verdict
        stored beside the result decide whether it blocks; each exemption stored for the head is held again to
        the rules it was made under (a declared risk of none, a clear report) and to git in the same way, and
        its base to the first parent of the head (it is for one commit). The
        head is cleared when at least one result binds it and every one is clear, or when an exemption binds
        it and no result does; a result that blocks keeps the head blocked whatever was recorded after it and
        whatever exemption exists, a result with a severe finding no verifier checked is not clear either, and
        a check that did not run never passes. A result or an exemption that no longer holds refuses the head.
        Before its review, every commit it checks must hold what the engine lists for it, in this order: a
        `Risk:` trailer that reads, a sweep record (`review sweep`), a sweeper record that answers it when the
        sweep fired; the first thing it lacks refuses it
        (exit 1, the reason on stderr, nothing on stdout), and a commit that lacks only its review is refused
        as it always was. A record that cannot be read or does not hold is refused with its path. A passive commit
        (`Risk: none`) needs no record and is a link of the chain from its first parent; a result
        or an exemption that binds it is still held as above.
        stdout is one JSON object (head, outcome, results, and exemptions when one of them cleared the head).
        Nothing is stored. The verifier runs it before it closes the feature. With --base <rev>, the
        integration base of the delivery (main, a tracker or a dev branch), the check is by chain: reviews are
        per commit, so the head is cleared only when clear results or exemptions cover base..head as an
        unbroken chain, each range starting where the one before ended. It walks back from the head: each
        commit is held as above, the base its range names is the next commit, and the walk is done at the
        base, or at a range that starts at an ancestor of the base and covers no commit of it, as a branch
        made on a merge commit of the base begins. It is refused at a gap (no result or exemption ends at a
        commit, which is also where a chain that passes the base ends), at a range that is not clear and at a
        commit it already passed. stdout is then one JSON object (head, base, outcome, and ranges, from the
        one that starts at the base or at that ancestor, each with base, head, results and exemptions). Without --base the check is by head alone. `--onto <rev>`
        names the integration branch of the delivery (main, a tracker or a dev branch) and starts the chain at
        the one merge base of that branch and the head, which the engine finds, so the role does not compute
        it when the branch moved on after the head's branch was made: it is the check of `--base <that merge
        base>` and prints the same, none or several merge bases refuse it, and it cannot be given with
        `--base`. It is still a revision the caller names: a commit of the head's own branch given as `--onto`
        shortens the chain, as a wrong `--base` does. Exit 0 cleared, 1 usage error, refusal or any other failure.
    exempt --feature <name> --base <rev> --head <rev> --risk <none|items> [--cwd <repo>]
        Exempt a head from review when its work takes none, on the evidence of the verifier and the risk the
        agent declares. The verifier's report is read from stdin and from nowhere else: one JSON object and no
        prose, {"checks": [{"command": ..., "result": pass, fail or not-run, "output": ...}]}, the checks it
        ran in the order it ran them; every member is required, and the report is clear only when it names at
        least one check and every check passed (a check that did not run never passes). --risk is `none` or
        the numbers 1 to 6 of the high-risk items of the orchestrator's Task Size list, separated by commas
        with no space and none written twice (`2,4`): 1 data or irreversible effects, 2 security, 3 contracts
        others consume, 4 concurrency, 5 delivery or environment, 6 no test would catch a regression. The
        engine does not compute the risk from the diff: it holds the declaration to this grammar, and a head
        that names any item is never exempt, because that is what a review is for. The commit has to declare
        its risk as well: a head whose own Risk trailer is missing, malformed or names an item is refused
        before anything is stored. An exemption is for one
        commit: --base must be the first parent of --head (for a merge, the parent it was made on), and one
        of several commits, or of a head with no parent, is refused, because a chain from the delivery base
        would step over the reviews of the commits in between. Compute the binding from
        git as `record` does and store the exemption as edd/review-results/<feature>/<head12>-<n>.exempt.json,
        numbered with the results and the verdicts of the head and never over an existing file; the file holds
        the binding, the declared risk and the report. stdout is the RoleHandoff skeleton for `roles append
        --stdin` (from_role left to the parent, the role the chain is at: builder or sweeper, because
        the exemption skips the reviewer; to_role verifier, payload_kind review-exemption, payload_sha256 of the
        stored file, evidence review-diff and review-exemption); the parent of the chain fills from_role,
        project_id, goal_id, chain_id, seq, prev_sha256 and context.summary. A declaration or a report that does not hold
        writes nothing and the error names the rule. `check` clears an exempted head unless a stored result
        blocks it. Exit 0 stored, 2 report refused, 1 usage error, a risk that is refused or any other failure.
    sweep  --feature <name> --base <rev> --head <rev> [--cwd <repo>]
        Run the checks T1 to T4 of the sweeper once on the one commit from --base
        to --head (--base must be the first parent of --head, as for `exempt`) and store their findings as
        edd/review-results/<feature>/<head12>-<n>.sweep.json, numbered with the other files of the head and never
        over an existing one. T1: the paths the commit deleted or renamed, and the names its removed lines
        declared and the flags (--name) its removed lines of .go and .sh files held that the head still
        mentions outside the diff. T2: `deadcode -test ./...` over each Go module
        the commit changes, `staticcheck`, `errcheck` and `nilerr` over the packages of its changed .go files and `shellcheck` over its
        changed .sh files and `go mod tidy -diff` over each module whose go.mod or go.sum it changes or whose .go files lose an import, a finding being a required module the head no longer needs, each on a copy of the base and a copy of the head kept under
        $XDG_STATE_HOME/trysm/review-sweep/ (default ~/.local/state), outside the working tree; a line is a
        finding when it occurs more times at the head than at the base. T3: `git status` of the working tree
        as it is, but for the records under edd/review-results/ and the legacy odd/review-results/. T4: the paths the commit changes whose name ends .orig or .bak, and the test fixtures it leaves unread. A tool that is not found, or that fails
        without printing a finding, is a check that did not run: nothing is stored and the error names the
        tool (it needs deadcode, staticcheck, errcheck, nilerr and shellcheck on PATH, and go on PATH (Go 1.23 or newer) with the module cache of a module whose dependencies the commit touches, so until they are there the delivery stops
        with it). A tree whose blobs pass 256 MiB in the one `git cat-file --batch` answer that fills the copies
        cannot be swept: the sweep exits 2 and stores nothing, so the delivery of such a repository stops. A
        second sweep of the repository while one runs is refused at once: another review sweep of this
        repository is running. stdout is one JSON object: outcome (`clean`, or `fired` when any check found
        something), the path and sha256 of the stored record, and the candidates the sweeper answers for (`T1 path: <path>`, `T1 name: <name>`, `T2 <tool> <module>: <line>`, `T3: <line>`,
        T4 leftover: <path>, T4 fixture: <path>). Exit 0
        stored (clean or fired), 2 refused or a check that did not run, 1 usage error.
    record --role sweeper --feature <name> --base <rev> --head <rev> [--result <file>|-] [--cwd <repo>]
        Store the report of the sweeper (read from --result, or from
        stdin), for the one commit from --base to --head, with the binding computed from git. The sweeper's
        report, {"commit": "<full sha>"|null, "candidates": [{"candidate": ..., "disposition": removed,
        corrected, live or finding, "evidence": ...}]}, must answer once for each candidate of the latest fired
        sweep of the head and for no other; a commit it names must have --head as its first parent and a subject
        that starts `chore(sweep)`, and it may not be null while a candidate is removed or corrected. It is
        stored as <head12>-<n>.sweeper.json with the name of the sweep it answers for.
        stdout is the path and
        sha256 of the stored file, with no skeleton for `roles append`. `--rows` with another role is a usage
        error, and `--role reviewer` is the default and the `record` verb above. Exit 0 stored, 2 report
        refused, 1 usage error or any other failure.
    anchor --merge <rev> [--cwd <repo>]
        Decide whether the merge `<rev>` (M) of a pull request lands a tree that stored reviews cleared. CI runs it as
        `review anchor --merge HEAD` (job `Merge Lands A Reviewed Tree`) on every pull request, where HEAD is the merge
        GitHub prepares of the pull request into its base, and on every push to `main`. M must have exactly two
        parents, the first P (the base) and the second H (the head of the pull request), and P and H exactly one
        merge base B; a squash or rebase landing, or a direct push, is refused, never passed. The features are the
        `<f>` of the paths `docs/playbook/works/<f>/spec.md` among the paths of B..H, each once; a
        merge that changes none has no feature and passes with the outcome `no-feature`. Each feature is checked as
        `review check --feature <f> --base B --head H` checks it, every one also after one clears, and the merge is
        reviewed when at least one feature's chain clears: a chain that clears covers every commit of B..H. When none
        clears it is refused with `no work the merge changes clears <B>..<H>: <f>: <reason>`, each
        further feature joined with `; `. Once a chain clears, the tree of the merge must equal the tree of the head:
        equal is the outcome `verified`; a different tree is refused, because the branch did not hold P when it was
        merged (bringing the branch up to date adds commits that need their own records). stdout is one JSON object:
        `merge`, `base` (B), `head`, `tree` (the tree of H, only when verified), `outcome`, and `features` (each
        `{"feature", "outcome": clear or refused, "reason"}`, `[]` for `no-feature`). Every refusal and any failure of
        git or of the store is one line `error: review anchor: <reason>` on stderr and nothing on stdout. Nothing is
        stored. The job refuses a merge only once the owner marks it a required check in the branch protection of the
        repository, and a pull request whose commits were reviewed only by gentle-ai receipts is refused. The gate
        for openspec archives (`tools/archive-anchor-gate`) is not changed. Exit 0 verified or no-feature, 1 usage
        error, refusal or any other failure.
    launch --runtime claude --feature <name> --base <rev> --head <rev> --rows <id,id> --model <model> [--cwd <repo>]
        This is the one verb that starts a reviewer, on Claude Code with no tool. It reads the brief on stdin, binds the candidate as
        `bind` does (making or reusing the detached worktree) and runs one tool-free `claude --print
        --output-format text --tools "" --permission-mode dontAsk --no-session-persistence --setting-sources "" --strict-mcp-config
        --model <model> --system-prompt <an isolated reviewer's>`, started in the worktree under the same deadline and bounds, its
        stdin the lean preamble (the JSON Schema of the reply; no agent file is read), a blank line, the
        brief and the frozen context of the candidate: a heading `## Frozen context (base <base>, head <head>)`, a line `changed paths: <path>, <path>` (a path that is not plain in Go quotes, and then a note to list it unquoted) and `git
        diff --no-renames -U3` in one fenced block, refused with the brief when both are over the reply
        limit. Its stdout is the reply; one with nothing but white space is no answer. `--runtime` takes `claude` alone:
        --runtime must be claude. `--model` is
        required and passed through, with no default. Refused before the reviewer starts, as exit 1: an unsafe feature, rows that are not rows of `skills/role-chain/references/reviewer-rows.json`,
        a model that is empty, starts with `-` or holds a control character, a candidate over the 150000-byte limit of
        one launch (split it into one launch per commit), and a brief that is empty, not UTF-8, over the reply limit or
        that does not name the full base, the full head, the diff_sha256 and the worktree path of the binding. A claude
        that is not found, exits non-zero, stops at its deadline or leaves no reply is an error that names claude
        and repeats what it printed on stderr, and nothing is stored. The check of the brief is textual: a
        brief that names the binding and asks something else passes it, and the reply is still held to the binding by
        `record`. A reply refused for its shape (a member missing, unknown or of the wrong type, an id missing or
        repeated, a value outside its enumeration, a severe finding with no proof, a location that is not `path:line` or `path:start-end`) is asked for again once, the brief
        followed by `## Your previous reply was refused` and the refusal (its first 1024 bytes) in a fenced block, unless that is over the
        reply limit; a refusal of the second reply, or of the binding or the inspection, is not asked again, and a
        re-ask the reviewer does not answer leaves the first refusal, with the re-ask's failure said after it. Exit 0 stored,
        2 reply refused, 1 usage error or any other failure.
    frozen-context [--cwd <repo>]
        Reads the brief of the parent on stdin and prints the brief followed by the frozen context of its candidate: the
        bytes `review launch --runtime claude` hands the reviewer after its preamble (a heading `## Frozen context (base
        <base>, head <head>)`, a line `changed paths: <path>, <path>` and `git diff --no-renames -U3` in one fenced
        block). The candidate is the one base and head the brief names in the form `review bind` prints them, one `"base"`
        and one `"head"` member with a full object name; it is bound as `launch` binds it (making or reusing the detached
        worktree). It starts no reviewer and stores no result. It exists for a runtime whose reviewer cannot run git. Refused as
        exit 2, with one line on stderr (`error: review frozen-context: <reason>`) and nothing on stdout: an empty brief, a
        brief that names no pair or more than one, a candidate over the 150000-byte limit of one launch (split it into one
        launch per commit), a brief that does not name the full base, the full head, the diff_sha256 and the worktree path
        of the binding, and a brief and context over the reply limit. Exit 0 printed, 2 brief refused, 1 usage error or any
        other failure.
    proposals [--cwd <repo>]
        Prints, and never runs, what the owner may remove: the worktrees of the repository other than the main one and the
        one of `--cwd`, not locked, that git marks prunable (`git worktree prune`) or whose HEAD is an ancestor of the tip of
        the default branch (origin/HEAD, else main, else master; `git worktree remove <path>`), then the local branches other
        than the default one and the one checked out at `--cwd` that are merged into it (`git branch -d <branch>`). stdout is
        one JSON object `{default, worktrees: [{path, head, reason, command}], branches: [{name, command}]}` with both lists
        always there and `reason` `merged` or `prunable`; the commands are git's own refusing forms, never `--force` or
        `-D`. A repository with no default branch is refused (the repository has no default branch (origin/HEAD, main or
        master), so nothing can be told merged), and so is a detached HEAD at `--cwd`. Nothing is stored and nothing is
        deleted: the parent relays each proposal to the owner and runs a proposed command only after the owner confirms it.
        Remote branches are not proposed, and a branch merged by squash or rebase is not. Exit 0 listed, 1 usage error,
        refusal or any other failure.
    ci --landing <rev> --head <rev> [--cwd <repo>]
        Says whether the repository has no CI for the commit a delivery landed (the closure of a repository with no CI). It
        exits 0 and prints one line on stdout that starts `CI: none configured` and names the full landing and head ids
        (`CI: none configured: landing <id> holds head <id>, no remote, no CI marker in its tree`) only when all three
        hold: the landing holds the head (it is the head or a descendant of it); `git remote` lists no remote; and the tree
        of the landing commit, never the working tree, holds no CI marker. The markers are the paths from the root of the
        tree: any file under `.github/workflows/`, `.gitea/workflows/`, `.forgejo/workflows/`, `.buildkite/` or
        `.woodpecker/`, and the files `.gitlab-ci.yml`, `.circleci/config.yml`, `.travis.yml`, `azure-pipelines.yml`,
        `Jenkinsfile`, `bitbucket-pipelines.yml`, `.drone.yml`, `.woodpecker.yml`, `appveyor.yml` and `.appveyor.yml`; a
        file of those names below the root (`sub/.github/workflows/x.yml`) is not one. Every other case is exit 1 with one
        line on stderr and nothing on stdout, `error: review ci: <what was found>`: the head the landing does not hold, the
        markers found (comma-separated, in tree order) or the remotes, each ending `the no-CI closure does not apply`. A
        missing flag, a revision git cannot resolve and a failing git are non-zero too and never print `CI: none
        configured`. Nothing is stored. Exit 0 no CI configured, 1 refusal, usage error or any other failure.
    stop-hook
        Not run by a person: the Claude Code Stop hook that `install-hooks` wires (the review stop-hook, described
        below as `engine review stop-hook`). It asks the agent for what the first commit with unfinished
        review steps misses, each thing once for each session and commit. Exit 0 always, 1
        usage error.

trysm memory <verb>
    Forward memory-directive verbs to the engine unchanged. Read-only: it only plans what memory
    a caller may read (scope, sources, and identifying filters) and never queries or writes
    memory itself; executing a plan is a runtime adapter's responsibility outside this overlay
    (Phase 7).
    plan --profile <name> [--goal <path>] [--goal-directive <path>] [--handoff-directive <path>]
        Resolve <name>'s default MemoryDirective (derived from that workflow profile's
        memory_policy; it is the ceiling of what that profile can read, so every source is
        granted by at least one profile), optionally narrow it with a directive read from
        --goal-directive and
        then --handoff-directive (each narrower may only shrink scope and reuse a subset of the
        running sources; any widening is refused with a named reason), and print the resulting
        query plan as JSON. --goal, when given, is parsed with the Goal v2 or v3 schema and
        supplies the plan's project_id (and goal_id, for scope goal) filters; a Goal v3's own
        memory_directive narrows first, before --goal-directive, as it does in a workflow created
        from that Goal. Exit 0 on a resolved
        plan, 2 on a refused or invalid input, 1 on a usage error or a failed write of the plan.
        This form tries a directive before a workflow records it.
        The source of memorycard is named `memorycard`. A directive, a Goal, a handoff or a workflow log
        written while the plan named it `engram` is read as `memorycard`, and nothing is rewritten:
        its bytes stay as they were, because the digest of a profile snapshot and the chain of a log are
        over them, and what a verb appends after them names `memorycard`: the dependencies
        (`memory:memorycard`) and the directives of a Goal or a role handoff that `create` and `narrow`
        copy into the event, which are written under `memorycard` while the Goal and the handoff stay as
        they are. A directive that lists both names lists the source twice and is refused.
    plan --project <id> --workflow <id>
        Print the plan the memory gate applies to the workflow, computed from its log alone, in
        the same JSON: the profile's ceiling (from the profile snapshot the log carries) narrowed
        by the Goal's directive, then the handoff's a log of an older version recorded, then the role handoff directive in
        force (the latest narrowed event's, or the one recorded at create; a role handoff with no
        directive means the base). The project filter is the identity the workflow recorded, or
        its slug when it recorded none. A workflow created before narrowers (a log of version 1
        or 2) holds none, so its plan is the profile's ceiling. It does not combine with
        --profile, --goal, --goal-directive or --handoff-directive (a usage error, exit 1), and
        --project and --workflow go together. Exit 2 for a workflow that is not owned or a plan
        that cannot be computed.
    plan --instructions [--project <id> --workflow <id>]
        Print that plan as the memory instructions an agent follows (C23 M6), the same block the
        SessionStart hook puts into a session and gate-task appends to a sub-agent's prompt:
        the sources to read from, the project each source is read with (memorycard by the name it
        gives the workflow's identity), under scope goal the `goal:<id>/` topic_key prefix of a
        goal's memorycard records, that writes are not limited, and the T1/T2 procedural-candidate contract;
        under scope none it says to read no memory. With --project and --workflow it is that
        workflow's; without them, `trysm memory plan --instructions` reads the binding of the
        repository of the working directory, and when no workflow is bound it prints that no
        workflow is bound to this repository and exits 0. A binding or workflow that cannot be
        followed, or a closed one, is refused with the hook's own warning (exit 2). It does not
        combine with --profile, --goal, --goal-directive or --handoff-directive (exit 1).

trysm workflow <verb>
    Forward standalone workflow lifecycle verbs (Phase 6) to the engine unchanged: create,
    start, pause, resume, narrow, stage, verify, close, and status, plus the session-binding verbs bind,
    unbind, and binding (Phase 7, described after status). A workflow is its own append-only,
    hash-chained event log stored outside the repository at
    $XDG_STATE_HOME/trysm/workflows/<project_id>/<workflow_id>.jsonl (or
    $HOME/.local/state/... when XDG_STATE_HOME is unset), keyed by project_id so every git
    worktree of a project observes the same workflow. Lifecycle operations never need Gentle AI,
    a runtime, memory, or auth to be present: a declared dependency that is
    unavailable is recorded as an "unavailable" observation on the event, never hidden; a
    dependency is recorded "available" only when its file or binary is seen by stat (the memorycard
    store, gentle-ai on PATH), never opened, run, or
    trusted, and the detail says what presence does not prove. No verb here executes a workflow step or check; that is a runtime adapter's
    responsibility outside this overlay (Phase 7).
    create --project <id> --workflow <id> --goal <path> --profile <name> [--role-chain <id>]
        Create a workflow: binds the Goal's SHA-256 digest, the named Workflow Profile, and,
        when --role-chain is given, that role chain's current head digest (the chain may grow
        afterward, but verify requires this exact record to still be present). A new workflow
        is a log of version 3, which also records the memory narrowers there are: the
        memory_directive of a Goal v3, the directive of the role chain's head record (a role
        handoff v2 that carries one). A directive that widens the plan
        (a scope above the running one, or a source not in it) is refused with its name, for
        example "the role handoff memory directive widens the plan: adds source procedural-skills not
        present in the current scope", and nothing is written.
    start | pause | resume --project <id> --workflow <id>
        Advance the workflow's status (created -> running -> paused -> running -> ...).
    narrow --project <id> --workflow <id>
        Record the role handoff the bound role chain received since the log last recorded its
        head: one narrowed event with the chain's new head digest and the directive that record
        carries (none when it carries none, which means the base: the ceiling narrowed by the Goal
        and the handoff a log of an older version recorded). Only the latest role directive applies, over the base, so a later
        role can get back to the base and never past it. Legal while created, running, or paused;
        it changes no status, and a completed close still needs a verify right before it. Refused,
        writing nothing, for a workflow with no role chain, a chain that no longer verifies or no
        longer holds the last recorded head, a chain with no new handoff, a directive that widens
        the plan, and a workflow created before narrowers (version 1 or 2: create it again).
        Prints the state; the narrowers appear in it only when there are any.
    stage --project <id> --workflow <id> --stage <name>
        Record the Workflow Profile's next declared stage; rejected if <name> is not exactly
        that next stage.
    verify --project <id> --workflow <id> --goal <path>
        Structural-only re-verification (no execution): the event hash chain, the Workflow
        Profile, the recorded stage order, the Goal's digest (re-read from --goal, never from a
        path recorded at create), and, if referenced, the role chain. --goal is required on
        every verify call; the CLI never persists a Goal file path.
    close --project <id> --workflow <id> --outcome completed|abandoned [--reason <text>]
        Close the workflow. completed requires an immediately preceding successful verify;
        abandoned is legal from any non-closed state (even if the recorded profile no longer
        resolves) and requires --reason.
    status --project <id> --workflow <id>
        Read-only: the on-disk classification (absent, owned, foreign, malformed, drifted, or
        unavailable) and, when owned, the replayed state. Never appends anything.
    bind --project <id> --workflow <id>
        Record that the git repository containing the working directory follows this workflow.
        The binding is a pointer stored outside the repository, at
        $XDG_STATE_HOME/trysm/bindings/<repo-key>.json (or $HOME/.local/state/... when
        XDG_STATE_HOME is unset). <repo-key> is the SHA-256 of the repository's git common
        directory, so every worktree of a repository, and every symlinked spelling of its path,
        shares one binding. The repository is found by walking up from the working directory
        for a .git entry, by hand, without running git; outside a repository bind is refused.
        The workflow must exist, be owned, and not be closed. Binding the workflow the
        repository is already bound to changes nothing. A binding to a workflow that is still
        active (created, running, or paused), or whose log cannot be read right now and so may
        still be active, is never replaced silently: bind is refused, names the bound workflow,
        and asks for unbind first. A binding to a workflow that is closed, gone, corrupt, or not
        ours (drifted, malformed, or foreign) is stale, and bind replaces it, but only if the
        binding is still exactly the one it judged stale: if another process changed it in
        between, bind exits 2, leaves it alone, and asks you to run 'workflow binding' and retry. A binding
        file that is not ours (foreign or malformed) is never overwritten. Prints the
        classification and the binding as JSON. A binding records the association only; it does
        not change the workflow.
        Bind and unbind take turns per repository: one that cannot get the repository's lock
        within 2 seconds is refused (exit 2) and can be retried. bind prints the binding only if
        it is the one requested; if another process changed it meanwhile, bind exits 2 and says so.
    unbind
        Remove the binding of the repository containing the working directory and print
        {"removed": true} or {"removed": false}. Idempotent: unbinding a repository that is not
        bound succeeds. A foreign or malformed binding file is refused and left untouched.
    binding
        Read-only: print the binding's classification (absent, owned, foreign, malformed, or
        unavailable) and, when it is owned, the binding plus the bound workflow's classification
        and status (absent when its log is gone). A workflow store that cannot be read is
        reported in that section as data, not as an error.
    The lifecycle verbs print the resulting classification and state (or, for status, the
    current one) as JSON on stdout and report errors on stderr. Exit 0 on success, 2 on a
    refused or invalid operation (an illegal transition, a failed verify, non-owned on-disk
    state; for the binding verbs, no git repository, a workflow that cannot be bound, a
    binding file that is not ours or cannot be used (foreign, malformed, unavailable), another
    bind or unbind in progress for the repository (busy), or a binding another process changed
    meanwhile), 1 on a usage error (including an unknown flag). Provenance
    (worktree root, git HEAD) is observed by walking the .git directory by hand; it never runs
    the git binary or any other subprocess, and any part it cannot read is left empty rather
    than failing the operation.

engine <verb>
    The sections that follow are verbs of the installed engine binary, ~/.claude/bin/trysm, which was
    ~/.claude/bin/gentle-ai-overlay. It has the command's name but not all its verbs: `engine status` checks the
    installed hooks, and `trysm status` the deployed targets. After an update, `trysm install-hooks` builds the
    binary under the new name and makes the hooks run it. Wherever the script builds the binary and the old path is
    still there, the old path becomes a link to the new one, so a hook that has not been installed again keeps working.

engine plugin-generate [--check]
    Engine verb, for who builds trysm: run it from a checkout as `OVERLAY_DIR=<repo-root> go run ./cmd/ plugin-generate`
    in `engine/`. It writes plugins/trysm/, the root of the Claude Code plugin, from the shipped skills and agents, the
    output style, LICENSE, NOTICE, LICENSES/, the ask-first line of the owner rules, the hooks and the command `trysm` of a plugin install. Every file there but
    .claude-plugin/ is the generator's: it removes what it did not write. --check writes nothing and names each file that
    is missing, differs or is not part of the plugin (exit 1). Any other argument is a usage error.
    The plugin it writes downloads its engine: `hooks/fetch-engine.sh`, the first SessionStart hook, puts the binary of
    this machine (Linux only, amd64 or arm64) in the plugin's data folder, after it checks the sha256 that comes
    with the plugin, and downloads only when the engine there does not have that sha256, as after an update or a rollback. In a checkout, which is of no release, it does nothing. When it cannot (no
    network, a wrong checksum, another platform) it says why to the user, keeps the engine that was there and exits 2;
    the session goes on, and without an engine the plugin's hooks that run it do nothing. The hooks of one event run at once,
    so in the first session after an install the SessionStart hook that runs the engine finds none; those of later events do.
    Another SessionStart hook runs no engine: it prints `hooks/ask-first.md`, which Claude Code adds to the session when it
    starts, resumes, is cleared or is compacted. The file is the ask-first line of instructions/owner-rules.md; the
    generator fails unless that file holds exactly one such line. The hook prints nothing when the `CLAUDE.md` of the Claude
    directory (`CLAUDE_CONFIG_DIR`, else `~/.claude`) already holds that line, as the owner rules block of `trysm apply`
    does, so a machine with both gets it once.
    The two `propagate` hooks name the plugin's copy of their contract (`--contract-path`), so the row they write in
    `.atl/skill-registry.md` points at a file that exists: a project of a plugin install holds no `skills/_shared/`.

engine plugin-release --version <version> --assets-url <https url> --checksums <file>
    Engine verb, for the release workflow, which runs it as `OVERLAY_DIR=<repo-root> go run ./cmd/ plugin-release` on
    the checkout it is about to publish. It writes into plugins/trysm/.claude-plugin/plugin.json the version, which is
    how Claude Code sees an update; into .claude-plugin/marketplace.json a source that takes the plugin from that same
    commit; and plugins/trysm/.claude-plugin/engine.release, with where the binaries are and their sha256, which the
    download hook reads. --checksums is what sha256sum printed for trysm-<os>-<arch>, each of the two targets, linux-amd64 and linux-arm64, once and
    nothing else. It writes nothing and exits 1 on anything else, on a version or a URL of another form, or without all
    three flags.

engine manifest routes --overlay-root <dir> --target <name> --skills-root <dir> [--agents-root <dir>] [--manifest <file>] [--managed] [--all-destinations] [--carried]
    Where the settings.json beside --skills-root enables the plugin trysm@trysm, a row the plugin carries has no
    destination, so apply, status, the backups and the digest leave it out; --all-destinations keeps it (capture and
    bootstrap read what is deployed), and --carried tells those rows alone, with their destinations (the migration).
    A settings.json that cannot be read is said on stderr and counts as one without the plugin.
    Engine verb (Phase 9, B1): there is no `overlay manifest` wrapper, so run it on the installed engine binary,
    ~/.claude/bin/trysm. It decides where each row of overlay.manifest goes, and is what `apply`, `status`,
    `sync-check`, `capture`, `restore` and `bootstrap` ask. Read-only: it prints one line per
    row, in the order of the manifest, in five columns separated by a tab: the row's path; its route (`skill`, `claude-skill` (Claude Code only), `agent`, `output-style`,
    `non-deployable`, or the third column when it is none of these, which takes the skill route under its own name);
    where its file is in the overlay repository (`skills/<path>` for a skill, `agents/<path>`, the path itself for the
    others); the absolute path the overlay copies it from (empty for a row that is never deployed); and the absolute
    path it is copied to for --target (empty when the row goes nowhere for it, such as a row that is
    never deployed). A column with nothing to
    say is empty, and an empty column is never followed by one that is not. --managed keeps the rows whose second column
    is `managed`. The script owns the directories of its targets and hands them over: --skills-root is where --target
    keeps its skills, --agents-root where it keeps its native agents (needed when the manifest routes an agent or an output style to claude; an output style
    goes to the output-styles directory beside it); --manifest defaults to <overlay-root>/overlay.manifest. A manifest is read as the script
    always read it: a line is blank or a comment when only white space comes before its end or a `#`, and columns are
    separated by spaces and tabs alone. A path named twice takes the route of the first row that names it. An unknown
    --target and a manifest that is there and cannot be read are refused; a manifest that is not there has no row, and a warning on stderr says so (as the script always
    read it). Exit 0 on success; 1 on a usage error (including an unknown flag) or a refusal, with nothing on stdout,
    so a caller never acts on part of a manifest.

engine registry refresh --cwd <dir> [--force] [--quiet] [--skip-if-busy]
    Engine verb (T30, S17): there is no `overlay registry` wrapper, so run it on the installed
    engine binary, ~/.claude/bin/trysm. It writes the table of skills that `gentle-ai skill-registry refresh` used
    to write into `<dir>/.atl/skill-registry.md`, so that trysm does not need the gentle-ai binary to keep it current. The
    skills are listed in this order of sources: the directories of the project (`skills` and `.claude/skills`), then the
    directory of the home that exists (`~/.claude/skills`), and the registry names each source it
    found under `## Sources scanned`. A skill is keyed by the `name:` of the frontmatter of its `SKILL.md` (its directory when
    there is none); the first one found wins, the skills named `_shared` or `skill-registry` are left out (an `sdd-*` skill is listed like any other), and the rows
    are sorted by name in byte order. A description is the value of `description:` with the white space and the quotes at its ends
    dropped, a `>`, `|`, `>-` or `|-` block folded with single spaces, every `|` escaped, and a dash when there is none. Two
    differences from gentle-ai: it kept the first line of a value of several lines, where a quoted description written over several
    lines is read whole here; and it scanned the skill directories of twenty and more agents, where only Claude's are scanned here. The rows were checked against what gentle-ai 4.2.0 wrote in a sandbox. Every line of the registry that
    is not the generated head (title, the comment that names this command, `Last updated:`, `## Sources scanned`, `## Contract`)
    or a row stays as it was, byte for byte: a section another tool owns, the loading
    protocol and the blocks `propagate` writes. The executor repair is gone, so a refresh drops what it wrote: every row with the
    scope executor in the table block (never inside another tool's section or below a heading) and the note "`sdd-*` phase skills are
    executor contracts." with the one blank line after it; a second refresh changes nothing. A project with no registry gets one, loading protocol included. It takes the lock
    `propagate` takes (`<registry>.lock`, waiting up to 2 seconds) and writes the registry whole through a temporary file and a
    rename (mode 0644). It writes nothing when only the `Last updated:` day (UTC) would change, unless --force, and it never edits
    `.gitignore`. A directory that holds neither `.git` nor `.atl` is skipped: stdout says `Skill registry refresh skipped
    (no-project-marker): <dir> is not a project root; run it from a project directory (one containing .git or .atl), or create the
    project first.` and nothing is written. Otherwise stdout says `Skill registry refreshed (<n> skills): <path>` or `Skill registry
    up to date (cache-hit): <path>`; --quiet says nothing. Exit 0 on success or when skipped; 1 on a usage error (--cwd is
    required, an unknown flag), a lock that stays taken, a registry it does not recognise (one with no `## Skills` table) or a file
    that cannot be read or written (`error: ...` on stderr), with the registry as it was. --skip-if-busy (the `UserPromptSubmit` hook
    runs with it) tries the lock once: a registry whose lock another process holds is left alone at once, silently, with exit 0,
    instead of waiting up to 2 seconds and failing. A cache-hit run takes a few milliseconds.

engine plugin-enabled --settings <path>
    Engine verb: exit 0 when the settings enable the plugin trysm@trysm, 1 when they do not (a file that is not there
    included), 2 on a usage error or a file that cannot be read. It writes nothing on stdout. The script asks it.

engine status [--only registry] [--cwd <dir>]
    Engine verb: `trysm status-hooks` runs it on the installed engine binary, ~/.claude/bin/trysm. It is the doctor
    of an installation: one line per check -- the binary, the hook families and guards in Claude Code's settings.json, the
    minimalism contract and the skill registry of the project -- as `[OK  ]`, `[WARN]` or `[FAIL]` with the words that say why.
    Exit 0 when every check is OK, 1 when one failed, 2 when none failed and one warns. `--cwd` names the directory whose
    `.atl/skill-registry.md` is looked for (the working directory by default). `--only registry` reports that registry alone, as
    the one line the full report would give, and exits with the code of that one check: a registry that is not there is OK (a
    project that does not use the overlay is no problem), one that is empty or white space only or cannot be read fails, one
    that lacks a scoped block (`minimalism-contract-scope`, `anti-generic-design-scope`) warns, and one that has both is OK. It
    is how `trysm doctor` judges the registry of a project, so the two never judge it differently. The arguments are read
    strictly, left to right. A flag takes its value as the next argument or after an equals sign in its own (`--cwd=<dir>`,
    `--only=registry`); the second is how a directory whose name starts with two dashes is given (`--cwd=--odd`), since a
    flag is never taken for the value of another. Any other argument, a flag without its value (missing, empty, or another
    flag in its place, so `--cwd --only registry` is a `--cwd` with no value), and an `--only` that names no check are usage
    errors, exit 1 with the reason on stderr and nothing on stdout. A usage error is not exit 2, which is the code of a
    degraded report. The callers in this repository are the overlay script's `status-hooks` (no argument) and its `doctor`
    (`--only registry --cwd <dir>`), and a test holds both.

engine runtime install|update|uninstall|status --target claude
    Besides the hooks of ~/.claude/settings.json, the Claude adapter keeps the owner's rules
    (`instructions/owner-rules.md`) in `<claude root>/CLAUDE.md` (~/.claude/CLAUDE.md), between the lines
    `<!-- trysm:owner-rules -->` and `<!-- /trysm:owner-rules -->`. A block an earlier install wrote between the
    `labdrian:owner-rules` lines is the same block: `install` and `update` rewrite it between the new lines, in its
    place, `status` calls it stale, and `uninstall` removes it. The rules are read from the overlay checkout
    in `TRYSM_OVERLAY_DIR`, else the nearest one
    above the working directory. `install` and `update` append the block after one blank line when it is absent (a missing file is created with the block alone) and replace it in place when
    it is there; every byte outside the two lines stays as it was, the `gentle-ai:` blocks and `user:memorycard-store`
    included; the file keeps its line ending (CRLF too) and a missing final newline. `uninstall` removes the block and
    the blank line `install` put before it, so an untouched file is given back byte for byte (a file `install` created
    is removed); a block that text follows is removed alone. A write is refused when the file changed after it was read,
    and a symbolic link to a missing file is refused. `status` is partial when the block is missing or stale, and says
    which verb fixes it. With no overlay checkout the result is the hooks-only one, with a note; with a checkout whose
    rules cannot be read, or markers, of either name, that are not one open line followed by one close line (the
    message names their lines), the action is partial and CLAUDE.md is left as it is.
    `install` and `update` write neither the `"agent"` nor the `"outputStyle"` key of `settings.json`. The style
    `output-styles/trysm.md` deploys to `~/.claude/output-styles` (route `output-style`); `uninstall` removes the
    `"outputStyle"` key an older install wrote only while it holds exactly `"trysm"` or `"labdrian"`, its former
    name; any other value (`"Gentleman"`, `null`, a number) belongs to the owner and is kept. The style file an
    earlier apply deployed under the former name is removed by `apply` (`retire-output-style`), and the key that
    named it is changed by `install-hooks`, as below.
    `trysm apply --target claude` (and `--target all`) runs
    `engine runtime install --target claude --component owner-rules` after the state row: it writes
    the owner rules block of `~/.claude/CLAUDE.md` and nothing else of the Claude adapter, so `settings.json` (the hooks,
    `permissions.deny`, `agent`, `outputStyle`) stays `trysm install-hooks`' alone; a checkout without
    `instructions/owner-rules.md` is silent, a missing engine binary prints the note, and a failed install is shown on
    stderr and makes apply exit non-zero. The `gentle-ai:` blocks leave the live files only through the owner-approved
    removal of the gentle-ai detach (S17), never through this adapter.
    After the deploy of the claude target, `apply` runs `engine retire-output-style --dir <the output styles directory it
    deployed to>`: it removes `labdrian.md` from there when the file equals a copy this product shipped and `settings.json`
    no longer names `"labdrian"` in `outputStyle`. A key that still names it, a file that differs from every copy, a file
    that is not a regular file and a `settings.json` that cannot be read leave the file where it is with one line that says
    why, and apply does not fail for it; `install-hooks` changes the key, and the next `apply` removes the file. Only the
    `settings.json` of the Claude home beside that directory is read: a project's own `.claude/settings.json` or
    `settings.local.json` that still sets `"outputStyle": "labdrian"` is not, and a session there loads no style once
    the file is gone.

engine runtime capabilities [--target claude|all]
    Engine verb (Phase 7): there is no `trysm runtime` wrapper, so run it on the installed engine
    binary, ~/.claude/bin/trysm. Read-only and declarative: it prints, as JSON, what
    each runtime adapter declares it supports (default --target all; a single target prints one
    declaration). A declaration has one claim per capability -- installation, projection, dispatch,
    cancellation, persistence, restart, authentication, memory-enforcement, skills -- each supported,
    partial, or unsupported. A supported or partial claim names the tests that prove it as
    <directory under engine/>:<TestName>, and a guard test verifies every named test exists; a
    partial or unsupported claim states its limit in "detail". "untested" appears only on a runtime
    whose model sessions no test drives (the Claude Code declaration has none). The output states what the engine's own
    tests prove, never what a runtime happened to do: a capability no test proves is declared
    unsupported, with the limit written. It reads no configuration, HOME, or file and starts no
    session. Exit 0 on success, 2 on an unknown --target value, 1 on a usage error (including an unknown flag).
    Claude Code memory-enforcement is partial: the PreToolUse gate denies a memory read of a source the plan
    excludes (memorycard reads, a procedural skill of the project lock), and every read
    with no project; memorycard searches must name the plan's project. Not
    enforced: a skill file read through Bash, and the project of a read by id. Writes are never blocked.
    The skills claim (Phase 8) says what carrying the overlay's governed skills into a runtime's skill
    directories is proven to do, and it is partial. The project tier -- skills install
    and skills adopt (.claude/skills), and project-register, project-revise, and
    project-retire -- is proven by engine tests: ownership by hash, foreign files kept, locks, the approval
    record that skills add needs for a global skill. The global tier is deployed by `trysm apply` (the
    overlay script), not by the engine, and there is no standalone global installer: its tests run the script
    on a fixture overlay and a sandbox home, never the real skills tree. Nothing detects an unused skill:
    retirement is an explicit decision, `skills project-retire` for the project tier and by hand for a global skill.
    No test observes a runtime loading a skill. A bound Claude Code
    session's projected context lists every capability that is not supported, so it now lists skills=partial
    with the others.

engine runtime probe [--target claude|all]
    Engine verb (Phase 7), run on the installed engine binary like runtime capabilities. Read-only: it
    prints, as JSON ({"version":1,"observations":[...]}), one observation per signal, from the
    real HOME and PATH: whether each selected runtime's credentials file is present (credentials:claude-code;
    default --target all) and, on every run, whether the memorycard store
    (memory:memorycard, `~/.memorycard/memory.db`) and the gentle-ai binary on
    PATH (gentle-ai-review) are present, stat only; and whether the project's procedural skills lock can be read
    (memory:procedural-skills), the one file it reads, through the same reader session start uses, so a lock that
    is present but invalid is unavailable with the reason. It never opens, reads, hashes, or prints the contents
    of any of the other files, never runs gentle-ai, and never
    names a path in its output, so "available" says a file or binary is present and nothing else: a present
    credentials file is not proof that the runtime is authenticated, a present database is not a healthy one, and
    a binary on PATH has not been run (each detail says so, and a test parses the prober's source to forbid opening
    files). The workflow verbs record the same observations on their events. The probe asks nothing of longterm-mem,
    which is no memory source any more (remove-longterm-mem-5): a workflow log that recorded memory:longterm-mem
    still reads, and the observation it holds stays what it was. Exit 0 on success,
    2 on an unknown --target value, 1 on a usage error (including an unknown flag).

engine projection hook --event UserPromptSubmit|PreToolUse|SessionStart|PostToolUse
    Internal hook command (Phase 7): Claude Code is meant to run it before each prompt (UserPromptSubmit),
    before each tool call (PreToolUse), when a session starts (SessionStart) and after a memory read has run (PostToolUse); a person does
    not. There is no `overlay projection` wrapper, so it runs on the installed engine binary,
    ~/.claude/bin/trysm. `install-hooks` installs it into Claude Code settings.json
    (one UserPromptSubmit entry and three PreToolUse entries: the file-edit tools, the Skill and Read tools,
    and the memorycard reads mem_search, mem_context and mem_get; plus one SessionStart entry, and two
    PostToolUse entries with the same memory-read matchers: Skill and Read, and the memorycard reads);
    removing the hooks removes all of them;
    on an existing install, re-run `install-hooks` and restart Claude Code to load it, because Claude Code reads
    hooks only at start and `status-hooks` reports degraded until the entries are in place. An install made
    before longterm-mem was taken out holds two more PreToolUse entries and two more PostToolUse entries, for
    its query and get tools: nothing runs them now, so `status-hooks` reports them as drifted entries,
    and `install-hooks` removes them. An install made before the gate stopped checking Engram holds one more
    PreToolUse entry and one more PostToolUse entry, for the Engram reads: they are drifted in the same way,
    reported by `status-hooks` and removed by `install-hooks` and by the removal of the hooks, and an entry of
    another program that shares their matcher is left as it is. Its tests feed it hook JSON.
    UserPromptSubmit, PreToolUse, SessionStart and PostToolUse are the events supported.
    PostToolUse (C23 M7, docs/architecture/adr-c23-m7-read-evidence.md): after a memory read the PreToolUse
    gate checks has run (a memorycard mem_search, mem_context or mem_get; the Skill tool for a procedural skill of the lock, or a Read of its SKILL.md), while an open
    workflow is bound, append one line to `<state home>/trysm/workflows/<project>/<workflow>.memory.jsonl`
    (0600, its own lock; the workflow log is never touched): the tool, the source, the project and goal or
    the id or skill the call named, the call and session ids, and the SHA-256 and length of tool_response,
    never the response itself. Its input may be up to 64 MiB. Writes are not recorded. Silent,
    or, when the line cannot be written, one
    {"hookSpecificOutput":{"hookEventName":"PostToolUse","additionalContext":"..."}} telling the agent the
    evidence of that read was not recorded and why.
    SessionStart (C23 M6): when a session starts, resumes, is cleared or is compacted, put the memory
    instructions of the workflow the repository is bound to into its context, once, as
    {"hookSpecificOutput":{"hookEventName":"SessionStart","additionalContext":"..."}}: the block
    `trysm memory plan --instructions` prints, plus (C23 M8) one line for each source of the plan that
    the hook found it cannot read, "memorycard has no store yet (<reason>): memorycard creates it when it
    first opens it, so its reads find nothing until a record is saved." for memorycard when its store
    does not exist or is empty, "Do not call the memorycard tools: memorycard is unavailable in this
    session (<reason>), though the plan allows its reads and does not limit its writes." for memorycard
    otherwise and "Do not read <source>: it is unavailable in this session (<reason>)." for
    procedural-skills, without " (<reason>)" when the probe gives no reason: for memorycard it checks that
    its store (`MEMORYCARD_DB`, else `~/.memorycard/memory.db`) is a regular file that is not
    empty and only then runs `memorycard list`, so it runs nothing on a missing or empty store and never
    runs `engram` (best-effort: a store removed between the check and the run is created by memorycard);
    for procedural-skills it reads the project's procedural skills lock, with a three-second deadline. A source
    the probe has no check for, such as longterm-mem in a plan recorded before it was taken out, gets the same
    "Do not read <source>" line with the reason that no availability check exists for it, and nothing is run for it.
    The line only informs; the gate is unchanged. Silent when no workflow is bound, and for a binding or
    workflow it cannot follow, a closed one, a store it cannot read, or input it cannot use (the next
    prompt warns about those); it never removes a binding. When the input names a session it also
    records that the session's context was cut, so the next UserPromptSubmit of the session adds its block
    again (below); its output does not depend on that. Each UserPromptSubmit that adds a block keeps its
    one-line memory plan, so a workflow bound or narrowed in the middle of a session is still seen.
    UserPromptSubmit: put the workflow the repository is bound to (see `workflow bind`) into the session's
    context, so a new or restarted session is told the same thing as the last one. PreToolUse: gate a tool
    call against that workflow (below).
    Input: the hook JSON on stdin, at most 1 MiB. Only hook_event_name, cwd and session_id are read (cwd only when
    absolute, else the process's working directory is used; session_id only when it is text). The prompt is
    ignored, so the block depends on it no more than it did. The session id decides only whether the block is
    added again: UserPromptSubmit adds the block to a session only when its bytes differ from the last block it
    added to that session (S19), always on the session's first prompt and on the first one after SessionStart
    (start, resume, clear or compact). The last block is kept as a SHA-256, one line for each change, in
    `<state home>/trysm/projection-prompt/<sha256 of the source and the session>/last` (0700 directories, 0600 file, no
    cleanup), after the block was written to stdout; the same id sent under two `--source` values is two sessions. A prompt with no session id, a store that cannot be read or written, a warning, and the note of a
    closed workflow (which repeats until the binding is removed) are printed as they always were.
    Output: nothing, or exactly one JSON object,
    {"hookSpecificOutput":{"hookEventName":"UserPromptSubmit","additionalContext":"..."},"systemMessage":"..."},
    with either part left out when it is empty. additionalContext (at most 16 KiB, the same bytes for
    the same state, no timestamps) states the workflow id and project, the profile, the status, the
    goal id and a short digest, the recorded, current, and next stage, the memory plan (a read-only
    plan: scope, sources, project_id, goal_id, write=none; the profile ceiling narrowed by the
    directives the workflow log stored, exactly as `memory plan --project --workflow` prints it), the dependencies the last event recorded
    as unavailable, and the Claude Code capabilities the engine declares partial or unsupported. A
    paused workflow is announced as paused, to be advanced only after `workflow resume`. systemMessage is
    one warning line for the user.
    Silent (no output on either stream) when the repository has no binding, the working directory is
    not in a repository, or the input is not a usable hook input. A binding, or a bound workflow, that
    cannot be followed (foreign, malformed, drifted, unavailable, or gone) gives one warning and
    projects nothing; so does a binding store that cannot be opened or read (a real error, not an absent
    binding) and so does an internal error the hook recovered from (the warning is one short sanitized
    line; the full text goes to stderr). A closed workflow is announced in one line and its binding is
    removed, best effort and only if it is still the binding the hook read; the note says whether the
    binding was removed, left alone (another process had changed it), or the removal failed, in which
    case it names `trysm workflow unbind` and repeats on every prompt until the binding is gone.
    Read-only otherwise: UserPromptSubmit never appends to a workflow log or rewrites a binding (its one
    write is removing the binding of a closed workflow, above), starts no process, and makes no network
    call. Exit 0 always, so it can never block a prompt (it never exits 2), except 1 on a command line
    it does not understand.

    PreToolUse (the gate): reads the same hook JSON (hook_event_name, cwd, tool_name, and tool_input;
    everything else is ignored) and is strictly read-only: it never writes or unbinds, not even for a
    closed workflow (UserPromptSubmit does that). It decides from the binding and the bound workflow:
      - Paused workflow: Write, Edit, MultiEdit, and NotebookEdit are denied, with a reason that names the
        workflow and project and the two ways out, `trysm workflow resume --project <p> --workflow <w>`
        or `trysm workflow unbind`. It never denies Bash (a shell command cannot be classified
        reliably), a read, or any other tool.
      - Memory gate, for a created, running, or paused workflow, against the workflow's memory plan (the
        plan the context states: the profile ceiling narrowed by the directives the log stored). It checks
        the memory reads: the memorycard `mem_search`, `mem_context` and `mem_get` tools (all of source
        memorycard), each by its MCP name, bare (mcp__memorycard__mem_search) or
        plugin-prefixed (mcp__plugin_memorycard_memorycard__mem_search); a lookalike server
        name (mcp__memorycardx__mem_search) is not one. No tool of longterm-mem is a memory read, whatever
        project it names (remove-longterm-mem-5). No tool of Engram is a memory read either (S15 of
        phase 9): an Engram read passes whatever it names. A plan with no project (scope none, the
        standalone-minimal profile) permits no read at all, and a read of a source the plan does not
        include is denied (a Goal that narrows a plan to procedural-skills alone leaves out memorycard, so a
        memory read is denied; the reason names the source and the profile and says to unbind). Then a
        `mem_search` or `mem_context` is denied when its `project` is missing, not a string, empty, or
        other than the name memorycard gives the workflow's identity (its last path segment:
        github.com/acme/proj-1 is proj-1), or when it sets `all_projects` to true; under scope goal it
        checks no goal, since no tool of a plan names one. A read by id (a memorycard `mem_get`)
        passes once its source is in the plan. A workflow that
        recorded no project identity (created before workflows recorded one) has its project checks
        skipped with one warning. The project's procedural skills are of source `procedural-skills`: the
        Skill tool for a skill the project's procedural skills lock records
        (`.trysm/procedural-skills.lock.json` at the worktree root, or `.labdrian/` in a project that keeps it there), and a Read whose absolute path,
        cleaned, is one of that skill's SKILL.md files (the lock's targets under the worktree root), are
        denied when the plan does not include that source (sdd), naming the skill. A skill the lock does
        not record, a skill the lock records as a registry install, and a global skill pass. A Read of any
        other file is not looked at: the hook decides that from the path before it reads the binding,
        the workflow, or the lock. No lock means no procedural skill. A lock that cannot be read allows,
        with one warning, when the plan would have denied a procedural skill.
        It never denies a write of any memory store.
      - Everything else is allowed: no binding, a binding or workflow it cannot follow (foreign, malformed,
        drifted, unavailable, gone), a closed workflow, an unrecognized status, a plan that cannot be
        computed, or input it cannot use. It never blocks on an unknown state.
    Output: a denial is exactly one JSON object,
    {"hookSpecificOutput":{"hookEventName":"PreToolUse","permissionDecision":"deny","permissionDecisionReason":"..."}},
    with exit 0 (the JSON decides; exit 2 is never used). An allow prints nothing, or only a
    {"systemMessage":"..."} warning when the gate had something to check and could not (a memory plan it
    cannot compute, a memorycard read whose input is not an object, a procedural skills lock it cannot read, a recovered internal error, which also goes to
    stderr in full); it never prints permissionDecision "allow", which would bypass Claude Code's normal
    permission flow. It stays silent for a binding or workflow it cannot follow, because it runs on every
    tool call and UserPromptSubmit already warns once per prompt. An in-flight tool call cannot be
    interrupted: the gate acts at the next tool call. Like the projection, it does nothing until you re-run
    `install-hooks` and restart Claude Code.

engine skills guard-hook
    Internal hook command: Claude Code is meant to run it before each Bash and file-edit tool call; a person does
    not. It runs on the installed engine binary, ~/.claude/bin/trysm. `install-hooks` installs it into Claude
    Code settings.json (two PreToolUse entries, one for Bash and one for Write, Edit, MultiEdit, and NotebookEdit);
    on an existing install, re-run `install-hooks` and restart Claude Code to load it, because Claude Code reads
    hooks only at start and `status-hooks` reports degraded until the entries are in place.
    It denies the agent running `skills approve` unless the approver label starts with `agent:` (`--approver agent:claude` or
    `--approver=agent:claude`, quoted or not, and a quoted label may hold spaces, as in `--approver "agent:claude sonnet"`, but not a quote, a backslash, a `$` or a word `--approver`; every `--approver` written in the command must, though one a shell expansion adds, such as `$(echo --approver alice)`, is not seen and the CLI keeps the last; and `agent:` in any other word does not
    count; the label is read as written, so `'\agent:x'` is not an agent label; the guard cuts a command at parentheses, so put `--approver` before any `$(...)`; the CLI itself accepts only `--approver <value>`, the `=` form is tolerated by the guard only), and writing a skill's `.approval.json` record with a file-edit tool. The reason names the verb, gives the agent the
    form it may run after reading every file of the skill, `trysm skills approve --id <id> --approver agent:<name>`, and gives the
    human the command to run in their own terminal: `trysm skills approve --id <id> --approver <name>`. Reading the record, the other skills verbs, and file
    contents that merely mention the verb are never denied.
    It is a speed bump, not a security boundary. It matches text only: the entry point (trysm, which names the command and the engine
    binary; labdrian and labdrian-overlay, the command's former names, as a script under them can be on disk; or gentle-ai-overlay, the binary's former name; with or without a path) followed by `skills approve` anywhere in a Bash command, including after
    `cd x &&` and inside `sh -c '...'`, or a file tool whose target file is named `.approval.json` (the last path component
    is compared, case-insensitively, in any directory; a longer name that merely ends in it is not matched). It is not a shell parser, so
    it can be bypassed (an alias under another name, a variable that holds the entry point, a script written to a file
    and run, an encoded command, or a shell redirection into the record), and it can deny a command that only spells
    the invocation, such as an `echo`, a commit message, or a heredoc line naming `trysm skills approve`; `rg` and
    `grep` searches for it are not denied, unless the `rg` segment is handed a program to run with `--pre` or
    `--hostname-bin` (bare or as `--flag=value`; flags that only start with the same letters, such as `--pretty` and
    `--pre-glob`, do not count). Reword such a command. The record's real guarantee is unchanged: it matches
    the exact bytes of every file of the skill beside it.
    Input: the hook JSON on stdin, at most 8 MiB (input over that is denied, unjudged: the agent controls the length of its own command). Only tool_name and the command,
    file_path, and notebook_path fields of tool_input are read.
    Output: nothing, or exactly one JSON object,
    {"hookSpecificOutput":{"hookEventName":"PreToolUse","permissionDecision":"deny","permissionDecisionReason":"..."}},
    with exit 0 (the JSON decides; exit 2 is never used). An allow prints nothing and never permissionDecision "allow".
    It never blocks on an error: input it cannot decode, a failing stdin or stdout, and a recovered internal error all
    allow the call (this hook runs on every Bash and file-edit call). A recovered internal error also shows one short sanitized `systemMessage` naming
    the approve guard and saying the tool call was not checked and was not denied, so a guard that stopped guarding does
    not look like one that allowed; the full error goes to stderr. It is never a permission decision. With the engine binary missing the hook does nothing, and `status-hooks` reports it.
    Exit 0 always, except 1 on a command line it does not understand.

engine review stop-hook
    Internal hook command: Claude Code is meant to run it each time the agent is about to stop; a person does not.
    It runs on the installed engine binary, ~/.claude/bin/trysm. `install-hooks` installs it into Claude
    Code settings.json (one entry, on Stop); on an existing install, re-run `install-hooks` and restart Claude Code to
    load it, because Claude Code reads hooks only at start and `status-hooks` reports degraded until the entry is in
    place. `uninstall-hooks` removes that entry and, on Stop, no other: an entry of another program stays.
    It asks for what the first commit with unfinished review steps misses, one commit and not the whole branch. In a
    working tree that keeps features (edd/review-results, or the legacy odd/review-results; the features are those of both) with HEAD on a branch other than the default one
    (origin/HEAD, else main, else master), it walks the first-parent line of the branch, from the commit the branch was
    made on, and blocks the stop for the first commit that misses anything `review check` asks of it. The commits are
    those of the branch that the default branch lacks and, when the branch tracks a local branch of another name (its
    upstream, `branch.<b>.remote` being `.`), the commits of that branch up to the fork point (`git merge-base HEAD
    <upstream tip>`, never the tip) lack too, so a branch made with `git switch -c <child> --track <parent>` is asked only
    for its own commits. It is asked as before with no upstream, a remote upstream of any name (`git push -u` included),
    an upstream of the branch's own name, an upstream tip that already holds HEAD (the parent took the child's commits by
    fast-forward or merge), a branch that does not exist, or any read that fails. Residual: a parent that merged some of
    the child's commits, with the child adding more after, leaves the merged ones out, which the parent's own chain then
    holds. The reason lists
    each thing the commit misses with the command that answers it: the `Risk:` trailer (`git commit --amend --trailer`
    when the commit is HEAD), `trysm review sweep --feature <feature> --base <base> --head <head>`, `trysm review
    record --role sweeper` for a sweep that fired, and the review, `trysm review bind --base <base> --head <head>`, then record and verify the reviewer's
    reply. A passive commit (`Risk: none`) needs nothing, so a
    passive commit is never asked. A commit is reviewed when a stored result or an exemption that binds a commit, of any
    feature, reads back and holds to git as `review check` holds it, whatever its outcome: a result that blocks counts
    as a review of the commit, and `review check` is what judges how the reviews turned out. So the review is asked for
    the commit after the last one that an unbroken chain of reviews reaches, and a reviewed commit that misses a record
    is asked again. It does not judge the work of a commit beyond that: a commit whose `Risk:` names an item is asked for as any other,
    and only a `Risk: none` commit, which is passive, is never asked (`review exempt` stays for a record that binds one).
    It asks for each thing a commit misses once for each session and commit (a repository that does not tell its
    default branch, once for each session), remembered under $XDG_STATE_HOME/trysm/review-stop/ (default ~/.local/state), outside the
    working tree; a session with no session_id counts as one session. It never blocks the stop of an agent that a stop
    hook is already making continue (stop_hook_active).
    Input: the hook JSON on stdin, at most 1 MiB (more is input it cannot use). Only session_id, cwd, hook_event_name
    and stop_hook_active are read, and an event other than Stop is ignored.
    Output: nothing (the stop happens), or exactly one JSON object, {"decision":"block","reason":"..."}, with exit 0.
    It never blocks on an error: input it cannot use, a tree with no features, a detached HEAD, the default branch, a
    state home it cannot find, a git or a store that fails, and a recovered internal error all let the stop happen
    (an error is one line on stderr). With the engine binary missing the hook does nothing, and `status-hooks` reports it.
    Exit 0 always, except 1 on a command line it does not understand.

engine roles builder-guard
    Internal hook command: Claude Code is meant to run it before every Agent call; a person does not. It runs on the
    installed engine binary, ~/.claude/bin/trysm. `install-hooks` installs it into Claude Code settings.json
    (one PreToolUse entry on the Agent tool, beside the minimalism and design entries of gate-task, which it neither
    claims nor changes); on an existing install, re-run `install-hooks` and restart Claude Code to load it, because
    Claude Code reads hooks only at start and `status-hooks` reports it as a warning, and `runtime status --target
    claude` as partial, until the entry is in place. `uninstall-hooks` removes that entry and no other on the Agent
    matcher: an entry of another program stays.
    It denies launching the builder (subagent_type "builder", or "trysm:builder" as a plugin install names it) unless its prompt cites a unit of a work spec.
    The plugin's hooks run it, and the two entries of gate-task, with `--plugin`: they then judge only the plugin's own
    agents, so "trysm:builder" is guarded and given the contracts, and an agent named "builder" is the user's and is left
    alone. The
    prompt must hold exactly one line `Spec: docs/playbook/works/<work>/spec.md, U<n>[, U<n>...]` (the path is absolute,
    or relative to the root of the git worktree that holds the session cwd; a relative path that leaves the worktree,
    or one with no git repository holding the cwd, is refused). Each cited unit is exactly one row of the `## Units`
    table of that spec, a line that starts `| U<n> |`. Defining the work with `/playbook:define` writes the spec and its
    units; the builder never writes them. Every builder launch needs a unit, review fix rounds included. A denial says
    why and to define the work first, then to launch the builder with the line
    `Spec: docs/playbook/works/<work>/spec.md, U<n>`. The launch is not held to a workflow.
    Once the call is decoded as a builder launch, every failure denies: a spec that cannot be read (not found, not
    a regular file, a link, over 8 MiB), a prompt that cites nothing, an internal error. Input it cannot decode, or a
    failing stdin, is allowed with one line on stderr, because denying it would block every Agent call of the session.
    An Agent call over 4 MiB is denied whatever the agent. Every other agent is allowed untouched, with no output and no
    file read.
    Output: nothing, or exactly one JSON object, {"hookSpecificOutput":{"hookEventName":"PreToolUse","permissionDecision":"deny","permissionDecisionReason":"..."}},
    with exit 0 (the JSON decides; exit 2 is never used); an allow prints nothing and never permissionDecision "allow".
    The installed command never blocks by its exit code, and with the engine binary missing the hook does nothing and
    `status-hooks` reports it. Exit 0 always, except 1 on a command line it does not understand.
    Limits: it is a speed bump against building what nobody defined, not a security boundary. It reads text, so the
    writer of the spec can add a row for a unit nobody defined, and it guards Claude Code only.

overlay --help
    Show this help.
```
