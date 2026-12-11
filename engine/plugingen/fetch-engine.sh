#!/bin/sh
# Puts the engine of this release of the plugin in the plugin's data folder; a SessionStart hook runs it.
# A release writes .claude-plugin/engine.release: the line "url <where its binaries are>", then their
# sha256. The checksums come with the plugin and not with the download, so a binary replaced in the
# release is refused. A checkout of the repository has no such file, and then there is nothing to do.
set -eu

release=${CLAUDE_PLUGIN_ROOT:?}/.claude-plugin/engine.release
data=${CLAUDE_PLUGIN_DATA:?}
[ -f "$release" ] || exit 0

engine=$data/bin/trysm

# Exit 2 makes Claude Code show the message to the user; the session goes on.
fail() {
	if [ -x "$engine" ]; then
		echo "trysm: $1; the engine that was there stays" >&2
	else
		echo "trysm: $1; without the engine the hooks of trysm that run it do nothing" >&2
	fi
	exit 2
}

system=$(uname -s)
[ "$system" = Linux ] || fail "there is no engine for $system, trysm runs on Linux only"
case $(uname -m) in
x86_64 | amd64) arch=amd64 ;;
aarch64 | arm64) arch=arm64 ;;
*) fail "there is no engine for $(uname -m)" ;;
esac
asset=trysm-linux-$arch
url=$(sed -n 's/^url //p' "$release")
want=$(awk -v asset="$asset" '$2 == asset { print $1 }' "$release")
if [ -z "$url" ] || [ -z "$want" ]; then
	fail "$release does not name $asset"
fi

sha256_of() {
	if command -v sha256sum >/dev/null 2>&1; then
		sum=$(sha256sum "$1") || return 1
	else
		sum=$(shasum -a 256 "$1") || return 1
	fi
	echo "${sum%% *}"
}

# The engine that is there is this release's when it hashes to what the plugin carries. Nothing else
# records what is installed, so an update, a rollback or a stopped install downloads again.
if [ -x "$engine" ] && [ "$(sha256_of "$engine" 2>/dev/null)" = "$want" ]; then
	exit 0
fi

# Beside the engine, so that the rename below replaces it in one step.
mkdir -p "$data/bin" || fail "cannot write in $data/bin"
tmp=$(mktemp "$data/bin/.download.XXXXXX") || fail "cannot write in $data/bin"
trap 'rm -f "$tmp"' EXIT
trap 'exit 2' HUP INT TERM
# At the worst a retry starts 20 seconds in and runs for 90, within the 120 the hook is given.
curl -fsSL --retry 2 --retry-max-time 20 --connect-timeout 10 --max-time 90 -o "$tmp" "$url/$asset" ||
	fail "could not download $url/$asset"
got=$(sha256_of "$tmp") || fail "cannot compute a sha256, with neither sha256sum nor shasum"
if [ "$got" != "$want" ]; then
	fail "the checksum of $url/$asset is $got and the plugin expects $want"
fi
chmod 755 "$tmp" || fail "cannot install the engine in $data/bin"
mv -f "$tmp" "$engine" || fail "cannot install the engine in $data/bin"
