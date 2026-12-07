package config

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUnknownKeysAcceptsEveryKnownKey(t *testing.T) {
	unknown, err := UnknownKeys([]byte(`
[General]
snippetfile = "/tmp/snippets.toml"
snippetdirs = ["/tmp/snippets"]
editor = "vim"
column = 20
backend = "gist"
sortby = "description"
color = true
cmd = ["sh", "-c"]

[Theme]
accent = "45"

[Gist]
file_name = "remote.toml"
auto_sync = true

[GitLab]
skip_ssl = true
visibility = "private"
`))
	require.NoError(t, err)
	assert.Empty(t, unknown)
}

func TestUnknownKeysMatchesFieldNamesAndTags(t *testing.T) {
	unknown, err := UnknownKeys([]byte(`
[Gist]
FileName = "remote.toml"
[General]
SnippetFile = "/tmp/snippets.toml"
`))
	require.NoError(t, err)
	assert.Empty(t, unknown, "keys match case-insensitively, by name or tag")
}

func TestUnknownKeysReportsNestedKeys(t *testing.T) {
	unknown, err := UnknownKeys([]byte(`
[General]
snippetdir = "/tmp/snippets"
selectcmd = "peco"

[Theme]
accentt = "45"
`))
	require.NoError(t, err)
	assert.Equal(t, []string{"General.selectcmd", "General.snippetdir", "Theme.accentt"}, unknown)
}

func TestUnknownKeysRejectsBrokenTOML(t *testing.T) {
	_, err := UnknownKeys([]byte("this is not toml"))
	assert.ErrorContains(t, err, "parse config")
}
