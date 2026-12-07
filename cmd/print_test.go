package cmd

import (
	"bytes"
	"io"
	"testing"

	"github.com/knqyf263/pet/snippet"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func printSnippets() []snippet.SnippetInfo {
	return []snippet.SnippetInfo{
		{Description: "git status", Command: "git status --short", Tag: []string{"git"}},
		{Description: "git log", Command: "git log <branch=main>", Tag: []string{"git"}},
		{Description: "list files", Command: "ls -la"},
	}
}

func TestPrintFillsTheDefaults(t *testing.T) {
	o := testOptions(t, printSnippets()...)

	var out bytes.Buffer
	require.NoError(t, o.runPrint([]string{"log"}, &out))
	assert.Equal(t, "git log main\n", out.String())
}

func TestPrintKeepsPlaceholdersWithRaw(t *testing.T) {
	o := testOptions(t, printSnippets()...)
	o.print.raw = true

	var out bytes.Buffer
	require.NoError(t, o.runPrint([]string{"log"}, &out))
	assert.Equal(t, "git log <branch=main>\n", out.String())
}

func TestPrintRequiresAUniqueMatch(t *testing.T) {
	o := testOptions(t, printSnippets()...)

	err := o.runPrint([]string{"git"}, io.Discard)
	require.Error(t, err)
	assert.Contains(t, err.Error(), `"git status"`)
	assert.Contains(t, err.Error(), `"git log"`)
	assert.Contains(t, err.Error(), "--all")
}

func TestPrintAllPrintsEveryMatch(t *testing.T) {
	o := testOptions(t, printSnippets()...)
	o.print.all = true

	var out bytes.Buffer
	require.NoError(t, o.runPrint([]string{"git"}, &out))
	assert.Equal(t, "git status --short\ngit log main\n", out.String())
}

func TestPrintAllNeedsNoQuery(t *testing.T) {
	o := testOptions(t, printSnippets()...)
	o.print.all = true

	var out bytes.Buffer
	require.NoError(t, o.runPrint(nil, &out))
	assert.Equal(t, "git status --short\ngit log main\nls -la\n", out.String())
}

func TestPrintReportsNoMatch(t *testing.T) {
	o := testOptions(t, printSnippets()...)

	err := o.runPrint([]string{"nothing"}, io.Discard)
	assert.ErrorContains(t, err, `no snippets match "nothing"`)
}

func TestPrintNeedsAQueryOrAll(t *testing.T) {
	o := testOptions(t, printSnippets()...)

	err := o.runPrint(nil, io.Discard)
	assert.ErrorContains(t, err, "--all")
}

func TestPrintFiltersByTag(t *testing.T) {
	o := testOptions(t, printSnippets()...)
	o.print.tag = "git"

	var out bytes.Buffer
	require.NoError(t, o.runPrint([]string{"log"}, &out))
	assert.Equal(t, "git log main\n", out.String())

	require.ErrorContains(t, o.runPrint([]string{"la"}, io.Discard), "no snippets match",
		"the untagged snippet is filtered out")
}

func TestPrintMatchesCommandTextIgnoringCase(t *testing.T) {
	o := testOptions(t, printSnippets()...)

	var out bytes.Buffer
	require.NoError(t, o.runPrint([]string{"--SHORT"}, &out))
	assert.Equal(t, "git status --short\n", out.String())
}
