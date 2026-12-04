# shellcheck shell=bash
#
# targets
#
# The deployment target: where Claude Code keeps its skills and native agents, the catalog that
# declares it (the ONE place a target is declared), the rules that read it
# (is_valid_target, is_copy_target, resolve_targets), and the targets command.
#
# Claude Code is the only target (playbook-v5-convergence-6): the overlay deploys to ~/.claude and the
# playbook plugin owns the rest.
#
# Sourced by bin/labdrian-overlay in the order it lists, never run: it defines functions and
# variables and does nothing else.

# shellcheck disable=SC2034  # read by the other modules
declare -A TARGET_PATHS=(
  [claude]="$HOME/.claude/skills"
)

# Native agent-route destinations.
# shellcheck disable=SC2034  # read by the other modules
declare -A AGENT_TARGET_PATHS=(
  [claude]="$HOME/.claude/agents"
)

# Every recognized --target, in the order `--target all` expands to, each as "<name>:<kind>". "copy":
# per-file, deployed via TARGET_PATHS above.
#
# This is the ONE place a target is declared. ALL_TARGETS (the order and the `--target all` expansion,
# see resolve_targets), TARGET_KINDS (the lookup behind is_valid_target/is_copy_target) and the
# `targets` subcommand (the catalog the TUI reads) are all derived from it just below.
TARGET_CATALOG=(
  claude:copy
)

declare -a ALL_TARGETS=()
declare -A TARGET_KINDS=()
for _catalog_entry in "${TARGET_CATALOG[@]}"; do
  ALL_TARGETS+=("${_catalog_entry%%:*}")
  TARGET_KINDS["${_catalog_entry%%:*}"]="${_catalog_entry#*:}"
done
unset _catalog_entry

# True (exit 0) when $1 names any recognized target.
is_valid_target() {
  [[ -v TARGET_KINDS["${1:-}"] ]]
}

# True (exit 0) when $1 is a per-file copy target with a TARGET_PATHS entry.
is_copy_target() {
  [[ "${TARGET_KINDS[${1:-}]:-}" == "copy" ]]
}

# Resolve --target argument to a space-separated list of target names.
# `all` expands to ALL_TARGETS, the same list `targets` prints.
resolve_targets() {
  local arg="${1:-all}"
  if [[ "$arg" == "all" ]]; then
    echo "${ALL_TARGETS[*]}"
  elif is_valid_target "$arg"; then
    echo "$arg"
  else
    local valid
    printf -v valid '%s, ' "${ALL_TARGETS[@]}"
    die "Unknown target: $arg. Valid: ${valid}all"
  fi
}

# cmd_targets: print the target catalog, one target per line, as "<name><TAB><kind>", in the order
# `--target all` expands to. The TUI reads this instead of keeping a list of its own. Read-only: it
# takes no arguments and touches no file.
cmd_targets() {
  [[ $# -eq 0 ]] || die "targets takes no arguments (got: $*)"
  local name
  for name in "${ALL_TARGETS[@]}"; do
    printf '%s\t%s\n' "$name" "${TARGET_KINDS[$name]}"
  done
}
