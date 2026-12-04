# pet refactoring plan

Baseline: `3661dc9`, ~2.5k lines of non-test Go across 7 packages.
`go build`, `go vet`, `gofmt -l` and `go test ./...` all pass, so every change below
can be judged on behaviour, not on fixing a broken tree.

Target: remove the duplication that makes bug fixes land in several places, drop
the dead and fragile code, and modernise onto the current Go and library idioms
without changing the CLI surface.

Each phase is a separate PR and leaves the tool working.

## 1. Highest value items

These are the five things that actually cost maintenance time.

### 1.1 Split the picker pipeline in `cmd/util.go`

`filter()` (lines 17-98) and `selectFile()` (lines 103-164) are the same function
written twice. Both:

- load snippets with `snippets.Load(true)`
- filter by tag with a hand-rolled nested loop
- escape `\n` to `\n` literal in the command
- build `selectCmd` by joining options onto `config.Conf.General.SelectCmd`
- run it through `run()` and split stdout on newlines
- look up the selected line in a `map[string]SnippetInfo`

They differ only in the display format and in what happens after selection.

Plan:

- One `picker` type in a new `select` package (or `cmd/picker.go`) with:
  - `pick(snippets, opts) ([]snippet.SnippetInfo, error)`
  - a single `format(snippet.SnippetInfo) string` used for both the picker rows
    and the `list` output
  - a `runPicker` that builds the command from a `[]string` argv, not a string
    join, so quoting is not the caller's problem
- `filter()` becomes: pick, then decide whether to run the parameter dialog.
- `selectFile()` becomes: pick, then return the first result's `Filename`.

Also fixes while in here:

- `filter` returns `(nil, nil)` when the select command fails (line 71-73). A
  broken `fzf` path exits 0 with no output. Return the error.
- Tag filtering duplicates a snippet that matches two tags, because it appends
  inside the tag loop (lines 26-32). `snippet.FilterByTags` already exists and
  does not have this bug, yet neither caller uses it.
- `clip` passes the query unquoted (line 26) while `search`, `edit` and `exec`
  use `shellescape.Quote`. Same input, different behaviour.
- `selectFile` has an unreachable `len(lines) == 0` check (line 154);
  `strings.Split` always returns at least one element.
- The map key is the formatted row, so two snippets with identical description,
  command and tags collide silently. Key on an index or the slice position instead.

### 1.2 Collapse the three sync backends

`sync/gist.go` (146 lines) and `sync/ghe.go` (158 lines) are the same file with
three differences: the env var name, which config struct is read, and the client
constructor. `sync/gitlab.go` shares the rest of the shape.

Plan:

- Keep `sync.Client` as the seam. Add one `gistClient` implementation with an
  injected `gistConfig` struct (`FilePrefix for errors`, `FileName`, `GistID`,
  `Public`, `Client *github.Client`, `BackendName string`).
- `NewGistClient` and `NewGHEGistClient` become thin constructors: resolve the
  token, build the `*github.Client`, fill the struct.
- One `accessToken(configValue, envVar, backendName) (string, error)` replaces
  the three near-identical `getXAccessToken` functions.
- One `spinner` helper: `withSpinner(suffix string, fn func() error) error`.
  `spinner.New(spinner.CharSets[14], 100*time.Millisecond)` appears 9 times.
- One `newGitHubClient(token, baseURL, uploadURL string) (*github.Client, error)`.
  `githubClient` and `githubEnterpriseClient` share the oauth2 token source block
  and the second one discards the error from `github.NewEnterpriseClient`.

### 1.3 Remove the `path.AbsolutePath` interface

`path.AbsolutePath` is an interface over a struct with one string field. `Set` is
called only from `path_windows_test.go`. Every call site is
`path.NewAbsolutePath(x)` then `.Get()`.

Plan:

- Replace with `path.Expand(string) (string, error)` plus `path.MustExpand` where
  a panic is genuinely acceptable. All `.Get()` calls disappear.
- Delete the `Set` method with the interface.

This also fixes a real bug. `expandPath` does not check for a `~/` prefix:

```
"foo" -> "/home/josh/o"   (drops characters)
"~"   -> "/home/josh"
"/x"  -> "/x"
```

`path[2:]` (line 35) is applied to any non-absolute, non-`~` string. And `Set`
returns `nil` on failure instead of the error (line 62-64).

### 1.4 Replace sentinel-free panics and swallowed errors

