package picker

import (
	"bytes"
	"strings"
	"testing"

	"github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	fzfUtil "github.com/junegunn/fzf/src/util"
	"github.com/knqyf263/pet/snippet"
	"github.com/muesli/termenv"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func testSnippets() []snippet.SnippetInfo {
	return []snippet.SnippetInfo{
		{Description: "git status", Command: "git status --short", Tag: []string{"git"}},
		{Description: "list files", Command: "ls -la", Tag: []string{"shell"}},
		{Description: "digital clock", Command: "date +%H:%M"},
	}
}

func testModel(t *testing.T, opts Options) *model {
	t.Helper()
	m := newModel(testSnippets(), opts)
	m.resize(80, 24)
	return m
}

func setQuery(m *model, query string) {
	m.input.SetValue(query)
	m.cursor = 0
	m.offset = 0
	m.refilter()
}

func chosen(m *model) []string {
	var commands []string
	for _, s := range m.chosen {
		commands = append(commands, s.Command)
	}
	return commands
}

func TestFilterMatchesDescriptionCommandAndTags(t *testing.T) {
	tests := []struct {
		name  string
		query string
		want  string
	}{
		{"description", "list", "ls -la"},
		{"command", "short", "git status --short"},
		{"tag", "shell", "ls -la"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := testModel(t, Options{})
			setQuery(m, tt.query)
			require.NotEmpty(t, m.matches)
			assert.Equal(t, tt.want, m.items[m.matches[0].index].snippet.Command)
		})
	}
}

func TestFilterIsCaseInsensitive(t *testing.T) {
	m := testModel(t, Options{})
	setQuery(m, "GIT")
	require.NotEmpty(t, m.matches)
	assert.Equal(t, "git status --short", m.items[m.matches[0].index].snippet.Command)
}

func TestFilterTrimsTheQuery(t *testing.T) {
	m := testModel(t, Options{})
	setQuery(m, "  git  ")
	require.NotEmpty(t, m.matches)
	assert.Equal(t, "git status --short", m.items[m.matches[0].index].snippet.Command)
}

func TestEmptyQueryKeepsTheConfiguredOrder(t *testing.T) {
	m := testModel(t, Options{})
	require.Len(t, m.matches, len(m.items))
	for i, match := range m.matches {
		assert.Equal(t, i, match.index)
	}
}

func TestFilterUsesPrecomputedChars(t *testing.T) {
	s := snippet.SnippetInfo{Description: "git status", Command: "git status"}
	s.SearchChars = fzfUtil.ToChars([]byte("something else"))

	m := newModel([]snippet.SnippetInfo{s}, Options{})
	setQuery(m, "git")

	assert.Empty(t, m.matches, "the precomputed search text is used, not the fields")
}

func TestEnterChoosesTheHoveredSnippet(t *testing.T) {
	m := testModel(t, Options{})
	m.move(1)

	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	assert.NotNil(t, cmd)
	assert.True(t, m.done)
	assert.False(t, m.insert)
	assert.Equal(t, []string{"ls -la"}, chosen(m))
}

func TestAltEnterChoosesForInsertion(t *testing.T) {
	m := testModel(t, Options{})

	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter, Alt: true})
	assert.NotNil(t, cmd)
	assert.True(t, m.done)
	assert.True(t, m.insert)
	assert.Equal(t, []string{"git status --short"}, chosen(m))
}

func TestEscapeCancels(t *testing.T) {
	m := testModel(t, Options{})

	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	assert.NotNil(t, cmd)
	assert.True(t, m.cancel)
	assert.Empty(t, m.chosen)
}

func TestTabMarksSeveralSnippets(t *testing.T) {
	m := testModel(t, Options{})

	m.Update(tea.KeyMsg{Type: tea.KeyTab})
	m.Update(tea.KeyMsg{Type: tea.KeyTab})
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})

	assert.Equal(t, []string{"git status --short", "ls -la"}, chosen(m))
}

func TestTabAgainUnmarks(t *testing.T) {
	m := testModel(t, Options{})

	m.Update(tea.KeyMsg{Type: tea.KeyTab})
	m.Update(tea.KeyMsg{Type: tea.KeyUp})
	m.Update(tea.KeyMsg{Type: tea.KeyTab})
	assert.Empty(t, m.marked)
}

