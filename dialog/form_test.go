package dialog

import (
	"io"
	"os"
	"testing"

	"github.com/charmbracelet/bubbles/cursor"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func key(s string) tea.KeyMsg {
	switch s {
	case "tab":
		return tea.KeyMsg{Type: tea.KeyTab}
	case "shift+tab":
		return tea.KeyMsg{Type: tea.KeyShiftTab}
	case "enter":
		return tea.KeyMsg{Type: tea.KeyEnter}
	case "ctrl+j":
		return tea.KeyMsg{Type: tea.KeyCtrlJ}
	case "ctrl+k":
		return tea.KeyMsg{Type: tea.KeyCtrlK}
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
	m := newForm("git log <branch=main> <author>", []Parameter{
		{"branch", "main"},
		{"author", ""},
	}, 0)

	require.Len(t, m.fields, 2)
	assert.Equal(t, "main", m.fields[0].input.Value())
	assert.Equal(t, "", m.fields[1].input.Value())
	assert.Equal(t, 0, m.focus)
	assert.True(t, m.fields[0].input.Focused())
}

func TestFormShowsFirstAlternative(t *testing.T) {
	m := newForm("echo <who=|_alice_||_bob_|>", ParseParams("echo <who=|_alice_||_bob_|>"), 0)

	require.Len(t, m.fields, 1)
	assert.Equal(t, []string{"alice", "bob"}, m.fields[0].options)
	assert.Equal(t, "alice", m.fields[0].input.Value())
}

func TestFormMoveFocus(t *testing.T) {
	m := newForm("echo <a> <b> <c>", ParseParams("echo <a> <b> <c>"), 0)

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
	m := newForm("echo hi", nil, 0)
	assert.NotPanics(t, func() { press(m, "tab", "up", "left", "right") })
	assert.Equal(t, 0, m.focus)
}

func TestFormCycleOptions(t *testing.T) {
	m := newForm("echo <who=|_alice_||_bob_||_carol_|>", ParseParams("echo <who=|_alice_||_bob_||_carol_|>"), 0)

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
	m := newForm("echo <a=1>", ParseParams("echo <a=1>"), 0)
	m = press(m, "right", "left")
	assert.Equal(t, 0, m.fields[0].option)
	assert.Equal(t, "1", m.fields[0].input.Value())
}

func TestFormTyping(t *testing.T) {
	m := newForm("echo <a>", ParseParams("echo <a>"), 0)
	m = press(m, "h", "i")
	assert.Equal(t, "hi", m.fields[0].input.Value())
}

func TestFormEnterSubmits(t *testing.T) {
	m := newForm("echo <a> <b>", ParseParams("echo <a> <b>"), 0)
	m = press(m, "x", "tab", "y", "enter")

	assert.True(t, m.done)
	assert.False(t, m.cancel)
	assert.Equal(t, []Parameter{{"a", "x"}, {"b", "y"}}, m.collect())
}

func TestFormMoveFocusWithControlKeys(t *testing.T) {
	m := newForm("echo <a> <b> <c>", ParseParams("echo <a> <b> <c>"), 0)

	m = press(m, "ctrl+j")
	assert.Equal(t, 1, m.focus)

	m = press(m, "ctrl+j")
	assert.Equal(t, 2, m.focus)

	m = press(m, "ctrl+j")
	assert.Equal(t, 0, m.focus, "ctrl+j wraps around")

	m = press(m, "ctrl+k")
	assert.Equal(t, 2, m.focus, "ctrl+k wraps backwards")

	m = press(m, "ctrl+k")
	assert.Equal(t, 1, m.focus)
}

func TestFormCancel(t *testing.T) {
	for _, k := range []string{"esc", "ctrl+c"} {
		t.Run(k, func(t *testing.T) {
			m := newForm("echo <a>", ParseParams("echo <a>"), 0)
			m = press(m, k)
			assert.True(t, m.cancel)
			assert.False(t, m.done)
		})
	}
}

func TestFormResize(t *testing.T) {
	m := newForm("echo <a>", ParseParams("echo <a>"), 0)
	next, _ := m.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	m = next.(*form)

	assert.Equal(t, 120, m.width)
	assert.Equal(t, 120, m.fields[0].input.Width)

	next, _ = m.Update(tea.WindowSizeMsg{Width: 0})
	assert.Equal(t, 120, next.(*form).width, "a zero width is ignored")
}

func TestFormView(t *testing.T) {
	m := newForm("echo <branch=main> <who=|_alice_||_bob_|>",
		ParseParams("echo <branch=main> <who=|_alice_||_bob_|>"), 0)

	view := m.View()
	assert.Contains(t, view, "Command")
	assert.Contains(t, view, "echo <branch=main> <who=|_alice_||_bob_|>")
	assert.Contains(t, view, "branch")
	assert.Contains(t, view, "who")
	assert.Contains(t, view, "1/2, left/right to change")
	assert.Contains(t, view, "esc cancel")
}

func TestFormViewEscapesNewlines(t *testing.T) {
	m := newForm("echo a\necho <b>", ParseParams("echo a\necho <b>"), 0)
	assert.Contains(t, m.View(), `echo a\necho <b>`)
}

func TestRunNeedsATerminal(t *testing.T) {
	in, out, err := os.Pipe()
	require.NoError(t, err)
	defer in.Close()
	defer out.Close()

	_, err = Run("echo <a>", ParseParams("echo <a>"), in, io.Discard)
	assert.ErrorContains(t, err, "needs a terminal")
}

func TestFormIgnoresMessagesWithoutFields(t *testing.T) {
	m := newForm("echo hi", nil, 0)
	assert.NotPanics(t, func() {
		next, _ := m.Update(cursor.BlinkMsg{})
		next, _ = next.Update(tea.WindowSizeMsg{Width: 80})
		next.(*form).View()
	})
}
