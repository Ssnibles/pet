package cmd

import (
	"bytes"
	"path/filepath"
	"testing"

	"github.com/knqyf263/pet/snippet"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMvRenamesTheDescription(t *testing.T) {
	o := testOptions(t,
		snippet.SnippetInfo{Description: "old name", Command: "echo one"},
		snippet.SnippetInfo{Description: "other", Command: "echo two"},
	)

	var out bytes.Buffer
	require.NoError(t, o.runMv("old name", "new name", &out))
	assert.Contains(t, out.String(), "Renamed: old name -> new name")

	list := readSnippets(t, o.config.General.SnippetFile)
	require.Len(t, list.Snippets, 2)
	assert.Equal(t, "new name", list.Snippets[0].Description)
	assert.Equal(t, "echo one", list.Snippets[0].Command)
}

func TestMvReportsAnUnknownDescription(t *testing.T) {
	o := testOptions(t, snippet.SnippetInfo{Description: "one", Command: "cmd"})

	assert.ErrorContains(t, o.runMv("missing", "new", &bytes.Buffer{}),
		`no snippet is called "missing"`)
}

func TestMvRejectsADescriptionInUse(t *testing.T) {
	o := testOptions(t,
		snippet.SnippetInfo{Description: "one", Command: "cmd"},
		snippet.SnippetInfo{Description: "two", Command: "cmd"},
	)

	assert.ErrorContains(t, o.runMv("one", "two", &bytes.Buffer{}),
		`a snippet with the description "two" already exists`)
}

func TestMvRejectsDuplicates(t *testing.T) {
	o := testOptions(t,
		snippet.SnippetInfo{Description: "same", Command: "cmd1"},
		snippet.SnippetInfo{Description: "same", Command: "cmd2"},
	)

	assert.ErrorContains(t, o.runMv("same", "other", &bytes.Buffer{}), "2 snippets are called")
}

func TestMvRenamesInTheFileTheSnippetCameFrom(t *testing.T) {
	dir := t.TempDir()
	dirFile := filepath.Join(dir, "extra.toml")
	require.NoError(t, snippet.Store{File: dirFile}.Save(&snippet.Snippets{
		Snippets: []snippet.SnippetInfo{{Description: "in a directory", Command: "echo dir"}},
	}))

	o := testOptions(t, snippet.SnippetInfo{Description: "main", Command: "echo main"})
	o.config.General.SnippetDirs = []string{dir}

	require.NoError(t, o.runMv("in a directory", "renamed", &bytes.Buffer{}))

	list := readSnippets(t, dirFile)
	require.Len(t, list.Snippets, 1)
	assert.Equal(t, "renamed", list.Snippets[0].Description)
}
