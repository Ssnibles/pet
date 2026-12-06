package cmd

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/knqyf263/pet/config"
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
				assert.ErrorIs(t, err, errCanceled)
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
	o := testOptions(t, "cat")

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
	o := testOptions(t, "cat")
	o.flags.askTags = true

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
	o := testOptions(t, "cat")
	o.flags.multiLine = true

	var out bytes.Buffer
	err := o.createSnippet(mockInput("echo a\necho b\n\n\na description\n"), &out, nil)
	require.NoError(t, err)

	list := readSnippets(t, o.config.General.SnippetFile)
	require.Len(t, list.Snippets, 1)
	assert.Equal(t, "echo a\necho b", list.Snippets[0].Command)
}

func TestCreateSnippetRejectsDuplicateDescription(t *testing.T) {
	o := testOptions(t, "cat", snippet.SnippetInfo{Description: "taken", Command: "echo old"})

	var out bytes.Buffer
	err := o.createSnippet(mockInput("taken\n"), &out, []string{"echo", "new"})
	assert.ErrorContains(t, err, "already exists")

	list := readSnippets(t, o.config.General.SnippetFile)
	assert.Len(t, list.Snippets, 1, "nothing is written on a duplicate")
}

func TestCreateSnippetCancel(t *testing.T) {
	o := testOptions(t, "cat")

	var out bytes.Buffer
	err := o.createSnippet(mockInput(""), &out, nil)
	assert.ErrorIs(t, err, errCanceled)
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
			SelectCmd:   "cat",
		}},
		flags: flags{delimiter: "; "},
	}

	var out bytes.Buffer
	require.NoError(t, o.createSnippet(mockInput("a description\n"), &out, []string{"echo", "hi"}))

	list := readSnippets(t, file)
	require.Len(t, list.Snippets, 1)
	assert.Equal(t, "echo hi", list.Snippets[0].Command)
}

func TestCreateSnippetWritesOnlyToTheMainFile(t *testing.T) {
	o := testOptions(t, "cat", snippet.SnippetInfo{Description: "existing", Command: "echo old"})

	dir := filepath.Join(t.TempDir(), "dir")
	require.NoError(t, os.Mkdir(dir, 0o755))
	dirFile := filepath.Join(dir, "extra.toml")
	require.NoError(t, (&snippet.Snippets{Snippets: []snippet.SnippetInfo{
		{Description: "in a directory", Command: "echo dir"},
	}}).Save(dirFile))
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
	o := testOptions(t, "cat")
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
	o := testOptions(t, "cat")
	assert.NoError(t, o.autoSync())
}

func TestAutoSyncNeedsCredentials(t *testing.T) {
	o := testOptions(t, "cat")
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
			o := testOptions(t, "cat")
			o.config.General.Backend = tt.backend
			tt.enable(o)

			assert.ErrorIs(t, o.autoSync(), petSync.ErrNoToken)
		})
	}
}

func TestAutoSyncIgnoresAnotherBackendsSetting(t *testing.T) {
	o := testOptions(t, "cat")
	o.config.General.Backend = "gitlab"
	o.config.Gist.AutoSync = true

	assert.NoError(t, o.autoSync())
}

func TestCreateSnippetConfirms(t *testing.T) {
	o := testOptions(t, "cat")

	var out bytes.Buffer
	require.NoError(t, o.createSnippet(mockInput("a description\n"), &out, []string{"echo", "hi"}))
	assert.Contains(t, out.String(), "Added: a description")
}

func TestDropEmptySnippets(t *testing.T) {
	o := testOptions(t, "cat",
		snippet.SnippetInfo{Description: "keep me", Command: "echo hi"},
		snippet.SnippetInfo{},
		snippet.SnippetInfo{Command: "echo only a command"},
	)

	require.NoError(t, o.dropEmptySnippets())

	list := readSnippets(t, o.config.General.SnippetFile)
	require.Len(t, list.Snippets, 2)
	assert.Equal(t, "keep me", list.Snippets[0].Description)
	assert.Equal(t, "echo only a command", list.Snippets[1].Command)
}

func TestDropEmptySnippetsRemovesTheLastSnippet(t *testing.T) {
	o := testOptions(t, "cat", snippet.SnippetInfo{})

	require.NoError(t, o.dropEmptySnippets())

	data, err := os.ReadFile(o.config.General.SnippetFile)
	require.NoError(t, err)
	assert.Empty(t, data)
}

func TestDropEmptySnippetsLeavesAFullFileAlone(t *testing.T) {
	o := testOptions(t, "cat", snippet.SnippetInfo{Description: "keep me", Command: "echo hi"})
	file := o.config.General.SnippetFile

	require.NoError(t, o.dropEmptySnippets())

	before, err := os.ReadFile(file)
	require.NoError(t, err)
	require.NoError(t, o.dropEmptySnippets())
	after, err := os.ReadFile(file)
	require.NoError(t, err)
	assert.Equal(t, string(before), string(after), "nothing is rewritten when there is nothing to drop")
}
