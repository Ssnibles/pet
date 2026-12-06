package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/knqyf263/pet/theme"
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

	fi, err := os.Stat(got)
	require.NoError(t, err)
	assert.True(t, fi.IsDir())
}

func TestLoadCreatesDefaultConfig(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("PET_CONFIG_DIR", filepath.Join(dir, "config"))
	file := filepath.Join(dir, "config", "config.toml")

	cfg, err := Load(file)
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

func TestLoadDoesNotTruncateAnExistingSnippetFile(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("PET_CONFIG_DIR", dir)
	file := filepath.Join(dir, "config.toml")

	snippetFile := filepath.Join(dir, "snippet.toml")
	require.NoError(t, os.WriteFile(snippetFile, []byte("precious"), 0o600))

	cfg, err := Load(file)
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
