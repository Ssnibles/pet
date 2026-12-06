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
	titleStyle       = lipgloss.NewStyle().Bold(true)
	focusedStyle     = lipgloss.NewStyle().Foreground(lipgloss.Color("212")).Bold(true)
	placeholderStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("212"))
	dimStyle         = lipgloss.NewStyle().Faint(true)
)

const (
	defaultWidth  = 60
	defaultHeight = 24
)

// Content is what the form shows above the parameters: the description, the
// command, which is previewed with the current values filled in, and the words
// used for its two commit keys.
type Content struct {
	Description string
	Command     string
	// EnterHint and InsertHint default to "run" and "insert".
	EnterHint  string
	InsertHint string
}

// Result is what the user committed to.
type Result struct {
	Command string
	// Insert is set when the user asked for the command back rather than for
	// it to be run.
	Insert bool
}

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
	content     Content
	height      int
	fields      []field
	focus       int
	width       int
	labels      int
	fieldsWidth int
	done        bool
	insert      bool
	cancel      bool
}

func newForm(content Content, params []Parameter, width int) *form {
	if width <= 0 {
		width = defaultWidth
	}

	f := &form{content: content, width: width, height: defaultHeight}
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
		if msg.Height > 0 {
			m.height = msg.Height
		}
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
		case "alt+enter":
			// Terminals send the same byte for enter and ctrl+enter, so the
			// second action is on a key that can be told apart.
			m.done = true
			m.insert = true
			return m, tea.Quit
		case "tab", "down", "ctrl+j":
			m.move(1)
			return m, nil
		case "shift+tab", "up", "ctrl+k":
			m.move(-1)
			return m, nil
		case "left", "right":
			// Cycling takes the arrow keys only where there is something to
			// cycle; everywhere else they belong to the text cursor.
			if len(m.fields[m.focus].options) > 1 {
				delta := 1
				if msg.String() == "left" {
					delta = -1
				}
				m.cycle(delta)
				return m, nil
			}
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
	var lines []string

	if description := runewidth.Truncate(m.content.Description, m.width, "..."); description != "" {
		lines = append(lines, titleStyle.Render(description))
	}
	lines = append(lines, m.previewLines()...)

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

// previewLines renders the command with the values typed so far, showing the
// name of any parameter that is still empty. It wraps, and stops before the
// form would grow past the terminal.
func (m *form) previewLines() []string {
	preview := fill(m.content.Command, m.collect(), func(name string) string {
		return placeholderStyle.Render("<" + name + ">")
	})
	wrapped := strings.Split(wrap(preview, m.width), "\n")

	limit := max(m.height-10, 3)
	if len(wrapped) <= limit {
		return wrapped
	}

	// Truncating has to go through lipgloss to keep the styling intact.
	last := lipgloss.NewStyle().MaxWidth(max(m.width-3, 1)).Render(wrapped[limit-1])
	return append(wrapped[:limit-1], last+"...")
}

// wrap breaks text at the given width so a long command does not rely on the
// terminal to wrap it, which would desynchronise the renderer.
func wrap(text string, width int) string {
	rendered := lipgloss.NewStyle().Width(width).Render(text)

	lines := strings.Split(rendered, "\n")
	for i := range lines {
		lines[i] = strings.TrimRight(lines[i], " ")
	}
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

// help lists the keys that do something in this form. Navigation is left out
// because tab and the arrow keys are conventional, which keeps the line short
// enough not to be truncated.
func (m *form) help() []string {
	enter := or(m.content.EnterHint, "run")
	insert := or(m.content.InsertHint, "insert")

	keys := []string{"enter " + enter}
	if insert != enter {
		keys = append(keys, "alt+enter "+insert)
	}
	keys = append(keys, "esc cancel")

	for i := range m.fields {
		if len(m.fields[i].options) > 1 {
			return append([]string{"left/right change"}, keys...)
		}
	}
	return keys
}

func or(value, fallback string) string {
	if value == "" {
		return fallback
	}
	return value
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

// Run opens the parameter form and returns the filled command together with
// what the user asked for. It returns ErrCanceled when the user quits.
func Run(content Content, params []Parameter, in io.Reader, out io.Writer) (Result, error) {
	if out == nil {
		out = os.Stderr
	}
	if in == nil {
		in = os.Stdin
	}

	// bubbletea cannot read keys from a pipe, so fail with a plain message
	// instead of its internal reader error.
	if file, ok := in.(*os.File); ok && !term.IsTerminal(int(file.Fd())) {
		return Result{}, errors.New("the parameter form needs a terminal")
	}

	// The form is drawn on out, which is stderr when stdout is captured for a
	// shell binding. Detect colour from that stream, not from the captured one.
	lipgloss.SetColorProfile(lipgloss.NewRenderer(out).ColorProfile())

	final, err := tea.NewProgram(newForm(content, params, 0),
		tea.WithInput(in), tea.WithOutput(out)).Run()
	if err != nil {
		return Result{}, fmt.Errorf("run parameter form: %w", err)
	}

	m, ok := final.(*form)
	if !ok {
		return Result{}, errors.New("unexpected form state")
	}

	clearForm(out, m.View())

	if m.cancel {
		return Result{}, ErrCanceled
	}

	return Result{Command: Fill(content.Command, m.collect()), Insert: m.insert}, nil
}

// clearForm removes the form from the screen. bubbletea keeps every line of its
// last frame apart from the final one, which would otherwise be left behind
// above the shell prompt.
func clearForm(out io.Writer, view string) {
	lines := strings.Count(view, "\n")
	if lines == 0 {
		return
	}
	fmt.Fprintf(out, "\r\033[%dA\033[0J", lines)
}

// updateWidths sizes the value area to what the terminal has left.
func (m *form) updateWidths() {
	// Two for the focus marker, two between label and value, two to keep the
	// cursor cell off the last column so the line never wraps.
	m.fieldsWidth = max(m.width-m.labels-6, 10)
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
