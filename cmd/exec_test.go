package cmd

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"

	snippetpicker "github.com/knqyf263/pet/picker"
	"github.com/knqyf263/pet/snippet"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestExecRunsTheSelectedCommand(t *testing.T) {
	requirePOSIX(t)
	o := testOptions(t,
		snippet.SnippetInfo{Description: "one", Command: "echo one"},
		snippet.SnippetInfo{Description: "two", Command: "echo two"},
	)

	var out bytes.Buffer
	require.NoError(t, o.exec(&out))
	assert.Contains(t, out.String(), "> echo one")
	assert.Contains(t, out.String(), "one")
}

func TestExecJoinsSeveralCommandsWithTheDelimiter(t *testing.T) {
	requirePOSIX(t)
	o := testOptionsWith(t, selectAll,
		snippet.SnippetInfo{Description: "one", Command: "echo one"},
		snippet.SnippetInfo{Description: "two", Command: "echo two"},
	)

	var out bytes.Buffer
	require.NoError(t, o.exec(&out))
	assert.Contains(t, out.String(), "> echo one; echo two")
}

func TestExecSilentHidesTheCommand(t *testing.T) {
	requirePOSIX(t)
	o := testOptions(t, snippet.SnippetInfo{Description: "one", Command: "echo one"})
	o.flags.silent = true

	var out bytes.Buffer
	require.NoError(t, o.exec(&out))
	assert.Equal(t, "one\n", out.String())
}

func TestExecWithoutSelectionDoesNothing(t *testing.T) {
	requirePOSIX(t)
	o := testOptionsWith(t, selectNone, snippet.SnippetInfo{Description: "one", Command: "echo one"})

	var out bytes.Buffer
	require.NoError(t, o.exec(&out))
	assert.Empty(t, out.String(), "a cancelled picker prints nothing")
}

func TestExecReportsThePickerFailure(t *testing.T) {
	requirePOSIX(t)
	o := testOptionsWith(t, func([]snippet.SnippetInfo, snippetpicker.Options) (snippetpicker.Result, error) {
		return snippetpicker.Result{}, errors.New("picker failed")
	}, snippet.SnippetInfo{Description: "one", Command: "echo one"})

	var out bytes.Buffer
	assert.ErrorContains(t, o.exec(&out), "picker failed")
}

func TestSearchInsertsTheCommandWithRaw(t *testing.T) {
	requirePOSIX(t)
	o := testOptions(t, snippet.SnippetInfo{Description: "one", Command: "echo one"})
	o.flags.raw = true

	var out bytes.Buffer
	require.NoError(t, o.runSearch(&out))
	assert.Equal(t, "echo one", out.String(), "raw prints the command and runs nothing")
}

func TestSearchInsertsTheCommandOnAltEnter(t *testing.T) {
	requirePOSIX(t)
	o := testOptionsWith(t, func(list []snippet.SnippetInfo, _ snippetpicker.Options) (snippetpicker.Result, error) {
		return snippetpicker.Result{Snippets: list, Insert: true}, nil
	}, snippet.SnippetInfo{Description: "one", Command: "echo one"})

	var out bytes.Buffer
	require.NoError(t, o.runSearch(&out))
	assert.Equal(t, "echo one", out.String(), "alt+enter prints the command and runs nothing")
}

func TestSearchRunsWhenOutputIsCaptured(t *testing.T) {
	requirePOSIX(t)

	file := filepath.Join(t.TempDir(), "ran")
	o := testOptions(t,
		snippet.SnippetInfo{Description: "one", Command: "echo ran > " + file})

	var out bytes.Buffer
	require.NoError(t, o.runSearch(&out))
	assert.Empty(t, out.String(), "the command output does not replace the shell buffer")

	data, err := os.ReadFile(file)
	require.NoError(t, err)
	assert.Equal(t, "ran\n", string(data))
}

func TestClipWithoutSelectionLeavesTheClipboardAlone(t *testing.T) {
	requirePOSIX(t)
	o := testOptionsWith(t, selectNone, snippet.SnippetInfo{Description: "one", Command: "echo one"})

	// Picking nothing must return before clipboard.WriteAll(""), which would
	// empty the clipboard.
	require.NoError(t, o.runClip())
}
