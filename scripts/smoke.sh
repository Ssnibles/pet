#!/bin/sh
# Exercises pet end to end without a terminal, using a stand-in for fzf.
# Usage: ./scripts/smoke.sh [path-to-pet-binary]
set -eu

bin=${1:-./pet}
if [ ! -x "$bin" ]; then
	echo "build pet first: make build" >&2
	exit 1
fi

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT INT TERM

export HOME="$tmp/home"
export PET_CONFIG_DIR="$tmp/config"
unset EDITOR
mkdir -p "$HOME" "$PET_CONFIG_DIR"

fail=0

pass() {
	printf 'ok   %s\n' "$1"
}

failmsg() {
	printf 'FAIL %s\n' "$1"
	shift
	for line in "$@"; do
		printf '     %s\n' "$line"
	done
	fail=1
}

check() {
	if [ "$2" = "$3" ]; then
		pass "$1"
	else
		failmsg "$1" "want: $2" "got:  $3"
	fi
}

contains() {
	case "$3" in
	*"$2"*) pass "$1" ;;
	*) failmsg "$1" "want to contain: $2" "got: $3" ;;
	esac
}

exists() {
	if [ -e "$2" ]; then
		pass "$1"
	else
		failmsg "$1" "missing: $2"
	fi
}

config="$PET_CONFIG_DIR/config.toml"
snippets="$PET_CONFIG_DIR/snippet.toml"

# Replace the picker so the script does not need fzf or a terminal.
set_picker() {
	sed "s|^SelectCmd = .*|SelectCmd = '$1'|" "$config" >"$tmp/config.new"
	mv "$tmp/config.new" "$config"
}

printf 'First run\n'
out=$("$bin" version)
contains "version runs" "pet version" "$out"
# version does not need the config, so ask list to create the first-run files.
"$bin" list >/dev/null
exists "config file is created" "$config"
exists "snippet file is created" "$snippets"

printf '\nCreating snippets\n'
printf 'echo hello\ngreeting\n\n' | "$bin" new
printf 'echo <who=world>\nparameterised\n\n' | "$bin" new
out=$("$bin" list)
contains "list shows a new snippet" "Command: echo hello" "$out"
contains "list shows the second snippet" "Description: parameterised" "$out"

out=$("$bin" list --oneline)
contains "oneline shows description and command" "greeting" "$out"

set_picker 'head -n 1'

printf '\nSearching\n'
out=$("$bin" search --raw)
check "raw search returns the command text" "echo hello" "$out"

err=$("$bin" search 2>&1 >/dev/null)
contains "a captured search runs the command" "hello" "$err"
out=$("$bin" search 2>/dev/null)
check "a captured search leaves the buffer alone" "" "$out"

set_picker 'sed -n 2p'
out=$("$bin" search --raw)
check "raw search keeps the placeholders" "echo <who=world>" "$out"

set_picker 'false'
out=$("$bin" search --raw)
check "cancelling the picker prints nothing" "" "$out"

set_picker 'exit 3'
if out=$("$bin" search 2>&1); then
	failmsg "a broken picker fails" "want: non-zero exit" "got: success"
else
	contains "a broken picker fails" "exit status 3" "$out"
fi

set_picker 'cat'

printf '\nRunning\n'
set_picker 'head -n 1'
out=$("$bin" exec)
contains "exec prints the command it runs" "> echo hello" "$out"
contains "exec runs the command" "hello" "$out"

out=$("$bin" exec --silent)
check "silent hides the command line" "hello" "$out"

printf '\nTags\n'
printf 'echo tagged\ntagged snippet\nwork tools\n' | "$bin" new --tag
out=$("$bin" list --tags work)
contains "list filters by tag" "tagged snippet" "$out"
out=$("$bin" list --tags work,tools)
contains "list accepts comma separated tags" "tagged snippet" "$out"
out=$("$bin" list --tags nothing)
check "list with an unknown tag is empty" "" "$out"

printf '\nSnippet directories\n'
mkdir -p "$tmp/extra"
cat >"$tmp/extra/extra.toml" <<'EOF'
[[Snippets]]
Description = 'from a directory'
command = 'echo extra'
Tag = ['extra']
Output = ''
EOF
sed "s|^SnippetDirs = .*|SnippetDirs = ['$tmp/extra']|" "$config" >"$tmp/config.new"
mv "$tmp/config.new" "$config"
out=$("$bin" list)
contains "list reads snippet directories" "from a directory" "$out"

printf 'echo from main\ndesc main\n\n' | "$bin" new
count=$(grep -c '\[\[Snippets\]\]' "$snippets")
check "a new snippet only goes to the main file" "4" "$count"
extra=$(grep -c '\[\[Snippets\]\]' "$tmp/extra/extra.toml")
check "the snippet directory is left alone" "1" "$extra"

printf '\nDemo snippets\n'
demo_file="$(CDPATH='' cd -- "$(dirname -- "$0")" && pwd)/demo-snippets.toml"
mkdir -p "$tmp/demo"
cat >"$tmp/demo/config.toml" <<DEMOCONF
[General]
snippetfile = "$demo_file"
DEMOCONF
want=$(grep -c '^Description = ' "$demo_file")
out=$("$bin" --config "$tmp/demo/config.toml" list)
check "every demo snippet loads" "$want" "$(printf '%s\n' "$out" | grep -c '^Description:')"

printf '\nSync\n'
if out=$("$bin" sync 2>&1); then
	failmsg "sync without a token fails" "want: non-zero exit" "got: success"
else
	contains "sync explains the missing token" "access token is empty" "$out"
fi

printf '\nConfig compatibility\n'
mkdir -p "$tmp/other"
cat >"$tmp/other/config.toml" <<EOF
[General]
snippetfile = "$tmp/other/snippet.toml"
selectcmd = "head -n 1"
EOF
cat >"$tmp/other/snippet.toml" <<'EOF'
[[Snippets]]
Description = 'lower case config'
command = 'echo lower'
Tag = []
Output = ''
EOF
out=$("$bin" --config "$tmp/other/config.toml" list)
contains "lower case config keys are read" "lower case config" "$out"

printf '\n'
if [ "$fail" -eq 0 ]; then
	echo "all checks passed"
else
	echo "some checks failed"
	exit 1
fi
