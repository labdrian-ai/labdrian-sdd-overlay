#!/bin/sh
# The command trysm of a plugin install, which Claude Code puts on the PATH of its Bash tool. It runs
# the engine the plugin keeps in its data folder. This file is under
# <config>/plugins/cache/<marketplace>/<plugin>/<version>/bin and the data folder does not reach the
# environment of a command, so it is found from here.
set -eu

engine=$(dirname -- "$0")/../../../../../data/trysm-trysm/bin/trysm
if [ ! -x "$engine" ]; then
  echo "trysm: the engine is not at $engine; it is downloaded when a session starts, so start a new one" >&2
  exit 127
fi

# "skill-registry refresh" is how the command spells the engine's "registry refresh" of this directory.
if [ "${1:-}" = skill-registry ] && [ "${2:-}" = refresh ]; then
  shift 2
  exec "$engine" registry refresh --cwd "$PWD" "$@"
fi
exec "$engine" "$@"
