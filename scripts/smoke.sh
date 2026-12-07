#!/bin/sh
# Exercises the non-interactive pet commands end to end. The picker needs a
# terminal, so search, exec and clip are covered by the Go tests instead.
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

printf '\nTags\n'
printf 'echo tagged\ntagged snippet\nwork tools\n' | "$bin" new --tag
out=$("$bin" list --tags work)
contains "list filters by tag" "tagged snippet" "$out"
out=$("$bin" list --tags work,tools)
contains "list accepts comma separated tags" "tagged snippet" "$out"
out=$("$bin" list --tags nothing)
check "list with an unknown tag is empty" "" "$out"

out=$("$bin" tags)
contains "tags counts a tag" "work" "$out"

printf '\nCreating without prompts\n'
"$bin" new --description "flat list" --tags files ls -la
out=$("$bin" list)
contains "new --description writes the snippet" "flat list" "$out"

printf '\nAdding to a chosen file\n'
before=$(grep -c '\[\[Snippets\]\]' "$snippets")
out=$("$bin" new --description "somewhere else" --file "$tmp/other.toml" echo elsewhere)
contains "new --file says the file is not configured" "not in snippetfile or snippetdirs" "$out"
check "new --file writes the file it names" "1" "$(grep -c 'Description' "$tmp/other.toml")"
check "new --file leaves the main file alone" "$before" "$(grep -c '\[\[Snippets\]\]' "$snippets")"

printf '\nPrinting for scripts\n'
out=$("$bin" print greeting)
check "print returns the command" "echo hello" "$out"
out=$("$bin" print --raw parameterised)
check "print --raw keeps the placeholder" "echo <who=world>" "$out"
out=$("$bin" print --all echo)
check "print --all returns each match" "3" "$(printf '%s\n' "$out" | grep -c '^echo ')"

printf '\nMachine-readable list\n'
out=$("$bin" list --format json)
contains "json output names the fields" '"description": "greeting"' "$out"
out=$("$bin" list --format toml)
contains "toml output is a snippet file" "[[Snippets]]" "$out"

printf '\nShell integration\n'
out=$("$bin" init bash)
contains "init prints a binding" "pet search" "$out"

printf '\nDoctor\n'
out=$("$bin" doctor)
contains "doctor checks the config" "ok    config" "$out"
contains "doctor checks the snippets" "ok    snippets" "$out"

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

before=$(grep -c '\[\[Snippets\]\]' "$snippets")
printf 'echo from main\ndesc main\n\n' | "$bin" new
count=$(grep -c '\[\[Snippets\]\]' "$snippets")
check "a new snippet only goes to the main file" "$((before + 1))" "$count"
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
