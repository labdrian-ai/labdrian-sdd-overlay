#!/usr/bin/env bash
# The acceptance check of the trysm plugin (trysm-launch-12, -41), for Linux and macOS: what a user
# does with the commands of README.md, on the releases already published.
#
#   1. Install from GitHub into an empty Claude home, then uninstall. With --cycle, take a change
#      through define, build and close in between, on the newest release.
#   2. Install the release before the newest one, update to the newest, roll back, uninstall. A
#      local mirror stands in for GitHub there, so that the branch stable can be moved from one
#      release to the next.
#
# claude cannot use SSH here: ssh reads the keys of your account whatever HOME says, and whoever
# installs may have none.
#
# Nothing here logs in or holds a secret: a session with no login still runs the SessionStart hooks
# and lists what loaded. --cycle is run by hand: it opens a session on a sample repository, where
# you log in.
#
# Everything is written under a new temporary directory: HOME, CLAUDE_CONFIG_DIR and the XDG
# directories are inside it. It is removed when the check passes and kept when it fails. The login
# of --cycle is logged out after its session, which also takes it out of the macOS Keychain. Runs
# with the bash 3.2 of macOS.
#
# Environment:
#   CLAUDE_BIN   the claude executable, when the one on PATH is a wrapper that looks under HOME
#   ACCEPT_REPO  owner/name on GitHub (default: the one .claude-plugin/marketplace.json names)
#   ACCEPT_REF   take the marketplace from this branch or tag of it, to try an entry before it is
#                on the default branch
set -euo pipefail

cycle=false
case "${1:-}" in
    "") ;;
    --cycle) cycle=true ;;
    *)
        echo "usage: acceptance.sh [--cycle]" >&2
        exit 2
        ;;
esac

fail() {
    echo "FAIL: $*" >&2
    exit 1
}
ok() { echo "ok: $*"; }
step() { printf '\n== %s\n' "$*"; }

if $cycle && [ ! -t 0 ]; then
    fail "--cycle opens a session you drive, so it needs a terminal"
fi

# The git of this script is not yours: no global configuration (hooks, templates, signing) and no
# repository inherited from the caller.
unset GIT_DIR GIT_WORK_TREE GIT_INDEX_FILE GIT_COMMON_DIR GIT_OBJECT_DIRECTORY GIT_TEMPLATE_DIR
export GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1

repo_root="$(cd "$(dirname "$0")/../.." && pwd)"
# In two steps: bash 3.2 misreads quotes nested inside ${...:-$(...)}.
named="$(sed -n 's|.*"url": *"https://github\.com/\([^"]*\)".*|\1|p' "$repo_root/.claude-plugin/marketplace.json" | head -n 1)"
named="${named%.git}"
repo="${ACCEPT_REPO:-$named}"
case "$repo" in
    *:* | */*/*) fail "$repo is not owner/name on GitHub" ;;
    */*) ;;
    *) fail "no owner/name in .claude-plugin/marketplace.json" ;;
esac

