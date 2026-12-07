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

- [Main features](#main-features)
- [Parameters](#parameters)
- [Examples](#examples)
  - [Register the previous command easily](#register-the-previous-command-easily)
    - [bash](#bash-prev-function)
    - [zsh](#zsh-prev-function)
    - [fish](#fish)
  - [Select snippets at the current line (like C-r) (RECOMMENDED)](#select-snippets-at-the-current-line-like-c-r-recommended)
    - [bash](#bash)
    - [zsh](#zsh)
    - [fish](#fish-1)
  - [Copy snippets to clipboard](#copy-snippets-to-clipboard)
- [Features](#features)
  - [Edit snippets](#edit-snippets)
  - [Sync snippets](#sync-snippets)
- [Trying it out](#trying-it-out)
- [Usage](#usage)
- [Snippet](#snippet)
- [Configuration](#configuration)
  - [Picker](#picker)
  - [Tag](#tag)
  - [Sync](#sync)
  - [Auto Sync](#auto-sync)
- [Installation](#installation)
  - [Binary](#binary)
  - [macOS / Homebrew](#macos--homebrew)
  - [RedHat, CentOS](#redhat-centos)
  - [Debian, Ubuntu](#debian-ubuntu)
  - [Archlinux](#archlinux)
  - [Build](#build)
  - [Nix](#nix)
- [Migration](#migration)
- [Contribute](#contribute)

# Main features
`pet` has the following features.

- Register your command snippets easily.
- Use variables (with one or several default values) in snippets.
- Search snippets interactively
- Run snippets directly.
- Edit snippets easily (config is just a TOML file).
- Sync snippets via a Gist, a GitHub Enterprise gist or a GitLab snippet.

# Creating a snippet

You can create a snippet by running `pet new`.

```
$ pet new
Command> echo Hello world!
Description> print Hello world
```

To see all available arguments, run `pet new --help`.

Multiline commands can be entered by using the multiline argument `pet new --multiline`

You can use also use variables in snippets, these are called parameters. More information on that in the next section.

You can also *tag* snippets to search for them faster. More information on that in the tag section.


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
| `tab`, `down`, `ctrl+j` | next parameter |
| `shift+tab`, `up`, `ctrl+k` | previous parameter |
| `left`, `right` | cycle through the default values of a parameter that has several |
| `enter` | run the command |
| `alt+enter` | print the command as text, or insert it at the shell line when `pet search` is bound to a key |
| `esc`, `ctrl+c` | cancel |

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

### bash
By adding the following config to `.bashrc`, you can search snippets and output on the shell.
This will also allow you to execute the commands yourself, which will add them to your shell history! This is basically the only way we can manipulate shell history.
This also allows you to *chain* commands! [Example here](https://github.com/knqyf263/pet/discussions/266)

You can also customize the search and list commands with options, for example `-t` or `--tag` to only search the subset of snippets tagged with `myjob`: `pet search -t myjob`.

```
cat .bashrc
function pet-select() {
  BUFFER=$(pet search --query "$READLINE_LINE")
  READLINE_LINE=$BUFFER
  READLINE_POINT=${#BUFFER}
}
bind -x '"\C-x\C-r": pet-select'
```

### zsh

```
cat .zshrc
function pet-select() {
  BUFFER=$(pet search --query "$LBUFFER")
  CURSOR=$#BUFFER
  zle redisplay
}
zle -N pet-select
stty -ixon
bindkey '^s' pet-select
```

### fish

```fish
function pet-select
    set -l command (pet search --query (commandline -b) | string collect)
    if test -n "$command"
        commandline -r -- $command
    end
    commandline -f repaint
end
bind \cs pet-select
bind -M insert \cs pet-select
```

The function captures `pet search`'s output, so `alt+enter` puts the command on
the prompt while `enter` runs it with the output on the terminal. Change `\cs`
if Ctrl+S is taken. There is also a third-party plugin at
https://github.com/otms61/fish-pet.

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
By using `pbcopy` on macOS, you can copy snippets to clipboard.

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
make demo                     # pet search with the demo snippets
./scripts/demo.sh list -t git
./scripts/demo.sh list --oneline
./scripts/demo.sh exec -t shell
```

Changes made during a demo run are discarded when it exits. To keep the demo
snippets, append `scripts/demo-snippets.toml` to your own snippet file.

# Features

## Edit snippets
The snippets are managed in the TOML file, so it's easy to edit.

<img src="doc/pet04.gif" width="700">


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
  edit        Edit snippet file
  exec        Run the selected commands
  help        Help about any command
  list        Show all snippets
  new         Create a new snippet
  search      Search snippets
  sync        Sync snippets
  version     Print the version number

Flags:
      --config string   config file (default is $HOME/.config/pet/config.toml)
      --debug           show the snippet file in pet list
  -h, --help            help for pet

Use "pet [command] --help" for more information about a command.
```

# Snippet
Run `pet edit`  
You can also register the output of command (but cannot search).

```
[[snippets]]
  command = "echo | openssl s_client -connect example.com:443 2>/dev/null |openssl x509 -dates -noout"
  description = "Show expiration date of SSL certificate"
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


# Configuration

Run `pet configure`

```
[General]
  snippetfile = "~/.config/pet/snippet.toml"  # main snippet file
  snippetdirs = ["~/snippets"]                # additional directories (optional)
  editor = "vim"                   # your favourite text editor
  column = 40                      # column size for list --oneline
  backend = "gist"                 # service used to sync snippets (gist, ghe or gitlab, default: gist)
  sortby = "description"           # sort order (recency (default), -recency, description, -description, command, -command, output, -output)
  cmd = ["sh", "-c"]               # command used to run a snippet
  color = false                    # colour the snippet description, command and tags

[Theme]
  accent = "212"       # prompt, cursor bar, parameters and query matches
  text = "252"         # selected row text and the key hints
  description = "245"  # description column
  command = "252"      # command column
  tag = "245"          # tags in the preview
  muted = "245"        # column headers, match count and preview label
  dim = "240"          # dividers, panel border and hint text
  selection = "237"    # cursor row and focused parameter background

[Gist]
  file_name = "pet-snippet.toml"   # specify gist file name
  access_token = ""                # your access token
  gist_id = ""                     # Gist ID
  public = false                   # public or private
  auto_sync = false                # sync automatically when editing snippets

[GitLab]
  file_name = "pet-snippet.toml"   # specify GitLab Snippets file name
  access_token = "XXXXXXXXXXXXX"   # your access token
  url = ""                         # GitLab base URL, for a self-hosted instance
  id = ""                          # GitLab Snippets ID
  visibility = "private"           # public or internal or private
  skip_ssl = false                 # skip TLS verification (self-signed hosts only)
  auto_sync = false                # sync automatically when editing snippets
```

Keys are matched case-insensitively, so `snippetfile` and `SnippetFile` set the same option.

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
A main `snippetfile` is required to add snippets. The directories in `snippetdirs` are read-only, so `pet new` writes to the main file and `pet sync` leaves the other files alone. Keep those files in version control yourself.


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
| `tab` | mark the hovered snippet and move down |
| `shift+tab` | mark the hovered snippet and move up |
| `enter` | choose the hovered snippet, or every marked one |
| `alt+enter` | choose the raw command and skip the parameter form |
| `esc`, `ctrl+c` | cancel |

`--query` sets the initial filter. `--color` (or `color = true`) colours the
description, command and tags, and highlights query matches. Colours come
from the `[Theme]` section.

The picker is drawn on stderr in the alternate screen, so `pet search` only
writes the chosen command to stdout. That keeps shell bindings and `pet exec`
working when stdout is captured.

The old `selectcmd` and `format` options are ignored now and can be removed
from existing configs.

## Tag
You can use tags (delimiter: space).
```
pet new -t
Command> ping 8.8.8.8
Description> ping
Tag> network google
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

They are displayed with snippets.
```
pet search
[ping]: ping 8.8.8.8 #network #google
```

You can exec snippet with filtering the tag

```
pet exec -t google

[ping]: ping 8.8.8.8 #network #google
```

Several tags can be given at once as a comma separated list, for example `pet search -t network,google`.

## Sync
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

After you install Pet, it's HIGHLY recommended to install the shortcuts mentioned in the section on [ZSH Prev](#zsh-prev-function)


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
