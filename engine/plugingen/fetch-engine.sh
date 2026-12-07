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
installed=$data/bin/engine.release
# The record of what is installed is the release file itself, so an update or a rollback downloads again.
if [ -x "$engine" ] && cmp -s "$release" "$installed"; then
	exit 0
fi

# Exit 2 makes Claude Code show the message to the user; the session goes on.
fail() {
	if [ -x "$engine" ]; then
		echo "trysm: $1; the engine that was there stays" >&2
	else
		echo "trysm: $1; without the engine the hooks of trysm do nothing" >&2
	fi
	exit 2
}

case $(uname -s) in
Linux) os=linux ;;
Darwin) os=darwin ;;
*) fail "there is no engine for $(uname -s)" ;;
esac
case $(uname -m) in
x86_64 | amd64) arch=amd64 ;;
aarch64 | arm64) arch=arm64 ;;
*) fail "there is no engine for $(uname -m)" ;;
esac
asset=trysm-$os-$arch
url=$(sed -n 's/^url //p' "$release")
want=$(awk -v asset="$asset" '$2 == asset { print $1 }' "$release")
if [ -z "$url" ] || [ -z "$want" ]; then
	fail "$release does not name $asset"
fi

mkdir -p "$data/bin"
# Beside the engine, so that the rename below replaces it in one step.
tmp=$(mktemp "$data/bin/.download.XXXXXX")
trap 'rm -f "$tmp"' EXIT
trap 'exit 2' HUP INT TERM
# At the worst a retry starts 20 seconds in and runs for 90, within the 120 the hook is given.
curl -fsSL --retry 2 --retry-max-time 20 --connect-timeout 10 --max-time 90 -o "$tmp" "$url/$asset" ||
	fail "could not download $url/$asset"
if command -v sha256sum >/dev/null 2>&1; then
	got=$(sha256sum "$tmp")
else
	got=$(shasum -a 256 "$tmp")
fi
got=${got%% *}
if [ "$got" != "$want" ]; then
	fail "the checksum of $url/$asset is $got and the plugin expects $want"
fi
chmod 755 "$tmp"
mv -f "$tmp" "$engine"
cp "$release" "$installed"
