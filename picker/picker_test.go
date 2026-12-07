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
	"github.com/knqyf263/pet/theme"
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

// scrollbarModel builds a list long enough to scroll at the usual size.
func scrollbarModel(t *testing.T) *model {
	t.Helper()
	return longList(t, 30)
}

// longList builds a model with total snippets at the usual size.
func longList(t *testing.T, total int) *model {
	t.Helper()

	list := make([]snippet.SnippetInfo, total)
	for i := range list {
		list[i] = snippet.SnippetInfo{Description: "item", Command: "cmd"}
	}

	m := newModel(list, Options{})
	m.resize(80, 24)
	return m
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
	require.GreaterOrEqual(t, len(lines), 9)
	assert.Contains(t, ansi.Strip(lines[0]), "1/1", "the match count is in the search line")
	assert.Contains(t, ansi.Strip(lines[1]), "─", "the search field has a divider")
	assert.Equal(t, "", strings.TrimSpace(ansi.Strip(lines[2])), "the list has room to breathe")
	assert.Contains(t, ansi.Strip(lines[3]), "DESCRIPTION")
	assert.Contains(t, ansi.Strip(lines[4]), "echo one", "the first row is the snippet")

	view := ansi.Strip(m.View())
	label := strings.Index(view, previewLabel)
	preview := strings.LastIndex(view, "echo one")
	status := strings.Index(view, "enter")
	assert.Greater(t, preview, label, "the preview follows its label")
	assert.Less(t, preview, status, "the status line follows the preview")
}

func TestDividerUsesLineCharacters(t *testing.T) {
	assert.Equal(t, strings.Repeat("─", 5), divider(5), "the divider is unstyled")
}

func TestSelectedRowUsesABand(t *testing.T) {
	previous := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(termenv.ANSI256)
	t.Cleanup(func() { lipgloss.SetColorProfile(previous) })

	m := testModel(t, Options{})
	row := m.row(0, 80)

	assert.Contains(t, row, "48;5;237m", "the cursor row has a background")
	assert.Contains(t, row, cursorBar, "the cursor row has an accent bar")
}

func TestHeaderIsMuted(t *testing.T) {
	previous := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(termenv.ANSI256)
	t.Cleanup(func() { lipgloss.SetColorProfile(previous) })

	m := testModel(t, Options{})
	header := m.headerLine(80)

	assert.Contains(t, header, "\x1b[38;5;245m")
	assert.NotContains(t, header, cursorBar, "the header has no cursor bar")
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
	assert.Equal(t, columnOf(t, header, "DESCRIPTION"), columnOf(t, row, "one"))
	assert.Equal(t, columnOf(t, header, "COMMAND"), columnOf(t, row, "echo one"))
}

// columnOf returns the screen column where text starts, not its byte offset.
func columnOf(t *testing.T, line, text string) int {
	t.Helper()
	index := strings.Index(line, text)
	require.GreaterOrEqual(t, index, 0, "%q is not in %q", text, line)
	return ansi.StringWidth(line[:index])
}

func TestPreviewStylesParameters(t *testing.T) {
	previous := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(termenv.ANSI256)
	t.Cleanup(func() { lipgloss.SetColorProfile(previous) })

	list := []snippet.SnippetInfo{{Command: "echo <name> <path=/tmp>"}}
	m := newModel(list, Options{})
	m.resize(80, 24)

	view := m.View()
	assert.Contains(t, view, "\x1b[1;38;5;212m<name>\x1b[0m")
	assert.Contains(t, view, "\x1b[1;38;5;212m<path=/tmp>\x1b[0m")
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

	assert.Contains(t, header, "DESCRIPTION")
	assert.Contains(t, header, "COMMAND")
	assert.NotContains(t, header, "Tags", "tags are shown in the preview")
	assert.NotContains(t, header, "│", "the columns are separated by a gap")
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
	assert.Contains(t, ansi.Strip(lines[len(lines)-1]), "#git  #vcs")
}

func TestUnselectedRowUsesTheColumnColours(t *testing.T) {
	previous := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(termenv.ANSI256)
	t.Cleanup(func() { lipgloss.SetColorProfile(previous) })

	m := testModel(t, Options{Color: true})
	row := m.row(1, 80)

	assert.Contains(t, row, "\x1b[38;5;245m", "the description uses its colour")
	_, command, found := strings.Cut(row, "\x1b[0m")
	require.True(t, found)
	assert.Contains(t, command, "\x1b[38;5;252m", "the command uses its own colour")
}

func TestColorOffLeavesTheRowsPlain(t *testing.T) {
	m := testModel(t, Options{})

	assert.NotContains(t, m.row(1, 80), "\x1b[", "no colour when color is off")
}

