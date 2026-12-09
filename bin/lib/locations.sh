# shellcheck shell=bash
# shellcheck disable=SC2034  # every variable here is read by the other modules
#
# locations
#
# Where this overlay keeps and finds things: the gentle-ai snapshot tarball, the manifest, the
# state directory and file, and the engine binary and source. Every other module reads these;
# none assigns them.
#
# Sourced by bin/trysm in the order it lists, never run: it defines functions and
# variables and does nothing else.

TARBALL="$HOME/.gentle-ai/backups/upgrade-20260615T175529Z/snapshot.tar.gz"
# The gentle-ai version the snapshot at TARBALL was taken from: bootstrap names it in the upstream
# baseline commit, so the two change together.
TARBALL_GENTLE_AI_VERSION="1.40.2"
MANIFEST="${MANIFEST:-"$OVERLAY_DIR/overlay.manifest"}"

# Home-scoped per design decision D3: state describes deployments under
# $HOME (TARGET_PATHS/AGENT_TARGET_PATHS are all $HOME-anchored), so a
# repo-scoped file would let two clones of this repo hold divergent records
# of the same live targets.
#
# Normalized ONCE, here, so every path derived from it below and every
# `--state-dir "$STATE_DIR"` handed to the engine already looks the way the
# engine's own filepath.Join will make it look. Doing it at the point of use
# instead would mean remembering it at each of them, which is exactly the
# kind of agreement that decays.
STATE_DIR="$(path_clean "${STATE_DIR:-"$HOME/$BRAND_DATA_DIR_NAME"}")"
STATE_FILE="$STATE_DIR/state.json"

# Path where the engine binary is deployed. Using ~/.claude/bin/ keeps all
# Claude Code tooling co-located and makes the binary easy to find in hooks.
ENGINE_BINARY="$HOME/.claude/bin/$BRAND_ENGINE_BINARY_NAME"
ENGINE_SRC="$OVERLAY_DIR/engine"
