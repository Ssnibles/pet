package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/knqyf263/pet/theme"
	toml "github.com/pelletier/go-toml/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGeneralDefaults(t *testing.T) {
	var g General
	assert.Equal(t, DefaultColumn, g.ColumnWidth())

	g = General{Column: 10}
	assert.Equal(t, 10, g.ColumnWidth())
}

func TestDefaultEditorUsesTheEnvironment(t *testing.T) {
	t.Setenv("EDITOR", "nano")
	assert.Equal(t, "nano", DefaultEditor())
}

func TestDefaultDirUsesPETConfigDir(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "nested", "pet")
	t.Setenv("PET_CONFIG_DIR", dir)

	got, err := DefaultDir()
	require.NoError(t, err)
	assert.Equal(t, dir, got)

	_, err = os.Stat(got)
	assert.ErrorIs(t, err, os.ErrNotExist, "DefaultDir must not create the directory")
}

func TestLoadDoesNotCreateAnything(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "config.toml")

	_, err := Load(file)
	require.Error(t, err)

	entries, err := os.ReadDir(dir)
	require.NoError(t, err)
	assert.Empty(t, entries, "reading the config must not write anything")
}

func TestEnsureCreatesDefaultConfig(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "config", "config.toml")

	cfg, err := Ensure(file)
	require.NoError(t, err)

	assert.NotEmpty(t, cfg.General.SnippetFile)
	assert.Equal(t, DefaultColumn, cfg.General.Column)
	assert.Equal(t, DefaultBackend, cfg.General.Backend)
	assert.Equal(t, DefaultRemoteFile, cfg.Gist.FileName)
	assert.Equal(t, DefaultRemoteFile, cfg.GHEGist.FileName)
	assert.Equal(t, DefaultRemoteFile, cfg.GitLab.FileName)
	assert.Equal(t, "private", cfg.GitLab.Visibility)
	assert.Equal(t, theme.Default(), cfg.Theme)
	assert.NotEmpty(t, cfg.General.Editor)

	_, err = os.Stat(file)
	assert.NoError(t, err, "the config file is written")
	data, err := os.ReadFile(file)
	require.NoError(t, err)
	assert.Contains(t, string(data), "[Theme]", "the theme is written out")
	_, err = os.Stat(cfg.General.SnippetFile)
	assert.NoError(t, err, "the snippet file is created")
}

func TestEnsureKeepsTheSnippetFileBesideTheConfig(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("PET_CONFIG_DIR", filepath.Join(t.TempDir(), "elsewhere"))
	file := filepath.Join(dir, "config.toml")

	cfg, err := Ensure(file)
	require.NoError(t, err)

	assert.Equal(t, filepath.Join(dir, "snippet.toml"), cfg.General.SnippetFile,
		"a config kept elsewhere keeps its snippets with it")
}

func TestEnsureDoesNotTruncateAnExistingSnippetFile(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "config.toml")

	snippetFile := filepath.Join(dir, "snippet.toml")
	require.NoError(t, os.WriteFile(snippetFile, []byte("precious"), 0o600))

	cfg, err := Ensure(file)
	require.NoError(t, err)
	assert.Equal(t, snippetFile, cfg.General.SnippetFile)

	data, err := os.ReadFile(snippetFile)
	require.NoError(t, err)
	assert.Equal(t, "precious", string(data))
}

func TestLoadReadsExistingConfig(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "config.toml")

	// pet has always written field names, but the README uses lower case.
	// The decoder matches both, and this test keeps that working.
	require.NoError(t, os.WriteFile(file, []byte(`
[General]
snippetfile = "/tmp/snippet.toml"
selectcmd = "peco" # old key, now ignored
format = "$command" # old key, now ignored
sortby = "command"
column = 20
color = true

[GitLab]
SkipSsl = true
skip_ssl_ignored = false
`), 0o600))

	cfg, err := Load(file)
	require.NoError(t, err)

	assert.Equal(t, "/tmp/snippet.toml", cfg.General.SnippetFile)
	assert.Equal(t, "command", cfg.General.SortBy)
	assert.Equal(t, 20, cfg.General.Column)
	assert.True(t, cfg.General.Color)
}

func TestLoadParsesFieldNamesWithTags(t *testing.T) {
	file := filepath.Join(t.TempDir(), "config.toml")
	require.NoError(t, os.WriteFile(file, []byte(`
[Gist]
file_name = "remote.toml"
auto_sync = true
`), 0o600))

	cfg, err := Load(file)
	require.NoError(t, err)
	assert.Equal(t, "remote.toml", cfg.Gist.FileName)
	assert.True(t, cfg.Gist.AutoSync)
}

func TestLoadReadsTheTheme(t *testing.T) {
	file := filepath.Join(t.TempDir(), "config.toml")
	require.NoError(t, os.WriteFile(file, []byte(`
[Theme]
accent = "45"
selection = "#303030"
`), 0o600))

	cfg, err := Load(file)
	require.NoError(t, err)
	assert.Equal(t, "45", cfg.Theme.Accent)
	assert.Equal(t, "#303030", cfg.Theme.Selection)
	assert.Empty(t, cfg.Theme.Description, "an unset colour keeps the default later")
}

func TestLoadRejectsBrokenConfig(t *testing.T) {
	file := filepath.Join(t.TempDir(), "config.toml")
	require.NoError(t, os.WriteFile(file, []byte("this is not toml"), 0o600))

	_, err := Load(file)
	assert.ErrorContains(t, err, "parse config")
}

func TestExampleConfigIsValid(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "misc", "example-config.toml"))
	require.NoError(t, err)

	unknown, err := UnknownKeys(data)
	require.NoError(t, err)
	assert.Empty(t, unknown, "the example shows only keys pet understands")

	var cfg Config
	require.NoError(t, toml.Unmarshal(data, &cfg))
	assert.NotEmpty(t, cfg.General.SnippetFile)
	assert.NotEmpty(t, cfg.General.SnippetDirs)
	assert.NotEmpty(t, cfg.General.Editor)
	assert.NotEmpty(t, cfg.Theme.Accent)
	assert.NotEmpty(t, cfg.Gist.FileName)
	assert.NotEmpty(t, cfg.GHEGist.BaseUrl)
	assert.NotEmpty(t, cfg.GitLab.Url)
}