- `countSnippetLines` panics three times (`cmd/new.go` lines 181, 186, 191) on
  conditions the user can cause, such as a missing snippet file. Return errors.
- `snippet/util.go` calls `log.Fatal` inside a library function. Return the error
  and let `cmd` decide.
- `cmd/edit.go` `fileContent` discards the `os.ReadFile` error, so a permissions
  problem looks like "no change" and the sync is skipped.
- `dialog.evaluateParams` ignores the `g.View(v)` error.
- `sync/gist.go` calls `errors.Wrapf` with no format verbs (line 68).

### 1.5 Atomic, permission-consistent snippet writes

`snippet.Save` (lines 98-131) and `sync.download` write with different
permissions (`os.Create` -> 0666 vs `os.ModePerm`), and `Save` defers `f.Close()`
inside a loop, so file handles accumulate until the function returns.

Plan: one `writeFile(path string, data []byte) error` in `snippet` that writes to
a temp file in the same directory, `Sync`s, then `Rename`s. Use it from `Save`
and from `sync.download`. 0600 throughout, since snippet files can contain tokens.

## 2. Duplication inventory

| Duplication | Where | Fix |
|---|---|---|
| Picker pipeline | `cmd/util.go:17-98`, `cmd/util.go:103-164` | one picker (1.1) |
| Tag filtering | `cmd/util.go:26-32`, `cmd/util.go:113-119`, `snippet/snippet.go:169` | use `FilterByTags`, fix duplicate bug |
| Gist backends | `sync/gist.go`, `sync/ghe.go` | one client (1.2) |
| Token getters | `sync/gist.go:43`, `sync/ghe.go:55`, `sync/gitlab.go:82` | one helper |
| Spinner boilerplate | 9 sites in `sync/` | `withSpinner` helper |
| GitHub client construction | `sync/gist.go:139`, `sync/ghe.go:151` | one helper |
| Query to `--query` option | `search.go:25`, `edit.go:32`, `exec.go:26`, `clip.go:25` | one `pickerOptions(query)` |
| Flag registration | `--query` x4, `--tag` x4, `--delimiter` x2, `--color` x2, `--raw` x2 | `addCommonFlags(cmd, ...)` |
| `run()` | `cmd/util_unix.go:15`, `cmd/util_windows.go:16` | share argv building, keep only the shell wrapper per OS |
| `strings.Replace(s,"\n","\\n",-1)` | `cmd/util.go:41`, `cmd/util.go:128`, `cmd/list.go:46`, `cmd/list.go:75` | `escapeNewlines` / `strings.ReplaceAll` |
| Auto-sync after edit | `cmd/edit.go:60-62`, `cmd/new.go:170-172` | one `syncIfEnabled(path)` |
| Sort types | `snippet/snippet.go:192-208` | `slices.SortFunc` with a key function |
| `StringInSlice` | `dialog/util.go` | `slices.Contains`, delete file |
| `reverse` | `snippet/snippet.go:186` | `slices.Reverse` |
| `CountLines` | `cmd/util.go:167` | `bufio.Scanner` loop, or delete if `countSnippetLines` goes |
| Command skeleton | 9 files, `var xCmd` + `init()` | `NewRootCmd()` constructors |

## 3. Modernisation

Standard library:

