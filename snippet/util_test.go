package snippet

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTomlFiles(t *testing.T) {
	dir := t.TempDir()
	sub := filepath.Join(dir, "sub")
	require.NoError(t, os.Mkdir(sub, 0o755))

	for _, name := range []string{"a.toml", "b.json", "c.toml", "d.tomlx", "e.xtoml"} {
		require.NoError(t, os.WriteFile(filepath.Join(dir, name), nil, 0o600))
	}
	require.NoError(t, os.WriteFile(filepath.Join(sub, "nested.toml"), nil, 0o600))

	got, err := tomlFiles(dir)
	require.NoError(t, err)
	assert.Equal(t, []string{
		filepath.Join(dir, "a.toml"),
		filepath.Join(dir, "c.toml"),
		filepath.Join(sub, "nested.toml"),
	}, got)
}

func TestTomlFilesMissingDirectory(t *testing.T) {
	_, err := tomlFiles(filepath.Join(t.TempDir(), "missing"))
	assert.Error(t, err)
}
