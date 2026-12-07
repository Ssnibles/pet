package cmd

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestVersionIgnoresABrokenConfig(t *testing.T) {
	file := filepath.Join(t.TempDir(), "config.toml")
	require.NoError(t, os.WriteFile(file, []byte("this is not toml"), 0o600))

	cmd := NewRootCmd()
	cmd.SetArgs([]string{"--config", file, "version"})

	require.NoError(t, cmd.Execute())
}

func TestConfigureCreatesADefaultConfig(t *testing.T) {
	requirePOSIX(t)
	t.Setenv("EDITOR", "sh -c 'exit 0'")

	dir := t.TempDir()
	t.Setenv("PET_CONFIG_DIR", filepath.Join(dir, "pet"))
	file := filepath.Join(dir, "config.toml")

	cmd := NewRootCmd()
	cmd.SetArgs([]string{"--config", file, "configure"})

	require.NoError(t, cmd.Execute())
	_, err := os.Stat(file)
	require.NoError(t, err, "the default config is written before the editor opens")
}

func TestConfigureUsesTheConfiguredEditor(t *testing.T) {
	requirePOSIX(t)
	t.Setenv("EDITOR", "false")

	dir := t.TempDir()
	marker := filepath.Join(dir, "opened")
	file := filepath.Join(dir, "config.toml")
	require.NoError(t, os.WriteFile(file,
		[]byte("[General]\neditor = \"touch "+marker+"\"\n"), 0o600))

	cmd := NewRootCmd()
	cmd.SetArgs([]string{"--config", file, "configure"})

	require.NoError(t, cmd.Execute())
	_, err := os.Stat(marker)
	require.NoError(t, err, "the editor from the config is used")
}

func TestConfigureCanRepairABrokenConfig(t *testing.T) {
	requirePOSIX(t)
	t.Setenv("EDITOR", "sh -c 'exit 0'")

	file := filepath.Join(t.TempDir(), "config.toml")
	require.NoError(t, os.WriteFile(file, []byte("this is not toml"), 0o600))

	cmd := NewRootCmd()
	cmd.SetArgs([]string{"--config", file, "configure"})

	require.NoError(t, cmd.Execute())
}

func TestCompletionIgnoresABrokenConfig(t *testing.T) {
	file := filepath.Join(t.TempDir(), "config.toml")
	require.NoError(t, os.WriteFile(file, []byte("this is not toml"), 0o600))

	cmd := NewRootCmd()
	cmd.SetArgs([]string{"--config", file, "completion", "bash"})

	require.NoError(t, cmd.Execute())
}

func TestCommandsWriteToTheCobraWriter(t *testing.T) {
	var out bytes.Buffer
	cmd := NewRootCmd()
	cmd.SetOut(&out)
	cmd.SetArgs([]string{"version"})

	require.NoError(t, cmd.Execute())
	// The build can override version, so compare with the variable.
	assert.Equal(t, "pet version "+version+"\n", out.String())
}
