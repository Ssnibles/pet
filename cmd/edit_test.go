package cmd

import (
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/knqyf263/pet/dialog"
	"github.com/knqyf263/pet/snippet"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestEditUsesTheEnvironmentEditorWhenTheConfigHasNone(t *testing.T) {
	requirePOSIX(t)

	marker := filepath.Join(t.TempDir(), "opened")
	t.Setenv("EDITOR", "sh -c 'touch "+marker+"' --")

	o := testOptions(t, snippet.SnippetInfo{Description: "one", Command: "echo one"})
	require.NoError(t, o.runEdit())

	_, err := os.Stat(marker)
	require.NoError(t, err, "the editor from the environment is used")
}

func TestNewInEditorUsesTheEnvironmentEditorWhenTheConfigHasNone(t *testing.T) {
	requirePOSIX(t)

	marker := filepath.Join(t.TempDir(), "opened")
	t.Setenv("EDITOR", "sh -c 'touch "+marker+"' --")

	o := testOptions(t)
	o.new.useEditor = true

	require.NoError(t, o.createSnippet(mockInput(""), io.Discard, nil))

	_, err := os.Stat(marker)
	require.NoError(t, err, "the editor from the environment is used")
}

func TestNewEditorSkipsTheWindow(t *testing.T) {
	requirePOSIX(t)
	t.Setenv("EDITOR", "sh -c 'exit 0' --")

	o := testOptions(t)
	o.new.useEditor = true
	o.fillForm = func(dialog.Content, []dialog.Field, func([]string) error, io.Reader, io.Writer) ([]string, error) {
		t.Fatal("the window must not open for --editor")
		return nil, nil
	}

	require.NoError(t, o.createSnippet(mockInput(""), io.Discard, nil))
}

func TestEditSnippetsOpensTheChosenBlock(t *testing.T) {
	requirePOSIX(t)

	marker := filepath.Join(t.TempDir(), "args")
	t.Setenv("EDITOR", "sh -c 'echo \"$@\" > "+marker+"' --")

	o := testOptions(t,
		snippet.SnippetInfo{Description: "one", Command: "cmd1"},
		snippet.SnippetInfo{Description: "two", Command: "cmd2"},
		snippet.SnippetInfo{Description: "three", Command: "cmd3"},
	)

	list, err := o.store().Load(true)
	require.NoError(t, err)

	want, err := snippetHeaderLine(o.config.General.SnippetFile, 1)
	require.NoError(t, err)

	require.NoError(t, o.editSnippets(list, []snippet.SnippetInfo{list.Snippets[1]}))

	args, err := os.ReadFile(marker)
	require.NoError(t, err)
	assert.True(t, strings.HasPrefix(string(args), "+"+strconv.Itoa(want)+" "),
		"the editor opens at the second block, got %q", args)
}
