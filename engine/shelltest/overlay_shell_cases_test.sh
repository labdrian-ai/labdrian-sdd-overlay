#!/usr/bin/env bash
# The scripts these cases hand to `bash -c` are single-quoted on purpose: the
# inner shell expands them, not this one.
# shellcheck disable=SC2016
#
# Shell-level tests for bin/trysm: the engine binary that heals itself, `doctor`
# and `status-hooks` reporting it, the guard against messages that name a command
# that does not exist, and `self-update`.
#
# This repository had no shell test harness at all, which is why the shell
# hazards this file guards went unnoticed: every other suite here is a Go
# suite, and none of them execute a single line of bin/trysm.
#
# These cases used to share one script with the longterm-mem install path. When
# that path left (remove-longterm-mem), the cases below stayed, because they
# test code that is still in bin/trysm and nothing else pins it.
#
# It is a plain bash script on purpose — no new dependency, runnable by hand
# ("engine/shelltest/overlay_shell_cases_test.sh") — and it is wired into CI
# through overlay_shell_test.go, so the existing "Engine Tests" job runs it
# with no workflow change.
#
# bin/trysm guards its own dispatch with a BASH_SOURCE check
# precisely so it can be sourced and its internal functions called directly;
# that is the seam every case below uses.

set -uo pipefail

SCRIPT_DIR="$(cd -P "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "$SCRIPT_DIR/../.." && pwd)"
OVERLAY="$REPO_ROOT/bin/trysm"

if [[ ! -f "$OVERLAY" ]]; then
  echo "FAIL - overlay entrypoint not found at $OVERLAY" >&2
  exit 1
fi