func TestThemeColoursEverySurface(t *testing.T) {
	previous := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(termenv.ANSI256)
	t.Cleanup(func() { lipgloss.SetColorProfile(previous) })

	list := []snippet.SnippetInfo{
		{Description: "one", Command: "echo <a>", Tag: []string{"tag"}},
		{Description: "two", Command: "ls"},
	}
	m := newModel(list, Options{Color: true, Theme: theme.Theme{
		Accent: "45", Text: "46", Description: "47", Command: "48",
		Tag: "49", Muted: "50", Dim: "51", Selection: "52",
	}})
	m.resize(80, 24)
	view := m.View()

	assert.Contains(t, view, "\x1b[1;38;5;45mSnippets> ", "the prompt uses the accent")
	assert.Contains(t, view, "\x1b[38;5;51m─", "the divider uses dim")
	assert.Contains(t, view, "\x1b[38;5;50mDESCRIPTION", "the header uses muted")
	assert.Contains(t, view, "\x1b[38;5;47mtwo", "the description uses its colour")
	assert.Contains(t, view, "\x1b[38;5;48mls", "the command uses its colour")
	assert.Contains(t, view, "\x1b[1;38;5;45m<a>", "the placeholder uses the accent")
	assert.Contains(t, view, "\x1b[38;5;49m#tag", "the tags use their colour")
	assert.Contains(t, view, "\x1b[38;5;46menter", "the key hints use the text colour")
	assert.Contains(t, view, "38;5;46;48;5;52m", "the cursor row uses the selection colours")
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
	assert.NotContains(t, row, "│", "the columns are separated by a gap")
	assert.Less(t, strings.Index(row, "show repo"), strings.Index(row, "git status --short"))
}

func TestStatusLineDropsHintsThatDoNotFit(t *testing.T) {
	m := testModel(t, Options{})

	wide := ansi.Strip(m.statusLine(80))
	assert.Contains(t, wide, "alt+enter")

	narrow := ansi.Strip(m.statusLine(40))
	assert.Contains(t, narrow, "enter select", "the main action stays")
	assert.Contains(t, narrow, "esc cancel", "the escape hatch stays")
	assert.NotContains(t, narrow, "alt+enter", "the rare keys go first")
	assert.LessOrEqual(t, ansi.StringWidth(m.statusLine(40)), 40)
}

func TestFilterIsCaseInsensitiveInTheSnippetText(t *testing.T) {
	list := []snippet.SnippetInfo{{
		Description: "Search TODO/FIXME excluding .git",
		Command:     "rg -n --hidden '<query=TODO|FIXME>' '<path=.>'",
	}}
	m := newModel(list, Options{})
	m.resize(80, 24)

	for _, query := range []string{"todo", "TODO", "fixme", "FiXmE"} {
		setQuery(m, query)
		assert.NotEmpty(t, m.matches, "query %q finds the snippet", query)
	}
}

func TestFocusedRowHighlightsTheMatch(t *testing.T) {
	previous := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(termenv.ANSI256)
	t.Cleanup(func() { lipgloss.SetColorProfile(previous) })

	list := []snippet.SnippetInfo{{
		Description: "Search TODO/FIXME",
		Command:     "rg -n 'TODO|FIXME' file",
	}}
	m := newModel(list, Options{Color: true})
	m.resize(80, 24)
	setQuery(m, "todo")

	require.NotEmpty(t, m.matches)
	assert.Contains(t, m.row(0, 80),
		"\x1b[1;38;5;212;48;5;237mTODO\x1b[0m",
		"the match uses the accent on the selection band")
}

func TestRowHighlightsTheCommand(t *testing.T) {
	previous := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(termenv.ANSI256)
	t.Cleanup(func() { lipgloss.SetColorProfile(previous) })

	list := []snippet.SnippetInfo{{
		Description: "Search TODO/FIXME",
		Command:     "rg -n 'TODO|FIXME' file",
	}}
	m := newModel(list, Options{Color: true})
	m.resize(80, 24)
	setQuery(m, "rg")

	require.NotEmpty(t, m.matches)
	assert.Contains(t, m.row(0, 80),
		"\x1b[1;38;5;212;48;5;237mrg\x1b[0m",
		"a command match is highlighted too")
}

func TestUnselectedRowHighlightsWithoutTheBand(t *testing.T) {
	previous := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(termenv.ANSI256)
	t.Cleanup(func() { lipgloss.SetColorProfile(previous) })

	list := []snippet.SnippetInfo{
		{Description: "Search TODO/FIXME", Command: "rg TODO file"},
		{Description: "Search TODO again", Command: "grep TODO file"},
	}
	m := newModel(list, Options{Color: true})
	m.resize(80, 24)
	setQuery(m, "todo")

	require.Len(t, m.matches, 2)
	assert.Contains(t, m.row(1, 80), "\x1b[1;38;5;212mTODO\x1b[0m",
		"the unselected row highlights with the plain accent")
}

