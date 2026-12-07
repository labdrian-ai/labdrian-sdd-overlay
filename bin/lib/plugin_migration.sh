# shellcheck shell=bash
#
# plugin_migration
#
# The migrate-to-plugin command: an installation made by apply and install-hooks becomes one of the
# Claude Code plugin, and keeps what the plugin does not carry (trysm-launch-39).
#
# Sourced by bin/trysm in the order it lists, never run: it defines functions and
# variables and does nothing else.

# The marketplaces the plugin is installed from, each as "<name> <source>": the first is the
# marketplace of the plugin it depends on.
PLUGIN_MARKETPLACES=(
  "playbook andresfrei/playbook"
  "$BRAND_NAME $BRAND_REPOSITORY"
)

# install_plugin SETTINGS installs the plugin into the Claude Code home of SETTINGS with the claude CLI,
# which reads CLAUDE_CONFIG_DIR as this script does. It asks even when SETTINGS enables the plugin
# already, which does not say that it is installed; the CLI does nothing for one that is. A marketplace
# the home already declares is kept as it is, whatever its source. It ends the run when SETTINGS does
# not enable the plugin afterwards.
install_plugin() {
  local settings="$1" rc=0
  "$ENGINE_BINARY" plugin-enabled --settings "$settings" || rc=$?
  [[ "$rc" -le 1 ]] || die "cannot tell whether $settings enables the plugin; nothing was changed"

  command -v claude >/dev/null 2>&1 || die "claude is not on PATH, and the plugin is installed with it; nothing was changed"
  local known entry name source
  known="$(claude plugin marketplace list --json)" || die "'claude plugin marketplace list' failed; nothing was removed"
  for entry in "${PLUGIN_MARKETPLACES[@]}"; do
    read -r name source <<<"$entry"
    grep -qE "\"name\"[[:space:]]*:[[:space:]]*\"$name\"" <<<"$known" && continue
    claude plugin marketplace add "$source" || die "could not add the marketplace $source; nothing was removed"
  done
  claude plugin install "$PLUGIN_ID" || die "could not install $PLUGIN_ID; nothing was removed"
  plugin_enabled "$settings" || die "$settings does not enable $PLUGIN_ID after the install; nothing was removed"
}

# shipped_copy FILE REPO_REL is true when FILE holds what REPO_REL holds in some commit of main, local
# or of origin, which is what apply deploys: a copy of this version or an earlier one. A file that was
# edited, or is not ours, matches none; a stash and a branch that was not merged, checked out or not, do
# not count. A checkout with no main has only what is checked out to go by.
shipped_copy() {
  local blob history ref
  local -a refs=()
  for ref in refs/heads/main refs/remotes/origin/main; do
    git -C "$OVERLAY_DIR" rev-parse --verify --quiet "$ref" >/dev/null && refs+=("$ref")
  done
  [[ "${#refs[@]}" -gt 0 ]] || refs=(HEAD)
  blob="$(git -C "$OVERLAY_DIR" hash-object --no-filters -- "$1")" || return 1
  history="$(git -C "$OVERLAY_DIR" log "${refs[@]}" -m --no-renames --format= --raw --no-abbrev -- "$2")" || return 1
  grep -qF -- " $blob " <<<"$history"
}

# reached_through_a_link FILE ROOT is true when FILE, or a directory between it and ROOT, is a link:
# removing it could remove a file that lives somewhere else.
reached_through_a_link() {
  local path="$1" root="$2"
  while [[ "$path" != "$root" && "$path" == */* ]]; do
    [[ -L "$path" ]] && return 0
    path="${path%/*}"
  done
  return 1
}

# How many copies the last remove_deployed_copies took out.
REMOVED_COPIES=0

# remove_deployed_copies HOME BACKUP removes from the Claude Code home the files the plugin carries that
# are copies this product shipped, after copying each into BACKUP, and the directories that leaves empty.
# Every other file of those paths stays, and is named.
remove_deployed_copies() {
  local home="$1" backup="$2" rr_repo_rel rr_dest dir removed=0
  local -a kept=()
  manifest_routes_load claude "" --carried
  while IFS=$'\t' read -r _ _ rr_repo_rel _ rr_dest; do
    [[ -n "$rr_dest" && ( -e "$rr_dest" || -L "$rr_dest" ) ]] || continue
    if reached_through_a_link "$rr_dest" "$home" || [[ ! -f "$rr_dest" ]] || ! shipped_copy "$rr_dest" "$rr_repo_rel"; then
      kept+=("$rr_dest")
      continue
    fi
    ensure_parent "$backup/$rr_repo_rel"
    cp -p -- "$rr_dest" "$backup/$rr_repo_rel"
    rm -- "$rr_dest"
    removed=$((removed + 1))
    dir="${rr_dest%/*}"
    while [[ "$dir" != "$home" && "$dir" == */* ]] && rmdir -- "$dir" 2>/dev/null; do
      dir="${dir%/*}"
    done
  done < <(manifest_routes_rows)

  REMOVED_COPIES="$removed"
  echo "  removed $removed deployed copies of what the plugin carries"
  if [[ "${#kept[@]}" -gt 0 ]]; then
    echo "  kept ${#kept[@]} files that are not a copy this product shipped (edited, or a link); the plugin has its own:"
    printf '    %s\n' "${kept[@]}"
  fi
}