claude_bin="${CLAUDE_BIN:-$(command -v claude || true)}"
[ -x "$claude_bin" ] || fail "no claude executable; set CLAUDE_BIN"
case "$claude_bin" in
    /*) ;;
    *) claude_bin="$PWD/$claude_bin" ;;
esac

work="$(mktemp -d "${TMPDIR:-/tmp}/plugin-acceptance.XXXXXX")"
login_box="" # the home a person may be logged in to
finish() {
    status=$?
    if [ -n "$login_box" ]; then
        box="$login_box"
        claude_in auth logout </dev/null >/dev/null 2>&1 || echo "could not log out of $box/claude" >&2
    fi
    # The files that can hold a login or an API key, with the copies Claude Code makes of them under
    # backups/. The transcript of a --cycle session stays and names the account: it is what a failed
    # run is read from, in a directory only you can read.
    find "$work" \( -name '.credentials.json*' -o -name '.claude.json*' \) -type f -exec rm -f {} +
    if [ "$status" -eq 0 ]; then
        rm -rf "$work"
    else
        echo "kept for reading: $work" >&2
    fi
}
trap finish EXIT

# A PATH of its own: a trysm command of a clone on yours would be run by the sample session instead
# of the one the plugin brings. claude, git and node come one by one, not with their directories.
mkdir "$work/bin"
ln -s "$claude_bin" "$work/bin/claude"
for tool in git node; do
    if found="$(command -v "$tool")"; then
        ln -s "$found" "$work/bin/$tool"
    fi
done
tool_path="$work/bin:/usr/bin:/bin:/usr/sbin:/sbin"

# claude, inside the home under test and with nothing of the caller's environment.
claude_in() {
    env -i \
        HOME="$box/home" CLAUDE_CONFIG_DIR="$box/claude" \
        XDG_CONFIG_HOME="$box/config" XDG_STATE_HOME="$box/state" \
        XDG_DATA_HOME="$box/share" XDG_CACHE_HOME="$box/cache" TMPDIR="$box/tmp" \
        PATH="$tool_path" TERM="${TERM:-dumb}" LANG="${LANG:-C.UTF-8}" GIT_TERMINAL_PROMPT=0 \
        DISABLE_AUTOUPDATER=1 GIT_SSH_COMMAND=false \
        ${DISPLAY:+"DISPLAY=$DISPLAY"} ${WAYLAND_DISPLAY:+"WAYLAND_DISPLAY=$WAYLAND_DISPLAY"} \
        "$work/bin/claude" "$@"
}

# Runs a claude command that has to succeed, showing its output only when it does not. Like every
# claude that is not the session by hand, it gets no stdin, or it would eat what you type.
must() {
    local out
    out="$(claude_in "$@" </dev/null 2>&1)" || fail "claude $*: $out"
}

new_box() {
    box="$work/$1"
    mkdir -p "$box/home" "$box/claude" "$box/sample" "$box/tmp"
    git -C "$box/sample" init -q
    git -C "$box/sample" config user.name acceptance
    git -C "$box/sample" config user.email acceptance@localhost
    claude_in --version </dev/null >/dev/null 2>&1 ||
        fail "claude does not run with an empty home; set CLAUDE_BIN to the executable itself, not a wrapper"
}

installed_version() {
    claude_in plugin list --json </dev/null | tr -d ' \n' |
        sed -n 's/.*"id":"trysm@trysm","version":"\([^"]*\)".*/\1/p'
}

sha256_of() {
    if command -v sha256sum >/dev/null 2>&1; then
        sha256sum "$1" | cut -d' ' -f1
    else
        shasum -a 256 "$1" | cut -d' ' -f1
    fi
}

engine_asset() {
    local os arch
    case "$(uname -s)" in
        Linux) os=linux ;;
        Darwin) os=darwin ;;
        *) fail "the plugin has no engine for $(uname -s)" ;;
    esac
    case "$(uname -m)" in
        x86_64) arch=amd64 ;;
        arm64 | aarch64) arch=arm64 ;;
        *) fail "the plugin has no engine for $(uname -m)" ;;
    esac
    echo "trysm-$os-$arch"
}

# One session in the sample repository. With no login it ends with "Not logged in", after the
# hooks of its start and of the prompt have run. It has to start, or nothing was observed, and
# none of its hooks may fail. Leaves its init event in $init.
session() {
    local failed

    rm -rf "$box/sample/.atl"
    (cd "$box/sample" && claude_in -p hi --output-format stream-json --verbose --include-hook-events </dev/null) \
        >"$box/session.jsonl" 2>&1 || true
    init="$(grep '"subtype":"init"' "$box/session.jsonl" || true)"
    [ -n "$init" ] || fail "the session did not start: $(head -c 2000 "$box/session.jsonl")"
    failed="$(grep '"subtype":"hook_response"' "$box/session.jsonl" | grep -v '"exit_code":0[,}]' || true)"
    [ -z "$failed" ] || fail "a hook failed: $failed"
}

# The list the init event holds under the key $1.
listed() {
    printf '%s\n' "$init" | grep -o "\"$1\":\[[^]]*\]" | head -n 1
}

# A file or a directory of the plugin as the release $1 holds it, so that what an install lost is
# still expected.
released_names() {
    git -C "$mirror" ls-tree --name-only "trysm--v$1:plugins/trysm/$2"
}

