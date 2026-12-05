# shellcheck shell=bash
#
# migration
#
# The move of an installation made under the old name: its data directory under the home and its
# directory under the state home. The engine does it (`migrate-home`); this module says when the
# engine has to be asked.
#
# Sourced by bin/trysm in the order it lists, never run: it defines functions and
# variables and does nothing else.

# legacy_dir_pending <old> <new> succeeds when <old> is a directory (or a link to one) that does not
# lead to <new>: one that is still to be moved, or that stands beside the new one.
legacy_dir_pending() {
  [[ -d "$1" ]] && ! [[ "$1" -ef "$2" ]]
}

# migrate_legacy_home runs before every command that does something, so that no command reads or
# writes the new directories before what was under the old ones is in them. It asks for nothing, and
# needs no engine, on a machine that holds nothing under the old names.
migrate_legacy_home() {
  local state_home="${XDG_STATE_HOME:-$HOME/.local/state}"
  legacy_dir_pending "$HOME/$BRAND_LEGACY_DATA_DIR_NAME" "$HOME/$BRAND_DATA_DIR_NAME" \
    || legacy_dir_pending "$state_home/$BRAND_LEGACY_STATE_NAMESPACE" "$state_home/$BRAND_STATE_NAMESPACE" \
    || return 0
  ensure_engine_binary >&2
  "$ENGINE_BINARY" migrate-home >&2 \
    || die "this installation could not be moved to its new directories, so nothing else was done. If the engine did not know 'migrate-home', remove $ENGINE_BINARY and run the command again to build it."
}
