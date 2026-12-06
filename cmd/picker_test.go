package cmd

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"testing"

	"github.com/fatih/color"
	"github.com/knqyf263/pet/snippet"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// requirePOSIX skips a test that needs a POSIX shell as the select command.
func requirePOSIX(t *testing.T) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("the select command used by this test needs a POSIX shell")
	}
}

func TestPickerKeepsSelectionOrder(t *testing.T) {
	requirePOSIX(t)

	o := testOptions(t, "cat",
		snippet.SnippetInfo{Description: "one", Command: "echo one"},
		snippet.SnippetInfo{Description: "two", Command: "echo two"},
	)

	picked, err := o.picker().selected(true, nil)
	require.NoError(t, err)
	require.Len(t, picked, 2)
	assert.Equal(t, "echo one", picked[0].Command)
	assert.Equal(t, "echo two", picked[1].Command)
}

func TestPickerUsesFirstLine(t *testing.T) {
	requirePOSIX(t)

	o := testOptions(t, "head -n 1",
		snippet.SnippetInfo{Description: "one", Command: "echo one"},
		snippet.SnippetInfo{Description: "two", Command: "echo two"},
	)

	picked, err := o.picker().selected(true, nil)
	require.NoError(t, err)
	require.Len(t, picked, 1)
	assert.Equal(t, "echo one", picked[0].Command)
}

func TestPickerCancelIsNotAnError(t *testing.T) {
	requirePOSIX(t)

	for _, selectCmd := range []string{"false", "exit 130"} {
		t.Run(selectCmd, func(t *testing.T) {
			o := testOptions(t, selectCmd, snippet.SnippetInfo{Description: "one", Command: "echo one"})

			picked, err := o.picker().selected(true, nil)
			assert.NoError(t, err)
			assert.Empty(t, picked)
		})
	}
}

func TestPickerReportsSelectCommandFailure(t *testing.T) {
	requirePOSIX(t)

	o := testOptions(t, "exit 3", snippet.SnippetInfo{Description: "one", Command: "echo one"})

	_, err := o.picker().selected(true, nil)
	assert.ErrorContains(t, err, "run")
}

func TestPickerMissingSelectCommand(t *testing.T) {
	requirePOSIX(t)

	o := testOptions(t, "pet-no-such-command", snippet.SnippetInfo{Description: "one", Command: "cmd"})

	_, err := o.picker().selected(true, nil)
	assert.Error(t, err)
}

func TestPickerFiltersByTag(t *testing.T) {
	requirePOSIX(t)

	o := testOptions(t, "cat",
		snippet.SnippetInfo{Description: "one", Command: "cmd1", Tag: []string{"a"}},
		snippet.SnippetInfo{Description: "two", Command: "cmd2", Tag: []string{"b"}},
	)
	o.flags.tag = "b"

	picked, err := o.picker().selected(true, nil)
	require.NoError(t, err)
	require.Len(t, picked, 1)
	assert.Equal(t, "cmd2", picked[0].Command)
}

func TestPickerAcceptsCommaSeparatedTags(t *testing.T) {
	requirePOSIX(t)

	o := testOptions(t, "cat",
		snippet.SnippetInfo{Description: "one", Command: "cmd1", Tag: []string{"a"}},
		snippet.SnippetInfo{Description: "two", Command: "cmd2", Tag: []string{"b"}},
		snippet.SnippetInfo{Description: "three", Command: "cmd3", Tag: []string{"c"}},
	)
	o.flags.tag = "a, c"

	picked, err := o.picker().selected(true, nil)
	require.NoError(t, err)
	assert.Len(t, picked, 2)
}

func TestPickerFile(t *testing.T) {
	requirePOSIX(t)

	o := testOptions(t, "head -n 1", snippet.SnippetInfo{Description: "one", Command: "cmd"})

	file, err := o.picker().file(nil)
	require.NoError(t, err)
	assert.Equal(t, o.config.General.SnippetFile, file)
}

func TestPickerFileWithoutSelection(t *testing.T) {
	requirePOSIX(t)

	o := testOptions(t, "false", snippet.SnippetInfo{Description: "one", Command: "cmd"})

	file, err := o.picker().file(nil)
	require.NoError(t, err)
	assert.Empty(t, file)
}

func TestPickerRawCommandsSkipTheForm(t *testing.T) {
	requirePOSIX(t)

	o := testOptions(t, "head -n 1", snippet.SnippetInfo{Description: "one", Command: "echo <a>"})

	picked, err := o.picker().commands(nil, true, captureHints)
	require.NoError(t, err)
	assert.Equal(t, []string{"echo <a>"}, picked.commands)

	// raw only skips the form; search decides from its own --raw flag whether
	// to print, and clip still copies.
	assert.False(t, picked.insert)
}

