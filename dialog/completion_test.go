package dialog

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/knqyf263/pet/ui"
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

func TestLooksLikePath(t *testing.T) {
	for _, value := range []string{".", "..", "~", "~/docs", "./file", "../up", "/tmp/file", `C:\tmp`, "a/b"} {
		assert.True(t, looksLikePath(value), value)
	}
	for _, value := range []string{"", "main", "https://example.com/a", "document.docx"} {
		assert.False(t, looksLikePath(value), value)
	}
}

func TestPathFieldNames(t *testing.T) {
	for _, name := range []string{"input", "output", "file", "filename", "path", "target", "snippet_file"} {
		assert.True(t, isPathField(name), name)
	}
	for _, name := range []string{"branch", "query", "who", "count"} {
		assert.False(t, isPathField(name), name)
	}
}

func TestFormCompletionPopup(t *testing.T) {
	complete := func(value string) []string {
		var matches []string
		for _, candidate := range []string{"docs/", "document.docx"} {
			if strings.HasPrefix(candidate, value) {
				matches = append(matches, candidate)
			}
		}
		return matches
	}

	m := newForm(Content{Command: "pandoc <input> <output>"}, []Field{
		{Label: "input", Complete: complete},
		{Label: "output"},
	}, 60, nil)

	m = press(m, "d", "o", "c")
	require.True(t, m.completionOpen())
	body := strings.Join(bodyLines(m), "\n")
	assert.Contains(t, body, focusMarker+" docs/")
	assert.Contains(t, body, "document.docx")

	m = press(m, "down")
	assert.Equal(t, 1, m.fields[0].suggestion)

	m = press(m, "up")
	assert.Equal(t, 0, m.fields[0].suggestion)

	m = press(m, "down")
	assert.Equal(t, 1, m.fields[0].suggestion)

	m = press(m, "enter")
	assert.Equal(t, "document.docx", m.fields[0].input.Value())
	assert.False(t, m.done, "enter accepts the completion instead of committing")
	assert.False(t, m.completionOpen(), "accepting a file closes the popup")
	assert.Equal(t, 0, m.focus, "enter accepts instead of moving while the popup is open")

	m = press(m, "enter")
	assert.True(t, m.done, "enter commits once the popup is closed")
}

func TestFormCompletionShowsScrollIndicators(t *testing.T) {
	suggestions := []string{"one", "two", "three", "four", "five", "six", "seven"}
	m := newForm(Content{}, []Field{{
		Label:    "input",
		Complete: func(string) []string { return suggestions },
	}}, 60, nil)

	m = press(m, "a")
	require.True(t, m.completionOpen())
	body := strings.Join(bodyLines(m), "\n")
	assert.Contains(t, body, "2 more below")
	assert.NotContains(t, body, "above")
	for _, line := range bodyLines(m) {
		assert.LessOrEqual(t, ui.Width(line), m.contentWidth())
	}

	m = press(m, "up")
	body = strings.Join(bodyLines(m), "\n")
	assert.Contains(t, body, "2 more above")
	assert.NotContains(t, body, "below")
}

func TestAltEnterCommitsWhileCompletionIsOpen(t *testing.T) {
	m := newForm(Content{}, []Field{{
		Label:    "input",
		Complete: func(string) []string { return []string{"document.docx"} },
	}}, 60, nil)

	m = press(m, "d")
	require.True(t, m.completionOpen())
	m = press(m, "alt+enter")

	assert.True(t, m.done)
	assert.True(t, m.insert)
	assert.Equal(t, "d", m.fields[0].input.Value(), "alt+enter does not accept the completion")
}

func TestFormCompletionStaysOpenForDirectory(t *testing.T) {
	complete := func(value string) []string {
		switch value {
		case "":
			return []string{"docs/"}
		case "docs/":
			return []string{"docs/a.txt"}
		default:
			return nil
		}
	}
	m := newForm(Content{}, []Field{{Label: "input", Complete: complete}}, 60, nil)

	m = press(m, "tab")
	assert.Equal(t, 0, m.focus)
	m = press(m, "ctrl+space")
	require.True(t, m.completionOpen())

	m = press(m, "tab")
	assert.Equal(t, "docs/", m.fields[0].input.Value())
	assert.True(t, m.completionOpen(), "a directory keeps the popup open for its contents")

	m = press(m, "tab")
	assert.Equal(t, "docs/a.txt", m.fields[0].input.Value())
	assert.False(t, m.completionOpen())
}