func TestRowHighlightsMultilineCommands(t *testing.T) {
	previous := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(termenv.ANSI256)
	t.Cleanup(func() { lipgloss.SetColorProfile(previous) })

	list := []snippet.SnippetInfo{{
		Description: "two lines",
		Command:     "echo first\necho second",
	}}
	m := newModel(list, Options{Color: true})
	m.resize(80, 24)
	setQuery(m, "second")

	require.NotEmpty(t, m.matches)
	assert.Contains(t, m.row(0, 80),
		"\x1b[1;38;5;212;48;5;237msecond\x1b[0m",
		"positions survive the newline the column shows as \\n")
}

func TestRowsAreNotHighlightedWithoutColor(t *testing.T) {
	list := []snippet.SnippetInfo{
		{Description: "Search TODO/FIXME", Command: "rg TODO file"},
		{Description: "Search TODO again", Command: "grep TODO file"},
	}
	m := newModel(list, Options{})
	m.resize(80, 24)
	setQuery(m, "todo")

	require.Len(t, m.matches, 2)
	assert.NotContains(t, m.row(1, 80), "\x1b[", "the row stays plain")
	assert.NotContains(t, m.row(0, 80), "\x1b[1;38;5;212;48;5;237m",
		"no match highlight without colour")
}

func TestRowHighlightsEveryOccurrence(t *testing.T) {
	previous := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(termenv.ANSI256)
	t.Cleanup(func() { lipgloss.SetColorProfile(previous) })

	list := []snippet.SnippetInfo{{
		Description: "Nix flake update all inputs",
		Command:     "cd /home/josh/NixConfig && nix flake update",
	}}
	m := newModel(list, Options{Color: true})
	m.resize(100, 24)
	setQuery(m, "nix")

	require.NotEmpty(t, m.matches)
	row := m.row(0, 100)
	assert.Equal(t, 3, strings.Count(row, "\x1b[1;38;5;212;48;5;237m"),
		"the description and both NixConfig and nix in the command are highlighted")
}

func TestFuzzyQueryFallsBackToTheMatchedPositions(t *testing.T) {
	previous := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(termenv.ANSI256)
	t.Cleanup(func() { lipgloss.SetColorProfile(previous) })

	list := []snippet.SnippetInfo{{Description: "Nix flake", Command: "update"}}
	m := newModel(list, Options{Color: true})
	m.resize(80, 24)
	setQuery(m, "nxf")

	require.NotEmpty(t, m.matches)
	row := m.row(0, 80)
	assert.Equal(t, 3, strings.Count(row, "\x1b[1;38;5;212;48;5;237m"),
		"the fuzzy alignment marks three characters")
}

func TestScrollbarIsHiddenWhenEverythingFits(t *testing.T) {
	m := testModel(t, Options{})

	assert.Nil(t, m.scrollbar(), "a short list needs no scrollbar")
}

func TestScrollbarThumbScalesWithTheList(t *testing.T) {
	rows := longList(t, 10).listHeight()

	for _, tt := range []struct {
		total int
		want  int
	}{
		{10, 0},
		{11, rows - 1},
		{20, rows / 2},
		{30, rows * rows / 30},
		{60, 1},
	} {
		bar := longList(t, tt.total).scrollbar()
		thumb := 0
		for _, cell := range bar {
			if ansi.Strip(cell) == " "+scrollThumb {
				thumb++
			}
		}
		assert.Equal(t, tt.want, thumb, "a list of %d", tt.total)
	}
}

func TestScrollbarFillsTheList(t *testing.T) {
	m := scrollbarModel(t)

	bar := m.scrollbar()
	require.Len(t, bar, m.listHeight())
	assert.Contains(t, ansi.Strip(bar[0]), scrollThumb, "the thumb starts at the top")
	assert.Contains(t, ansi.Strip(bar[len(bar)-1]), scrollTrack, "the rest is track")
}

func TestScrollbarFollowsTheOffset(t *testing.T) {
	m := scrollbarModel(t)
	m.move(-1)

	bar := m.scrollbar()
	require.NotEmpty(t, bar)
	assert.Contains(t, ansi.Strip(bar[len(bar)-1]), scrollThumb,
		"the thumb follows the cursor to the last row")
}

func TestScrollbarSitsAtTheRightEdge(t *testing.T) {
	m := scrollbarModel(t)
	bar := m.scrollbar()
	require.NotNil(t, bar)

	line := m.row(0, 80) + bar[0]
	assert.Equal(t, 80, ansi.StringWidth(line))
	assert.True(t, strings.HasSuffix(ansi.Strip(line), scrollThumb))
}

