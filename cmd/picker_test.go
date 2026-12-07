package cmd

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/knqyf263/pet/dialog"
	snippetpicker "github.com/knqyf263/pet/picker"
	"github.com/knqyf263/pet/snippet"
	"github.com/knqyf263/pet/theme"
	"github.com/knqyf263/pet/ui"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPickerKeepsSnippetOrder(t *testing.T) {
	o := testOptionsWith(t, selectAll,
		snippet.SnippetInfo{Description: "one", Command: "echo one"},
		snippet.SnippetInfo{Description: "two", Command: "echo two"},
	)

	picked, err := o.picker(pickOptions{}).selected(true, runHints)
	require.NoError(t, err)
	require.Len(t, picked.Snippets, 2)
	assert.Equal(t, "echo one", picked.Snippets[0].Command)
	assert.Equal(t, "echo two", picked.Snippets[1].Command)
}

func TestPickerUsesTheFirstSelection(t *testing.T) {
	o := testOptions(t,
		snippet.SnippetInfo{Description: "one", Command: "echo one"},
		snippet.SnippetInfo{Description: "two", Command: "echo two"},
	)

	picked, err := o.picker(pickOptions{}).selected(true, runHints)
	require.NoError(t, err)
	require.Len(t, picked.Snippets, 1)
	assert.Equal(t, "echo one", picked.Snippets[0].Command)
}

func TestPickerCancelIsNotAnError(t *testing.T) {
	o := testOptionsWith(t, selectNone, snippet.SnippetInfo{Description: "one", Command: "echo one"})

	picked, err := o.picker(pickOptions{}).selected(true, runHints)
	assert.NoError(t, err)
	assert.Empty(t, picked.Snippets)
}

func TestPickerReportsPickerFailure(t *testing.T) {
	o := testOptionsWith(t, func([]snippet.SnippetInfo, snippetpicker.Options) (snippetpicker.Result, error) {
		return snippetpicker.Result{}, errors.New("picker failed")
	}, snippet.SnippetInfo{Description: "one", Command: "echo one"})

	_, err := o.picker(pickOptions{}).selected(true, runHints)
	assert.ErrorContains(t, err, "picker failed")
}

func TestPickerFiltersByTag(t *testing.T) {
	o := testOptionsWith(t, selectAll,
		snippet.SnippetInfo{Description: "one", Command: "cmd1", Tag: []string{"a"}},
		snippet.SnippetInfo{Description: "two", Command: "cmd2", Tag: []string{"b"}},
	)
	picked, err := o.picker(pickOptions{tag: "b"}).selected(true, runHints)
	require.NoError(t, err)
	require.Len(t, picked.Snippets, 1)
	assert.Equal(t, "cmd2", picked.Snippets[0].Command)
}

func TestPickerAcceptsCommaSeparatedTags(t *testing.T) {
	o := testOptionsWith(t, selectAll,
		snippet.SnippetInfo{Description: "one", Command: "cmd1", Tag: []string{"a"}},
		snippet.SnippetInfo{Description: "two", Command: "cmd2", Tag: []string{"b"}},
		snippet.SnippetInfo{Description: "three", Command: "cmd3", Tag: []string{"c"}},
	)
	picked, err := o.picker(pickOptions{tag: "a, c"}).selected(true, runHints)
	require.NoError(t, err)
	assert.Len(t, picked.Snippets, 2)
}

func TestPickerFile(t *testing.T) {
	o := testOptions(t, snippet.SnippetInfo{Description: "one", Command: "cmd"})

	file, err := o.picker(pickOptions{}).file(editHints)
	require.NoError(t, err)
	assert.Equal(t, o.config.General.SnippetFile, file)
}

func TestPickerFileWithoutSelection(t *testing.T) {
	o := testOptionsWith(t, selectNone, snippet.SnippetInfo{Description: "one", Command: "cmd"})

	file, err := o.picker(pickOptions{}).file(editHints)
	require.NoError(t, err)
	assert.Empty(t, file)
}

func TestPickerRawCommandsSkipTheForm(t *testing.T) {
	o := testOptions(t, snippet.SnippetInfo{Description: "one", Command: "echo <a>"})

	picked, err := o.picker(pickOptions{}).commands(true, runHints)
	require.NoError(t, err)
	assert.Equal(t, []string{"echo <a>"}, picked.commands)

	// raw only skips the form; search decides from its own --raw flag whether
	// to print, and clip still copies.
	assert.False(t, picked.insert)
}

func TestPickerWithoutRawAsksToRun(t *testing.T) {
	o := testOptionsWith(t, selectAll,
		snippet.SnippetInfo{Description: "one", Command: "echo one"},
		snippet.SnippetInfo{Description: "two", Command: "echo two"},
	)

	picked, err := o.picker(pickOptions{}).commands(false, runHints)
	require.NoError(t, err)
	assert.Equal(t, []string{"echo one", "echo two"}, picked.commands)
	assert.False(t, picked.insert, "enter means run")
}

