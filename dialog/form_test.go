package dialog

import (
	"errors"
	"io"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/charmbracelet/bubbles/cursor"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/knqyf263/pet/ui"
	"github.com/muesli/termenv"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var ansiPattern = regexp.MustCompile(`\x1b\[[0-9;?]*[a-zA-Z]`)

// stripANSI removes styling, which lipgloss drops when not on a terminal.
func stripANSI(s string) string {
	return ansiPattern.ReplaceAllString(s, "")
}

// bodyLines returns the panel content, one plain entry per line.
func bodyLines(m *form) []string {
	lines := m.body()
	for i := range lines {
		lines[i] = stripANSI(lines[i])
	}
	return lines
}

func key(s string) tea.KeyMsg {
	switch s {
	case "tab":
		return tea.KeyMsg{Type: tea.KeyTab}
	case "shift+tab":
		return tea.KeyMsg{Type: tea.KeyShiftTab}
	case "enter":
		return tea.KeyMsg{Type: tea.KeyEnter}
	case "alt+enter":
		return tea.KeyMsg{Type: tea.KeyEnter, Alt: true}
	case "ctrl+j":
		return tea.KeyMsg{Type: tea.KeyCtrlJ}
	case "ctrl+k":
		return tea.KeyMsg{Type: tea.KeyCtrlK}
	case "ctrl+h":
		return tea.KeyMsg{Type: tea.KeyCtrlH}
	case "ctrl+l":
		return tea.KeyMsg{Type: tea.KeyCtrlL}
	case "ctrl+r":
		return tea.KeyMsg{Type: tea.KeyCtrlR}
	case "ctrl+n":
		return tea.KeyMsg{Type: tea.KeyCtrlN}
	case "ctrl+p":
		return tea.KeyMsg{Type: tea.KeyCtrlP}
	case "ctrl+space":
		return tea.KeyMsg{Type: tea.KeyCtrlAt}
	case "ctrl+w":
		return tea.KeyMsg{Type: tea.KeyCtrlW}
	case "esc":
		return tea.KeyMsg{Type: tea.KeyEsc}
	case "up":
		return tea.KeyMsg{Type: tea.KeyUp}
	case "down":
		return tea.KeyMsg{Type: tea.KeyDown}
	case "left":
		return tea.KeyMsg{Type: tea.KeyLeft}
	case "right":
		return tea.KeyMsg{Type: tea.KeyRight}
	}
	return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)}
}

// press sends each key to the form and returns the resulting model.
func press(m *form, keys ...string) *form {
	for _, k := range keys {
		next, _ := m.Update(key(k))
		m = next.(*form)
	}
	return m
}

func TestFormPrefillsDefaults(t *testing.T) {
	m := newForm(Content{Command: "git log <branch=main> <author>"}, []Field{
		{Label: "branch", Value: "main"},
		{Label: "author"},
	}, 0, nil)

	require.Len(t, m.fields, 2)
	assert.Equal(t, "main", m.fields[0].input.Value())
	assert.Equal(t, "", m.fields[1].input.Value())
	assert.Equal(t, 0, m.focus)
	assert.True(t, m.fields[0].input.Focused())
}

func TestFormShowsFirstAlternative(t *testing.T) {
	m := testForm("echo <who=|_alice_||_bob_|>", 0)

	require.Len(t, m.fields, 1)
	assert.Equal(t, []string{"alice", "bob"}, m.fields[0].options)
	assert.Equal(t, "alice", m.fields[0].input.Value())
}

func TestFormMoveFocus(t *testing.T) {
	m := testForm("echo <a> <b> <c>", 0)

	m = press(m, "tab")
	assert.Equal(t, 1, m.focus)
	assert.False(t, m.fields[0].input.Focused())
	assert.True(t, m.fields[1].input.Focused())

	m = press(m, "down")
	assert.Equal(t, 2, m.focus)

	m = press(m, "tab")
	assert.Equal(t, 0, m.focus, "tab wraps around")

	m = press(m, "shift+tab")
	assert.Equal(t, 2, m.focus, "shift+tab wraps backwards")

	m = press(m, "up")
	assert.Equal(t, 1, m.focus)
}

func TestFormMoveFocusWithoutFields(t *testing.T) {
	m := testForm("echo hi", 0)
	assert.NotPanics(t, func() { press(m, "tab", "up", "left", "right") })
	assert.Equal(t, 0, m.focus)
}