- `github.com/pkg/errors` in 6 files: deprecated since Go 1.13. Use
  `fmt.Errorf("...: %w", err)`. Messages are currently capitalised ("Failed to
  ..."), which contradicts Go style; lowercase them in the same pass.
- `interface{}` -> `any` (`dialog/view.go:22`).
- `strings.Replace(..., -1)` -> `strings.ReplaceAll`.
- `strings.ContainsAny(command, "\n")` -> `strings.Contains`.
- `filepath.Walk` -> `filepath.WalkDir` (`snippet/util.go:22`), and
  `regexp.MustCompile(`^.+\.(toml)$`)` -> `strings.HasSuffix(name, ".toml")`.
- `[][2]string` for parameters (`dialog/params.go:50`, `cmd/util.go:76`) ->
  `type Parameter struct { Name, Value string }`. It is currently passed around
  as index-addressed pairs and unpacked at every use.
- `CanceledError()` (`cmd/new.go:29`) -> `var ErrCanceled = errors.New("canceled")`.
- `os.Exit(-1)` (`cmd/root.go:51`) -> `os.Exit(1)`; `panic(err)` for a path
  failure while neighbouring code exits with a message.
- `config.GetDefaultConfigDir` reimplements `os.UserConfigDir` and hand-rolls the
  `APPDATA`/`USERPROFILE` fallback (lines 153-178). `expandPath` reimplements
  `os.UserHomeDir` expansion.

Naming and structure:

- `_execute` and `_new` are not idiomatic Go. Rename to `runExec` and `runNew`.
- Command `RunE` handlers share names with the package-level command vars
  (`list`, `search`, `sync`, `edit`, `clip`, `configure`, `new`), so `sync` needs
  the `petSync` import alias. Rename handlers `runList`, `runSearch`, ...
- Config fields `Url`, `SkipSsl`, `BaseUrl`, `UploadUrl` -> `URL`, `SkipSSL`,
  `BaseURL`, `UploadURL`. Add explicit `toml:"..."` tags to every field rather
  than relying on case-insensitive matching; this is the moment to do it.
- `GeneralConfig`, `GistConfig`, `Config.Conf`, `config.Flag` are stuttery and
  global. Move the flag struct into `cmd` (it is only read there) and pass it to
  handlers as an argument.
- `ordered_params`, `param_exists`, `lastLineNotEmpty` are snake_case.

Dependencies (each is a separate, testable PR):

| Dependency | Issue | Replacement |
|---|---|---|
| `google/go-github` v17 | pre-modules, 2017, `+incompatible` | `google/go-github/v69` |
| `xanzy/go-gitlab` | archived, author recommends migration | `gitlab-org/api/client-go` |
| `gopkg.in/alessio/shellescape.v1` | 2017 pseudo-version, unmaintained | small local `quote` or `mvdan.cc/sh/v3/syntax` |
| `pelletier/go-toml` v1 | v1 in maintenance | `pelletier/go-toml/v2` |
| `go-test/deep` | only used in one test file | `testify` (already a dependency) |
| `chzyer/readline` | unmaintained | `ergochat/readline` |
| `pkg/errors` | deprecated | stdlib |

Also: `go.mod` is `go 1.21` and has four separate `require` blocks. Bump to a
current minor, run `go mod tidy`, and let it consolidate.

## 4. Fragile code worth fixing

Not strictly duplication, but cheap and worth doing before the code moves around.

- **`run()` mutates config**: `append(config.Conf.General.Cmd, command)`
  (`cmd/util_unix.go:18`, `cmd/util_windows.go:19`) can write into the config
  slice's spare capacity. Copy before appending.
- **`scanMultiLine` history file**: writes a fixed `/tmp/pet.tmp`
  (`cmd/new.go:89-93`) and never removes it, while `scan` correctly uses
  `os.CreateTemp` plus cleanup. Two invocations share history. Same helper for both.
- **Editor-mode `new`**: writes an empty snippet to the file, then opens the
  editor at `lineCount+3` (`cmd/new.go:235`). The offset is fragile and the empty
  snippet is visible to a concurrent `pet search`.
- **`dialog.createView` returns `(nil, nil)`** when the view name is already
  registered, and `generateSingleParameterView` then calls `view.Name()`. The
  package-level `views` slice is never reset, so a second
  `GenerateParamsLayout` in one process panics. Reachable from tests, not from the
  CLI. Return an explicit error or reset `views` per GUI.
- **`dialog` globals**: `views`, `curView`, `CurrentCommand`, `FinalCommand` are
  package state mutated by the UI. `GenerateParamsLayout(params, command)` even
  accepts the command that the caller just assigned to `CurrentCommand`. Return
  `(string, error)` from a `paramsUI` struct instead.
- **`NewGitLabClient` prints to stdout** unconditionally (`sync/gitlab.go:44`);
  `NewGHEGistClient` does the same twice (lines 39, 45). Debug leftovers that
  corrupt piped output.
- **`NewGitLabClient` error messages** use `%d` with a value that is always 0
  (lines 57, 71). `Wrapf` with no format verbs in three places.
- **`SkipSsl`** sets `InsecureSkipVerify` (`sync/gitlab.go:50`) with no comment.
  Needs a comment explaining the opt-in, or a lint suppression, or both.
- **`edit` change detection** compares the whole file before and after. Use
  `os.Stat` mtime, which `sync.AutoSync` already relies on.
- **`run` treats `General.Cmd` as a prefix argv**, so the select command becomes
  one argument. Correct as designed, but undocumented; add a comment and a test.
- **`list --tags a,b`** takes a comma-separated list, while `search --tag` takes
  one tag. Pick one, or accept both in both places.
- **`exec` hardcodes `"; "`** (`cmd/exec.go:34`) instead of the `--delimiter`
  flag or a config value.
- **`list` column default** is `40` in `cmd/list.go:15` and again in
  `config/config.go:139`.

## 5. Structure

Proposed end state, staying on the current module path:

```
main.go                  thin, calls cli.Run(os.Args)
cli/                     cobra commands, one file per command
  root.go                NewRootCmd() (*cobra.Command, error)
  picker.go              picker pipeline (1.1), common flags
snippet/                 Snippets, SnippetInfo, Load/Save, FilterByTags, Format
config/                  Config with toml tags, defaults, no globals
sync/                    Client interface, one gist client, one gitlab client
dialog/                  parameter extraction (pure) + paramsUI
path/                    Expand only
```

Two changes carry most of the weight:

- **Dependency injection over globals.** `config.Conf` and `config.Flag` are read
  from 20+ places, which is why nothing outside `path` and `dialog` is easy to
  test. Pass a `config.Config` into the commands and into `snippet`, and the
  `internal` packages stop importing `config` at all. This is the change that
  makes `sync` testable, and `sync` currently has zero tests.
- **Constructors over `init()`.** `NewRootCmd()` returns a command tree with
  flags bound to a fresh struct. Tests then execute commands with
  `cmd.SetArgs(...)` against a `bytes.Buffer` instead of relying on `init()`
  side effects and package state.

## 6. Tooling

- Add `.golangci.yml` with `staticcheck`, `errcheck`, `govet`, `gosec`,
  `revive` (or `golint` comment rules), `misspell`, `gofumpt`, `unused`,
  `bodyclose`. `gofumpt` will flag the redundant doc comments that restate the
  identifier (`// Get returns the absolute file path as a string.`,
  `// Order snippets regarding SortBy option...` on the line above `Order`).
- Extend `.github/workflows/test.yaml` with `go vet`, `gofmt -l`, lint and
  `govulncheck` alongside `make test`. One job, same matrix, no new workflow.
- `Makefile`: add `lint`, `fmt`, `vuln` targets; `vet` currently runs
  `go vet` with no `./...`.

## 7. Order of work

Ordered so each step is small, reviewable and independently revertable.

1. `path`: `Expand` replaces the interface; fix the `~/` bug and the swallowed
   `Set` error. Add table tests for `foo`, `~/x`, `~`, `.`, absolute paths.
2. Errors: drop `pkg/errors` for `fmt.Errorf`/`%w`, lowercase messages,
   `os.Exit(1)`, remove the panics in `countSnippetLines`.
3. `snippet`: `slices.SortFunc`, `slices.Reverse`, `WalkDir`, `writeFile` with
   atomic rename and 0600, `FilterByTags` used by callers.
4. `cmd/util.go`: single picker, shared flag registration, shared option
   building. Fix the swallowed error, the tag duplication, the unquoted query in
   `clip` and the `exec` delimiter.
5. `dialog`: `Parameter` struct, `paramsUI` struct replacing the globals, return
   the final command, fix the `(nil, nil)` view bug, delete `layout` and
   `StringInSlice`.
6. `sync`: one gist client, shared token and spinner helpers, `context` threaded
   from command down to client, remove the stray `fmt.Println` calls.
7. `config`: explicit toml tags, `URL`/`SSL` naming, `os.UserConfigDir`,
   single source for the column default.
8. `cli` restructure: `NewRootCmd()`, handlers renamed, flag struct injected,
   commands executed from tests.
9. Dependencies, one PR each: go-github, go-gitlab, go-toml v2, readline,
   shellescape. `shellescape` last, since it needs a decision on quoting.
10. Lint config plus CI job, then burn down whatever it reports.

Steps 1 to 4 remove most of the duplication. Steps 5 to 8 remove the global
state, which is what makes the remaining code hard to test.

## 8. Out of scope

Worth writing down so the plan stays reviewable:

- No new user-visible flags or config keys, and no changes to the snippet file
  format or the config file format. Step 7 must keep reading existing files.
- No new backends, no change to the `fzf` default command string.
- `awesome-gocui` stays. A full TUI rewrite is a different project.
- No `internal/` move for its own sake; only if the `cli` restructure happens.
- No test-coverage target. Add tests where a change is risky (`sync`, `config`,
  the picker) and leave the rest.