# What counts as "version $1 is installed and its hooks are active".
check_loaded() {
    local version="$1" engine asset want name names list

    [ "$(installed_version)" = "$version" ] || fail "installed $(installed_version), want $version"

    # The first session downloads the engine, as README says; the hooks of the second one find it.
    engine="$box/claude/plugins/data/trysm-trysm/bin/trysm"
    asset="$(engine_asset)"
    want="$(git -C "$mirror" show "trysm--v$version:plugins/trysm/.claude-plugin/engine.release" |
        sed -n "s/^\([0-9a-f]*\)  $asset\$/\1/p")"
    [ -n "$want" ] || fail "the release $version names no checksum for $asset"
    session
    [ -x "$engine" ] || fail "the first session downloaded no engine to $engine"
    [ "$(sha256_of "$engine")" = "$want" ] || fail "the engine is not the one $version carries"
    session

    # _shared holds the contracts the skills read; it is not a skill of its own.
    names="$(released_names "$version" skills | grep -vx _shared)"
    [ -n "$names" ] || fail "the release $version holds no skill"
    list="$(listed skills)"
    for name in $names; do
        case "$list" in *"\"trysm:$name\""*) ;; *) fail "the session lists no skill trysm:$name" ;; esac
    done
    names="$(released_names "$version" agents | sed 's/\.md$//')"
    [ -n "$names" ] || fail "the release $version holds no agent"
    list="$(listed agents)"
    for name in $names; do
        case "$list" in *"\"trysm:$name\""*) ;; *) fail "the session lists no agent trysm:$name" ;; esac
    done

    grep -q '"subtype":"hook_response"' "$box/session.jsonl" || fail "the session ran no hook"

    [ -f "$box/sample/.atl/skill-registry.md" ] || fail "the SessionStart hook did not run the engine"

    ok "$version: installed, its skills and agents listed, no hook failed, its engine downloaded and run"
}

install() {
    must plugin marketplace add andresfrei/playbook
    must plugin marketplace add "$repo${ACCEPT_REF:+#$ACCEPT_REF}"
    must plugin install trysm@trysm
}

# As README says; -y answers the question --prune asks, which there is no one here to answer.
uninstall_all() {
    must plugin uninstall trysm --prune -y
    must plugin marketplace remove trysm
    must plugin marketplace remove playbook
}

