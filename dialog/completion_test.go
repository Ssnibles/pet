package dialog

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCompletePathListsDirectory(t *testing.T) {
	dir := t.TempDir()
	sep := string(filepath.Separator)
	require.NoError(t, os.Mkdir(filepath.Join(dir, "docs"), 0o700))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "document.docx"), nil, 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(dir, ".hidden"), nil, 0o600))
	base := dir + sep

	assert.Equal(t, []string{base + "docs" + sep, base + "document.docx"}, CompletePath(base))
	assert.Equal(t, []string{base + "docs" + sep, base + "document.docx"}, CompletePath(base+"doc"))
	assert.Equal(t, []string{base + ".hidden"}, CompletePath(base+".h"))
	assert.Empty(t, CompletePath(base+"missing"))
}

func TestCompletePathEntersADirectory(t *testing.T) {
	dir := t.TempDir()
	sep := string(filepath.Separator)
	docs := filepath.Join(dir, "docs")
	require.NoError(t, os.Mkdir(docs, 0o700))
	require.NoError(t, os.WriteFile(filepath.Join(docs, "a.txt"), nil, 0o600))

	assert.Equal(t, []string{docs + sep + "a.txt"}, CompletePath(docs))
}

func TestPathFieldNames(t *testing.T) {
	for _, name := range []string{"input", "output", "file", "filename", "path", "target", "snippet_file"} {
		assert.True(t, isPathField(name), name)
	}
	for _, name := range []string{"branch", "query", "who", "count"} {
		assert.False(t, isPathField(name), name)
	}
}

