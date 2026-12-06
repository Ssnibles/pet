package cmd

import (
	"bytes"
	"testing"

	"github.com/knqyf263/pet/snippet"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestExecRunsTheSelectedCommand(t *testing.T) {
	requirePOSIX(t)
	o := testOptions(t, "head -n 1",
		snippet.SnippetInfo{Description: "one", Command: "echo one"},
		snippet.SnippetInfo{Description: "two", Command: "echo two"},
	)

	var out bytes.Buffer
	require.NoError(t, o.exec(mockInput(""), &out))
	assert.Contains(t, out.String(), "> echo one")
	assert.Contains(t, out.String(), "one")
}

func TestExecJoinsSeveralCommandsWithTheDelimiter(t *testing.T) {
	requirePOSIX(t)
	o := testOptions(t, "cat",
		snippet.SnippetInfo{Description: "one", Command: "echo one"},
		snippet.SnippetInfo{Description: "two", Command: "echo two"},
	)

	var out bytes.Buffer
	require.NoError(t, o.exec(mockInput(""), &out))
	assert.Contains(t, out.String(), "> echo one; echo two")
}

func TestExecSilentHidesTheCommand(t *testing.T) {
	requirePOSIX(t)
	o := testOptions(t, "head -n 1", snippet.SnippetInfo{Description: "one", Command: "echo one"})
	o.flags.silent = true

	var out bytes.Buffer
	require.NoError(t, o.exec(mockInput(""), &out))
	assert.Equal(t, "one\n", out.String())
}

func TestExecWithoutSelectionDoesNothing(t *testing.T) {
	requirePOSIX(t)
	o := testOptions(t, "false", snippet.SnippetInfo{Description: "one", Command: "echo one"})

	var out bytes.Buffer
	require.NoError(t, o.exec(mockInput(""), &out))
	assert.Empty(t, out.String(), "a cancelled picker prints nothing")
}

func TestExecReportsTheSelectCommandFailure(t *testing.T) {
	requirePOSIX(t)
	o := testOptions(t, "exit 3", snippet.SnippetInfo{Description: "one", Command: "echo one"})

	var out bytes.Buffer
	assert.ErrorContains(t, o.exec(mockInput(""), &out), "run")
}

func TestSearchInsertsTheCommandWithRaw(t *testing.T) {
	requirePOSIX(t)
	o := testOptions(t, "head -n 1", snippet.SnippetInfo{Description: "one", Command: "echo one"})
	o.flags.raw = true

	var out bytes.Buffer
	require.NoError(t, o.runSearch(&out))
	assert.Equal(t, "echo one", out.String(), "raw prints the command and runs nothing")
}

func TestSearchRunsTheCommandWithoutRaw(t *testing.T) {
	requirePOSIX(t)
	o := testOptions(t, "head -n 1", snippet.SnippetInfo{Description: "one", Command: "echo one"})

	var out bytes.Buffer
	require.NoError(t, o.runSearch(&out))
	assert.Contains(t, out.String(), "> echo one")
	assert.Contains(t, out.String(), "\none\n", "the command ran")
}

func TestClipWithoutSelectionLeavesTheClipboardAlone(t *testing.T) {
	requirePOSIX(t)
	o := testOptions(t, "false", snippet.SnippetInfo{Description: "one", Command: "echo one"})

	// Picking nothing must return before clipboard.WriteAll(""), which would
	// empty the clipboard.
	require.NoError(t, o.runClip())
}