func TestFormCycleOptions(t *testing.T) {
	m := testForm("echo <who=|_alice_||_bob_||_carol_|>", 0)

	m = press(m, "right")
	assert.Equal(t, 1, m.fields[0].option)
	assert.Equal(t, "bob", m.fields[0].input.Value())

	m = press(m, "right", "right")
	assert.Equal(t, 0, m.fields[0].option, "cycles forward around the end")
	assert.Equal(t, "alice", m.fields[0].input.Value())

	m = press(m, "left")
	assert.Equal(t, 2, m.fields[0].option, "cycles backward around the start")
	assert.Equal(t, "carol", m.fields[0].input.Value())
}

func TestFormCycleIgnoredWithoutOptions(t *testing.T) {
	m := testForm("echo <a=1>", 0)
	m = press(m, "right", "left")
	assert.Equal(t, 0, m.fields[0].option)
	assert.Equal(t, "1", m.fields[0].input.Value())
}

func TestFormTyping(t *testing.T) {
	m := testForm("echo <a>", 0)
	m = press(m, "h", "i")
	assert.Equal(t, "hi", m.fields[0].input.Value())
}

func TestFormEnterSubmits(t *testing.T) {
	m := testForm("echo <a> <b>", 0)
	m = press(m, "x", "tab", "y", "enter")

	assert.True(t, m.done)
	assert.False(t, m.cancel)
	assert.Equal(t, []Parameter{{"a", "x"}, {"b", "y"}}, m.collect())
}

func TestFormMoveFocusWithTabAndArrows(t *testing.T) {
	m := testForm("echo <a> <b> <c>", 0)

	m = press(m, "down")
	assert.Equal(t, 1, m.focus)

	m = press(m, "down")
	assert.Equal(t, 2, m.focus)

	m = press(m, "down")
	assert.Equal(t, 0, m.focus, "down wraps around")

	m = press(m, "up")
	assert.Equal(t, 2, m.focus, "up wraps backwards")

	m = press(m, "up")
	assert.Equal(t, 1, m.focus)

	m = press(m, "tab")
	assert.Equal(t, 2, m.focus)

	m = press(m, "shift+tab")
	assert.Equal(t, 1, m.focus)

	m = press(m, "ctrl+j")
	assert.Equal(t, 2, m.focus, "ctrl+j moves down a field")

	m = press(m, "ctrl+k")
	assert.Equal(t, 1, m.focus, "ctrl+k moves up a field")

	m = press(m, "ctrl+n")
	assert.Equal(t, 2, m.focus, "ctrl+n moves down a field")

	m = press(m, "ctrl+p")
	assert.Equal(t, 1, m.focus, "ctrl+p moves up a field")
}

func TestFormCancel(t *testing.T) {
	for _, k := range []string{"esc", "ctrl+c"} {
		t.Run(k, func(t *testing.T) {
			m := testForm("echo <a>", 0)
			m = press(m, k)
			assert.True(t, m.cancel)
			assert.False(t, m.done)
		})
	}
}

func TestFormResize(t *testing.T) {
	m := testForm("echo <branch>", 0)
	next, _ := m.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	m = next.(*form)

	assert.Equal(t, 120, m.width)
	// The value area is the panel content minus the marker, the label column
	// and the gap between them.
	assert.Equal(t, m.contentWidth()-len("branch")-5, m.fields[0].input.Width)
	assert.Equal(t, 72, m.panelWidth(), "the popup stays narrow on a wide terminal")

	next, _ = m.Update(tea.WindowSizeMsg{Width: 0})
	assert.Equal(t, 120, next.(*form).width, "a zero width is ignored")
}

func TestFormNarrowTerminalKeepsSpaceForTheValue(t *testing.T) {
	m := testForm("echo <a>", 8)
	assert.GreaterOrEqual(t, m.fields[0].input.Width, 10)
}

func TestFormView(t *testing.T) {
	m := newForm(Content{Description: "Git: current branch", Command: "echo <branch=main> <who=|_alice_||_bob_|>"},
		fieldsOf(ParseParams("echo <branch=main> <who=|_alice_||_bob_|>")), 80, nil)

	plain := strings.Join(bodyLines(m), "\n")
	assert.Contains(t, plain, "Git: current branch\n", "the description comes first")
	assert.Contains(t, plain, "echo main alice", "the command is previewed with the defaults")
	assert.Contains(t, plain, focusMarker+" branch  main")
	assert.Contains(t, plain, "  who     alice  (1/2)")
	assert.Contains(t, plain, "left/right change")
	assert.Contains(t, plain, "esc cancel")
}

func TestFormViewWithoutDescription(t *testing.T) {
	m := testForm("echo <a=1>", 60)
	assert.Contains(t, bodyLines(m)[0], "echo 1", "the preview is the first line")
}

