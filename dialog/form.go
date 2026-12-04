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
	focusedStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("212")).Bold(true)
	dimStyle     = lipgloss.NewStyle().Faint(true)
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
	command     string
	fields      []field
	focus       int
	width       int
	labels      int
	fieldsWidth int
	done        bool
	cancel      bool
}

func newForm(command string, params []Parameter, width int) *form {
	if width <= 0 {
		width = defaultWidth
	}

	f := &form{command: command, width: width}
	for _, p := range params {
		f.labels = max(f.labels, runewidth.StringWidth(p.Name))
	}

	for _, p := range params {
		options := Options(p.Value)
		value := p.Value
		if len(options) > 0 {
			value = options[0]
		}

		input := textinput.New()
		input.Prompt = ""
		input.SetValue(value)
		input.CursorEnd()

		f.fields = append(f.fields, field{name: p.Name, options: options, input: input})
	}

	f.resize(width)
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
	lines := []string{dimStyle.Render(
		runewidth.Truncate(strings.ReplaceAll(m.command, "\n", `\n`), m.width, "..."))}

	if len(m.fields) > 0 {
		lines = append(lines, "")
	}
	for i := range m.fields {
		lines = append(lines, m.fieldLine(i))
	}

	help := runewidth.Truncate(strings.Join(m.help(), "  "), m.width, "...")
	lines = append(lines, "", dimStyle.Render(help))
	return strings.Join(lines, "\n")
}

// fieldLine renders one parameter as "marker label value (n/m)".
func (m *form) fieldLine(i int) string {
	f := &m.fields[i]

	marker, label := "  ", dimStyle
	if i == m.focus {
		marker, label = "> ", focusedStyle
	}

	value := f.input.View()
	if i != m.focus {
		value = dimStyle.Render(runewidth.Truncate(f.input.Value(), m.fieldsWidth, "..."))
	}

	line := marker + label.Render(padRight(f.name, m.labels)) + "  "
	if counter := m.counter(i); counter != "" {
		// The input pads its value to the full width, which would push the
		// hint far to the right.
		line += strings.TrimRight(value, " ") + dimStyle.Render("  "+counter)
	} else {
		line += value
	}
	return line
}

// help lists the keys that do something in this form.
func (m *form) help() []string {
	keys := []string{"tab/ctrl+j next", "enter run", "esc cancel"}
	for i := range m.fields {
		if len(m.fields[i].options) > 1 {
			return append(keys, "left/right change")
		}
	}
	return keys
}

func padRight(s string, width int) string {
	if w := runewidth.StringWidth(s); w < width {
		return s + strings.Repeat(" ", width-w)
	}
	return s
}

// resize keeps the values inside the terminal. The label column takes the rest.
func (m *form) resize(width int) {
	if width <= 0 {
		return
	}

	m.width = width
	m.updateWidths()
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

// updateWidths sizes the value area to what the terminal has left.
func (m *form) updateWidths() {
	// Two for the focus marker, two between label and value.
	m.fieldsWidth = max(m.width-m.labels-4, 10)
	for i := range m.fields {
		m.fields[i].input.Width = m.fieldsWidth
	}
}

// counter returns the "(n/m)" hint of a field with several defaults.
func (m *form) counter(i int) string {
	f := &m.fields[i]
	if len(f.options) < 2 {
		return ""
	}
	return fmt.Sprintf("(%d/%d)", f.option+1, len(f.options))
}