func TestPickerWithoutRawAsksToRun(t *testing.T) {
	requirePOSIX(t)

	o := testOptions(t, "cat",
		snippet.SnippetInfo{Description: "one", Command: "echo one"},
		snippet.SnippetInfo{Description: "two", Command: "echo two"},
	)

	picked, err := o.picker().commands(nil, false, captureHints)
	require.NoError(t, err)
	assert.Equal(t, []string{"echo one", "echo two"}, picked.commands)
	assert.False(t, picked.insert, "enter means run")
}

func TestRenderLine(t *testing.T) {
	s := snippet.SnippetInfo{Description: "desc", Command: "echo a\necho b", Tag: []string{"one"}}

	assert.Equal(t, "[desc]: echo a\\necho b #one", renderLine(s, "[$description]: $command $tags", false))
	assert.Equal(t, "echo a\\necho b", renderLine(s, "$command", false))
}

func TestPickerOptionsQuoteTheQuery(t *testing.T) {
	o := &options{}
	assert.Empty(t, o.pickerOptions())

	o.flags.query = "two words"
	assert.Equal(t, []string{"--query 'two words'"}, o.pickerOptions())

	o.flags.query = "plain"
	assert.Equal(t, []string{"--query plain"}, o.pickerOptions())
}

func TestTagFlagsShareOneValue(t *testing.T) {
	o := &options{}
	cmd := newListCmd(o)

	require.NoError(t, cmd.Flags().Parse([]string{"--tags", "one,two"}))
	assert.Equal(t, "one,two", o.flags.tag)

	require.NoError(t, cmd.Flags().Parse([]string{"--tag", "three"}))
	assert.Equal(t, "three", o.flags.tag)
}

func TestIsTerminalWithABuffer(t *testing.T) {
	assert.False(t, isTerminal(&bytes.Buffer{}))
}

func TestSplitTags(t *testing.T) {
	assert.Nil(t, splitTags(""))
	assert.Nil(t, splitTags(" , "))
	assert.Equal(t, []string{"a", "b"}, splitTags("a, b"))
	assert.Equal(t, []string{"a"}, splitTags("a"))
}

func TestIsCancel(t *testing.T) {
	requirePOSIX(t)

	assert.False(t, isCancel(nil))
	assert.False(t, isCancel(exec.ErrNotFound))

	for _, code := range []int{1, 130} {
		err := exec.Command("sh", "-c", "exit "+strconv.Itoa(code)).Run()
		assert.True(t, isCancel(err), "exit code %d", code)
	}

	assert.False(t, isCancel(exec.Command("sh", "-c", "exit 3").Run()))
}

func TestPickerMatchesWhenThePickerStripsColour(t *testing.T) {
	requirePOSIX(t)

	// fzf --ansi prints the selected line without the codes pet sent it.
	o := testOptions(t, "sed 's/\\x1b\\[[0-9;]*m//g' | head -n 1",
		snippet.SnippetInfo{Description: "one", Command: "echo one"})

	wasNoColor := color.NoColor
	color.NoColor = false
	t.Cleanup(func() { color.NoColor = wasNoColor })
	o.flags.color = true

	picked, err := o.picker().selected(true, nil)
	require.NoError(t, err)
	require.Len(t, picked, 1)
	assert.Equal(t, "echo one", picked[0].Command)
}

func TestPickerKeepsColourWhenItsOutputIsCaptured(t *testing.T) {
	requirePOSIX(t)

	dir := t.TempDir()
	input := filepath.Join(dir, "picker-input")
	o := testOptions(t, "tee "+input+" | head -n 1",
		snippet.SnippetInfo{Description: "one", Command: "echo one", Tag: []string{"demo"}})
	o.flags.color = true

	wasNoColor := color.NoColor
	color.NoColor = true
	t.Cleanup(func() { color.NoColor = wasNoColor })

	_, err := o.picker().selected(true, nil)
	require.NoError(t, err)

	data, err := os.ReadFile(input)
	require.NoError(t, err)
	assert.Contains(t, string(data), "\x1b[", "the picker keeps the colour codes")
}

func TestPickerReportsNoSnippets(t *testing.T) {
	requirePOSIX(t)

	o := testOptions(t, "cat")
	_, err := o.picker().selected(true, nil)
	assert.ErrorContains(t, err, "no snippets yet")
}

func TestPickerReportsATagWithNoMatches(t *testing.T) {
	requirePOSIX(t)

	o := testOptions(t, "cat",
		snippet.SnippetInfo{Description: "one", Command: "cmd", Tag: []string{"a"}})
	o.flags.tag = "b"

	_, err := o.picker().selected(true, nil)
	assert.ErrorContains(t, err, "no snippets tagged b")
}