func TestFormPreviewFollowsTyping(t *testing.T) {
	m := testForm("git log <branch=main> --author=<who>", 60)
	assert.Contains(t, stripANSI(m.View()), "git log main --author=")

	m = press(m, "tab", "a", "l", "i", "c", "e")

	plain := stripANSI(m.View())
	assert.Contains(t, plain, "git log main --author=alice")
}

func TestFormPreviewFollowsOptionCycling(t *testing.T) {
	m := testForm("echo <who=|_alice_||_bob_|>", 60)
	assert.Contains(t, stripANSI(m.View()), "echo alice")

	m = press(m, "right")
	assert.Contains(t, stripANSI(m.View()), "echo bob")
}

func TestFormPreviewShowsEmptyValues(t *testing.T) {
	m := testForm(`find <path=.> -iname "<name>*_test.go"`, 60)
	assert.Contains(t, stripANSI(m.View()), `find . -iname "<name>*_test.go"`)

	m = press(m, "tab", "m", "a", "i", "n")
	assert.Contains(t, stripANSI(m.View()), `find . -iname "main*_test.go"`)
}

func TestFormPreviewColoursParameters(t *testing.T) {
	previous := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(termenv.ANSI256)
	t.Cleanup(func() { lipgloss.SetColorProfile(previous) })

	view := testForm("echo <a> <b=2>", 40).View()

	assert.Contains(t, view, "\x1b[1;38;5;212m<a>\x1b[0m", "an empty parameter shows its name")
	assert.Contains(t, view, "\x1b[1;38;5;212m2\x1b[0m", "a filled value keeps the accent")
	assert.Contains(t, view, "\x1b[38;5;252mecho \x1b[0m", "the command text uses its own colour")
	assert.Contains(t, stripANSI(view), "echo <a> 2")
}

func TestFormPreviewWrapsLongCommands(t *testing.T) {
	command := "echo <a> " + strings.Repeat("padding ", 10)
	narrow := newForm(Content{Command: command}, []Field{{Label: "a", Value: "x"}}, 30, nil)

	plain := stripANSI(narrow.View())
	for _, line := range strings.Split(plain, "\n") {
		assert.LessOrEqual(t, ui.Width(line), 30, "no line may exceed the terminal width")
	}
	assert.Greater(t, strings.Count(plain, "\n"), 6, "the long command takes several lines")
}

func TestFormPreviewIsCappedToTheTerminal(t *testing.T) {
	command := "echo <a>\n" + strings.Repeat("filler\n", 30)
	m := newForm(Content{Command: command}, fieldsOf(ParseParams(command)), 40, nil)
	m.height = 12

	plain := stripANSI(m.View())
	assert.Contains(t, plain, "...", "the capped preview is marked")
	assert.LessOrEqual(t, strings.Count(plain, "\n")+1, 12, "the form stays inside the terminal")
}

func TestFormRendersACentredPanel(t *testing.T) {
	m := testForm("echo <a>", 60)
	m.height = 20

	view := stripANSI(m.View())
	lines := strings.Split(view, "\n")
	require.Len(t, lines, 20, "the frame fills the alternate screen")
	for _, line := range lines {
		assert.LessOrEqual(t, ui.Width(line), 60)
	}

	for _, corner := range []string{"╭", "╮", "╰", "╯"} {
		assert.Contains(t, view, corner, "the panel has rounded corners")
	}

	margin := (m.width - m.panelWidth()) / 2
	assert.Contains(t, view, strings.Repeat(" ", margin)+"╭", "the panel is centred")
}

func TestFormViewHasOneLinePerParameter(t *testing.T) {
	m := testForm("kubectl <verb=get> <kind=pods> <name=|_web_||_api_|>", 80)

	// command, blank, three parameters, blank, help
	assert.Len(t, m.body(), 7)
}

func TestFormViewHidesOptionHintWithoutDefaults(t *testing.T) {
	m := testForm("echo <a> <b>", 80)
	assert.NotContains(t, m.View(), "left/right change")
	assert.NotContains(t, m.View(), "(")
}

func TestFormViewMovesTheMarker(t *testing.T) {
	m := testForm("echo <a=1> <b=2>", 60)
	assert.Contains(t, stripANSI(m.View()), focusMarker+" a  1")
	assert.Contains(t, stripANSI(m.View()), "  b  2")

	m = press(m, "tab")
	assert.Contains(t, stripANSI(m.View()), "  a  1")
	assert.Contains(t, stripANSI(m.View()), focusMarker+" b  2")
}