func TestFormCompletionEscapeClosesThePopupFirst(t *testing.T) {
	m := newForm(Content{}, []Field{{
		Label:    "input",
		Complete: func(string) []string { return []string{"document.docx"} },
	}}, 60, nil)
	m = press(m, "d")
	require.True(t, m.completionOpen())

	next, _ := m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = next.(*form)
	assert.False(t, m.completionOpen())
	assert.False(t, m.cancel, "the first esc only closes the popup")

	m = press(m, "esc")
	assert.True(t, m.cancel)
}

func TestCtrlCCancelsTheFormWhileThePopupIsOpen(t *testing.T) {
	m := newForm(Content{}, []Field{{
		Label:    "input",
		Complete: func(string) []string { return []string{"document.docx"} },
	}}, 60, nil)
	m = press(m, "d")
	require.True(t, m.completionOpen())

	next, _ := m.Update(tea.KeyMsg{Type: tea.KeyCtrlC})
	m = next.(*form)
	assert.True(t, m.cancel, "ctrl+c always cancels")
}

func TestFormCompletionDoesNotModifyTheSourceSlice(t *testing.T) {
	shared := []string{"doc", "document.docx"}
	m := newForm(Content{}, []Field{{
		Label:    "input",
		Complete: func(string) []string { return shared },
	}}, 60, nil)

	m = press(m, "d", "o", "c")
	assert.Equal(t, []string{"doc", "document.docx"}, shared)
	assert.Equal(t, []string{"document.docx"}, m.fields[0].suggestions)
}

func TestFormCompletionClosesOnAnExactTypedMatch(t *testing.T) {
	m := newForm(Content{}, []Field{{
		Label: "input",
		Complete: func(value string) []string {
			candidate := "doc"
			if strings.HasPrefix(candidate, value) {
				return []string{candidate}
			}
			return nil
		},
	}}, 60, nil)

	m = press(m, "d", "o", "c")
	assert.False(t, m.completionOpen(), "the exact match closes the popup")
}

func TestFormCompletionCtrlSpaceOpensOnEmptyValue(t *testing.T) {
	m := newForm(Content{}, []Field{{
		Label:    "input",
		Complete: func(string) []string { return []string{"document.docx"} },
	}}, 60, nil)

	next, _ := m.Update(tea.KeyMsg{Type: tea.KeyCtrlAt})
	m = next.(*form)
	assert.True(t, m.completionOpen())
}

func TestFormUsesPathCompletionForPathParameters(t *testing.T) {
	m := testForm("pandoc <input=document.docx> <branch=main> <output=document.pdf>", 60)
	assert.NotNil(t, m.fields[0].complete)
	assert.Nil(t, m.fields[1].complete)
	assert.NotNil(t, m.fields[2].complete)
}

func TestFormUsesPathCompletionForPathValues(t *testing.T) {
	m := testForm(`echo <doc=/tmp/report.pdf> <url=https://example.com/a> <name=main> <dot=.>`, 80)
	assert.NotNil(t, m.fields[0].complete)
	assert.Nil(t, m.fields[1].complete)
	assert.Nil(t, m.fields[2].complete)
	assert.NotNil(t, m.fields[3].complete)
}

func TestCompletePathOrdersDirectoriesFirst(t *testing.T) {
	dir := t.TempDir()
	sep := string(filepath.Separator)
	require.NoError(t, os.Mkdir(filepath.Join(dir, "z-dir"), 0o700))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "a.txt"), nil, 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "B.txt"), nil, 0o600))
	base := dir + sep

	assert.Equal(t, []string{
		base + "z-dir" + sep,
		base + "a.txt",
		base + "B.txt",
	}, CompletePath(base))
}

func TestCompletePathFollowsDirectorySymlinks(t *testing.T) {
	dir := t.TempDir()
	sep := string(filepath.Separator)
	docs := filepath.Join(dir, "docs")
	require.NoError(t, os.Mkdir(docs, 0o700))
	require.NoError(t, os.WriteFile(filepath.Join(docs, "a.txt"), nil, 0o600))

	link := filepath.Join(dir, "link")
	if err := os.Symlink(docs, link); err != nil {
		t.Skipf("cannot create symlinks: %v", err)
	}

	base := dir + sep
	assert.Equal(t, []string{
		base + "docs" + sep,
		base + "link" + sep,
	}, CompletePath(base))
	assert.Equal(t, []string{base + "link" + sep + "a.txt"}, CompletePath(link))
}

func TestPathPrefixMatching(t *testing.T) {
	assert.False(t, matchesPrefix("Document.docx", "doc", false))
	assert.True(t, matchesPrefix("Document.docx", "doc", true))
	assert.True(t, matchesPrefix("docs", "doc", false))
}
