package cmd

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/knqyf263/pet/snippet"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// doctorOptions writes a config and a snippet file and returns options that
// point at them. $SNIPPETS in the config is replaced with the snippet path.
func doctorOptions(t *testing.T, cfg, snippets string) *options {
	t.Helper()

	dir := t.TempDir()
	configFile := filepath.Join(dir, "config.toml")
	snippetFile := filepath.Join(dir, "snippet.toml")
	require.NoError(t, os.WriteFile(configFile,
		[]byte(strings.ReplaceAll(cfg, "$SNIPPETS", snippetFile)), 0o600))
	require.NoError(t, os.WriteFile(snippetFile, []byte(snippets), 0o600))

	return &options{configFile: configFile}
}

const healthyConfig = `
[General]
snippetfile = "$SNIPPETS"
editor = "sh"

[Gist]
access_token = "token"
`

const oneSnippet = `
[[Snippets]]
  Description = "one"
  Command = "echo one"
`

func TestDoctorPassesAHealthyConfig(t *testing.T) {
	requirePOSIX(t) // the healthy config names a POSIX editor
	o := doctorOptions(t, healthyConfig, oneSnippet)

	var out bytes.Buffer
	require.NoError(t, o.runDoctor(&out))
	assert.Contains(t, out.String(), "ok    config keys")
	assert.Contains(t, out.String(), "ok    snippets: 1 loaded")
	assert.Contains(t, out.String(), "ok    sync: gist")
	assert.NotContains(t, out.String(), "fail")
	assert.NotContains(t, out.String(), "warn")
}

func TestDoctorWarnsAboutUnknownKeys(t *testing.T) {
	o := doctorOptions(t, `
[General]
snippetfile = "$SNIPPETS"
editor = "sh"
snippetdir = "/tmp/x"

[Gist]
access_token = "token"
`, oneSnippet)

	var out bytes.Buffer
	require.NoError(t, o.runDoctor(&out))
	assert.Contains(t, out.String(), "warn  config keys: unknown: General.snippetdir")
}

func TestDoctorWarnsAboutANonColour(t *testing.T) {
	o := doctorOptions(t, healthyConfig+"\n[Theme]\naccent = \"purple\"\n", oneSnippet)

	var out bytes.Buffer
	require.NoError(t, o.runDoctor(&out))
	assert.Contains(t, out.String(), `warn  theme: not a colour: accent = purple`)
}

func TestDoctorFailsWhenASnippetFileIsMissing(t *testing.T) {
	o := doctorOptions(t, healthyConfig, oneSnippet)
	require.NoError(t, os.Remove(filepath.Join(filepath.Dir(o.configFile), "snippet.toml")))

	var out bytes.Buffer
	var status *ExitStatus
	require.ErrorAs(t, o.runDoctor(&out), &status)
	assert.Equal(t, 1, status.Code)
	assert.Contains(t, out.String(), "fail  snippets:")
}

func TestDoctorFailsWhenTheConfigIsMissing(t *testing.T) {
	o := &options{configFile: filepath.Join(t.TempDir(), "config.toml")}

	var out bytes.Buffer
	var status *ExitStatus
	require.ErrorAs(t, o.runDoctor(&out), &status)
	assert.Equal(t, 1, status.Code)
	assert.Contains(t, out.String(), "run 'pet configure'")
}

func TestDoctorFailsOnAnUnknownBackend(t *testing.T) {
	o := doctorOptions(t, `
[General]
snippetfile = "$SNIPPETS"
editor = "sh"
backend = "gitbucket"
`, oneSnippet)

	var out bytes.Buffer
	var status *ExitStatus
	require.ErrorAs(t, o.runDoctor(&out), &status)
	assert.Equal(t, 1, status.Code)
	assert.Contains(t, out.String(), "fail  sync:")
}

func TestDoctorWarnsAboutAMissingEditor(t *testing.T) {
	o := doctorOptions(t, strings.Replace(healthyConfig, `editor = "sh"`,
		`editor = "no-such-editor-anywhere"`, 1), oneSnippet)

	var out bytes.Buffer
	require.NoError(t, o.runDoctor(&out))
	assert.Contains(t, out.String(), `warn  editor: "no-such-editor-anywhere" not found`)
}

func TestDoctorDoesNotCreateAConfig(t *testing.T) {
	o := &options{configFile: filepath.Join(t.TempDir(), "config.toml")}
	_ = o.resolveConfigFile()

	_ = o.runDoctor(&bytes.Buffer{})

	_, err := os.Stat(o.configFile)
	assert.True(t, os.IsNotExist(err), "a check must not write anything")
}

func TestValidColour(t *testing.T) {
	for _, value := range []string{"0", "212", "255", "#fff", "#FF79C6"} {
		assert.True(t, validColour(value), "%q is a colour", value)
	}
	for _, value := range []string{"256", "-1", "purple", "#ff", "#gggggg", ""} {
		assert.False(t, validColour(value), "%q is not a colour", value)
	}
}

func TestDoctorWarnsAboutStaleUsageCounts(t *testing.T) {
	o := doctorOptions(t, healthyConfig, oneSnippet)
	usagePath := filepath.Join(filepath.Dir(o.configFile), "usage.toml")
	require.NoError(t, snippet.LoadUsage(usagePath).Record([]string{"gone"}))

	var out bytes.Buffer
	require.NoError(t, o.runDoctor(&out))
	assert.Contains(t, out.String(), "warn  usage: counts for snippets that no longer exist: gone")
}