func TestFormViewCounterFollowsTheValue(t *testing.T) {
	m := testForm("echo <x=|_one_||_two_|>", 60)
	assert.Contains(t, stripANSI(m.View()), focusMarker+" x  one  (1/2)")

	m = press(m, "right")
	assert.Contains(t, stripANSI(m.View()), focusMarker+" x  two  (2/2)")
}

func TestFormBlinkingCursorKeepsTheBand(t *testing.T) {
	previous := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(termenv.ANSI256)
	t.Cleanup(func() { lipgloss.SetColorProfile(previous) })

	m := testForm("echo <a>", 60)
	m = press(m, "x")

	visible := m.fieldLine(0)
	m.fields[0].input.Cursor.Blink = true
	hidden := m.fieldLine(0)

	assert.Equal(t, ansi.Strip(visible), ansi.Strip(hidden), "the row does not shift")
	assert.NotContains(t, hidden, "\x1b[0m ", "the band has no gap while the cursor is hidden")
}

func TestFormPreviewKeepsNewlines(t *testing.T) {
	m := newForm(Content{Command: "echo a\necho <b>"}, []Field{{Label: "b", Value: "b"}}, 40, nil)
	assert.Contains(t, strings.Join(bodyLines(m), "\n"), "echo a\necho b")
}

func TestRunNeedsATerminal(t *testing.T) {
	in, out, err := os.Pipe()
	require.NoError(t, err)
	defer in.Close()
	defer out.Close()

	_, err = Run(Content{Command: "echo <a>"}, ParseParams("echo <a>"), in, io.Discard)
	assert.ErrorContains(t, err, "needs a terminal")
}

func TestFormIgnoresMessagesWithoutFields(t *testing.T) {
	m := testForm("echo hi", 0)
	assert.NotPanics(t, func() {
		next, _ := m.Update(cursor.BlinkMsg{})
		next, _ = next.Update(tea.WindowSizeMsg{Width: 80})
		next.(*form).View()
	})
}

// testForm builds a form for command with its parameters parsed.
func testForm(command string, width int) *form {
	return newForm(Content{Command: command}, fieldsOf(ParseParams(command)), width, nil)
}

func TestFormEnterRunsAndAltEnterInserts(t *testing.T) {
	m := testForm("echo <a=1>", 60)
	m = press(m, "enter")
	assert.True(t, m.done)
	assert.False(t, m.insert, "enter asks for the command to be run")

	m = testForm("echo <a=1>", 60)
	m = press(m, "alt+enter")
	assert.True(t, m.done)
	assert.True(t, m.insert, "alt+enter asks for the command back")
}

func TestFormHelpNamesTheActions(t *testing.T) {
	m := newForm(Content{Command: "echo <a>", EnterHint: "copy", InsertHint: "print"}, fieldsOf(ParseParams("echo <a>")), 60, nil)
	help := stripANSI(m.View())
	assert.Contains(t, help, "enter copy")
	assert.Contains(t, help, "alt+enter print")
}

func TestFormHelpCollapsesTheSameAction(t *testing.T) {
	m := newForm(Content{Command: "echo <a>", EnterHint: "insert", InsertHint: "insert"}, fieldsOf(ParseParams("echo <a>")), 60, nil)
	help := stripANSI(m.View())

	assert.Contains(t, help, "enter insert")
	assert.NotContains(t, help, "alt+enter")
}

func TestFormHelpMentionsCyclingOnlyWhenUseful(t *testing.T) {
	m := testForm("echo <a> <b=|_one_||_two_|>", 80)
	assert.Contains(t, stripANSI(m.View()), "left/right change")

	plain := testForm("echo <a> <b>", 80)
	assert.NotContains(t, stripANSI(plain.View()), "left/right change")
}

func TestFormArrowsMoveTheCaretWithoutOptions(t *testing.T) {
	m := testForm("echo <a>", 40)
	m = press(m, "x", "y", "left", "Z")

	assert.Equal(t, "xZy", m.fields[0].input.Value(), "left moves the caret, it does not cycle")
}

func TestFormArrowsCycleWithOptions(t *testing.T) {
	m := testForm("echo <a=|_one_||_two_|>", 40)
	m = press(m, "left")

	assert.Equal(t, "two", m.fields[0].input.Value(), "left cycles when there is something to cycle")
}