func TestShiftTabMarksAndMovesUp(t *testing.T) {
	m := testModel(t, Options{})
	m.move(1)

	m.Update(tea.KeyMsg{Type: tea.KeyShiftTab})
	assert.Equal(t, 0, m.cursor)
	assert.Len(t, m.marked, 1)
}

func TestNavigationWraps(t *testing.T) {
	m := testModel(t, Options{})

	m.move(-1)
	assert.Equal(t, len(m.matches)-1, m.cursor)

	m.move(1)
	assert.Equal(t, 0, m.cursor)
}

func TestPageKeysStopAtTheEnds(t *testing.T) {
	m := testModel(t, Options{})
	m.resize(80, 10)

	m.movePage(1)
	assert.Equal(t, len(m.matches)-1, m.cursor)

	m.movePage(-1)
	assert.Equal(t, 0, m.cursor)
}

func TestSelectionScrollsIntoView(t *testing.T) {
	list := make([]snippet.SnippetInfo, 10)
	for i := range list {
		list[i] = snippet.SnippetInfo{Description: "snippet", Command: "cmd"}
	}

	m := newModel(list, Options{})
	m.resize(80, 10)
	rows := m.listHeight()
	require.Greater(t, len(m.matches), rows)

	for range rows {
		m.move(1)
	}
	assert.Equal(t, 1, m.offset, "the cursor stays on the last visible row")
}

func TestViewFitsTheTerminal(t *testing.T) {
	m := testModel(t, Options{})
	m.resize(40, 10)
	m.move(1)

	lines := strings.Split(m.View(), "\n")
	require.Len(t, lines, 10)
	for i, line := range lines {
		assert.LessOrEqual(t, ansi.StringWidth(line), 40, "line %d is too wide", i)
	}
}

func TestViewShowsTheHoveredCommand(t *testing.T) {
	m := testModel(t, Options{})
	m.move(1)

	assert.Contains(t, ansi.Strip(m.View()), "ls -la")
}

func TestPreviewFollowsTheList(t *testing.T) {
	list := []snippet.SnippetInfo{{Description: "one", Command: "echo one"}}
	m := newModel(list, Options{})
	m.resize(80, 24)

	lines := strings.Split(m.View(), "\n")
	require.GreaterOrEqual(t, len(lines), 7)
	assert.Contains(t, ansi.Strip(lines[0]), "1/1", "the match count is in the search line")
	assert.Contains(t, ansi.Strip(lines[1]), "─", "the search field has a divider")
	assert.Contains(t, ansi.Strip(lines[2]), "Description")
	assert.Contains(t, ansi.Strip(lines[3]), "echo one", "the first row is the snippet")
	assert.Contains(t, ansi.Strip(lines[4]), "─", "the preview starts right below the list")
	assert.Contains(t, ansi.Strip(lines[5]), "echo one")
	assert.Contains(t, ansi.Strip(lines[6]), "enter", "the status line follows the preview")
}

func TestDividerUsesLineCharacters(t *testing.T) {
	assert.Equal(t, strings.Repeat("─", 5), divider(5), "the divider is unstyled")
}

func TestSelectedRowKeepsColumnSeparatorsUnstyled(t *testing.T) {
	previous := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(termenv.ANSI256)
	t.Cleanup(func() { lipgloss.SetColorProfile(previous) })

	m := testModel(t, Options{})
	row := m.row(0, 80)

	assert.Contains(t, row, "\x1b[0m │ \x1b[")
}

func TestHeaderKeepsColumnSeparatorUnstyled(t *testing.T) {
	previous := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(termenv.ANSI256)
	t.Cleanup(func() { lipgloss.SetColorProfile(previous) })

	m := testModel(t, Options{})
	header := m.headerLine(80)

	assert.Contains(t, header, "\x1b[0m │ \x1b[")
}

func TestHeaderAlignsWithRows(t *testing.T) {
	list := []snippet.SnippetInfo{{
		Description: "one",
		Command:     "echo one",
		Tag:         []string{"tag"},
	}}
	m := newModel(list, Options{})
	m.resize(80, 24)

	header := ansi.Strip(m.headerLine(80))
	row := ansi.Strip(m.row(0, 80))
	assert.Equal(t, strings.Index(header, "Description"), strings.Index(row, "one"))
	assert.Equal(t, strings.Index(header, "│"), strings.Index(row, "│"))
}

