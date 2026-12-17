# Pet - CLI Snippet Manager

[![GitHub release](https://img.shields.io/github/release/knqyf263/pet.svg)](https://github.com/knqyf263/pet/releases/latest)
[![MIT License](http://img.shields.io/badge/license-MIT-blue.svg?style=flat)](https://github.com/knqyf263/pet/blob/master/LICENSE)

<div align="center">
<img src="doc/logo.png" width="350">
</div>


# Motivation

`pet` is a simple command-line snippet manager (inspired by [memo](https://github.com/mattn/memo)).

I have a hard time remembering complex command or ones that I rarely use. Moreover, it is difficult to find them in shell history.

It's time to let go of the expectation of remembering every command, and focus on productivity and finding the right commands as fast as possible. It's fun when you're 2 years in and work with 2 tools, but less so when you're a decade in and work across backend/frontend/infrastructure with tons of tools. You most probably relate to this if you're a developer.

`pet` is a simple tool that allows you to save, tag, search, and execute command-line snippets easily! It's now nearly 8 years old and is used by many developers around the world.

`pet` is written in Go, and therefore you can just grab the binary releases and drop it in your $PATH.

<img src="doc/pet01.gif" width="700">

You can use variables (`<param>` or `<param=default_value>` ) in snippets.

<img src="doc/pet08.gif" width="700">

# TOC

- [Motivation](#motivation)
- [Main features](#main-features)
- [Creating a snippet](#creating-a-snippet)
- [Parameters](#parameters)
- [Examples](#examples)
  - [Register the previous command easily](#register-the-previous-command-easily)
    - [bash](#bash-prev-function)
    - [zsh](#zsh-prev-function)
    - [fish](#fish)
  - [Select snippets at the current line (like C-r) (RECOMMENDED)](#select-snippets-at-the-current-line-like-c-r-recommended)
  - [Expand snippet parameters inline on shell](#expand-snippet-parameters-inline-on-shell)
    - [bash](#bash)
    - [zsh](#zsh)
  - [Copy snippets to clipboard](#copy-snippets-to-clipboard)
  - [Allow to register from history when using fzf](#allow-to-register-from-history-when-using-fzf)
- [Trying it out](#trying-it-out)
- [Features](#features)
  - [Edit snippets](#edit-snippets)
  - [Delete snippets](#delete-snippets)
  - [Rename snippets](#rename-snippets)
  - [Use snippets from a script](#use-snippets-from-a-script)
  - [Check your setup](#check-your-setup)
  - [Sync snippets](#sync-snippets)
- [Usage](#usage)
- [Snippet](#snippet)
- [Configuration](#configuration)
  - [Multi directory and multi file setup](#multi-directory-and-multi-file-setup)
  - [Picker](#picker)
  - [Tag](#tag)
  - [Sync](#sync)
    - [Gist](#gist)
    - [GHE Gist](#ghe-gist)
    - [GitLab Snippets](#gitlab-snippets)
  - [Auto Sync](#auto-sync)
- [Installation](#installation)
  - [Shell completion](#shell-completion)
  - [Binary](#binary)
  - [macOS / Homebrew](#macos--homebrew)
  - [Fedora, RedHat, CentOS](#fedora-redhat-centos)
  - [Debian, Ubuntu](#debian-ubuntu)
  - [Archlinux](#archlinux)
  - [Build](#build)
  - [Nix](#nix)
- [Migration](#migration)
- [Contribute](#contribute)
- [License](#license)
- [Author](#author)

# Main features
`pet` has the following features.

- Register your command snippets easily.
- Use variables (with one or several default values) in snippets.
- Search snippets interactively.
- Run snippets directly, copy them, or print them from a script.
- Edit, rename and delete snippets.
- Add a snippet to any file, not just the main one.
- Sync snippets via a Gist, a GitHub Enterprise gist or a GitLab snippet.
- Check the setup with `pet doctor`.

# Creating a snippet

You can create a snippet by running `pet new`. It asks in the same floating
window as the parameter form: type the command, `tab` to the next field, and
`enter` to create it. `esc` cancels. The command and description are required;
`--ask-tag` adds a tag field, and the `File` field says where to write.

```
$ pet new
╭────────────────────────────────────────────╮
│                                            │
│  New snippet                               │
│                                            │
│  ▌ Command      echo Hello world!          │
│    Description  print Hello world          │
│    File         ~/.config/pet/snippet.toml │
│                                            │
│  enter create   ctrl+r clear   esc cancel  │
│                                            │
╰────────────────────────────────────────────╯
```

The `File` field starts at `snippetfile` from the config. Tab to it to point the
snippet somewhere else, either an existing file or a new one in a directory that
exists. Inside the window the command and description are required, and the file
must be writable; otherwise the message stays in the window and nothing is
saved. If the file is not `snippetfile` and not below `snippetdirs`, pet says so
after saving, because `pet list` will not show it until it is configured.

Both forms use vim keys: `ctrl+h` and `ctrl+l` move the caret, `ctrl+j` and
`ctrl+k` move between fields, and `ctrl+r` clears every field. `tab`, `shift+tab`
and the up and down arrows move between fields too, and Backspace deletes one
character.

The same choice is on the command line with `--file`, for the paths that do not
open a window:

```
pet new --description "deploy notes" --file ~/work/snippets.toml open deploy.md
```

When the command is given as arguments, it is shown above the fields and only
the description and file are asked for:

```
pet new git log --oneline
```

With piped input, or with `--multiline` or `--editor`, there is no window to
draw, so pet falls back to the plain prompts. That is what a script sees:

```
printf 'echo Hello world!\nprint Hello world\n' | pet new
```

To see all available arguments, run `pet new --help`.

Multiline commands can be entered by using the multiline argument `pet new --multiline`

You can use also use variables in snippets, these are called parameters. More information on that in the next section.

You can also *tag* snippets to search for them faster. More information on that in the tag section.

For scripts, `pet new` can skip the prompts:

```
pet new --description "list files" --tags shell,files ls -la
```

Everything after the first word belongs to the command, so
`pet new --description "log" git log --oneline` keeps the command's own flags.

# Parameters
There are `<n_ways>` ways of entering parameters.

They can contain default values: Hello `<subject=world>`
defined by the equal sign. 

They can even contain `<content=spaces & = signs>` where the default value would be \<content=<mark>spaces & = signs</mark>\>.

Default values just can't \<end with spaces \>.

They can also contain multiple default values:
Hello `<subject=|_John_||_Sam_||_Jane Doe = special #chars_|>`

The values in this case would be :Hello \<subject=\|\_<mark>John</mark>\_\|\|\_<mark>Sam</mark>\_\|\|\_<mark>Jane Doe = special #chars</mark>\_\|\>

The parameter form takes:

| Key | Action |
| --- | --- |
| `tab`, `down`, `ctrl+j`, `ctrl+n` | next parameter |
| `shift+tab`, `up`, `ctrl+k`, `ctrl+p` | previous parameter |
| `left`, `right` | cycle through the default values of a parameter that has several |
| `ctrl+h`, `ctrl+l` | move the caret left and right in the focused field |
| `ctrl+r` | clear every field |
| `enter` | run the command, or accept the highlighted completion |
| `alt+enter` | print the command as text, or insert it at the shell line when `pet search` is bound to a key |
| `esc`, `ctrl+c` | cancel |

Fields whose parameter name looks like a path (`input`, `output`, `path`,
`file` and so on), or whose default value is a path, complete files and
directories as you type. `pet new` also completes its File and Tag fields.
While the completion popup is open, the same movement keys choose a suggestion,
`enter` or `tab` accepts it, and `esc` closes the popup. `alt+enter` commits the
form directly. `ctrl+c` still cancels the form, and `ctrl+space` opens
completion for the focused field.

Backspace deletes one character. The readline keys still work too: `ctrl+a` and
`ctrl+e` jump to the start and end of the line, and `ctrl+u` deletes to the
start.

`ctrl+enter` cannot be bound for the second action: a terminal sends the same
character for `enter` and `ctrl+enter`, so pet has no way to tell them apart.
`alt+enter` arrives as its own key, which is why it is the one bound here. For
`pet clip` the first key copies to the clipboard instead of running.

A process cannot edit the input line of the shell that started it. `pet search`
prints the command to stdout for the shell binding to insert. When the output is
captured, `enter` runs the command with its output on the terminal, and
`alt+enter` prints the command for insertion. Running `pet search` directly has
no buffer to insert into, so the form says `print` instead of `insert`.

The form opens in a centred panel with rounded corners. The snippet
description sits above the command, which is rebuilt from the values you type,
so you can check the result before running it. The focused parameter uses the
same band and accent bar as the selected row of the list. A long command wraps
at spaces so flags stay whole, and one that would not fit the panel is cut off
with `...`.

Parameters in the preview always use the accent colour, both the value you
typed and the name in angle brackets while the value is still empty, so it is
clear which parts of the command came from the form:

```
Search: find a Go file by name
find <path> -iname "<name>*_test.go"
```

# Examples
Some examples are shown below.

## Register the previous command easily
By adding the following config to `.bashrc` or `.zshrc`, you can easily register the previous command.

### bash prev function

```
function prev() {
  PREV=$(echo `history | tail -n2 | head -n1` | sed 's/[0-9]* //')
  sh -c "pet new `printf %q "$PREV"`"
}
```

### zsh prev function

```
cat .zshrc
function prev() {
  PREV=$(fc -lrn | head -n 1)
  sh -c "pet new `printf %q "$PREV"`"
}
```

### fish
See below for details.  
https://github.com/otms61/fish-pet

<img src="doc/pet02.gif" width="700">

## Select snippets at the current line (like C-r) (RECOMMENDED)

`pet init` prints the function and key binding for a shell. Add one line to
your startup file, with the shell you use:

```
eval "$(pet init bash)"    # in ~/.bashrc
eval "$(pet init zsh)"     # in ~/.zshrc
eval "$(pet init fish)"    # in ~/.config/fish/config.fish
```

`pet init` without an argument uses the shell in `$SHELL`, so
`eval "$(pet init)"` usually works as it is.

All three bind `ctrl+x ctrl+r`. The binding captures `pet search`'s output, so
`enter` runs the chosen command with its output on the terminal and `alt+enter`
puts it on the prompt for editing. Running the command yourself adds it to your
shell history, and commands can be chained.
[Example here](https://github.com/knqyf263/pet/discussions/266)

You can also customize the search with options, for example `-t` or `--tag` to
only search the snippets tagged with `myjob`. Edit the function from
`pet init` to add them: `pet search --query "$READLINE_LINE" -t myjob`.

There is also a third-party fish plugin at https://github.com/otms61/fish-pet.

<img src="doc/pet03.gif" width="700">


## Expand snippet parameters inline on shell

You can expand parameters using the shell instead of the builtin TUI dialog. This allows you to edit the parameters with native shell features, like tab-completion, highlighting, etc.

### bash

```bash
function pet-select() {
  BUFFER=$(pet search --raw --query "$READLINE_LINE")
  READLINE_LINE=$BUFFER
  READLINE_POINT=${#BUFFER}
}
bind -x '"\C-x\C-r": pet-select'

function _pet_move_cursor_to_next_parameter() {
  match="$(echo "$READLINE_LINE" | perl -nle 'print $& if /<.*?>/')"
  if [ -n "$match" ]; then
    default="$(echo "$match" | perl -nle 'print $& if /(?<==).*(?=>)/')"
    match_len=${#match}
    default_len=${#default}

    pre_match=${READLINE_LINE%%$match*}
    parameter_offset=${#pre_match}

    READLINE_POINT="$((${parameter_offset} + ${default_len}))"
    READLINE_LINE="${READLINE_LINE:0:$parameter_offset}${default}${READLINE_LINE:$parameter_offset+$match_len}"
  fi        
}
bind -x '"\C-n": _pet_move_cursor_to_next_parameter'
```

### zsh

```zsh
function pet-select() {
  BUFFER=$(pet search --raw --query "$LBUFFER")
  CURSOR=$#BUFFER
  zle redisplay
}
zle -N pet-select
stty -ixon
bindkey '^s' pet-select

function _pet_move_cursor_to_next_parameter() {
    match="$(echo "$BUFFER" | perl -nle 'print $& if /<.*?>/')"
    if [ -n "$match" ]; then
      default="$(echo "$match" | perl -nle 'print $& if /(?<==).*(?=>)/')"
      match_len=${#match}
      default_len=${#default}
      parameter_offset=${#BUFFER%%$match*}

      CURSOR="$((${parameter_offset} + ${default_len}))"
      BUFFER="${BUFFER[1,$parameter_offset]}${default}${BUFFER[$parameter_offset+$match_len+1,-1]}"
    fi        
}
zle -N _pet_move_cursor_to_next_parameter
bindkey '^n' _pet_move_cursor_to_next_parameter 
```

## Copy snippets to clipboard
`pet clip` copies the chosen command to the clipboard. `--command` prints it
first, and `alt+enter` prints it instead of copying. On Linux the clipboard
needs `xclip` or `xsel`.

<img src="doc/pet06.gif" width="700">

## Allow to register from history when using fzf

Just export this to your `.bashrc` or `.zshrc` file. This will show your history
as default (when using fzf) and it also binds the `alt+s` key combination
to allow you to search and save some previous used command command.

```
export FZF_CTRL_R_OPTS="
  --reverse
  --cycle
  --info=right
  --color header:italic
  --header 'alt+s (pet new)'
  --preview 'echo {}' --preview-window down:3:hidden:wrap 
  --bind '?:toggle-preview'
  --bind 'alt-s:execute(pet new --tag {2..})+abort'"
```

# Trying it out
The repository ships 23 demo snippets that cover tags, one and several
parameters, alternative defaults, a repeated parameter, a multiline command and
the Output field. Load them into a throwaway config so your own snippets stay
untouched:

```
make demo                          # pet search with the demo snippets
./scripts/demo.sh list -t git
./scripts/demo.sh list --oneline
./scripts/demo.sh list --format json
./scripts/demo.sh tags
./scripts/demo.sh print 'git branch'
./scripts/demo.sh exec -t shell
```

Changes made during a demo run are discarded when it exits. To keep the demo
snippets, append `scripts/demo-snippets.toml` to your own snippet file.

# Features

## Edit snippets
The snippets are managed in the TOML file, so it's easy to edit.

<img src="doc/pet04.gif" width="700">

In the picker, `ctrl+e` opens the chosen snippets in the editor at their own
blocks and leaves the picker, one after another when several are marked. That is
quicker than choosing the file yourself when `snippetdirs` is in use. The editor
is attached to the terminal, so it also works when `pet search` runs from a
shell binding that captures its output.

## Delete snippets
`pet rm` opens the picker and deletes what you choose. Mark several with `tab`.
A snippet is removed from the file it came from, and the rest of that file is
rewritten as usual. pet asks before deleting; `--force` skips the question.

```
pet rm
pet rm -t obsolete
pet rm --force
```

## Rename snippets
`pet mv` renames a description by its exact name, so the file does not have to
be opened. The new name must not already be in use.

```
pet mv "list files" "list everything"
```

## Use snippets from a script
`pet search` needs a terminal. `pet print` does not: it matches on the description,
command and tags, fills the parameters with their defaults and prints the
command. One snippet has to match, so a script does not silently run the wrong
one.

```
$ pet print log
 git log main
$ pet print --raw log
 git log <branch=main>
$ pet print --all git
 git status --short
 git log main
```

Use `--tag` to narrow the set, `--all` to print every match, and `--raw` to keep
the parameter placeholders for the shell to expand.

## Check your setup
`pet doctor` reads the config without changing it, then reports on the config,
the snippet files, the usage counts, the theme, the editor and the sync
settings. It exits 1 when a check fails, so it can be used in a script.

```
$ pet doctor
ok    config: /home/me/.config/pet/config.toml
warn  config keys: unknown: General.snippetdir
ok    snippets: 23 loaded
ok    usage
ok    theme
ok    editor: vim
warn  sync: gist, set access_token or the token environment variable
```

The unknown-key warning is there because pet ignores keys it does not know, so
a typo such as `snippetdir` is otherwise silent. Old keys such as `selectcmd`
are reported the same way and can be deleted.

## Sync snippets
You can share snippets via Gist.

<img src="doc/pet05.gif" width="700">

# Usage

```
Usage:
  pet [command]

Available Commands:
  clip        Copy the selected commands
  completion  Generate the autocompletion script for the specified shell
  configure   Edit config file
  doctor      Check the config and snippet files
  edit        Edit snippet file
  exec        Run the selected commands
  help        Help about any command
  init        Print the shell integration for a shell
  list        Show all snippets
  mv          Rename a snippet description
  new         Create a new snippet
  print       Print the command for a snippet
  rm          Delete the selected snippets
  search      Search snippets
  sync        Sync snippets
  tags        List the tags in use
  version     Print the version number

Flags:
      --config string   config file (default is $HOME/.config/pet/config.toml)
      --debug           show the snippet file in pet list
  -h, --help            help for pet

Use "pet [command] --help" for more information about a command.
```

# Snippet

Snippets are TOML files. Edit them with `pet edit` or the picker's `ctrl+e`, or
point the `File` field in `pet new` at any file. A snippet uses every field like
this:

```toml
[[Snippets]]
  description = "Git: log for a branch"
  command = "git log <branch=main> --oneline -<count=20>"
  tag = ["git", "log"]
  output = ""
```

- `description` names the snippet. It must be unique across every file pet
  reads, because it is how a snippet is referred to on the command line.
- `command` is what pet runs, prints or copies. It can use parameters: `<name>`,
  `<name=default>` or `<name=|_one_||_two_|>`; see [Parameters](#parameters).
- `tag` is a list of labels.
- `output` is optional saved output. `pet list` shows it and the picker preview
  does too; it is not searched.

A command can span several lines, because the TOML value can:

```toml
[[Snippets]]
  description = "Deploy and report"
  command = """
./deploy.sh <environment=staging>
kubectl rollout status deploy/web"""
  tag = ["deploy"]
```

You can also register the output of a command:

```toml
[[Snippets]]
  description = "Show expiration date of SSL certificate"
  command = "echo | openssl s_client -connect example.com:443 2>/dev/null |openssl x509 -dates -noout"
  output = """
notBefore=Nov  3 00:00:00 2015 GMT
notAfter=Nov 28 12:00:00 2018 GMT"""
```

Run `pet list`

```
    Command: echo | openssl s_client -connect example.com:443 2>/dev/null |openssl x509 -dates -noout
Description: Show expiration date of SSL certificate
     Output: notBefore=Nov  3 00:00:00 2015 GMT
             notAfter=Nov 28 12:00:00 2018 GMT
------------------------------
```

`--oneline` prints one row per snippet instead, and `--debug` adds the file each
snippet came from:

```
pet list --oneline
pet list --debug
```

For a script, `pet list --format json` (or `toml`) prints the snippets as data.
`--oneline` describes the plain text output, so it cannot be combined with
`--format`.

# Configuration

Run `pet configure`

```
# pet configuration. Every key pet understands is shown here; delete or empty
# the ones you do not use. Paths may be absolute or start with ~.

[General]
# The main snippet file: where new snippets go by default, and one of the files
# pet reads.
snippetfile = "~/.config/pet/snippet.toml"

# Extra directories of .toml snippet files that pet reads. pet sync only syncs
# snippetfile, so keep these in version control yourself.
snippetdirs = ["~/snippets"]

# Used by pet edit, pet new --editor and pet configure. When empty, $EDITOR is
# used, then a sensible default.
editor = "vim"

# Width of the description column in pet list --oneline.
column = 40

# Sync backend: gist, ghe or gitlab.
backend = "gist"

# Order for pet list and the picker: recency (default), description, command,
# output or usage. A leading - reverses it.
sortby = "usage"

# Colour the description, command and tag columns in the picker. The accent
# colour for the prompt, cursor and parameters is always used.
color = true

# Shell prefix used to run a snippet. Leave it out for sh -c.
cmd = ["sh", "-c"]

[Theme]
# 256-colour indexes or hex colours. An empty value keeps the default.
accent = "212"       # prompt, cursor bar, parameters and query matches
text = "252"         # selected row text and the key hints
description = "245"  # description column, form title and labels
command = "252"      # command column and form preview
tag = "245"          # tags in the preview
muted = "245"        # column headers, counts and the preview label
dim = "240"          # dividers, panel border and hint text
selection = "237"    # cursor row and focused field background

[Gist]
file_name = "pet-snippet.toml"
access_token = ""
gist_id = ""
public = false
auto_sync = false

[GHEGist]
base_url = "https://github.example.com/api/v3"
upload_url = "https://github.example.com/api/v3"
file_name = "pet-snippet.toml"
access_token = ""
gist_id = ""
public = false
auto_sync = false

[GitLab]
file_name = "pet-snippet.toml"
access_token = ""
url = "https://gitlab.example.com"
id = ""
visibility = "private"
skip_ssl = false
auto_sync = false
```

The same example is in `misc/example-config.toml`, ready to copy.

Keys are matched case-insensitively, so `snippetfile` and `SnippetFile` set the same option.

`sortby = "usage"` puts the snippets you run most often first. pet counts a run
when it runs a command itself (`pet exec`, or `enter` in `pet search`), and keeps
the counts in `usage.toml` beside the config file. They are deliberately not
part of the snippet file, which is synced: a run on one machine would otherwise
cause an upload, and the counts would fight each other.

The config lives in `$HOME/.config/pet/config.toml` unless `--config` or
`PET_CONFIG_DIR` says otherwise. When pet writes a default config, the snippet
file it points at is created in the same directory as the config, so a config
kept elsewhere keeps its snippets with it.

The configured editor is used as it is. When it is empty, `$EDITOR` is used
instead, and `vim` when that is empty too, so `pet edit`, `pet new --editor` and
`pet configure` all open something.

Theme colours are 256-colour indexes (`"212"`) or hex values (`"#ff79c6"`). A
colour left out keeps its default, so an older config without a `[Theme]`
section still looks right. `color = true` enables the description, command and
tag colours. The accent is always used, because it marks the prompt, the cursor
and the parameters. The picker and the parameter form share the palette.
The default config written by `pet configure` contains every key.

## Multi directory and multi file setup

Directories must be specified as an array.
All `toml` files will be scraped and found snippets will be added.

Example1: single directory

```
$ pet configure
[General]
...
  snippetdirs = ["/path/to/some/snippets/"]
...
```

Example2: multiple directories

```
$ pet configure
[General]
...
  snippetdirs = ["/path/to/some/snippets/", "/more/snippets/"]
...
```
A main `snippetfile` is required to add snippets, and it is where `pet new` writes
by default. The `File` field in the new-snippet window and `--file` can point a
snippet at any writable file, including one inside `snippetdirs`. `pet rm` and
`pet mv` write back to the file the snippet came from. `pet sync` still syncs
only the main file, so keep the other files in version control yourself.


## Picker

The picker is built in, so pet no longer needs fzf or peco. Type to filter on
the description, command and tags. Matching ignores case, and every occurrence
of the query is highlighted in the accent colour. A fuzzy match falls back to
the characters it aligned. Matches are listed in description and command
columns. The command under the cursor is shown in full in a preview pane below
the list, with its tags below it and its parameters highlighted in the accent
colour just as they are in the parameter form. The match count is shown at the
top right of the search line. A scrollbar on the right shows the position when
the list is longer than the screen.

| Key | Action |
| --- | --- |
| any text | filter the list |
| `down`, `ctrl+j`, `ctrl+n` | next snippet |
| `up`, `ctrl+k`, `ctrl+p` | previous snippet |
| `pgdown`, `pgup` | move by a screen |
| `ctrl+h`, `ctrl+l` | move the caret in the search line |
| `ctrl+r` | clear the search line |
| `tab` | mark the hovered snippet and move down |
| `shift+tab` | mark the hovered snippet and move up |
| `enter` | choose the hovered snippet, or every marked one |
| `alt+enter` | choose the raw commands and skip the parameter forms |
| `ctrl+e` | edit every chosen snippet in the editor |
| `esc`, `ctrl+c` | cancel |

`--query` sets the initial filter. `--color` (or `color = true`) colours the
description, command and tags, and highlights query matches. Colours come
from the `[Theme]` section.

The picker is drawn on stderr in the alternate screen, so `pet search` only
writes the chosen command to stdout. That keeps shell bindings and `pet exec`
working when stdout is captured.

The preview below the list shows the command with its parameters highlighted,
the saved `output` when there is one, and the tags.

Mark several snippets with `tab`; `enter` then acts on all of them. Each marked
snippet that has parameters gets its own form, in list order, so the commands
are filled before they are joined with `--delimiter` (default `; `). `pet exec`
runs them, `pet clip` copies them, `pet search` inserts or runs them, and
`pet rm` deletes them. `ctrl+e` opens every marked snippet in the editor, one at
a time; `alt+enter` skips the forms and returns the raw commands.

The old `selectcmd` and `format` options are ignored now and can be removed
from existing configs.

Colour follows the terminal. Set `NO_COLOR` (or `CLICOLOR=0`) to turn it off in
the picker, the form and `pet list`.

## Tag
Tags are a space-separated list when you type them, and are stored as a list.
`pet new --ask-tag` (or `-t`) adds a `Tag` field to the new-snippet window:

```
pet new -t
╭────────────────────────────────────────────╮
│                                            │
│  New snippet                               │
│                                            │
│  ▌ Command      ping 8.8.8.8               │
│    Description  ping                       │
│    Tag          network google             │
│    File         ~/.config/pet/snippet.toml │
│                                            │
│  enter create   ctrl+r clear   esc cancel  │
│                                            │
╰────────────────────────────────────────────╯
```

Or edit manually.
```
pet edit
[[snippets]]
  description = "ping"
  command = "ping 8.8.8.8"
  tag = ["network", "google"]
  output = ""
```

`pet list` shows the tags with each snippet, and the picker's preview does the
same. Filter on one or more tags with `-t` on `list`, `search`, `exec`, `clip`,
`edit`, `print` and `rm`:

```
pet exec -t google
pet print --all -t network,google
```

`pet tags` lists every tag with the number of snippets that carry it, most used
first:

```
pet tags
git      7
docker   2
network  1
```

`--format json` gives the same rows as `[{"tag": "git", "count": 7}, ...]` for a
script.

## Sync
`pet sync` compares the local snippet file with the remote copy by update time.
When the remote copy is newer, the local file is written from it, and the
previous local contents are kept beside it as `snippet.toml.bak`, so an overwrite
can be undone.

To see what would happen without changing anything, use `--dry-run`. To pick a
side yourself, use `--force-upload` or `--force-download`; they can be combined
with `--dry-run`, but not with each other.

```
pet sync --dry-run
pet sync --force-download
```

### Gist
You must obtain access token.
Go https://github.com/settings/tokens/new and create access token (only need "gist" scope).
Set that to `access_token` in `[Gist]` or use an environment variable with the name `$PET_GITHUB_ACCESS_TOKEN`.

After setting, you can upload snippets to Gist.  
If `gist_id` is not set, new gist will be created.
```
pet sync
Gist ID: 1cedddf4e06d1170bf0c5612fb31a758
Upload success
```

Set `Gist ID` to `gist_id` in `[Gist]`.
`pet sync` compares the local file and gist with the update date and automatically download or upload.

If the local file is older than gist, `pet sync` download snippets.
```
pet sync
Download success
```

If gist is older than the local file, `pet sync` upload snippets.
```
pet sync
Upload success
```

### GHE Gist

To use Gist with GitHub Enterprise, you need to follow these steps:

1. Obtain an Access Token: Visit your GitHub Enterprise settings page to create a new access token with just the "gist" scope. This is necessary to authenticate and interact with the Gist API on GitHub Enterprise.
2. Set the Access Token: Assign the newly created access token to `access_token` in the `[GHEGist]` section of your configuration. Alternatively, you can use an environment variable named `$PET_GHE_ACCESS_TOKEN` to manage your token securely.
3. Configure API Endpoints: Unlike the regular Gist config, you need to set `base_url` and `upload_url` to point to your GitHub Enterprise API endpoints. For example:

```toml

[GHEGist]
base_url = "https://github-enterprise.example.com/api/v3/gists"
upload_url = "https://github-enterprise.example.com/api/v3/gists"  # Often the same as the base URL
```

By setting these parameters, your tool will be configured to interact with GitHub Enterprise Gist, enabling you to sync and manage your snippets just as you would with the standard GitHub Gist service.

Remember to replace `https://github-enterprise.example.com` with the actual URL of your GitHub Enterprise instance. This customization allows your tool to correctly connect to and use the Gist service in a GitHub Enterprise environment.

### GitLab Snippets
You must obtain access token.
Go https://gitlab.com/-/profile/personal_access_tokens and create access token.
Set that to `access_token` in `[GitLab]` or use an environment variable with the name `$PET_GITLAB_ACCESS_TOKEN`.

You also have to configure the `url` under `[GitLab]`, so pet knows which endpoint to access. You would use `url = "https://gitlab.com"`unless you have another instance of Gitlab.

At last, switch the `backend` under `[General]` to `backend = "gitlab"`.

After setting, you can upload snippets to GitLab Snippets.
If `id` is not set, new snippet will be created.
```
pet sync
GitLab Snippet ID: 12345678
Upload success
```

Set `GitLab Snippet ID` to `id` in `[GitLab]`.
`pet sync` compares the local file and gitlab with the update date and automatically download or upload.

If the local file is older than gitlab, `pet sync` download snippets.
```
pet sync
Download success
```

If gitlab is older than the local file, `pet sync` upload snippets.
```
pet sync
Upload success
```

## Auto Sync
You can sync snippets automatically.
Set `true` to `auto_sync` in `[Gist]`, `[GHEGist]` or `[GitLab]`.
Then, your snippets sync automatically when `pet new` or `pet edit`.

```
pet edit
Getting Gist...
Updating Gist...
Upload success
```

# Installation

After you install pet, add the shell binding to your startup file:

```
eval "$(pet init zsh)"   # or bash, fish
```

See [Select snippets at the current line](#select-snippets-at-the-current-line-like-c-r-recommended).


## Shell completion
`pet completion zsh` (or `bash`, `fish`) prints a completion script. It suggests
snippet descriptions with their commands for `pet print` and `pet mv`, tags for
`--tag`, and format names for `--format`. A zsh completion is also shipped in
`misc/completions/zsh/_pet` and installed by the Homebrew formula. For example:

```
pet completion zsh > "${fpath[1]}/_pet"
```

## Binary
Go to [the releases page](https://github.com/knqyf263/pet/releases), find the version you want, and download the zip file. Unpack the zip file, and put the binary to somewhere you want (on UNIX-y systems, /usr/local/bin or the like). Make sure it has execution bits turned on. 

## macOS / Homebrew

You can use homebrew on macOS.
```
brew install pet
```

If you receive an error (`Error: knqyf263/pet/pet 64 already installed`) during `brew upgrade`, try the following command

```
brew unlink pet && brew uninstall pet
(rm -rf /usr/local/Cellar/pet/64)
brew install knqyf263/pet/pet
```

## Fedora, RedHat, CentOS
Download rpm package from [the releases page](https://github.com/knqyf263/pet/releases)
```
sudo rpm -ivh https://github.com/knqyf263/pet/releases/download/vx.x.x/pet_x.x.x_linux_amd64.rpm
```
Also available on the [Terra repository](https://terra.fyralabs.com/) (3rd party) for Fedora/Fedora-based distros
```
sudo dnf install pet
```

## Debian, Ubuntu
Download deb package from [the releases page](https://github.com/knqyf263/pet/releases)
```
wget https://github.com/knqyf263/pet/releases/download/vx.x.x/pet_x.x.x_linux_amd64.deb
dpkg -i pet_x.x.x_linux_amd64.deb
```

## Archlinux
Two packages are available in [AUR](https://wiki.archlinux.org/index.php/Arch_User_Repository).
You can install the package [from source](https://aur.archlinux.org/packages/pet-git):
```
yay -S pet-git
```
Or [from the binary](https://aur.archlinux.org/packages/pet-bin):
```
yay -S pet-bin
```

## Build

```
mkdir -p $GOPATH/src/github.com/knqyf263
cd $GOPATH/src/github.com/knqyf263
git clone https://github.com/knqyf263/pet.git
cd pet
make install
```

## Nix
The flake builds pet, runs the test suite and gives you a development shell.

```
nix run github:knqyf263/pet            # run pet without installing
nix profile install github:knqyf263/pet   # install it
```

From a checkout:

| Command | Does |
| --- | --- |
| `nix build` | build `./result/bin/pet`, unit tests run as part of the build |
| `nix run . -- search` | run the built binary |
| `nix develop` | shell with the Go toolchain, golangci-lint, gofumpt, govulncheck, goreleaser and gopls |
| `nix flake check` | build, unit tests, gofumpt formatting and the end to end smoke script |
| `nix run .#test` | `make test` |
| `nix run .#lint` | `make lint` |
| `nix run .#check` | `make check` |
| `nix run .#build` | `make build` |
| `nix run .#smoke` | `make smoke` |
| `nix run .#vuln` | `make vuln` |
| `nix fmt` | format every `.nix` file |

The `nix run .#<target>` apps run the matching make target in the current
directory, so they work without entering the dev shell.

# Migration

## From Keep
https://blog.saltedbrain.org/2018/12/converting-keep-to-pet-snippets.html

# Contribute

1. fork a repository: github.com/knqyf263/pet to github.com/you/repo
2. get original code: `go get github.com/knqyf263/pet`
3. work on original code
4. add remote to your repo: git remote add myfork https://github.com/you/repo.git
5. push your changes: git push myfork
6. create a new Pull Request

Before opening a pull request, run:

```
make check   # vet, lint and unit tests
make smoke   # the non-interactive CLI end to end
```

With Nix the toolchain comes from the flake: `nix develop` and run the same
targets, or `nix flake check` for everything at once.

- see [GitHub and Go: forking, pull requests, and go-getting](http://blog.campoy.cat/2014/03/github-and-go-forking-pull-requests-and.html)

----

# License
MIT

# Author
Teppei Fukuda
