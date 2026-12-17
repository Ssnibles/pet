package cmd

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/knqyf263/pet/snippet"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func completionOutput(t *testing.T, configFile string, args ...string) string {
	t.Helper()

	var out bytes.Buffer
	cmd := NewRootCmd()
	cmd.SetOut(&out)
	cmd.SetErr(&bytes.Buffer{})
	cmd.SetArgs(append([]string{"--config", configFile, "__complete"}, args...))
	require.NoError(t, cmd.Execute())
	return out.String()
}

// completionLines strips the directive line from the __complete output.
func completionLines(out string) []string {
	lines := strings.Split(strings.TrimSpace(out), "\n")
	var values []string
	for _, line := range lines {
		if strings.HasPrefix(line, ":") || strings.HasPrefix(line, "Completion ended") {
			continue
		}
		values = append(values, line)
	}
	return values
}

func TestCompletionSuggestsSnippetValues(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "snippet.toml")
	require.NoError(t, snippet.Store{File: file}.Save(&snippet.Snippets{Snippets: []snippet.SnippetInfo{
		{Description: "Git: log", Command: "git log", Tag: []string{"git", "log"}},
		{Description: "Docker: ps", Command: "docker ps", Tag: []string{"docker", "log"}},
	}}))

	configFile := filepath.Join(dir, "config.toml")
	require.NoError(t, os.WriteFile(configFile,
		[]byte(fmt.Sprintf("[General]\nsnippetfile = %q\n", file)), 0o600))

	tests := []struct {
		name string
		args []string
		want []string
	}{
		{"print descriptions", []string{"print", ""}, []string{"Git: log\tgit log", "Docker: ps\tdocker ps"}},
		{"print after first word", []string{"print", "git", ""}, []string{"Git: log\tgit log"}},
		{"mv descriptions", []string{"mv", ""}, []string{"Git: log\tgit log", "Docker: ps\tdocker ps"}},
		{"mv second argument", []string{"mv", "Git: log", ""}, nil},
		{"tags", []string{"list", "--tag", ""}, []string{"docker", "git", "log"}},
		{"tags after comma", []string{"list", "--tag", "git,"}, []string{"git,docker", "git,log"}},
		{"list formats", []string{"list", "--format", ""}, []string{"text", "json", "toml"}},
		{"tags formats", []string{"tags", "--format", ""}, []string{"text", "json"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out := completionOutput(t, configFile, tt.args...)
			assert.Equal(t, tt.want, completionLines(out))
		})
	}
}

func TestCompletionIgnoresMissingAndBrokenConfig(t *testing.T) {
	dir := t.TempDir()

	missing := filepath.Join(dir, "missing.toml")
	out := completionOutput(t, missing, "list", "--tag", "")
	assert.Empty(t, completionLines(out))
	_, err := os.Stat(missing)
	assert.ErrorIs(t, err, os.ErrNotExist, "completion must not create a config")

	broken := filepath.Join(dir, "broken.toml")
	require.NoError(t, os.WriteFile(broken, []byte("this is not toml"), 0o600))
	out = completionOutput(t, broken, "list", "--tag", "")
	assert.Empty(t, completionLines(out))
}

func TestCompletionDoesNotCreateTheDefaultConfigDir(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "nested", "pet")
	t.Setenv("PET_CONFIG_DIR", dir)

	var out bytes.Buffer
	cmd := NewRootCmd()
	cmd.SetOut(&out)
	cmd.SetErr(&bytes.Buffer{})
	cmd.SetArgs([]string{"__complete", "list", "--tag", ""})
	require.NoError(t, cmd.Execute())
	assert.Empty(t, completionLines(out.String()))

	_, err := os.Stat(dir)
	assert.ErrorIs(t, err, os.ErrNotExist, "completion must not create the config directory")
}

func TestSnippetDescriptionCompletions(t *testing.T) {
	completions := snippetDescriptionCompletions([]snippet.SnippetInfo{
		{Description: "First", Command: "echo\tone\ntwo"},
		{Description: "First", Command: "duplicate"},
		{Description: "No command"},
		{Command: "ignored"},
	})

	assert.Equal(t, []string{
		"First\techo one two",
		"No command",
	}, completions)
}

func TestCompleteTagWord(t *testing.T) {
	tags := []string{"docker", "git", "log"}

	assert.Equal(t, []string{"docker", "git", "log"}, completeTagWord(tags, ""))
	assert.Equal(t, []string{"git"}, completeTagWord(tags, "gi"))
	assert.Equal(t, []string{"git docker", "git log"}, completeTagWord(tags, "git "))
	assert.Empty(t, completeTagWord(tags, "gitz"))
}