func TestFormFocusedRowFitsThePanel(t *testing.T) {
	m := testForm("rg -n --hidden --glob '!.git' '<query=TODO|FIXME|HACK>' '<path=.>'", 100)

	// The input draws its cursor past the end of its width, so the band would
	// wrap onto the next line if the row were one cell too wide.
	assert.Equal(t, m.contentWidth(), ansi.StringWidth(m.fieldLine(0)))
	for i, line := range m.body() {
		assert.LessOrEqual(t, ansi.StringWidth(line), m.contentWidth(), "line %d is too wide", i)
	}
}

func TestRequiredFieldsStopTheCommitAndTakeTheFocus(t *testing.T) {
	m := newForm(Content{}, []Field{
		{Label: "Command", Required: true},
		{Label: "Description", Required: true},
	}, 60, nil)

	m = press(m, "ls", "enter")
	assert.False(t, m.done, "an empty required field stops the commit")
	assert.Equal(t, 1, m.focus, "the focus moves to the missing field")

	m = press(m, "list files", "enter")
	assert.True(t, m.done)
}

func TestOptionalFieldsMayStayEmpty(t *testing.T) {
	m := newForm(Content{}, []Field{
		{Label: "Command", Required: true, Value: "ls"},
		{Label: "Tag"},
	}, 60, nil)

	m = press(m, "enter")
	assert.True(t, m.done)
}

func TestValidatorKeepsTheWindowOpen(t *testing.T) {
	m := newForm(Content{}, []Field{{Label: "Command", Required: true}}, 60, nil)
	m.validate = func(values []string) error {
		if values[0] == "taken" {
			return errors.New("that description is taken")
		}
		return nil
	}

	m = press(m, "taken", "enter")
	assert.False(t, m.done, "the validator refused the commit")
	assert.Contains(t, strings.Join(bodyLines(m), "\n"), "that description is taken")

	m = press(m, "x")
	assert.NotContains(t, strings.Join(bodyLines(m), "\n"), "that description is taken",
		"typing clears the message")

	m = press(m, "enter")
	assert.True(t, m.done)
}

func TestABlinkDoesNotClearTheError(t *testing.T) {
	m := newForm(Content{}, []Field{{Label: "Command", Required: true}}, 60, nil)
	m.validate = func([]string) error { return errors.New("taken") }
	m = press(m, "x", "enter")
	require.False(t, m.done)

	// The cursor blinks while the window waits, and must not wipe the message.
	next, _ := m.Update(cursor.BlinkMsg{})
	m = next.(*form)
	assert.Contains(t, strings.Join(bodyLines(m), "\n"), "taken")
}

func TestCtrlHAndCtrlLMoveTheCaret(t *testing.T) {
	m := newForm(Content{}, []Field{
		{Label: "Command", Value: "abc"},
		{Label: "Description"},
	}, 60, nil)
	require.Equal(t, 3, m.fields[0].input.Position(), "the caret starts at the end")

	m = press(m, "ctrl+h")
	assert.Equal(t, 2, m.fields[0].input.Position(), "ctrl+h moves left")
	assert.Equal(t, 0, m.focus, "the field focus stays put")

	m = press(m, "ctrl+l")
	assert.Equal(t, 3, m.fields[0].input.Position(), "ctrl+l moves right")
	assert.Equal(t, 0, m.focus)
}

func TestCtrlWDoesNotDeleteAWord(t *testing.T) {
	m := newForm(Content{}, []Field{{Label: "Command", Value: "one two"}}, 60, nil)

	m = press(m, "ctrl+w")
	assert.Equal(t, "one two", m.fields[0].input.Value(), "word deletion is not bound")
}

func TestCtrlRClearsEveryField(t *testing.T) {
	m := newForm(Content{}, []Field{
		{Label: "Command", Value: "echo one"},
		{Label: "Description", Value: "one"},
	}, 60, nil)
	m = press(m, "tab")
	require.Equal(t, 1, m.focus)

	m = press(m, "ctrl+r")
	assert.Empty(t, m.fields[0].input.Value())
	assert.Empty(t, m.fields[1].input.Value())
	assert.Equal(t, 0, m.focus, "the focus goes back to the first field")
}

func TestFocusStartsTheBlink(t *testing.T) {
	m := newForm(Content{}, []Field{
		{Label: "A", Value: "a"},
		{Label: "B", Value: "b"},
	}, 60, nil)

	next, cmd := m.Update(tea.KeyMsg{Type: tea.KeyTab})
	m = next.(*form)

	assert.Equal(t, 1, m.focus)
	assert.NotNil(t, cmd, "the new cursor is told to blink")
	assert.False(t, m.fields[1].input.Cursor.Blink, "the caret starts visible")
}
