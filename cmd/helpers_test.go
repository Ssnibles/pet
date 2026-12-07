package cmd

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/knqyf263/pet/config"
	snippetpicker "github.com/knqyf263/pet/picker"
	"github.com/knqyf263/pet/snippet"
	"github.com/stretchr/testify/require"
)

// requirePOSIX skips a test that needs a POSIX shell.
func requirePOSIX(t *testing.T) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("the command used by this test needs a POSIX shell")
	}
}

// MockReadCloser feeds a string to the prompts.
type MockReadCloser struct {
	*strings.Reader
}

func (m *MockReadCloser) Close() error { return nil }

func mockInput(s string) *MockReadCloser {
	return &MockReadCloser{strings.NewReader(s)}
}

// selectFirst is the default stand-in for the picker: it chooses the first
// snippet.
func selectFirst(list []snippet.SnippetInfo, _ snippetpicker.Options) (snippetpicker.Result, error) {
	if len(list) == 0 {
		return snippetpicker.Result{}, nil
	}
	return snippetpicker.Result{Snippets: list[:1]}, nil
}

func selectAll(list []snippet.SnippetInfo, _ snippetpicker.Options) (snippetpicker.Result, error) {
	return snippetpicker.Result{Snippets: list}, nil
}

func selectNone(_ []snippet.SnippetInfo, _ snippetpicker.Options) (snippetpicker.Result, error) {
	return snippetpicker.Result{}, nil
}

// testOptions returns options backed by a temporary snippet file. The picker
// chooses the first snippet.
func testOptions(t *testing.T, snippets ...snippet.SnippetInfo) *options {
	t.Helper()
	return testOptionsWith(t, selectFirst, snippets...)
}

func testOptionsWith(t *testing.T, choose chooser, snippets ...snippet.SnippetInfo) *options {
	t.Helper()

	dir := t.TempDir()
	file := filepath.Join(dir, "snippet.toml")
	require.NoError(t, os.WriteFile(file, nil, 0o600))
	if len(snippets) > 0 {
		require.NoError(t, snippet.Store{File: file}.Save(&snippet.Snippets{Snippets: snippets}))
	}

	o := &options{
		configFile: filepath.Join(dir, "config.toml"),
		config: &config.Config{General: config.General{
			SnippetFile: file,
		}},
		choose: choose,
	}
	o.search.delimiter = defaultDelimiter
	o.clip.delimiter = defaultDelimiter
	o.exec.delimiter = defaultDelimiter
	return o
}

func readSnippets(t *testing.T, file string) *snippet.Snippets {
	t.Helper()
	list, err := snippet.Store{File: file}.Load(false)
	require.NoError(t, err)
	return list
}
