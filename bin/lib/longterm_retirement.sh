# shellcheck shell=bash
#
# longterm_retirement
#
# The retire-longterm-mem command: an installation that has longterm-mem (its MCP server, its SessionEnd sync
# hook, its vaults and its binary) is taken off it (remove-longterm-mem-6). The work is the engine's, in Go, where
# it is tested on temporary homes; this module finds the Claude Code home and the data directory, makes sure there
# is an engine to run, and passes them. Nothing runs it but the owner.
#
# Sourced by bin/trysm in the order it lists, never run: it defines functions and
# variables and does nothing else.

cmd_retire_longterm_mem() {
  local -a dry_run=()
  while [[ $# -gt 0 ]]; do
    case "$1" in
      --dry-run) dry_run=(--dry-run) ;;
      *) die "retire-longterm-mem: unknown argument: $1 (usage: $BRAND_NAME retire-longterm-mem [--dry-run])" ;;
    esac
    shift
  done

  local home settings
  home="$(path_clean "${CLAUDE_CONFIG_DIR:-$HOME/.claude}")"
  settings="$home/settings.json"

  ensure_engine_binary
  [[ "${ENGINE_BINARY##*/}" == "$BRAND_ENGINE_BINARY_NAME" ]] || die "the engine could not be built (is go installed?); nothing was changed"

  "$ENGINE_BINARY" retire-longterm-mem --settings "$settings" --data-dir "$STATE_DIR" ${dry_run[@]+"${dry_run[@]}"}
}