func TestPreviewStylesParameters(t *testing.T) {
	previous := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(termenv.ANSI256)
	t.Cleanup(func() { lipgloss.SetColorProfile(previous) })

	list := []snippet.SnippetInfo{{Command: "echo <name> <path=/tmp>"}}
	m := newModel(list, Options{})
	m.resize(80, 24)

	view := m.View()
	assert.Contains(t, view, "\x1b[38;5;212m<name>\x1b[0m")
	assert.Contains(t, view, "\x1b[38;5;212m<path=/tmp>\x1b[0m")
}

func TestViewShowsMultilineCommands(t *testing.T) {
	list := []snippet.SnippetInfo{{
		Description: "two lines",
		Command:     "echo one\necho two",
	}}
	m := newModel(list, Options{})
	m.resize(80, 24)

	view := ansi.Strip(m.View())
	assert.Contains(t, view, "echo one")
	assert.Contains(t, view, "echo two")
}

func TestViewShowsNoMatches(t *testing.T) {
	m := testModel(t, Options{})
	setQuery(m, "no such snippet")

	assert.Contains(t, ansi.Strip(m.View()), "no matching snippets")
}

func TestTypingRefiltersAndResetsTheCursor(t *testing.T) {
	m := testModel(t, Options{})
	m.move(2)

	m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("git")})
	assert.Equal(t, 0, m.cursor)
	require.NotEmpty(t, m.matches)
	assert.Equal(t, "git status --short", m.items[m.matches[0].index].snippet.Command)
}

func TestMovingTheTextCursorKeepsTheListCursor(t *testing.T) {
	m := testModel(t, Options{})
	m.move(1)

	m.Update(tea.KeyMsg{Type: tea.KeyLeft})
	assert.Equal(t, 1, m.cursor, "editing the query position does not jump to the top")
}

func TestInitialQueryFilters(t *testing.T) {
	m := testModel(t, Options{Query: "shell"})
	require.Len(t, m.matches, 1)
	assert.Equal(t, "ls -la", m.items[m.matches[0].index].snippet.Command)
}

func TestEnterWithoutMatchesChoosesNothing(t *testing.T) {
	m := testModel(t, Options{})
	setQuery(m, "no such snippet")

	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	assert.True(t, m.done)
	assert.Empty(t, m.chosen)
}

func TestRunNeedsATerminal(t *testing.T) {
	_, err := Run(testSnippets(), Options{
		In:  bytes.NewBuffer(nil),
		Out: &bytes.Buffer{},
	})
	assert.ErrorContains(t, err, "needs a terminal")
}

func TestHeaderNamesTheColumns(t *testing.T) {
	m := testModel(t, Options{})
	header := ansi.Strip(m.headerLine(80))

	assert.Contains(t, header, "Description")
	assert.Contains(t, header, "Command")
	assert.NotContains(t, header, "Tags", "tags are shown in the preview")
	assert.Contains(t, header, "│", "the columns are separated by a line")
}

func TestTagsAppearBelowTheCommand(t *testing.T) {
	list := []snippet.SnippetInfo{{
		Description: "show repo",
		Command:     "git status --short",
		Tag:         []string{"git", "vcs"},
	}}
	m := newModel(list, Options{})
	m.resize(80, 24)

	lines := m.previewLines(m.previewHeight(), 80)
	require.NotEmpty(t, lines)
	assert.Contains(t, ansi.Strip(lines[len(lines)-1]), "#git #vcs")
}

func TestRowSplitsTheColumns(t *testing.T) {
	list := []snippet.SnippetInfo{{
		Description: "show repo",
		Command:     "git status --short",
		Tag:         []string{"git"},
	}}
	m := newModel(list, Options{})
	m.resize(80, 24)

	row := ansi.Strip(m.row(0, 80))
	assert.Contains(t, row, "show repo")
	assert.Contains(t, row, "git status --short")
	assert.NotContains(t, row, "#git", "tags belong to the preview")
	assert.Contains(t, row, "│", "the columns are separated by a line")
	assert.Less(t, strings.Index(row, "show repo"), strings.Index(row, "git status --short"))
}
