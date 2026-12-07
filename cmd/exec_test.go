package cmd

import (
	"bytes"
	"errors"
	"io"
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
	require.NoError(t, o.runExec(&out))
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
	require.NoError(t, o.runExec(&out))
	assert.Contains(t, out.String(), "> echo one; echo two")
}

func TestExecSilentHidesTheCommand(t *testing.T) {
	requirePOSIX(t)
	o := testOptions(t, snippet.SnippetInfo{Description: "one", Command: "echo one"})
	o.exec.silent = true

	var out bytes.Buffer
	require.NoError(t, o.runExec(&out))
	assert.Equal(t, "one\n", out.String())
}

func TestExecWithoutSelectionDoesNothing(t *testing.T) {
	requirePOSIX(t)
	o := testOptionsWith(t, selectNone, snippet.SnippetInfo{Description: "one", Command: "echo one"})

	var out bytes.Buffer
	require.NoError(t, o.runExec(&out))
	assert.Empty(t, out.String(), "a cancelled picker prints nothing")
}

func TestExecReportsThePickerFailure(t *testing.T) {
	requirePOSIX(t)
	o := testOptionsWith(t, func([]snippet.SnippetInfo, snippetpicker.Options) (snippetpicker.Result, error) {
		return snippetpicker.Result{}, errors.New("picker failed")
	}, snippet.SnippetInfo{Description: "one", Command: "echo one"})

	var out bytes.Buffer
	assert.ErrorContains(t, o.runExec(&out), "picker failed")
}

func TestSearchInsertsTheCommandWithRaw(t *testing.T) {
	requirePOSIX(t)
	o := testOptions(t, snippet.SnippetInfo{Description: "one", Command: "echo one"})
	o.search.raw = true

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
	require.NoError(t, o.runClip(io.Discard))
}

func TestSearchJoinsWithItsOwnDelimiter(t *testing.T) {
	requirePOSIX(t)

	marker := filepath.Join(t.TempDir(), "marker")
	o := testOptionsWith(t, selectAll,
		snippet.SnippetInfo{Description: "one", Command: "false"},
		snippet.SnippetInfo{Description: "two", Command: "touch " + marker},
	)
	o.search.delimiter = " && "

	var status *ExitStatus
	require.ErrorAs(t, o.runSearch(io.Discard), &status)
	assert.Equal(t, 1, status.Code)

	_, err := os.Stat(marker)
	assert.True(t, os.IsNotExist(err), "after && the touch must not run")
}

func TestRunningASnippetRecordsItsUse(t *testing.T) {
	requirePOSIX(t)
	o := testOptionsWith(t, selectAll,
		snippet.SnippetInfo{Description: "one", Command: "true"},
		snippet.SnippetInfo{Description: "two", Command: "true"},
	)

	require.NoError(t, o.runExec(io.Discard))
	require.NoError(t, o.runExec(io.Discard))

	usage := snippet.LoadUsage(filepath.Join(filepath.Dir(o.configFile), "usage.toml"))
	assert.Equal(t, 2, usage.Counts()["one"])
	assert.Equal(t, 2, usage.Counts()["two"])
}

func TestInsertingASnippetDoesNotCountAsUse(t *testing.T) {
	requirePOSIX(t)
	o := testOptions(t, snippet.SnippetInfo{Description: "one", Command: "echo one"})
	o.search.raw = true

	require.NoError(t, o.runSearch(io.Discard))

	usage := snippet.LoadUsage(filepath.Join(filepath.Dir(o.configFile), "usage.toml"))
	assert.Empty(t, usage.Counts(), "printing the command is not running it")
}