failures=0
pass() { echo "ok   - $*"; }
fail() {
  echo "FAIL - $1" >&2
  shift
  [[ $# -gt 0 ]] && printf '       %s\n' "$@" >&2
  failures=$((failures + 1))
}

work_root="$(mktemp -d "${TMPDIR:-/tmp}/overlay-shelltest.XXXXXX")"
cleanup() { rm -rf "$work_root"; }
trap cleanup EXIT

# The script under test works on $HOME, and this harness is run by hand too: it gets a home of its
# own, never the one of whoever runs it. go keeps its caches where they were.
if command -v go >/dev/null 2>&1; then
  GOCACHE="$(go env GOCACHE)"
  GOPATH="$(go env GOPATH)"
  export GOCACHE GOPATH
fi
export HOME="$work_root/home"
export XDG_STATE_HOME="$HOME/.local/state"
mkdir -p "$XDG_STATE_HOME"

# new_case_dir prints a fresh, empty working directory for one case.
new_case_dir() {
  local dir="$work_root/$1"
  mkdir -p "$dir"
  printf '%s\n' "$dir"
}

# ---------------------------------------------------------------------------
# hazard (e): an engine binary older than the engine source it was built from
# ---------------------------------------------------------------------------
#
# ensure_engine_binary used to build only when the binary was ABSENT, so a
# repository that moved forward left a compiled artifact silently out of sync
# with the source that defines it. The symptom is an engine that rejects a
# flag the overlay legitimately passes, which reads as an overlay bug.

# write_fake_engine_tree lays out an engine source tree plus a `go` stand-in
# whose "build" writes a recognizable marker into the output path. That makes
# a rebuild provable from the binary's CONTENT, not from log text.
write_fake_engine_tree() {
  local dir="$1"
  mkdir -p "$dir/bin" "$dir/engine/cmd"
  printf 'package main\n\nfunc main() {}\n' > "$dir/engine/cmd/main.go"
  printf 'module engine\n' > "$dir/engine/go.mod"
  printf '\n' > "$dir/engine/go.sum"

  cat > "$dir/bin/go" <<'GOSTUB'
#!/usr/bin/env bash
# Minimal `go build -o <path> ./cmd/` stand-in.
out=""
while [[ $# -gt 0 ]]; do
  if [[ "$1" == "-o" ]]; then
    shift
    out="${1:-}"
  fi
  shift || true
done
[[ -n "$out" ]] || exit 1
if [[ "${FAKE_GO_BUILD_FAILS:-}" == "1" ]]; then
  echo "fake go: build failed" >&2
  exit 1
fi
printf '#!/usr/bin/env bash\n# %s\nexit 0\n' "${FAKE_BUILD_TAG:-rebuilt}" > "$out"
chmod +x "$out"
GOSTUB
  chmod +x "$dir/bin/go"
}

# write_stale_binary drops a binary at <path> whose mtime predates the source
# tree, i.e. exactly the fast-forwarded-repository shape.
write_stale_binary() {
  local path="$1"
  mkdir -p "$(dirname "$path")"
  printf '#!/usr/bin/env bash\n# original\nexit 0\n' > "$path"
  chmod +x "$path"
  touch -t 200001010000 "$path"
}

run_ensure_engine_binary() {
  local dir="$1"
  shift
  env PATH="$dir/bin:/usr/bin:/bin" "$@" bash -c '
    source "$1"
    set +e
    ENGINE_BINARY="$2"
    ENGINE_SRC="$3"
    ensure_engine_binary
    echo "ENSURE-STATUS=$?"
  ' _ "$OVERLAY" "$dir/binary/trysm" "$dir/engine" 2>&1
}

case_binary_older_than_engine_source_is_rebuilt() {
  local dir out
  dir="$(new_case_dir engine-stale-go)"
  write_fake_engine_tree "$dir"
  write_stale_binary "$dir/binary/trysm"

  out="$(run_ensure_engine_binary "$dir" FAKE_BUILD_TAG=rebuilt-by-go-change)"

  if ! grep -q -F -e "ENSURE-STATUS=0" <<<"$out"; then
    fail "stale binary: ensure_engine_binary did not succeed" "$out"
    return
  fi
  if ! grep -q -F -e "rebuilt-by-go-change" "$dir/binary/trysm"; then
    fail "a binary older than a .go source was not rebuilt" "$out"
    return
  fi
  pass "a binary older than an engine source is rebuilt"
}

# The twin the find expression can silently miss: a dependency bump changes
# behaviour as surely as a source edit, so go.mod and go.sum count as source.
case_binary_older_than_go_mod_is_rebuilt() {
  local dir out
  dir="$(new_case_dir engine-stale-gomod)"
  write_fake_engine_tree "$dir"
  touch -t 200001010000 "$dir/engine/cmd/main.go" "$dir/engine/go.sum"
  write_stale_binary "$dir/binary/trysm"
  touch "$dir/engine/go.mod"

  out="$(run_ensure_engine_binary "$dir" FAKE_BUILD_TAG=rebuilt-by-gomod)"

  if ! grep -q -F -e "rebuilt-by-gomod" "$dir/binary/trysm"; then
    fail "a binary older than go.mod was not rebuilt" "$out"
    return
  fi
  pass "a binary older than go.mod is rebuilt"
}

case_binary_older_than_go_sum_is_rebuilt() {
  local dir out
  dir="$(new_case_dir engine-stale-gosum)"
  write_fake_engine_tree "$dir"
  touch -t 200001010000 "$dir/engine/cmd/main.go" "$dir/engine/go.mod"
  write_stale_binary "$dir/binary/trysm"
  touch "$dir/engine/go.sum"

  out="$(run_ensure_engine_binary "$dir" FAKE_BUILD_TAG=rebuilt-by-gosum)"

  if ! grep -q -F -e "rebuilt-by-gosum" "$dir/binary/trysm"; then
    fail "a binary older than go.sum was not rebuilt" "$out"
    return
  fi
  pass "a binary older than go.sum is rebuilt"
}

# The twin that stops the fix from becoming its own defect: rebuilding on
# every invocation would put a go build in front of every overlay command.
case_binary_newer_than_every_source_is_not_rebuilt() {
  local dir out before after
  dir="$(new_case_dir engine-fresh)"
  write_fake_engine_tree "$dir"
  touch -t 200001010000 "$dir/engine/cmd/main.go" "$dir/engine/go.mod" "$dir/engine/go.sum"
  write_stale_binary "$dir/binary/trysm"
  touch "$dir/binary/trysm"
  before="$(cat "$dir/binary/trysm")"

  out="$(run_ensure_engine_binary "$dir" FAKE_BUILD_TAG=should-not-happen)"
  after="$(cat "$dir/binary/trysm")"

  if ! grep -q -F -e "ENSURE-STATUS=0" <<<"$out"; then
    fail "fresh binary: ensure_engine_binary did not succeed" "$out"
    return
  fi
  if [[ "$before" != "$after" ]]; then
    fail "a binary newer than every engine source was rebuilt anyway" "$out"
    return
  fi
  pass "a binary newer than every engine source is not rebuilt"
}

case_absent_binary_is_still_built() {
  local dir out
  dir="$(new_case_dir engine-absent)"
  write_fake_engine_tree "$dir"
  mkdir -p "$dir/binary"

  out="$(run_ensure_engine_binary "$dir" FAKE_BUILD_TAG=built-from-absent)"

  if ! grep -q -F -e "ENSURE-STATUS=0" <<<"$out"; then
    fail "absent binary: ensure_engine_binary did not succeed" "$out"
    return
  fi
  if [[ ! -x "$dir/binary/trysm" ]]; then
    fail "an absent binary was not built" "$out"
    return
  fi
  if ! grep -q -F -e "built-from-absent" "$dir/binary/trysm"; then
    fail "an absent binary was not built from source" "$out"
    return
  fi
  pass "an absent binary is still built"
}

# Stale and unbuildable is NOT the absent case: a stale binary may serve the
# command at hand perfectly, so refusing would brick every overlay command for
# a user whose Go toolchain disappeared. It must warn — naming the staleness
# AND the unknown-flag symptom it predicts — and continue.
assert_stale_warning_is_diagnosed() {
  local label="$1" out="$2"
  if ! grep -q -i -F -e "stale" <<<"$out"; then
    fail "$label: the warning does not name the staleness" "$out"
    return 1
  fi
  if ! grep -q -i -F -e "unknown flag" <<<"$out"; then
    fail "$label: the warning does not predict the unknown-flag symptom" "$out"
    return 1
  fi
  return 0
}

case_stale_binary_without_go_warns_and_continues() {
  local dir out before after
  dir="$(new_case_dir engine-stale-no-go)"
  write_fake_engine_tree "$dir"
  rm -f "$dir/bin/go"
  write_stale_binary "$dir/binary/trysm"
  before="$(cat "$dir/binary/trysm")"

  # A PATH with no `go` on it at all. It carries symlinks to the few
  # utilities the staleness probe itself needs, so "go is missing" is the
  # only thing this case injects.
  local nogo="$dir/nogo-bin" util
  mkdir -p "$nogo"
  for util in bash dirname find head mkdir; do
    ln -sf "$(command -v "$util")" "$nogo/$util"
  done

  out="$(
    env PATH="$nogo" /usr/bin/env bash -c '
      source "$1"
      set +e
      ENGINE_BINARY="$2"
      ENGINE_SRC="$3"
      ensure_engine_binary
      echo "ENSURE-STATUS=$?"
    ' _ "$OVERLAY" "$dir/binary/trysm" "$dir/engine" 2>&1
  )"
  after="$(cat "$dir/binary/trysm")"

  if ! grep -q -F -e "ENSURE-STATUS=0" <<<"$out"; then
    fail "stale binary without go: the command did not continue" "$out"
    return
  fi
  if [[ "$before" != "$after" ]]; then
    fail "stale binary without go: the existing binary was disturbed" "$out"
    return
  fi
  assert_stale_warning_is_diagnosed "stale binary without go" "$out" || return
  pass "a stale binary with no go toolchain warns and continues"
}

case_stale_binary_with_failing_build_warns_and_continues() {
  local dir out before after
  dir="$(new_case_dir engine-stale-build-fails)"
  write_fake_engine_tree "$dir"
  write_stale_binary "$dir/binary/trysm"
  before="$(cat "$dir/binary/trysm")"

  out="$(run_ensure_engine_binary "$dir" FAKE_GO_BUILD_FAILS=1)"
  after="$(cat "$dir/binary/trysm")"

  if ! grep -q -F -e "ENSURE-STATUS=0" <<<"$out"; then
    fail "stale binary with a failing build: the command did not continue" "$out"
    return
  fi
  if [[ "$before" != "$after" ]]; then
    fail "stale binary with a failing build: the existing binary was replaced" "$out"
    return
  fi
  assert_stale_warning_is_diagnosed "stale binary with a failing build" "$out" || return
  pass "a stale binary whose rebuild fails warns and continues"
}

# ---------------------------------------------------------------------------
# hazard (f): the operator can neither SEE nor deliberately repair the engine
# ---------------------------------------------------------------------------
#
# ensure_engine_binary heals on the way to running something, silently and by
# design. That leaves two gaps this section pins: `doctor` never reported the
# engine binary's freshness at all, and the only deliberate rebuild was
# `install-hooks`, which also rewrites ~/.claude/settings.json.

# run_doctor runs cmd_doctor against a fixture engine tree. <bindir> is the
# first PATH entry, which is how a case chooses whether `go` exists at all.
run_doctor() {
  local dir="$1" path="$2"
  shift 2
  env PATH="$path" STATE_DIR="$dir/state" bash -c '
    overlay="$1"; binary="$2"; src="$3"; shift 3
    source "$overlay"
    set +e
    ENGINE_BINARY="$binary"
    ENGINE_SRC="$src"
    cmd_doctor "$@"
    echo "DOCTOR-STATUS=$?"
  ' _ "$OVERLAY" "$dir/binary/trysm" "$dir/engine" "$@" 2>&1
}

# engine_doctor_line prints doctor's engine-binary line(s) only, so a case can
# assert on that check without matching the rest of the preflight.
engine_doctor_line() {
  grep -i -e "engine binary" <<<"$1"
}

# no_go_bindir builds a PATH entry with every utility doctor's own checks need
# and no `go`, so "the toolchain is missing" is the only injected condition.
no_go_bindir() {
  local dir="$1" nogo="$1/nogo-bin" util
  mkdir -p "$nogo"
  for util in bash cat dirname find grep head mkdir tr; do
    ln -sf "$(command -v "$util")" "$nogo/$util"
  done
  printf '%s\n' "$nogo"
}

case_doctor_reports_a_stale_engine_binary() {
  local dir out line
  dir="$(new_case_dir doctor-stale)"
  write_fake_engine_tree "$dir"
  write_stale_binary "$dir/binary/trysm"

  out="$(run_doctor "$dir" "$dir/bin:/usr/bin:/bin")"
  line="$(engine_doctor_line "$out")"

  if ! grep -q -i -F -e "stale" <<<"$line"; then
    fail "doctor: a stale engine binary is not reported as stale" "$out"
    return
  fi
  # The expensive part of the original incident was not the staleness, it was
  # that the resulting engine error read as an overlay bug.
  if ! grep -q -i -F -e "unknown flag" <<<"$line"; then
    fail "doctor: the stale line does not name the unknown-flag symptom" "$out"
    return
  fi
  pass "doctor reports a stale engine binary and names its symptom"
}

case_doctor_reports_an_absent_engine_binary_differently() {
  local dir out line
  dir="$(new_case_dir doctor-absent)"
  write_fake_engine_tree "$dir"
  mkdir -p "$dir/binary"

  out="$(run_doctor "$dir" "$dir/bin:/usr/bin:/bin")"
  line="$(engine_doctor_line "$out")"

  if ! grep -q -i -F -e "not found" <<<"$line"; then
    fail "doctor: an absent engine binary is not reported as absent" "$out"
    return
  fi
  # Absent and stale need different remedies, so they must not read alike.
  if grep -q -i -F -e "stale" <<<"$line"; then
    fail "doctor: an absent engine binary is reported as if it were stale" "$out"
    return
  fi
  # The deliberate repair is doctor --fix; install-hooks also rewrites
  # ~/.claude/settings.json, which is a hammer for this tack.
  if ! grep -q -F -e "doctor --fix" <<<"$line"; then
    fail "doctor: the absent-binary line does not name the deliberate repair" "$out"
    return
  fi
  pass "doctor reports an absent engine binary differently from a stale one"
}

# The twin that stops the check from reporting a problem on every run.
case_doctor_reports_a_current_engine_binary_as_healthy() {
  local dir out line
  dir="$(new_case_dir doctor-healthy)"
  write_fake_engine_tree "$dir"
  touch -t 200001010000 "$dir/engine/cmd/main.go" "$dir/engine/go.mod" "$dir/engine/go.sum"
  write_stale_binary "$dir/binary/trysm"
  touch "$dir/binary/trysm"

  out="$(run_doctor "$dir" "$dir/bin:/usr/bin:/bin")"
  line="$(engine_doctor_line "$out")"

  if ! grep -q -F -e "PASS" <<<"$line"; then
    fail "doctor: a current engine binary is not reported as healthy" "$out"
    return
  fi
  if grep -q -i -e "stale" -e "not found" <<<"$line"; then
    fail "doctor: a current engine binary is reported as a problem" "$out"
    return
  fi
  # The healthy state is the third of three, and says so.
  if ! grep -q -i -F -e "current" <<<"$line"; then
    fail "doctor: the healthy line does not distinguish current from merely present" "$out"
    return
  fi
  pass "doctor reports a current engine binary as healthy"
}

case_doctor_fix_rebuilds_a_stale_engine_binary() {
  local dir out
  dir="$(new_case_dir doctor-fix-stale)"
  write_fake_engine_tree "$dir"
  write_stale_binary "$dir/binary/trysm"

  out="$(FAKE_BUILD_TAG=rebuilt-by-doctor-fix run_doctor "$dir" "$dir/bin:/usr/bin:/bin" --fix)"

  # Proven by CONTENT, not by log text.
  if ! grep -q -F -e "rebuilt-by-doctor-fix" "$dir/binary/trysm"; then
    fail "doctor --fix did not rebuild a stale engine binary" "$out"
    return
  fi
  pass "doctor --fix rebuilds a stale engine binary"
}

case_doctor_fix_without_go_does_not_claim_a_repair() {
  local dir out before after nogo
  dir="$(new_case_dir doctor-fix-no-go)"
  write_fake_engine_tree "$dir"
  rm -f "$dir/bin/go"
  write_stale_binary "$dir/binary/trysm"
  before="$(cat "$dir/binary/trysm")"
  nogo="$(no_go_bindir "$dir")"

  out="$(run_doctor "$dir" "$nogo" --fix)"
  after="$(cat "$dir/binary/trysm")"

  if [[ "$before" != "$after" ]]; then
    fail "doctor --fix without go: the existing binary was disturbed" "$out"
    return
  fi
  if ! grep -q -i -F -e "could not repair" <<<"$out"; then
    fail "doctor --fix without go does not say it could not repair the engine binary" "$out"
    return
  fi
  if grep -q -i -e "^Engine binary rebuilt" <<<"$out"; then
    fail "doctor --fix without go claims a rebuild it did not perform" "$out"
    return
  fi
  pass "doctor --fix without a Go toolchain reports that it could not repair"
}

# The TUI's "Estado" row folds status-hooks in, so the overlay's own
# status path is where an operator sees this without any new TUI code.
case_status_hooks_surfaces_a_stale_engine_binary() {
  local dir out hits
  dir="$(new_case_dir status-hooks-stale)"
  write_fake_engine_tree "$dir"
  write_stale_binary "$dir/binary/trysm"

  out="$(
    env PATH="$dir/bin:/usr/bin:/bin" bash -c '
      overlay="$1"; binary="$2"; src="$3"
      source "$overlay"
      set +e
      ENGINE_BINARY="$binary"
      ENGINE_SRC="$src"
      cmd_status_hooks
    ' _ "$OVERLAY" "$dir/binary/trysm" "$dir/engine" 2>&1
  )"

  hits="$(grep -c -i -F -e "stale" <<<"$out")"
  if [[ "$hits" -eq 0 ]]; then
    fail "status does not surface a stale engine binary" "$out"
    return
  fi
  # status is a summary, not a report.
  if [[ "$hits" -ne 1 ]]; then
    fail "status surfaces the stale engine binary in $hits lines, not one" "$out"
    return
  fi
  if ! grep -q -i -F -e "unknown flag" <<<"$out"; then
    fail "status does not name the unknown-flag symptom" "$out"
    return
  fi
  pass "status surfaces a stale engine binary in one line"
}
# ---------------------------------------------------------------------------
# hazard (f): messages must name a command that exists
# ---------------------------------------------------------------------------

# There is no `overlay` on PATH: the entrypoint operators actually have is
# `trysm` (install-alias symlinks it). Every "run 'overlay <something>'"
# handed the operator a command that cannot run.
#
# This asserts over the WHOLE script (the entry point and every module in
# bin/lib) against the script's OWN dispatch table, not against a fixed list of
# messages, so a subcommand added later is covered without editing this case
# and the wrong name cannot come back one message at a time.
case_no_message_names_a_command_called_overlay() {
  local subs sub offenders="" module
  local -a files=("$OVERLAY")
  for module in "$REPO_ROOT"/bin/lib/*.sh; do
    [[ -f "$module" ]] && files+=("$module")
  done
  subs="$(
    awk '/^  case "\$COMMAND" in$/{inside=1; next} inside && /^  esac$/{exit} inside' "$OVERLAY" \
      | grep -oE '^ *[a-z][a-z-]*\)' \
      | tr -d ' )'
  )"
  # '<command>' is the usage-line placeholder; it names the same command.
  subs="$subs
<command>"

  if ! grep -qv '^<command>$' <<<"$subs"; then
    fail "could not read the dispatch table out of $OVERLAY; the guard below would pass vacuously"
    return
  fi

  for sub in $subs; do
    local hits
    # The leading class rejects '-overlay ...' after a hyphen and 'bin/overlay ...',
    # which are file paths, not the invented command name.
    hits="$(grep -nE "(^|[^-a-zA-Z0-9_./])overlay[[:space:]]+${sub}([^-a-zA-Z0-9_]|$)" "${files[@]}" || true)"
    if [[ -n "$hits" ]]; then
      offenders="$offenders
$hits"
    fi
  done

  if [[ -n "$offenders" ]]; then
    fail "bin/trysm tells the operator to run a command named 'overlay', which does not exist" "$offenders"
    return
  fi
  pass "no message names a command called 'overlay'"
}

# ---------------------------------------------------------------------------
# hazard (g): self-update must never move the operator off their branch
# ---------------------------------------------------------------------------

# cmd_self_update used to checkout main, merge, and checkout back, guarded by
# an EXIT trap that swallowed its own failure. Failing to return left the
# operator standing on main with nothing said, and 'git checkout main' fails
# for ordinary reasons that are not theirs -- main checked out in another
# worktree being the obvious one, and this repository's own layout. The cases
# below pin the replacement: main converges, HEAD never moves, and a refusal
# is reported instead of silently stranding anyone.
#
# They need REAL git repositories (a local 'origin' to fetch from), which no
# earlier case here needed, so this section brings its own throwaway-repo
# helper.

# new_selfupdate_repo <name> <legacy|tag> creates a throwaway upstream repo
# plus a clone of it under a fresh case directory and prints that directory.
# The upstream is left ONE commit ahead of the clone, so the clone always has
# something to converge to. In 'tag' mode that new upstream commit also
# carries an annotated release tag, which is what puts cmd_self_update on its
# tag path instead of its legacy origin/main path; 'legacy' mode leaves the
# repositories with no tags at all.
new_selfupdate_repo() {
  local dir up clone
  dir="$(new_case_dir "$1")"
  up="$dir/upstream"
  clone="$dir/clone"

  git init -q -b main "$up"
  git -C "$up" config user.email overlay@test.local
  git -C "$up" config user.name "Overlay Test"
  echo one > "$up/f"
  git -C "$up" add f
  git -C "$up" commit -qm one

  git clone -q "$up" "$clone"
  git -C "$clone" config user.email overlay@test.local
  git -C "$clone" config user.name "Overlay Test"

  echo two >> "$up/f"
  git -C "$up" commit -qam two
  [[ "$2" == tag ]] && git -C "$up" tag -a v1.0.0 -m release

  printf '%s\n' "$dir"
}

# run_self_update <case dir> runs cmd_self_update against <case dir>/clone,
# leaving its combined output in su_out and its exit status in su_status.
su_out=""
su_status=0
run_self_update() {
  su_out="$(
    OVERLAY_DIR="$1/clone" \
    STATE_DIR="$1/state" \
    bash -c 'source "$1"; cmd_self_update' _ "$OVERLAY" 2>&1
  )"
  su_status=$?
}

# (a) The core case: the operator is on their own branch, and stays there.
assert_side_branch_update_keeps_the_branch() {
  local mode="$1" dir clone head_before branch main_now expected
  dir="$(new_selfupdate_repo "self-update-side-$mode" "$mode")"
  clone="$dir/clone"

  git -C "$clone" checkout -q -b feature
  head_before="$(git -C "$clone" rev-parse HEAD)"

  run_self_update "$dir"
  if [[ "$su_status" -ne 0 ]]; then
    fail "[$mode] self-update from a side branch failed (exit $su_status)" "$su_out"
    return
  fi

  branch="$(git -C "$clone" rev-parse --abbrev-ref HEAD)"
  if [[ "$branch" != "feature" ]]; then
    fail "[$mode] self-update left the operator on '$branch', not 'feature'" "$su_out"
    return
  fi
  if [[ "$(git -C "$clone" rev-parse HEAD)" != "$head_before" ]]; then
    fail "[$mode] self-update moved the operator's HEAD" "$su_out"
    return
  fi

  expected="$(git -C "$dir/upstream" rev-parse main)"
  main_now="$(git -C "$clone" rev-parse main)"
  if [[ "$main_now" != "$expected" ]]; then
    fail "[$mode] main is at $main_now, expected $expected" "$su_out"
    return
  fi
  if ! grep -q -F -e "you are on 'feature'" <<<"$su_out"; then
    fail "[$mode] self-update never reported which branch the operator ended up on" "$su_out"
    return
  fi
  pass "[$mode] self-update from a side branch leaves the operator on it and fast-forwards main"
}

case_self_update_from_a_side_branch_legacy() {
  assert_side_branch_update_keeps_the_branch legacy
}

case_self_update_from_a_side_branch_tag() {
  assert_side_branch_update_keeps_the_branch tag
}

# (b) On main, the fast-forward happens in place and leaves them on main.
assert_update_from_main_stays_on_main() {
  local mode="$1" dir clone branch main_now expected
  dir="$(new_selfupdate_repo "self-update-main-$mode" "$mode")"
  clone="$dir/clone"

  run_self_update "$dir"
  if [[ "$su_status" -ne 0 ]]; then
    fail "[$mode] self-update from main failed (exit $su_status)" "$su_out"
    return
  fi

  branch="$(git -C "$clone" rev-parse --abbrev-ref HEAD)"
  if [[ "$branch" != "main" ]]; then
    fail "[$mode] self-update from main left the operator on '$branch'" "$su_out"
    return
  fi

  expected="$(git -C "$dir/upstream" rev-parse main)"
  main_now="$(git -C "$clone" rev-parse main)"
  if [[ "$main_now" != "$expected" ]]; then
    fail "[$mode] main is at $main_now, expected $expected" "$su_out"
    return
  fi
  if [[ "$(git -C "$clone" rev-parse HEAD)" != "$expected" ]]; then
    fail "[$mode] main's working tree did not follow the fast-forward" "$su_out"
    return
  fi
  if ! grep -q -F -e "you are on 'main'" <<<"$su_out"; then
    fail "[$mode] self-update never reported which branch the operator ended up on" "$su_out"
    return
  fi
  pass "[$mode] self-update from main fast-forwards in place and stays on main"
}

case_self_update_from_main_legacy() {
  assert_update_from_main_stays_on_main legacy
}

case_self_update_from_main_tag() {
  assert_update_from_main_stays_on_main tag
}

# (c) main checked out in another worktree: the update must REFUSE and SAY
# SO. This is precisely the case the old silent trap turned into "you are on
# main now and nobody told you".
assert_worktree_conflict_is_reported() {
  local mode="$1" dir clone main_before head_before branch
  dir="$(new_selfupdate_repo "self-update-worktree-$mode" "$mode")"
  clone="$dir/clone"

  git -C "$clone" checkout -q -b feature
  git -C "$clone" worktree add -q "$dir/other-worktree" main
  main_before="$(git -C "$clone" rev-parse main)"
  head_before="$(git -C "$clone" rev-parse HEAD)"

  run_self_update "$dir"
  if [[ "$su_status" -eq 0 ]]; then
    fail "[$mode] self-update reported success while main was checked out elsewhere" "$su_out"
    return
  fi
  if ! grep -q -F -e "worktree" <<<"$su_out"; then
    fail "[$mode] the refusal never mentions that main is checked out in another worktree" "$su_out"
    return
  fi
  if ! grep -q -F -e "you are still on 'feature'" <<<"$su_out"; then
    fail "[$mode] the refusal never tells the operator which branch they are on" "$su_out"
    return
  fi

  branch="$(git -C "$clone" rev-parse --abbrev-ref HEAD)"
  if [[ "$branch" != "feature" ]]; then
    fail "[$mode] the refusal stranded the operator on '$branch'" "$su_out"
    return
  fi
  if [[ "$(git -C "$clone" rev-parse HEAD)" != "$head_before" ]]; then
    fail "[$mode] the refusal moved the operator's HEAD" "$su_out"
    return
  fi
  if [[ "$(git -C "$clone" rev-parse main)" != "$main_before" ]]; then
    fail "[$mode] the refusal moved main anyway" "$su_out"
    return
  fi
  if [[ -n "$(git -C "$clone" status --porcelain --untracked-files=no)" ]]; then
    fail "[$mode] the refusal dirtied the operator's working tree" "$su_out"
    return
  fi
  pass "[$mode] main checked out in another worktree is refused, out loud, on the operator's own branch"
}

case_self_update_worktree_conflict_legacy() {
  assert_worktree_conflict_is_reported legacy
}

case_self_update_worktree_conflict_tag() {
  assert_worktree_conflict_is_reported tag
}

# (d1) R-006 survives the rewrite: local main ahead of the target is refused.
assert_main_ahead_is_refused() {
  local mode="$1" dir clone main_before branch
  dir="$(new_selfupdate_repo "self-update-ahead-$mode" "$mode")"
  clone="$dir/clone"

  git -C "$clone" checkout -q main
  echo local-only > "$clone/local"
  git -C "$clone" add local
  git -C "$clone" commit -qm "local only"
  git -C "$clone" checkout -q -b feature
  main_before="$(git -C "$clone" rev-parse main)"

  run_self_update "$dir"
  if [[ "$su_status" -eq 0 ]]; then
    fail "[$mode] self-update converged a main that is ahead of the target" "$su_out"
    return
  fi
  if ! grep -q -F -e "ahead of origin/main" <<<"$su_out"; then
    fail "[$mode] the refusal does not name the ahead-of-origin/main reason (R-006)" "$su_out"
    return
  fi
  if [[ "$(git -C "$clone" rev-parse main)" != "$main_before" ]]; then
    fail "[$mode] the refusal moved main anyway" "$su_out"
    return
  fi
  branch="$(git -C "$clone" rev-parse --abbrev-ref HEAD)"
  if [[ "$branch" != "feature" ]]; then
    fail "[$mode] the refusal left the operator on '$branch'" "$su_out"
    return
  fi
  pass "[$mode] local main ahead of the target is still refused (R-006)"
}

case_self_update_main_ahead_legacy() {
  assert_main_ahead_is_refused legacy
}

case_self_update_main_ahead_tag() {
  assert_main_ahead_is_refused tag
}

# (d2) The ref move itself must refuse a non-fast-forward. R-006's guard
# above catches the ordinary path, so this drives the convergence helper
# directly with a genuinely divergent commit: merge --ff-only's guarantee has
# to survive the switch to moving the ref without a checkout.
case_self_update_refuses_a_non_fast_forward() {
  local dir clone divergent main_before out status
  dir="$(new_selfupdate_repo self-update-nonff legacy)"
  clone="$dir/clone"

  # feature forks at commit one; main is then advanced to commit two, so
  # feature's tip is NOT a fast-forward of main.
  git -C "$clone" checkout -q -b feature
  echo side > "$clone/g"
  git -C "$clone" add g
  git -C "$clone" commit -qm side
  divergent="$(git -C "$clone" rev-parse HEAD)"
  git -C "$clone" fetch -q origin main
  git -C "$clone" update-ref refs/heads/main "$(git -C "$clone" rev-parse origin/main)"
  main_before="$(git -C "$clone" rev-parse main)"

  out="$(
    OVERLAY_DIR="$clone" \
    STATE_DIR="$dir/state" \
    bash -c 'source "$1"; cd "$2"; selfupdate_converge_main "$3"' \
      _ "$OVERLAY" "$clone" "$divergent" 2>&1
  )"
  status=$?

  if [[ "$status" -eq 0 ]]; then
    fail "a non-fast-forward target was accepted" "$out"
    return
  fi
  if ! grep -q -F -e "fast-forward" <<<"$out"; then
    fail "the refusal does not say it is not a fast-forward" "$out"
    return
  fi
  if [[ "$(git -C "$clone" rev-parse main)" != "$main_before" ]]; then
    fail "a non-fast-forward target moved main anyway" "$out"
    return
  fi
  pass "a non-fast-forward target is refused and main is left alone"
}

# The TWIN of the case above, and the one it cannot reach.
#
# selfupdate_converge_main has two branch positions: on main it merges in
# place, off main it moves the ref with `git fetch .`. The case above always
# calls from a side branch, so it only ever exercises the fetch refusal.
# Replacing `git merge --ff-only` with a plain `git merge` therefore left the
# whole harness green while main silently gained a merge commit -- the exact
# non-fast-forward the refusal exists to prevent, on the half nobody drove.
case_self_update_refuses_a_non_fast_forward_from_main() {
  local dir clone divergent main_before commits_before out status
  dir="$(new_selfupdate_repo self-update-nonff-onmain legacy)"
  clone="$dir/clone"

  # A TRUE sibling: fork, commit on the fork, then advance main independently.
  # Forking and committing alone is not enough -- that tip is a DESCENDANT of
  # main and merges cleanly as a fast-forward, which is how the first draft of
  # this case passed against correct code and proved nothing.
  git -C "$clone" checkout -q -b sibling
  echo side > "$clone/g"
  git -C "$clone" add g
  git -C "$clone" commit -qm side
  divergent="$(git -C "$clone" rev-parse HEAD)"
  git -C "$clone" checkout -q main
  echo mainline > "$clone/h"
  git -C "$clone" add h
  git -C "$clone" commit -qm mainline
  main_before="$(git -C "$clone" rev-parse main)"
  commits_before="$(git -C "$clone" rev-list --count main)"

  out="$(
    OVERLAY_DIR="$clone" \
    STATE_DIR="$dir/state" \
    bash -c 'source "$1"; cd "$2"; selfupdate_converge_main "$3"' \
      _ "$OVERLAY" "$clone" "$divergent" 2>&1
  )"
  status=$?

  if [[ "$status" -eq 0 ]]; then
    fail "on main, a non-fast-forward target was accepted" "$out"
    return
  fi
  if [[ "$(git -C "$clone" rev-parse main)" != "$main_before" ]]; then
    fail "on main, a non-fast-forward target moved main anyway" "$out"
    return
  fi
  # The sharper assertion: a plain `git merge` would SUCCEED here and leave a
  # merge commit behind. Counting commits catches that even if some future
  # rewrite makes the exit status look right.
  if [[ "$(git -C "$clone" rev-list --count main)" != "$commits_before" ]]; then
    fail "on main, the target was merged instead of refused (main gained commits)" "$out"
    return
  fi
  if [[ "$(git -C "$clone" rev-parse --abbrev-ref HEAD)" != "main" ]]; then
    fail "on main, a refusal moved the operator off main" "$out"
    return
  fi
  pass "on main, a non-fast-forward target is refused without merging"
}

# (e) A dirty tracked tree is refused BEFORE anything is fetched or moved:
# origin/main must still be where the clone left it.
case_self_update_refuses_a_dirty_tracked_tree() {
  local dir clone origin_before main_before branch
  dir="$(new_selfupdate_repo self-update-dirty legacy)"
  clone="$dir/clone"

  git -C "$clone" checkout -q -b feature
  echo dirty >> "$clone/f"
  origin_before="$(git -C "$clone" rev-parse origin/main)"
  main_before="$(git -C "$clone" rev-parse main)"

  run_self_update "$dir"
  if [[ "$su_status" -eq 0 ]]; then
    fail "self-update ran with uncommitted tracked changes" "$su_out"
    return
  fi
  if ! grep -q -F -e "uncommitted tracked changes" <<<"$su_out"; then
    fail "the refusal does not name the dirty tracked tree" "$su_out"
    return
  fi
  if [[ "$(git -C "$clone" rev-parse origin/main)" != "$origin_before" ]]; then
    fail "self-update fetched before refusing a dirty tracked tree" "$su_out"
    return
  fi
  if [[ "$(git -C "$clone" rev-parse main)" != "$main_before" ]]; then
    fail "self-update moved main before refusing a dirty tracked tree" "$su_out"
    return
  fi
  branch="$(git -C "$clone" rev-parse --abbrev-ref HEAD)"
  if [[ "$branch" != "feature" ]]; then
    fail "the refusal left the operator on '$branch'" "$su_out"
    return
  fi
  if ! grep -q -F -e "dirty" "$clone/f"; then
    fail "the refusal discarded the operator's uncommitted change" "$su_out"
    return
  fi
  pass "a dirty tracked tree is refused before anything is fetched or moved"
}

# ---------------------------------------------------------------------------

case_binary_older_than_engine_source_is_rebuilt
case_binary_older_than_go_mod_is_rebuilt
case_binary_older_than_go_sum_is_rebuilt
case_binary_newer_than_every_source_is_not_rebuilt
case_absent_binary_is_still_built
case_stale_binary_without_go_warns_and_continues
case_stale_binary_with_failing_build_warns_and_continues
case_doctor_reports_a_stale_engine_binary
case_doctor_reports_an_absent_engine_binary_differently
case_doctor_reports_a_current_engine_binary_as_healthy
case_doctor_fix_rebuilds_a_stale_engine_binary
case_doctor_fix_without_go_does_not_claim_a_repair
case_status_hooks_surfaces_a_stale_engine_binary
case_no_message_names_a_command_called_overlay
case_self_update_from_a_side_branch_legacy
case_self_update_from_a_side_branch_tag
case_self_update_from_main_legacy
case_self_update_from_main_tag
case_self_update_worktree_conflict_legacy
case_self_update_worktree_conflict_tag
case_self_update_main_ahead_legacy
case_self_update_main_ahead_tag
case_self_update_refuses_a_non_fast_forward
case_self_update_refuses_a_non_fast_forward_from_main
case_self_update_refuses_a_dirty_tracked_tree

if [[ "$failures" -gt 0 ]]; then
  echo "$failures shell test case(s) failed" >&2
  exit 1
fi
echo "all shell test cases passed"
