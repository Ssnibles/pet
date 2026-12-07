package cmd

import (
	"bytes"
	"encoding/json"
	"os"
	"testing"

	toml "github.com/pelletier/go-toml/v2"

	"github.com/knqyf263/pet/snippet"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestListJSONOutput(t *testing.T) {
	o := testOptions(t,
		snippet.SnippetInfo{Description: "one", Command: "echo one", Tag: []string{"a"}, Output: "out"},
		snippet.SnippetInfo{Description: "two", Command: "echo two"},
	)
	o.list.format = "json"

	var out bytes.Buffer
	require.NoError(t, o.runList(&out))

	var got []snippet.SnippetInfo
	require.NoError(t, json.Unmarshal(out.Bytes(), &got))
	require.Len(t, got, 2)
	assert.Equal(t, "one", got[0].Description)
	assert.Equal(t, "echo one", got[0].Command)
	assert.Equal(t, []string{"a"}, got[0].Tag)
	assert.Equal(t, "out", got[0].Output)
	assert.Equal(t, o.config.General.SnippetFile, got[0].Filename)
	assert.NotContains(t, out.String(), "SearchChars", "the match cache stays out of the output")
}

func TestListTOMLOutput(t *testing.T) {
	o := testOptions(t, snippet.SnippetInfo{Description: "one", Command: "echo one"})
	o.list.format = "toml"

	var out bytes.Buffer
	require.NoError(t, o.runList(&out))

	var got snippet.Snippets
	require.NoError(t, toml.Unmarshal(out.Bytes(), &got))
	require.Len(t, got.Snippets, 1)
	assert.Equal(t, "one", got.Snippets[0].Description)
}

func TestListRejectsAnUnknownFormat(t *testing.T) {
	o := testOptions(t, snippet.SnippetInfo{Description: "one", Command: "cmd"})
	o.list.format = "yaml"

	assert.ErrorContains(t, o.runList(&bytes.Buffer{}), `unknown format "yaml"`)
}

func TestListOnelineCannotBeCombinedWithAFormat(t *testing.T) {
	o := testOptions(t, snippet.SnippetInfo{Description: "one", Command: "cmd"})
	o.list.format = "json"
	o.list.oneLine = true

	assert.ErrorContains(t, o.runList(&bytes.Buffer{}), "--oneline")
}

func TestListTextStillWorks(t *testing.T) {
	o := testOptions(t, snippet.SnippetInfo{Description: "one", Command: "echo one"})

	var out bytes.Buffer
	require.NoError(t, o.runList(&out))
	assert.Contains(t, out.String(), "Description: one")
}

func TestListJSONOutputForNoSnippetsIsAnEmptyArray(t *testing.T) {
	o := testOptions(t)
	o.list.format = "json"

	var out bytes.Buffer
	require.NoError(t, o.runList(&out))

	var got []snippet.SnippetInfo
	require.NoError(t, json.Unmarshal(out.Bytes(), &got))
	assert.NotNil(t, got)
	assert.Empty(t, got)
	assert.Equal(t, "[]\n", out.String())
}

func TestListJSONOutputUsesAnEmptyListForAMissingTagKey(t *testing.T) {
	o := testOptions(t)
	require.NoError(t, os.WriteFile(o.config.General.SnippetFile, []byte(
		"[[Snippets]]\n  Description = \"one\"\n  Command = \"cmd\"\n"), 0o600))
	o.list.format = "json"

	var out bytes.Buffer
	require.NoError(t, o.runList(&out))

	assert.Contains(t, out.String(), `"tag": []`)
	assert.NotContains(t, out.String(), `"tag": null`)
}