# What counts as "nothing left" in the home under test. Claude Code keeps its own cached copy,
# marked .orphaned_at, until its cleanup; the .atl/ of a project is the project's.
check_nothing_left() {
    local file dir left

    [ -f "$box/claude/settings.json" ] || fail "no settings.json to read"
    for file in settings.json plugins/installed_plugins.json plugins/known_marketplaces.json; do
        file="$box/claude/$file"
        [ -f "$file" ] || continue
        # The names as keys and ids, not the paths that may hold either word.
        if grep -Eq '"(trysm|playbook)["@]' "$file"; then
            fail "$file still names trysm or playbook: $(cat "$file")"
        fi
    done
    if grep -q '"hooks"' "$box/claude/settings.json"; then
        fail "settings.json holds hooks"
    fi
    [ ! -e "$box/claude/plugins/data/trysm-trysm" ] || fail "the plugin's data directory is left"
    for dir in "$box"/claude/plugins/cache/trysm/trysm/*/; do
        [ -d "$dir" ] || continue
        [ -f "$dir.orphaned_at" ] || fail "a cached version is left in use: $dir"
    done
    left="$(find "$box/home" "$box/config" "$box/state" "$box/share" "$box/cache" -name '*trysm*' 2>/dev/null || true)"
    [ -z "$left" ] || fail "files left outside the Claude home: $left"

    session
    if printf '%s\n' "$init" | grep -q '"trysm'; then
        fail "a session still loads trysm"
    fi
    [ ! -e "$box/sample/.atl" ] || fail "a hook of trysm still runs"

    ok "uninstalled: no plugin, marketplace, setting, hook or data of trysm left"
}

# The part by hand (trysm-launch-41).
run_cycle() {
    local sample="$box/sample" answer

    rm -rf "$sample/.atl"
    cat >"$sample/greet.sh" <<'EOS'
#!/bin/sh
echo "hello ${1:-world}"
EOS
    cat >"$sample/test.sh" <<'EOS'
#!/bin/sh
[ "$(sh greet.sh Ada)" = "hello Ada" ] || { echo "FAIL: greet"; exit 1; }
echo ok
EOS
    # define offers to adopt a repository that has code and no wiki, and stops on a no: the sample
    # comes adopted, with the lines it would otherwise ask for.
    mkdir -p "$sample/docs/playbook"
    cat >"$sample/docs/playbook/README.md" <<'EOS'
# greet

A shell script that prints a greeting. Owner: acceptance.

## Open work

None.

## Pages

- [technology.md](technology.md): how a change is checked and delivered.
EOS
    cat >"$sample/docs/playbook/technology.md" <<'EOS'
# Technology

- A POSIX shell script. `sh test.sh` checks it.
- Delivery default: commits on the current branch; there is no remote.
- Versioning: never.
EOS
    printf 'Build mode: main\n' >"$sample/CLAUDE.local.md"
    printf '.atl/\nCLAUDE.local.md\n' >"$sample/.gitignore"
    git -C "$sample" add .
    git -C "$sample" commit -qm "chore: sample greeting"

    # The change is small, which define and close leave without a work: the spec is asked for.
    cat <<'EOF'

A session opens on a sample repository. In it:
  1. /login
  2. /playbook:define add a --shout option: `sh greet.sh --shout Ada` prints HELLO ADA. Write its spec and decisions even though it is small
  3. accept the spec; when it offers to continue in a clean session, say no
  4. let it build and commit (ask for it if it stops)
  5. /playbook:close, and say no to what it offers afterwards
  6. /exit

EOF
    read -r -p "Press Enter to open it. " answer
    login_box="$box"
    (cd "$sample" && claude_in) || true
    # The checks that follow run with no login again.
    must auth logout
    login_box=""

    ls "$sample"/docs/playbook/works/*/spec.md >/dev/null 2>&1 || fail "define left no spec.md"
    ls "$sample"/docs/playbook/works/*/decisions.md >/dev/null 2>&1 || fail "define left no decisions.md"
    [ "$(cd "$sample" && sh greet.sh --shout Ada)" = "HELLO ADA" ] || fail "sh greet.sh --shout Ada does not print HELLO ADA"
    (cd "$sample" && sh test.sh >/dev/null) || fail "the sample's test.sh fails"
    git -C "$sample" diff --quiet HEAD -- greet.sh || fail "greet.sh is not committed"
    read -r -p "Did /playbook:close finish and report its result? [y/N] " answer
    case "$answer" in y | Y) ;; *) fail "close did not finish" ;; esac

    ok "define, build and close on the sample repository"
}

step "releases of $repo"
mirror="$work/mirror.git"
git clone -q --mirror "https://github.com/$repo.git" "$mirror"
released="$(git -C "$mirror" tag --list 'trysm--v*' |
    sed -n 's|^trysm--v\([0-9]*\.[0-9]*\.[0-9]*\)$|\1|p' |
    sort -t. -k1,1n -k2,2n -k3,3n)"
[ "$(printf '%s\n' "$released" | grep -c .)" -ge 2 ] || fail "an update needs two published releases"
newest="$(printf '%s\n' "$released" | tail -n 1)"
previous="$(printf '%s\n' "$released" | tail -n 2 | head -n 1)"
ok "newest $newest, previous $previous"

step "install from GitHub"
new_box published
install
check_loaded "$newest"
if $cycle; then
    step "define, build, close"
    run_cycle
fi
uninstall_all
check_nothing_left

step "install $previous"
new_box lifecycle
for url in "https://github.com/$repo.git" "https://github.com/$repo" "git@github.com:$repo.git"; do
    git config --file "$box/home/.gitconfig" --add "url.file://$mirror.insteadOf" "$url"
done
git -C "$mirror" update-ref refs/heads/stable "refs/tags/trysm--v$previous^{commit}"
install
check_loaded "$previous"

step "update to $newest"
git -C "$mirror" update-ref refs/heads/stable "refs/tags/trysm--v$newest^{commit}"
must plugin update trysm@trysm
check_loaded "$newest"

step "roll back to $previous"
must plugin uninstall trysm
must plugin marketplace remove trysm
must plugin marketplace add "$repo#trysm--v$previous"
must plugin install trysm@trysm
check_loaded "$previous"

step "uninstall"
uninstall_all
check_nothing_left

printf '\nacceptance passed on %s %s\n' "$(uname -s)" "$(uname -m)"
