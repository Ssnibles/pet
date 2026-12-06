//go:build !windows

package cmd

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestEditorCommandQuotesTheFile(t *testing.T) {
	assert.Equal(t, `vim +3 '/tmp/a b/c.toml'`, editorCommand("vim", "/tmp/a b/c.toml", 3))
	assert.Equal(t, `vim '/tmp/a b/c.toml'`, editorCommand("vim", "/tmp/a b/c.toml", 0))
}
