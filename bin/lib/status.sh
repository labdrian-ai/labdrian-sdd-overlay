# shellcheck shell=bash
#
# status
#
# The status command: drift between the repository and each target.
#
# Sourced by bin/labdrian-overlay in the order it lists, never run: it defines functions and
# variables and does nothing else.

# Lines of the file list of `git diff --stat upstream..main` that `status` prints before it cuts.
STATUS_DIFF_LINES=50

cmd_status() {
  # shellcheck disable=SC2164  # errexit is on (set -e in bin/labdrian-overlay): a failed cd ends the run
  cd "$OVERLAY_DIR"

  local target_arg="all"
  local full=false

  while [[ $# -gt 0 ]]; do
    case "$1" in
      --target)
        shift
        target_arg="${1:-}"
        [[ -n "$target_arg" ]] || die "--target requires an argument. Run '$BRAND_NAME targets' to list them, or omit the flag for all."
        ;;
      --full) full=true ;;
      *) die "Unknown option: $1. Usage: $BRAND_NAME status [--target <name>|all] [--full]" ;;
    esac
    shift || true
  done

  echo "=== Branch ==="
  git rev-parse --abbrev-ref HEAD

  echo ""
  echo "=== Diff upstream..main ==="
  local diff_stat diff_summary diff_files diff_lines
  if ! diff_stat="$(git diff --stat upstream..main 2>/dev/null)"; then
    echo "(no diff: the branch 'upstream' is missing. Run '$BRAND_NAME bootstrap' in a new clone.)"
  elif [[ -z "$diff_stat" ]]; then
    echo "(no diff)"
  else
    # Summary first (the last line of --stat), then the file list capped at STATUS_DIFF_LINES
    # lines: a long-lived overlay clone prints thousands of lines here (trysm-efficiency-7).
    # --full prints all of them. One git call: the diff is the slow part.
    diff_summary="${diff_stat##*$'\n'}"
    diff_files="${diff_stat%$'\n'*}"
    diff_lines="$(printf '%s\n' "$diff_files" | wc -l)"
    echo "$diff_summary"
    if [[ "$full" == true || "$diff_lines" -le "$STATUS_DIFF_LINES" ]]; then
      printf '%s\n' "$diff_files"
    else
      printf '%s\n' "$diff_files" | sed -n "1,${STATUS_DIFF_LINES}p"
      echo "... $((diff_lines - STATUS_DIFF_LINES)) more lines. Run '$BRAND_NAME status --full' or 'git diff --stat upstream..main' to see them all."
    fi
  fi

  for t in $(resolve_targets "$target_arg"); do
    echo ""
    echo "=== Status: $t ==="

    local rel_path rr_src rr_dest repo_file live_file
    manifest_routes_load "$t"
    while IFS=$'\t' read -r rel_path _ _ rr_src rr_dest; do
      # Skip if the route does not apply to this target
      [[ -z "$rr_dest" ]] && continue

      repo_file="$rr_src"
      live_file="$rr_dest"

      if [[ ! -f "$repo_file" ]]; then
        echo "  MISSING in repo: $rel_path"
      elif [[ ! -f "$live_file" ]]; then
        echo "  MISSING in target: $rel_path"
      else
        if diff --brief "$repo_file" "$live_file" > /dev/null 2>&1; then
          echo "  in sync  : $rel_path"
        else
          echo "  DIFFERS  : $rel_path"
        fi
      fi
    done < <(manifest_routes_rows)

    # overlay-release-state R-001/R-002, sync-check-verdicts R-008: report
    # this target's recorded release version against its live aggregate
    # digest, independent of the per-file drift lines above.
    local target_digest recorded recorded_version recorded_digest
    target_digest="$(compute_target_digest "$t" live)"
    recorded="$(state_read_target "$t")"
    if [[ "$recorded" == "NEVER_DEPLOYED" ]]; then
      echo "  version: never deployed"
    else
      IFS=$'\t' read -r recorded_version recorded_digest _ <<< "$recorded"
      if [[ "$target_digest" == "$recorded_digest" ]]; then
        echo "  version: in sync at $recorded_version"
      else
        echo "  version: $recorded_version (drift detected -- run '$BRAND_NAME apply --target $t')"
      fi
    fi
  done

  return 0
}
