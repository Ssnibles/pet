package cmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/knqyf263/pet/config"
	"github.com/knqyf263/pet/snippet"
	"github.com/stretchr/testify/require"
)

// MockReadCloser feeds a string to the prompts.
type MockReadCloser struct {
	*strings.Reader
}

func (m *MockReadCloser) Close() error { return nil }

func mockInput(s string) *MockReadCloser {
	return &MockReadCloser{strings.NewReader(s)}
}

// testOptions returns options backed by a temporary snippet file and the
// given select command.
func testOptions(t *testing.T, selectCmd string, snippets ...snippet.SnippetInfo) *options {
	t.Helper()

	dir := t.TempDir()
	file := filepath.Join(dir, "snippet.toml")
	require.NoError(t, os.WriteFile(file, nil, 0o600))
	if len(snippets) > 0 {
		require.NoError(t, (&snippet.Snippets{Snippets: snippets}).Save(file))
	}

	return &options{
		configFile: filepath.Join(dir, "config.toml"),
		config: &config.Config{General: config.General{
			SnippetFile: file,
			SelectCmd:   selectCmd,
		}},
		flags: flags{delimiter: "; "},
	}
}

func readSnippets(t *testing.T, file string) *snippet.Snippets {
	t.Helper()
	list, err := snippet.Store{File: file}.Load(false)
	require.NoError(t, err)
	return list
}

func fileExists(t *testing.T, file string) bool {
	t.Helper()
	_, err := os.Stat(file)
	return err == nil
}
