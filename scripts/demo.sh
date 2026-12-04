#!/bin/sh
# Runs pet against a throwaway config seeded with scripts/demo-snippets.toml,
# so the demo snippets never touch your own snippet file.
#
#   ./scripts/demo.sh search
#   ./scripts/demo.sh list -t git
#   ./scripts/demo.sh exec -t shell
#
# Changes made during a run are thrown away when it exits.
set -eu

here=$(CDPATH='' cd -- "$(dirname -- "$0")" && pwd)

bin=${PET_BIN:-}
if [ -z "$bin" ]; then
	if [ -x ./pet ]; then
		bin=./pet
	else
		bin=pet
	fi
fi

dir=$(mktemp -d)
trap 'rm -rf "$dir"' EXIT INT TERM

# Let pet write its own default config, then swap in the demo snippets.
PET_CONFIG_DIR="$dir" "$bin" version >/dev/null
cp "$here/demo-snippets.toml" "$dir/snippet.toml"

set +e
PET_CONFIG_DIR="$dir" "$bin" "$@"
status=$?
set -e

exit "$status"