func TestViewFitsWithAScrollbar(t *testing.T) {
	m := scrollbarModel(t)
	m.resize(40, 12)

	for i, line := range strings.Split(m.View(), "\n") {
		assert.LessOrEqual(t, ansi.StringWidth(line), 40, "line %d is too wide", i)
	}
}

func TestPreviewShowsTheSavedOutput(t *testing.T) {
	list := []snippet.SnippetInfo{{
		Description: "show repo",
		Command:     "git status --short",
		Output:      "M internal/picker/picker.go",
	}}
	m := newModel(list, Options{})
	m.resize(80, 24)

	lines := m.previewLines(m.previewHeight(), 80)
	assert.Contains(t, ansi.Strip(strings.Join(lines, "\n")), "M internal/picker/picker.go")
}

func TestPreviewKeepsTheOutputOutWhenTheCommandFillsIt(t *testing.T) {
	list := []snippet.SnippetInfo{{
		Description: "long",
		Command:     "echo one\necho two\necho three\necho four\necho five\necho six",
		Output:      "hidden",
	}}
	m := newModel(list, Options{})
	m.resize(80, 24)

	lines := m.previewLines(2, 80)
	assert.NotContains(t, ansi.Strip(strings.Join(lines, "\n")), "hidden")
}

func TestCtrlEEditsTheHoveredSnippet(t *testing.T) {
	m := testModel(t, Options{})
	m.move(1)

	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyCtrlE})
	assert.NotNil(t, cmd)
	assert.True(t, m.done)
	assert.True(t, m.edit)
	assert.Equal(t, []string{"ls -la"}, chosen(m))
}

func TestCtrlJAndCtrlKMoveTheList(t *testing.T) {
	m := testModel(t, Options{})

	m.Update(tea.KeyMsg{Type: tea.KeyCtrlJ})
	assert.Equal(t, 1, m.cursor)

	m.Update(tea.KeyMsg{Type: tea.KeyCtrlK})
	assert.Equal(t, 0, m.cursor)
}

func TestPickerStartsTheBlink(t *testing.T) {
	m := newModel(testSnippets(), Options{})
	assert.NotNil(t, m.Init(), "the search line cursor blinks")
}

func TestCtrlNStillMovesTheList(t *testing.T) {
	m := testModel(t, Options{})

	m.Update(tea.KeyMsg{Type: tea.KeyCtrlN})
	assert.Equal(t, 1, m.cursor)
}

func TestCtrlRClearsTheQuery(t *testing.T) {
	m := testModel(t, Options{})
	setQuery(m, "git")
	require.Less(t, len(m.matches), 3, "the query filters the list")

	m.Update(tea.KeyMsg{Type: tea.KeyCtrlR})
	assert.Empty(t, m.input.Value())
	assert.Len(t, m.matches, 3)
	assert.Equal(t, 0, m.cursor)
}

func TestPickerCaretUsesThePickerRenderer(t *testing.T) {
	m := newModel(testSnippets(), Options{})

	assert.Equal(t, m.styles.Selection, m.input.Cursor.Style,
		"the caret must not fall back to the default renderer")
}

func TestCtrlHAndCtrlLMoveTheQueryCaret(t *testing.T) {
	m := newModel(testSnippets(), Options{})
	m.resize(80, 24)
	setQuery(m, "abc")
	m.input.CursorEnd()
	require.Equal(t, 3, m.input.Position())

	m.Update(tea.KeyMsg{Type: tea.KeyCtrlH})
	assert.Equal(t, 2, m.input.Position(), "ctrl+h moves the caret left")
	assert.Equal(t, 0, m.cursor, "the list cursor stays put")

	m.Update(tea.KeyMsg{Type: tea.KeyCtrlL})
	assert.Equal(t, 3, m.input.Position(), "ctrl+l moves the caret right")
}

func TestCtrlWDoesNotDeleteInTheQuery(t *testing.T) {
	m := newModel(testSnippets(), Options{})
	setQuery(m, "one two")
	m.input.CursorEnd()

	m.Update(tea.KeyMsg{Type: tea.KeyCtrlW})
	assert.Equal(t, "one two", m.input.Value(), "word deletion is not bound")
}

func TestCtrlEEditsEveryMarkedSnippet(t *testing.T) {
	m := testModel(t, Options{})

	m.Update(tea.KeyMsg{Type: tea.KeyTab})
	m.Update(tea.KeyMsg{Type: tea.KeyTab})
	m.Update(tea.KeyMsg{Type: tea.KeyCtrlE})

	assert.True(t, m.edit)
	assert.Equal(t, []string{"git status --short", "ls -la"}, chosen(m))
}
