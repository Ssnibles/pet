package snippet

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUsageRecordsARunPerSnippet(t *testing.T) {
	path := filepath.Join(t.TempDir(), "usage.toml")
	usage := LoadUsage(path)

	require.NoError(t, usage.Record([]string{"one", "two"}))
	require.NoError(t, usage.Record([]string{"one"}))

	reloaded := LoadUsage(path)
	assert.Equal(t, 2, reloaded.Counts()["one"])
	assert.Equal(t, 1, reloaded.Counts()["two"])
}

func TestUsageToleratesAMissingFile(t *testing.T) {
	usage := LoadUsage(filepath.Join(t.TempDir(), "missing.toml"))
	assert.Empty(t, usage.Counts())
	require.NoError(t, usage.Record([]string{"one"}))
}

func TestUsageToleratesABrokenFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "usage.toml")
	require.NoError(t, os.WriteFile(path, []byte("this is not toml"), 0o600))

	usage := LoadUsage(path)
	assert.Empty(t, usage.Counts())
	require.NoError(t, usage.Record([]string{"one"}))
}

func TestUsageWritesOwnerOnly(t *testing.T) {
	path := filepath.Join(t.TempDir(), "usage.toml")
	require.NoError(t, LoadUsage(path).Record([]string{"one"}))

	fi, err := os.Stat(path)
	require.NoError(t, err)
	assert.Equal(t, os.FileMode(0o600), fi.Mode().Perm())
}

func TestSortByUsage(t *testing.T) {
	list := &Snippets{Snippets: []SnippetInfo{
		{Description: "rare", Command: "cmd"},
		{Description: "often", Command: "cmd"},
		{Description: "never", Command: "cmd"},
	}}
	usage := map[string]int{"often": 5, "rare": 1}

	list.Sort("usage", usage)
	assert.Equal(t, []string{"often", "rare", "never"}, descriptions(list))

	list.Sort("-usage", usage)
	assert.Equal(t, []string{"never", "rare", "often"}, descriptions(list))
}

func TestSortByUsageKeepsFileOrderForEqualCounts(t *testing.T) {
	list := &Snippets{Snippets: []SnippetInfo{
		{Description: "first"},
		{Description: "second"},
		{Description: "third"},
	}}
	usage := map[string]int{"third": 2, "first": 2}

	list.Sort("usage", usage)
	assert.Equal(t, []string{"first", "third", "second"}, descriptions(list),
		"equal counts keep the file order")
}

func descriptions(list *Snippets) []string {
	names := make([]string, 0, len(list.Snippets))
	for _, sn := range list.Snippets {
		names = append(names, sn.Description)
	}
	return names
}

func TestUsageRenameKeepsTheCount(t *testing.T) {
	path := filepath.Join(t.TempDir(), "usage.toml")
	usage := LoadUsage(path)
	require.NoError(t, usage.Record([]string{"old", "other"}))
	require.NoError(t, usage.Rename("old", "new"))

	reloaded := LoadUsage(path)
	assert.Equal(t, 1, reloaded.Counts()["new"])
	assert.Zero(t, reloaded.Counts()["old"])
	assert.Equal(t, 1, reloaded.Counts()["other"])
}

func TestUsageRenameIgnoresAnUnknownDescription(t *testing.T) {
	usage := LoadUsage(filepath.Join(t.TempDir(), "usage.toml"))
	require.NoError(t, usage.Rename("missing", "new"))
	assert.Empty(t, usage.Counts())
}

func TestUsageForgetDropsDeletedDescriptions(t *testing.T) {
	path := filepath.Join(t.TempDir(), "usage.toml")
	usage := LoadUsage(path)
	require.NoError(t, usage.Record([]string{"gone", "kept"}))
	require.NoError(t, usage.Forget([]string{"gone"}))

	reloaded := LoadUsage(path)
	assert.Zero(t, reloaded.Counts()["gone"])
	assert.Equal(t, 1, reloaded.Counts()["kept"])
}
