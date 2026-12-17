package cmd

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/knqyf263/pet/config"
	"github.com/knqyf263/pet/dialog"
	"github.com/knqyf263/pet/snippet"
	petSync "github.com/knqyf263/pet/sync"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPrompt(t *testing.T) {
	tests := []struct {
		name       string
		input      string
		allowEmpty bool
		want       string
		wantErr    bool
	}{
		{name: "plain input", input: "test\n", want: "test"},
		{name: "trims spaces", input: "  test  \n", want: "test"},
		{name: "empty input is skipped", input: "\nanswer\n", want: "answer"},
		{name: "empty allowed", input: "\n", allowEmpty: true, want: ""},
		{name: "eof cancels", input: "", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out bytes.Buffer
			p, err := newPrompter(&out, mockInput(tt.input))
			require.NoError(t, err)
			defer p.Close()

			got, err := p.ask("Enter: ", tt.allowEmpty)
			if tt.wantErr {
				assert.ErrorIs(t, err, errCancelled)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestPromptMultilineEndsOnTwoEmptyLines(t *testing.T) {
	var out bytes.Buffer
	p, err := newPrompter(&out, mockInput("test\nnewline here\nand another;\n\n\n"))
	require.NoError(t, err)
	defer p.Close()

	got, err := p.askMultiline("Command: ", "more: ")
	require.NoError(t, err)
	assert.Equal(t, "test\nnewline here\nand another;", got)
}

func TestPromptMultilineSkipsLeadingEmptyLines(t *testing.T) {
	var out bytes.Buffer
	p, err := newPrompter(&out, mockInput("\n\nfirst\n\n\n"))
	require.NoError(t, err)
	defer p.Close()

	got, err := p.askMultiline("Command: ", "more: ")
	require.NoError(t, err)
	assert.Equal(t, "first", got)
}

func TestCreateSnippetFromArguments(t *testing.T) {
	o := testOptions(t)

	var out bytes.Buffer
	err := o.createSnippet(mockInput("a description\n"), &out, []string{"echo", "hello"})
	require.NoError(t, err)

	assert.Contains(t, out.String(), "Command> echo hello")

	list := readSnippets(t, o.config.General.SnippetFile)
	require.Len(t, list.Snippets, 1)
	assert.Equal(t, "echo hello", list.Snippets[0].Command)
	assert.Equal(t, "a description", list.Snippets[0].Description)
	assert.Equal(t, o.config.General.SnippetFile, list.Snippets[0].Filename)
}

func TestCreateSnippetPromptsForEverything(t *testing.T) {
	o := testOptions(t)
	o.new.askTags = true

	var out bytes.Buffer
	err := o.createSnippet(mockInput("echo hi\na description\none two\n"), &out, nil)
	require.NoError(t, err)

	list := readSnippets(t, o.config.General.SnippetFile)
	require.Len(t, list.Snippets, 1)
	assert.Equal(t, "echo hi", list.Snippets[0].Command)
	assert.Equal(t, "a description", list.Snippets[0].Description)
	assert.Equal(t, []string{"one", "two"}, list.Snippets[0].Tag)
}

func TestCreateSnippetMultiline(t *testing.T) {
	o := testOptions(t)
	o.new.multiLine = true

	var out bytes.Buffer
	err := o.createSnippet(mockInput("echo a\necho b\n\n\na description\n"), &out, nil)
	require.NoError(t, err)

	list := readSnippets(t, o.config.General.SnippetFile)
	require.Len(t, list.Snippets, 1)
	assert.Equal(t, "echo a\necho b", list.Snippets[0].Command)
}

func TestCreateSnippetRejectsDuplicateDescription(t *testing.T) {
	o := testOptions(t, snippet.SnippetInfo{Description: "taken", Command: "echo old"})

	var out bytes.Buffer
	err := o.createSnippet(mockInput("taken\n"), &out, []string{"echo", "new"})
	assert.ErrorContains(t, err, "already exists")

	list := readSnippets(t, o.config.General.SnippetFile)
	assert.Len(t, list.Snippets, 1, "nothing is written on a duplicate")
}

func TestCreateSnippetCancel(t *testing.T) {
	o := testOptions(t)

	var out bytes.Buffer
	err := o.createSnippet(mockInput(""), &out, nil)
	assert.ErrorIs(t, err, errCancelled)
}

func TestCreateSnippetExpandsTildeInTheMainFile(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)

	dir := filepath.Join(home, ".config", "pet")
	require.NoError(t, os.MkdirAll(dir, 0o700))
	file := filepath.Join(dir, "snippet.toml")
	require.NoError(t, os.WriteFile(file, nil, 0o600))

	o := &options{
		config: &config.Config{General: config.General{
			SnippetFile: "~/.config/pet/snippet.toml",
		}},
		search: searchFlags{delimiter: defaultDelimiter},
	}

	var out bytes.Buffer
	require.NoError(t, o.createSnippet(mockInput("a description\n"), &out, []string{"echo", "hi"}))

	list := readSnippets(t, file)
	require.Len(t, list.Snippets, 1)
	assert.Equal(t, "echo hi", list.Snippets[0].Command)
}

func TestCreateSnippetWritesOnlyToTheMainFile(t *testing.T) {
	o := testOptions(t, snippet.SnippetInfo{Description: "existing", Command: "echo old"})

	dir := filepath.Join(t.TempDir(), "dir")
	require.NoError(t, os.Mkdir(dir, 0o755))
	dirFile := filepath.Join(dir, "extra.toml")
	require.NoError(t, snippet.Store{File: dirFile}.Save(&snippet.Snippets{Snippets: []snippet.SnippetInfo{
		{Description: "in a directory", Command: "echo dir"},
	}}))
	o.config.General.SnippetDirs = []string{dir}

	var out bytes.Buffer
	require.NoError(t, o.createSnippet(mockInput("a new one\n"), &out, []string{"echo", "new"}))

	main := readSnippets(t, o.config.General.SnippetFile)
	assert.Len(t, main.Snippets, 2, "the new snippet goes to the main file only")

	other := readSnippets(t, dirFile)
	require.Len(t, other.Snippets, 1)
	assert.Equal(t, "in a directory", other.Snippets[0].Description)
}

func TestLastSnippetLine(t *testing.T) {
	file := filepath.Join(t.TempDir(), "snippet.toml")
	require.NoError(t, os.WriteFile(file, []byte(strings.Join([]string{
		"[[Snippets]]",
		`  Description = "one"`,
		"",
		"[[Snippets]]",
		`  Description = "two"`,
		"",
	}, "\n")), 0o600))

	line, err := lastSnippetLine(file)
	require.NoError(t, err)
	assert.Equal(t, 4, line)
}

func TestLastSnippetLineEmptyFile(t *testing.T) {
	file := filepath.Join(t.TempDir(), "snippet.toml")
	require.NoError(t, os.WriteFile(file, nil, 0o600))

	line, err := lastSnippetLine(file)
	require.NoError(t, err)
	assert.Equal(t, 0, line)
}

func TestRunnerRejectsMissingEditor(t *testing.T) {
	o := testOptions(t)
	err := o.runner().edit("", o.config.General.SnippetFile, 0)
	assert.ErrorContains(t, err, "no editor configured")
}

func TestRunnerPrefixIsNotMutated(t *testing.T) {
	requirePOSIX(t)

	prefix := []string{"sh", "-c"}
	r := runner{prefix: prefix}

	var out bytes.Buffer
	require.NoError(t, r.run("echo hello", nil, &out))
	assert.Equal(t, "hello\n", out.String())
	assert.Equal(t, []string{"sh", "-c"}, prefix, "the config slice must not be appended to")
}

func TestAutoSyncIsSkippedByDefault(t *testing.T) {
	o := testOptions(t)
	assert.NoError(t, o.autoSync())
}

func TestAutoSyncNeedsCredentials(t *testing.T) {
	o := testOptions(t)
	o.config.Gist.AutoSync = true

	assert.ErrorIs(t, o.autoSync(), petSync.ErrNoToken)
}

func TestAutoSyncReadsTheBackendSetting(t *testing.T) {
	tests := []struct {
		name    string
		backend string
		enable  func(*options)
	}{
		{"gist", "gist", func(o *options) { o.config.Gist.AutoSync = true }},
		{"gitlab", "gitlab", func(o *options) { o.config.GitLab.AutoSync = true }},
		{"ghe", "ghe", func(o *options) { o.config.GHEGist.AutoSync = true }},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			o := testOptions(t)
			o.config.General.Backend = tt.backend
			tt.enable(o)

			assert.ErrorIs(t, o.autoSync(), petSync.ErrNoToken)
		})
	}
}

func TestAutoSyncIgnoresAnotherBackendsSetting(t *testing.T) {
	o := testOptions(t)
	o.config.General.Backend = "gitlab"
	o.config.Gist.AutoSync = true

	assert.NoError(t, o.autoSync())
}

func TestCreateSnippetConfirms(t *testing.T) {
	o := testOptions(t)

	var out bytes.Buffer
	require.NoError(t, o.createSnippet(mockInput("a description\n"), &out, []string{"echo", "hi"}))
	assert.Contains(t, out.String(), "Added: a description")
}

func TestDropEmptySnippets(t *testing.T) {
	o := testOptions(t,
		snippet.SnippetInfo{Description: "keep me", Command: "echo hi"},
		snippet.SnippetInfo{},
		snippet.SnippetInfo{Command: "echo only a command"},
	)

	require.NoError(t, o.dropEmptySnippets(o.config.General.SnippetFile))

	list := readSnippets(t, o.config.General.SnippetFile)
	require.Len(t, list.Snippets, 2)
	assert.Equal(t, "keep me", list.Snippets[0].Description)
	assert.Equal(t, "echo only a command", list.Snippets[1].Command)
}

func TestDropEmptySnippetsRemovesTheLastSnippet(t *testing.T) {
	o := testOptions(t, snippet.SnippetInfo{})

	require.NoError(t, o.dropEmptySnippets(o.config.General.SnippetFile))

	data, err := os.ReadFile(o.config.General.SnippetFile)
	require.NoError(t, err)
	assert.Empty(t, data)
}

func TestDropEmptySnippetsLeavesAFullFileAlone(t *testing.T) {
	o := testOptions(t, snippet.SnippetInfo{Description: "keep me", Command: "echo hi"})
	file := o.config.General.SnippetFile

	require.NoError(t, o.dropEmptySnippets(o.config.General.SnippetFile))

	before, err := os.ReadFile(file)
	require.NoError(t, err)
	require.NoError(t, o.dropEmptySnippets(o.config.General.SnippetFile))
	after, err := os.ReadFile(file)
	require.NoError(t, err)
	assert.Equal(t, string(before), string(after), "nothing is rewritten when there is nothing to drop")
}

func TestLastSnippetLineIgnoresCaseAndSpacing(t *testing.T) {
	file := filepath.Join(t.TempDir(), "snippet.toml")
	require.NoError(t, os.WriteFile(file, []byte(strings.Join([]string{
		"[[snippets]]",
		`  Description = "one"`,
		"",
		"  [[ Snippets ]]",
		`  Description = "two"`,
	}, "\n")), 0o600))

	line, err := lastSnippetLine(file)
	require.NoError(t, err)
	assert.Equal(t, 4, line)
}

func TestNewFromFlags(t *testing.T) {
	o := testOptions(t)
	o.new.description = "list files"
	o.new.tags = "shell, files"

	var out bytes.Buffer
	require.NoError(t, o.createSnippet(mockInput(""), &out, []string{"ls", "-la"}))
	assert.Contains(t, out.String(), "Added: list files")

	list := readSnippets(t, o.config.General.SnippetFile)
	require.Len(t, list.Snippets, 1)
	assert.Equal(t, "ls -la", list.Snippets[0].Command)
	assert.Equal(t, []string{"shell", "files"}, list.Snippets[0].Tag)
}

func TestNewFromFlagsNeedsACommand(t *testing.T) {
	o := testOptions(t)
	o.new.description = "nothing"

	err := o.createSnippet(mockInput(""), io.Discard, nil)
	assert.ErrorContains(t, err, "give the command after --description")
}

func TestNewFromFlagsRejectsTheEditor(t *testing.T) {
	o := testOptions(t)
	o.new.description = "x"
	o.new.useEditor = true

	err := o.createSnippet(mockInput(""), io.Discard, []string{"echo", "x"})
	assert.ErrorContains(t, err, "--editor and --description")
}

func TestNewFromFlagsRejectsADuplicateDescription(t *testing.T) {
	o := testOptions(t, snippet.SnippetInfo{Description: "one", Command: "cmd"})
	o.new.description = "one"

	err := o.createSnippet(mockInput(""), io.Discard, []string{"echo", "x"})
	assert.ErrorContains(t, err, `a snippet with the description "one" already exists`)
}

func TestNewStopsParsingFlagsAtTheCommand(t *testing.T) {
	o := &options{}
	cmd := newNewCmd(o)

	require.NoError(t, cmd.Flags().Parse([]string{
		"--description", "log", "git", "log", "--oneline",
	}))
	assert.Equal(t, "log", o.new.description)
	assert.Equal(t, []string{"git", "log", "--oneline"}, cmd.Flags().Args(),
		"the command keeps its own flags")
}

// fillWindow replaces the new-snippet form, which needs a terminal.
func fillWindow(o *options, fill fieldFiller) {
	o.fillForm = fill
}

func TestNewAsksInTheWindow(t *testing.T) {
	o := testOptions(t)
	o.new.askTags = true

	var content dialog.Content
	var fields []dialog.Field
	fillWindow(o, func(c dialog.Content, f []dialog.Field, _ func([]string) error, _ io.Reader, _ io.Writer) ([]string, error) {
		content, fields = c, f
		return []string{"ls -la", "list files", "shell files", fields[len(fields)-1].Value}, nil
	})

	var out bytes.Buffer
	require.NoError(t, o.createSnippet(mockInput(""), &out, nil))

	list := readSnippets(t, o.config.General.SnippetFile)
	require.Len(t, list.Snippets, 1)
	assert.Equal(t, "ls -la", list.Snippets[0].Command)
	assert.Equal(t, "list files", list.Snippets[0].Description)
	assert.Equal(t, []string{"shell", "files"}, list.Snippets[0].Tag)

	assert.Equal(t, "New snippet", content.Description)
	assert.Equal(t, "create", content.EnterHint)
	assert.Empty(t, content.Command, "there is no command to preview yet")
	require.Len(t, fields, 4)
	assert.True(t, fields[0].Required, "the command is required")
	assert.True(t, fields[1].Required, "the description is required")
	assert.False(t, fields[2].Required, "the tags are optional")
	assert.Equal(t, "File", fields[3].Label)
	assert.Equal(t, o.config.General.SnippetFile, fields[3].Value, "the file is prefilled")
	assert.NotNil(t, fields[2].Complete, "the tag field completes existing tags")
	assert.NotNil(t, fields[3].Complete, "the file field completes paths")
}

func TestNewWindowPreviewsTheCommandFromTheArguments(t *testing.T) {
	o := testOptions(t)

	fillWindow(o, func(content dialog.Content, fields []dialog.Field, _ func([]string) error, _ io.Reader, _ io.Writer) ([]string, error) {
		assert.Equal(t, "git log --oneline", content.Command)

		require.Len(t, fields, 2, "only the description and file are asked for")
		assert.Equal(t, "Description", fields[0].Label)
		assert.Equal(t, "File", fields[1].Label)
		return []string{"recent commits", fields[1].Value}, nil
	})

	require.NoError(t, o.createSnippet(mockInput(""), io.Discard,
		[]string{"git", "log", "--oneline"}))

	list := readSnippets(t, o.config.General.SnippetFile)
	require.Len(t, list.Snippets, 1)
	assert.Equal(t, "git log --oneline", list.Snippets[0].Command)
	assert.Equal(t, "recent commits", list.Snippets[0].Description)
}

func TestNewWindowCancelAddsNothing(t *testing.T) {
	o := testOptions(t)
	fillWindow(o, func(dialog.Content, []dialog.Field, func([]string) error, io.Reader, io.Writer) ([]string, error) {
		return nil, dialog.ErrCanceled
	})

	err := o.createSnippet(mockInput(""), io.Discard, nil)
	assert.ErrorIs(t, err, errCancelled)

	list := readSnippets(t, o.config.General.SnippetFile)
	assert.Empty(t, list.Snippets)
}

func TestNewFallsBackToPromptsWithoutATerminal(t *testing.T) {
	o := testOptions(t)
	assert.False(t, o.canFillInAWindow(mockInput(""), &bytes.Buffer{}),
		"a pipe cannot drive the window")

	o.new.multiLine = true
	fillWindow(o, func(dialog.Content, []dialog.Field, func([]string) error, io.Reader, io.Writer) ([]string, error) {
		t.Fatal("--multiline keeps the plain prompts")
		return nil, nil
	})
	require.NoError(t, o.createSnippet(mockInput("echo one\n\n\ndescription\n"), io.Discard, nil))
}

func TestNewRejectsADescriptionThatExistsInADirectory(t *testing.T) {
	o := testOptions(t)

	dir := t.TempDir()
	require.NoError(t, snippet.Store{File: filepath.Join(dir, "extra.toml")}.Save(&snippet.Snippets{
		Snippets: []snippet.SnippetInfo{{Description: "in a directory", Command: "echo dir"}},
	}))
	o.config.General.SnippetDirs = []string{dir}
	o.new.description = "in a directory"

	err := o.createSnippet(mockInput(""), io.Discard, []string{"echo", "dup"})
	assert.ErrorContains(t, err, `a snippet with the description "in a directory" already exists`)

	list := readSnippets(t, o.config.General.SnippetFile)
	assert.Empty(t, list.Snippets, "nothing is written")
}

func TestNewTagFlags(t *testing.T) {
	o := &options{}
	cmd := newNewCmd(o)

	require.NoError(t, cmd.Flags().Parse([]string{"--ask-tag"}))
	assert.True(t, o.new.askTags)

	o = &options{}
	cmd = newNewCmd(o)
	require.NoError(t, cmd.Flags().Parse([]string{"--tag"}))
	assert.True(t, o.new.askTags, "--tag is still accepted")

	o = &options{}
	cmd = newNewCmd(o)
	require.NoError(t, cmd.Flags().Parse([]string{"--tags", "a,b"}))
	assert.Equal(t, "a,b", o.new.tags)
	assert.False(t, o.new.askTags, "--tags sets the values instead")
}

func TestNewWindowValidatorRejectsADuplicate(t *testing.T) {
	o := testOptions(t, snippet.SnippetInfo{Description: "taken", Command: "cmd"})

	fillWindow(o, func(_ dialog.Content, fields []dialog.Field, validate func([]string) error,
		_ io.Reader, _ io.Writer,
	) ([]string, error) {
		require.NotNil(t, validate)
		file := fields[len(fields)-1].Value
		assert.ErrorContains(t, validate([]string{"taken", file}), "already exists")
		return []string{"free", file}, nil
	})

	require.NoError(t, o.createSnippet(mockInput(""), io.Discard, []string{"echo", "x"}))

	list := readSnippets(t, o.config.General.SnippetFile)
	require.Len(t, list.Snippets, 2)
	assert.Equal(t, "free", list.Snippets[1].Description)
}

func TestSnippetHeaderLine(t *testing.T) {
	file := filepath.Join(t.TempDir(), "snippet.toml")
	require.NoError(t, os.WriteFile(file, []byte(strings.Join([]string{
		"[[Snippets]]",
		`  Description = "one"`,
		"",
		"[[Snippets]]",
		`  Description = "two"`,
		"",
		"[[Snippets]]",
		`  Description = "three"`,
	}, "\n")), 0o600))

	for index, want := range []int{1, 4, 7} {
		line, err := snippetHeaderLine(file, index)
		require.NoError(t, err)
		assert.Equal(t, want, line)
	}

	line, err := snippetHeaderLine(file, 3)
	require.NoError(t, err)
	assert.Equal(t, 0, line, "a missing block opens the top of the file")
}

func TestSnippetBlockLine(t *testing.T) {
	list := &snippet.Snippets{Snippets: []snippet.SnippetInfo{
		{Filename: "/a.toml", Description: "one", Command: "cmd"},
		{Filename: "/b.toml", Description: "other file", Command: "cmd"},
		{Filename: "/a.toml", Description: "two", Command: "cmd"},
		{Filename: "/a.toml", Description: "three", Command: "cmd"},
	}}

	assert.Equal(t, 0, snippetBlockLine(list, list.Snippets[0]))
	assert.Equal(t, 0, snippetBlockLine(list, list.Snippets[1]), "each file counts its own blocks")
	assert.Equal(t, 1, snippetBlockLine(list, list.Snippets[2]))
	assert.Equal(t, 2, snippetBlockLine(list, list.Snippets[3]))
}

func TestNewWritesToTheFileFlag(t *testing.T) {
	o := testOptions(t)
	target := filepath.Join(t.TempDir(), "work.toml")
	o.new.description = "work snippet"
	o.new.file = target

	require.NoError(t, o.createSnippet(mockInput(""), io.Discard, []string{"echo", "work"}))

	list := readSnippets(t, target)
	require.Len(t, list.Snippets, 1)
	assert.Equal(t, "work snippet", list.Snippets[0].Description)

	main := readSnippets(t, o.config.General.SnippetFile)
	assert.Empty(t, main.Snippets, "the configured file is left alone")
}

func TestNewWindowCanChooseTheFile(t *testing.T) {
	o := testOptions(t)
	target := filepath.Join(t.TempDir(), "other.toml")

	fillWindow(o, func(_ dialog.Content, fields []dialog.Field, _ func([]string) error,
		_ io.Reader, _ io.Writer,
	) ([]string, error) {
		require.Len(t, fields, 3)
		return []string{"echo hi", "from the window", target}, nil
	})

	require.NoError(t, o.createSnippet(mockInput(""), io.Discard, nil))

	list := readSnippets(t, target)
	require.Len(t, list.Snippets, 1)
	assert.Equal(t, "from the window", list.Snippets[0].Description)
}

func TestNewKeepsTheSnippetsInTheTarget(t *testing.T) {
	o := testOptions(t)
	target := filepath.Join(t.TempDir(), "work.toml")
	require.NoError(t, snippet.Store{File: target}.Save(&snippet.Snippets{
		Snippets: []snippet.SnippetInfo{{Description: "existing", Command: "echo old"}},
	}))
	o.new.description = "added"
	o.new.file = target

	require.NoError(t, o.createSnippet(mockInput(""), io.Discard, []string{"echo", "new"}))

	list := readSnippets(t, target)
	require.Len(t, list.Snippets, 2)
	assert.Equal(t, "existing", list.Snippets[0].Description)
	assert.Equal(t, "added", list.Snippets[1].Description)
}

func TestNewRejectsADuplicateInTheTarget(t *testing.T) {
	o := testOptions(t)
	target := filepath.Join(t.TempDir(), "work.toml")
	require.NoError(t, snippet.Store{File: target}.Save(&snippet.Snippets{
		Snippets: []snippet.SnippetInfo{{Description: "taken", Command: "echo old"}},
	}))
	o.new.description = "taken"
	o.new.file = target

	err := o.createSnippet(mockInput(""), io.Discard, []string{"echo", "new"})
	assert.ErrorContains(t, err, `a snippet with the description "taken" already exists`)
}

func TestNewNotesAFileThatPetDoesNotRead(t *testing.T) {
	o := testOptions(t)
	o.new.description = "elsewhere"
	o.new.file = filepath.Join(t.TempDir(), "elsewhere.toml")

	var out bytes.Buffer
	require.NoError(t, o.createSnippet(mockInput(""), &out, []string{"echo", "x"}))
	assert.Contains(t, out.String(), "not in snippetfile or snippetdirs")
}

func TestNewPromptsUseTheFileFlag(t *testing.T) {
	o := testOptions(t)
	target := filepath.Join(t.TempDir(), "prompted.toml")
	o.new.file = target
	o.new.multiLine = true

	require.NoError(t, o.createSnippet(
		mockInput("echo one\n\n\ndescription\n"), io.Discard, nil))

	list := readSnippets(t, target)
	require.Len(t, list.Snippets, 1)
	assert.Equal(t, "description", list.Snippets[0].Description)
}

func TestNewWindowValidatorChecksTheFile(t *testing.T) {
	o := testOptions(t)
	missing := filepath.Join(t.TempDir(), "missing", "work.toml")

	fillWindow(o, func(_ dialog.Content, _ []dialog.Field, validate func([]string) error,
		_ io.Reader, _ io.Writer,
	) ([]string, error) {
		require.NotNil(t, validate)
		err := validate([]string{"echo hi", "desc", missing})
		assert.ErrorContains(t, err, "cannot write")
		return nil, err
	})

	require.ErrorContains(t,
		o.createSnippet(mockInput(""), io.Discard, nil), "cannot write")
}

func TestNewEditorWritesToTheFileFlag(t *testing.T) {
	requirePOSIX(t)
	t.Setenv("EDITOR", "sh -c 'exit 0' --")

	o := testOptions(t)
	target := filepath.Join(t.TempDir(), "edited.toml")
	o.new.file = target
	o.new.useEditor = true

	require.NoError(t, o.createSnippet(mockInput(""), io.Discard, nil))

	data, err := os.ReadFile(target)
	require.NoError(t, err)
	assert.Empty(t, data, "the placeholder is removed again")
}
