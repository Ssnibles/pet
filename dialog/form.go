package dialog

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/mattn/go-runewidth"
	"golang.org/x/term"
)

// ErrCanceled is returned when the user leaves the form without filling it in.
var ErrCanceled = errors.New("canceled")

var (
	labelStyle   = lipgloss.NewStyle().Bold(true)
	focusedStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("212"))
	dimStyle     = lipgloss.NewStyle().Faint(true)
	helpStyle    = lipgloss.NewStyle().Faint(true)
)

const defaultWidth = 60

// field is one parameter row. A field with options is cycled with the arrow
// keys and remains editable.
type field struct {
	name    string
	options []string
	option  int
	input   textinput.Model
}

// form is the bubbletea model for filling in snippet parameters.
type form struct {
	command string
	fields  []field
	focus   int
	width   int
	done    bool
	cancel  bool
}

func newForm(command string, params []Parameter, width int) *form {
	if width <= 0 {
		width = defaultWidth
	}

	f := &form{command: command, width: width}
	for _, p := range params {
		options := Options(p.Value)
		value := p.Value
		if len(options) > 0 {
			value = options[0]
		}

		input := textinput.New()
		input.Prompt = ""
		input.Width = width
		input.SetValue(value)
		input.CursorEnd()

		f.fields = append(f.fields, field{name: p.Name, options: options, input: input})
	}

	if len(f.fields) > 0 {
		f.fields[0].input.Focus()
	}
	return f
}

func (m *form) Init() tea.Cmd {
	return textinput.Blink
}

func (m *form) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.resize(msg.Width)
		return m, nil

	case tea.KeyMsg:
		if len(m.fields) == 0 {
			return m, nil
		}
		switch msg.String() {
		case "esc", "ctrl+c":
			m.cancel = true
			return m, tea.Quit
		case "enter":
			m.done = true
			return m, tea.Quit
		case "tab", "down", "ctrl+j":
			m.move(1)
			return m, nil
		case "shift+tab", "up", "ctrl+k":
			m.move(-1)
			return m, nil
		case "left":
			m.cycle(-1)
			return m, nil
		case "right":
			m.cycle(1)
			return m, nil
		}
	}

	if len(m.fields) == 0 {
		return m, nil
	}

	var cmd tea.Cmd
	m.fields[m.focus].input, cmd = m.fields[m.focus].input.Update(msg)
	return m, cmd
}

func (m *form) View() string {
	var b strings.Builder

	b.WriteString(labelStyle.Render("Command"))
	b.WriteString("\n")
	b.WriteString(dimStyle.Render(runewidth.Truncate(
		strings.ReplaceAll(m.command, "\n", `\n`), m.width, "...")))

	for i := range m.fields {
		f := &m.fields[i]

		b.WriteString("\n\n")
		label := f.name
		if len(f.options) > 1 {
			label += fmt.Sprintf("  (%d/%d, left/right to change)", f.option+1, len(f.options))
		}

		if i == m.focus {
			b.WriteString(focusedStyle.Render(label))
			b.WriteString("\n")
			b.WriteString(f.input.View())
			continue
		}
		b.WriteString(dimStyle.Render(label))
		b.WriteString("\n")
		b.WriteString(dimStyle.Render(runewidth.Truncate(f.input.Value(), m.width, "...")))
	}

	b.WriteString("\n\n")
	b.WriteString(helpStyle.Render(
		"tab or ctrl+j next  shift+tab or ctrl+k previous  enter run  esc cancel"))
	b.WriteString("\n")

	return b.String()
}

// resize keeps the inputs and the header inside the terminal.
func (m *form) resize(width int) {
	if width <= 0 {
		return
	}
	m.width = width
	for i := range m.fields {
		m.fields[i].input.Width = width
	}
}

func (m *form) move(delta int) {
	if len(m.fields) == 0 {
		return
	}
	m.fields[m.focus].input.Blur()

	m.focus = (m.focus + delta + len(m.fields)) % len(m.fields)
	m.fields[m.focus].input.Focus()
}

// cycle changes the selected default of the focused field, if it has any.
func (m *form) cycle(delta int) {
	f := &m.fields[m.focus]
	if len(f.options) == 0 {
		return
	}

	f.option = (f.option + delta + len(f.options)) % len(f.options)
	f.input.SetValue(f.options[f.option])
	f.input.CursorEnd()
}

func (m *form) collect() []Parameter {
	params := make([]Parameter, 0, len(m.fields))
	for i := range m.fields {
		params = append(params, Parameter{
			Name:  m.fields[i].name,
			Value: m.fields[i].input.Value(),
		})
	}
	return params
}

// Run opens the parameter form and returns the command with the values filled
// in. It returns ErrCanceled when the user quits.
func Run(command string, params []Parameter, in io.Reader, out io.Writer) (string, error) {
	if out == nil {
		out = os.Stderr
	}
	if in == nil {
		in = os.Stdin
	}

	// bubbletea cannot read keys from a pipe, so fail with a plain message
	// instead of its internal reader error.
	if file, ok := in.(*os.File); ok && !term.IsTerminal(int(file.Fd())) {
		return "", errors.New("the parameter form needs a terminal")
	}

	final, err := tea.NewProgram(newForm(command, params, 0),
		tea.WithInput(in), tea.WithOutput(out)).Run()
	if err != nil {
		return "", fmt.Errorf("run parameter form: %w", err)
	}

	m, ok := final.(*form)
	if !ok {
		return "", errors.New("unexpected form state")
	}
	if m.cancel {
		return "", ErrCanceled
	}

	return Fill(command, m.collect()), nil
}