func TestPickerAltEnterSkipsTheForm(t *testing.T) {
	o := testOptionsWith(t, func(list []snippet.SnippetInfo, _ snippetpicker.Options) (snippetpicker.Result, error) {
		return snippetpicker.Result{Snippets: list, Insert: true}, nil
	}, snippet.SnippetInfo{Description: "one", Command: "echo <a>"})

	picked, err := o.picker(pickOptions{}).commands(false, runHints)
	require.NoError(t, err)
	assert.Equal(t, []string{"echo <a>"}, picked.commands)
	assert.True(t, picked.insert, "alt+enter inserts the raw command")
}

func TestPickerReceivesTheQueryAndHints(t *testing.T) {
	var got snippetpicker.Options
	o := testOptionsWith(t, func(list []snippet.SnippetInfo, opts snippetpicker.Options) (snippetpicker.Result, error) {
		got = opts
		return snippetpicker.Result{Snippets: list[:1]}, nil
	}, snippet.SnippetInfo{Description: "one", Command: "cmd"})
	o.config.Theme = theme.Theme{Accent: "45"}

	pick := pickOptions{query: "two words", color: true}
	_, err := o.picker(pick).selected(true, copyHints)
	require.NoError(t, err)
	assert.Equal(t, "two words", got.Query)
	assert.True(t, got.Color)
	assert.Equal(t, "45", got.Theme.Accent, "the configured colours reach the picker")
	assert.Equal(t, "copy", got.EnterHint)
	assert.Equal(t, "print", got.InsertHint)
}

func TestTagFlagsShareOneValue(t *testing.T) {
	o := &options{}
	cmd := newListCmd(o)

	require.NoError(t, cmd.Flags().Parse([]string{"--tags", "one,two"}))
	assert.Equal(t, "one,two", o.list.tag)

	require.NoError(t, cmd.Flags().Parse([]string{"--tag", "three"}))
	assert.Equal(t, "three", o.list.tag)
}

func TestIsTerminalWithABuffer(t *testing.T) {
	assert.False(t, ui.IsTerminal(&bytes.Buffer{}))
}

func TestSplitTags(t *testing.T) {
	assert.Nil(t, splitTags(""))
	assert.Nil(t, splitTags(" , "))
	assert.Equal(t, []string{"a", "b"}, splitTags("a, b"))
	assert.Equal(t, []string{"a"}, splitTags("a"))
}

func TestPickerReportsNoSnippets(t *testing.T) {
	o := testOptions(t)
	_, err := o.picker(pickOptions{}).selected(true, runHints)
	assert.ErrorContains(t, err, "no snippets yet")
}

func TestPickerReportsATagWithNoMatches(t *testing.T) {
	o := testOptions(t,
		snippet.SnippetInfo{Description: "one", Command: "cmd", Tag: []string{"a"}})
	_, err := o.picker(pickOptions{tag: "b"}).selected(true, runHints)
	assert.ErrorContains(t, err, "no snippets tagged b")
}

func TestPickerEditsTheChosenSnippet(t *testing.T) {
	requirePOSIX(t)

	marker := filepath.Join(t.TempDir(), "opened")
	t.Setenv("EDITOR", "sh -c 'touch "+marker+"' --")

	edited := false
	o := testOptionsWith(t, func(list []snippet.SnippetInfo, _ snippetpicker.Options) (snippetpicker.Result, error) {
		edited = true
		return snippetpicker.Result{Snippets: list[:1], Edit: true}, nil
	}, snippet.SnippetInfo{Description: "one", Command: "cmd"})

	picked, err := o.picker(pickOptions{}).commands(false, runHints)
	require.NoError(t, err)
	assert.True(t, edited)
	assert.Empty(t, picked.commands, "editing does not choose a command")

	_, err = os.Stat(marker)
	require.NoError(t, err, "the editor from the environment is used")
}

func TestMultiSelectFillsEveryCommand(t *testing.T) {
	o := testOptionsWith(t, selectAll,
		snippet.SnippetInfo{Description: "one", Command: "echo <a=1>"},
		snippet.SnippetInfo{Description: "two", Command: "echo <b=2>"},
	)

	var forms int
	o.runForm = func(content dialog.Content, params []dialog.Parameter, _ io.Reader, _ io.Writer) (dialog.Result, error) {
		forms++
		return dialog.Result{Command: dialog.Fill(content.Command, params)}, nil
	}

	picked, err := o.picker(pickOptions{}).commands(false, runHints)
	require.NoError(t, err)
	assert.Equal(t, 2, forms, "one form per snippet with parameters")
	assert.Equal(t, []string{"echo 1", "echo 2"}, picked.commands)
}

func TestMultiSelectStopsWhenAFormIsCancelled(t *testing.T) {
	o := testOptionsWith(t, selectAll,
		snippet.SnippetInfo{Description: "one", Command: "echo <a=1>"},
		snippet.SnippetInfo{Description: "two", Command: "echo <b=2>"},
	)
	o.runForm = func(dialog.Content, []dialog.Parameter, io.Reader, io.Writer) (dialog.Result, error) {
		return dialog.Result{}, dialog.ErrCanceled
	}

	picked, err := o.picker(pickOptions{}).commands(false, runHints)
	require.NoError(t, err)
	assert.Empty(t, picked.commands, "a cancelled form cancels the whole selection")
}