# version_in_sync prints the version of the last apply when the claude target holds what that apply
# recorded, and nothing otherwise.
version_in_sync() {
  local recorded version digest
  recorded="$(state_read_target claude)"
  [[ "$recorded" != "NEVER_DEPLOYED" ]] || return 0
  IFS=$'\t' read -r version digest _ <<<"$recorded"
  [[ "$digest" == "$(compute_target_digest claude live)" ]] || return 0
  printf '%s' "$version"
}

cmd_migrate_to_plugin() {
  [[ $# -eq 0 ]] || die "migrate-to-plugin takes no arguments (got: $*)"
  git -C "$OVERLAY_DIR" rev-parse --git-dir >/dev/null 2>&1 \
    || die "$OVERLAY_DIR is not a git checkout: its history says which deployed files are ours"

  local home settings
  home="$(path_clean "${CLAUDE_CONFIG_DIR:-$HOME/.claude}")"
  settings="$home/settings.json"
  info "Migrating the installation in $home to the plugin $PLUGIN_ID"
  mkdir -p "$home"

  # The hooks that stay must name the engine by its current name, so the former one will not do.
  ensure_engine_binary
  [[ "${ENGINE_BINARY##*/}" == "$BRAND_ENGINE_BINARY_NAME" ]] || die "the engine could not be built (is go installed?); nothing was changed"

  local backups_dir="$STATE_DIR/backups/plugin-migration" backup
  mkdir -p "$backups_dir"
  backup="$(mktemp -d "$backups_dir/$(date -u +%Y%m%dT%H%M%SZ).XXXXXX")"
  [[ ! -f "$settings" ]] || cp -p -- "$settings" "$backup/settings.json"

  # The state of the last apply is that of the default home. It is rewritten, without the removed copies,
  # only when the home holds what it says: otherwise status goes on reporting the drift.
  local synced=""
  [[ "$home" != "$HOME/.claude" ]] || synced="$(version_in_sync)"

  install_plugin "$settings"

  "$ENGINE_BINARY" merge-settings --settings "$settings" --hook-command "$ENGINE_BINARY" \
    || die "merge-settings failed; no file was removed"

  # The rows are placed in the home being migrated, which is not always the default one.
  # shellcheck disable=SC2034  # read by manifest_routes_load
  TARGET_PATHS["claude"]="$home/skills"
  # shellcheck disable=SC2034  # read by manifest_routes_load
  AGENT_TARGET_PATHS["claude"]="$home/agents"
  remove_deployed_copies "$home" "$backup"
  retire_former_output_style "$home/output-styles"

  local former
  former="$(former_engine_binary)"
  if [[ -e "$former" || -L "$former" ]] \
    && ! grep -qsF -- "bin/$BRAND_LEGACY_ENGINE_BINARY_NAME" "$settings" "$HOME/.claude/settings.json"; then
    rm -f -- "$former"
    echo "  removed the engine under its former name, $former"
  fi

  [[ -z "$synced" ]] || state_write_target claude "$synced" "$(compute_target_digest claude live)"

  local kept_backup="$backup (settings.json as it was, and every removed file)"
  if [[ "$REMOVED_COPIES" -eq 0 && -f "$backup/settings.json" ]] && cmp -s -- "$backup/settings.json" "$settings"; then
    rm -- "$backup/settings.json"
    rmdir -- "$backup"
    kept_backup="none: no file was removed and settings.json is as it was"
  fi

  echo ""
  echo "migrate-to-plugin complete."
  echo "  backup: $kept_backup"
  echo "  kept  : the skills and agents the plugin does not carry, the owner rules, longterm-mem and the data"
  echo "  note  : only $home was migrated; for another Claude Code home, run it with CLAUDE_CONFIG_DIR set"
  echo "Restart Claude Code to load the plugin."
}
