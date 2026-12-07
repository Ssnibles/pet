package cmd

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/knqyf263/pet/snippet"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRmRemovesTheSelectedSnippet(t *testing.T) {
	o := testOptions(t, printSnippets()...)

	var out bytes.Buffer
	require.NoError(t, o.runRm(strings.NewReader("y\n"), &out))

	assert.Contains(t, out.String(), "Removed: git status")

	left := readSnippets(t, o.config.General.SnippetFile)
	require.Len(t, left.Snippets, 2)
	assert.Equal(t, "git log", left.Snippets[0].Description)
}

func TestRmKeepsTheOtherSnippetsFilesUntouched(t *testing.T) {
	o := testOptions(t, snippet.SnippetInfo{Description: "main", Command: "echo main"})

	dir := t.TempDir()
	dirFile := filepath.Join(dir, "extra.toml")
	require.NoError(t, snippet.Store{File: dirFile}.Save(&snippet.Snippets{Snippets: []snippet.SnippetInfo{
		{Description: "in a directory", Command: "echo dir"},
		{Description: "also in a directory", Command: "echo dir2"},
	}}))
	o.config.General.SnippetDirs = []string{dir}

	// The picker chooses the first snippet of the whole list, which is the
	// main one here.
	require.NoError(t, o.runRm(strings.NewReader("y\n"), &bytes.Buffer{}))

	left := readSnippets(t, o.config.General.SnippetFile)
	assert.Empty(t, left.Snippets)

	dirLeft := readSnippets(t, dirFile)
	assert.Len(t, dirLeft.Snippets, 2, "the directory file keeps its snippets")
}

func TestRmCancelIsNotAnError(t *testing.T) {
	o := testOptionsWith(t, selectNone, snippet.SnippetInfo{Description: "one", Command: "cmd"})

	var out bytes.Buffer
	require.NoError(t, o.runRm(strings.NewReader("y\n"), &out))
	assert.Empty(t, out.String())

	left := readSnippets(t, o.config.General.SnippetFile)
	assert.Len(t, left.Snippets, 1)
}

func TestRmRemovesFromTheFileTheSnippetCameFrom(t *testing.T) {
	dir := t.TempDir()
	dirFile := filepath.Join(dir, "extra.toml")
	require.NoError(t, snippet.Store{File: dirFile}.Save(&snippet.Snippets{Snippets: []snippet.SnippetInfo{
		{Description: "in a directory", Command: "echo dir"},
	}}))

	o := testOptionsWith(t, selectAll, snippet.SnippetInfo{Description: "main", Command: "echo main"})
	o.config.General.SnippetDirs = []string{dir}
	o.rm.tag = ""

	var out bytes.Buffer
	require.NoError(t, o.runRm(strings.NewReader("y\n"), &out))
	assert.Contains(t, out.String(), "Removed: main")
	assert.Contains(t, out.String(), "Removed: in a directory")

	dirLeft := readSnippets(t, dirFile)
	assert.Empty(t, dirLeft.Snippets, "the directory file is rewritten without the snippet")

	data, err := os.ReadFile(dirFile)
	require.NoError(t, err)
	assert.Empty(t, data, "an emptied file is left empty")
}

func TestRmAsksBeforeDeleting(t *testing.T) {
	o := testOptions(t, snippet.SnippetInfo{Description: "one", Command: "cmd"})

	var out bytes.Buffer
	require.NoError(t, o.runRm(strings.NewReader("n\n"), &out))

	assert.Contains(t, out.String(), "Remove 1 snippet(s)? [y/N]")
	assert.Contains(t, out.String(), "Nothing removed")

	left := readSnippets(t, o.config.General.SnippetFile)
	assert.Len(t, left.Snippets, 1, "the snippet is kept")
}

func TestRmForceSkipsTheQuestion(t *testing.T) {
	o := testOptions(t, snippet.SnippetInfo{Description: "one", Command: "cmd"})
	o.rm.force = true

	var out bytes.Buffer
	require.NoError(t, o.runRm(strings.NewReader(""), &out))

	assert.NotContains(t, out.String(), "[y/N]")
	assert.Contains(t, out.String(), "Removed: one")

	left := readSnippets(t, o.config.General.SnippetFile)
	assert.Empty(t, left.Snippets)
}

func TestRmForgetsTheUsageCount(t *testing.T) {
	o := testOptions(t, snippet.SnippetInfo{Description: "one", Command: "cmd"})
	usagePath := filepath.Join(filepath.Dir(o.configFile), "usage.toml")
	require.NoError(t, snippet.LoadUsage(usagePath).Record([]string{"one"}))

	require.NoError(t, o.runRm(strings.NewReader("y\n"), &bytes.Buffer{}))

	assert.Zero(t, snippet.LoadUsage(usagePath).Counts()["one"])
}
