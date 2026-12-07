package cmd

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/knqyf263/pet/snippet"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTagsCountsAndOrders(t *testing.T) {
	o := testOptions(t,
		snippet.SnippetInfo{Description: "one", Command: "cmd", Tag: []string{"git", "network"}},
		snippet.SnippetInfo{Description: "two", Command: "cmd", Tag: []string{"git"}},
		snippet.SnippetInfo{Description: "three", Command: "cmd", Tag: []string{"git"}},
		snippet.SnippetInfo{Description: "four", Command: "cmd", Tag: []string{"docker"}},
	)

	var out bytes.Buffer
	require.NoError(t, o.runTags(&out))

	assert.Equal(t, "git      3\ndocker   1\nnetwork  1\n", out.String(),
		"most used first, then alphabetically")
}

func TestTagsWithoutTagsPrintsNothing(t *testing.T) {
	o := testOptions(t, snippet.SnippetInfo{Description: "one", Command: "cmd"})

	var out bytes.Buffer
	require.NoError(t, o.runTags(&out))
	assert.Empty(t, out.String())
}

func TestTagsJSONOutput(t *testing.T) {
	o := testOptions(t,
		snippet.SnippetInfo{Description: "one", Command: "cmd", Tag: []string{"git"}},
		snippet.SnippetInfo{Description: "two", Command: "cmd", Tag: []string{"git", "k8s"}},
	)
	o.tags.format = "json"

	var out bytes.Buffer
	require.NoError(t, o.runTags(&out))

	var got []tagCount
	require.NoError(t, json.Unmarshal(out.Bytes(), &got))
	assert.Equal(t, []tagCount{{Tag: "git", Count: 2}, {Tag: "k8s", Count: 1}}, got)
}

func TestTagsRejectsAnUnknownFormat(t *testing.T) {
	o := testOptions(t, snippet.SnippetInfo{Description: "one", Command: "cmd", Tag: []string{"git"}})
	o.tags.format = "yaml"

	assert.ErrorContains(t, o.runTags(&bytes.Buffer{}), `unknown format "yaml"`)
}
