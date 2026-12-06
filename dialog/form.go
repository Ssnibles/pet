package dialog

import (
	"cmp"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/knqyf263/pet/theme"
	"github.com/knqyf263/pet/wrap"
	"github.com/mattn/go-runewidth"
	"golang.org/x/term"
)

// ErrCanceled is returned when the user leaves the form without filling it in.
var ErrCanceled = errors.New("canceled")

const (
	defaultWidth  = 60
	defaultHeight = 24
	focusMarker   = "▌"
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
	// Theme is the colour palette. The zero value uses the default palette.
	Theme theme.Theme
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
	styles      theme.Styles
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

	f := &form{
		content: content,
		styles:  content.Theme.Styles(),
		width:   width,
		height:  defaultHeight,
	}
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
	f.focusStyles()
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
	// Width counts the padding but not the border, so add the padding back.
	width := m.contentWidth() + m.styles.Panel.GetHorizontalPadding()
	panel := m.styles.Panel.Width(width).Render(strings.Join(m.body(), "\n"))
	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, panel)
}

// body is the text inside the panel, one entry per line.
func (m *form) body() []string {
	var lines []string

	if description := runewidth.Truncate(m.content.Description, m.contentWidth(), "..."); description != "" {
		lines = append(lines, m.styles.Description.Render(description))
	}
	lines = append(lines, m.previewLines()...)

	if len(m.fields) > 0 {
		lines = append(lines, "")
	}
	for i := range m.fields {
		lines = append(lines, m.fieldLine(i))
	}

	help := m.helpLine()
	return append(lines, "", help)
}

// previewLines renders the command with the values typed so far, showing the
// name of any parameter that is still empty. It wraps, and stops before the
// panel would grow past the terminal.
func (m *form) previewLines() []string {
	width := m.contentWidth()
	preview := fill(m.content.Command, m.collect(), func(name string) string {
		return m.styles.Accent.Render("<" + name + ">")
	}, func(s string) string { return m.styles.Accent.Render(s) }, m.commandText)
	wrapped := strings.Split(wrap.Text(preview, width), "\n")

	limit := m.previewHeight()
	if len(wrapped) <= limit {
		return wrapped
	}

	// Truncating has to go through lipgloss to keep the styling intact.
	last := lipgloss.NewStyle().MaxWidth(max(width-3, 1)).Render(wrapped[limit-1])
	return append(wrapped[:limit-1], last+"...")
}

// commandText colours a preview segment one line at a time, because lipgloss
// pads the lines of a multi-line block and would add spaces to the command.
func (m *form) commandText(s string) string {
	lines := strings.Split(s, "\n")
	for i := range lines {
		lines[i] = m.styles.Command.Render(lines[i])
	}
	return strings.Join(lines, "\n")
}

// fieldLine renders one parameter as "marker label value (n/m)". The focused
// row is a band with an accent bar, like the picker's cursor row.
func (m *form) fieldLine(i int) string {
	f := &m.fields[i]
	label := padRight(f.name, m.labels)
	counter := m.counter(i)

	if i == m.focus {
		value := f.input.View()
		if counter != "" {
			value = strings.TrimRight(value, " ") + m.styles.Selection.Render("  "+counter)
		}

		cells := m.styles.Selection.Render(" " + label + "  ")
		cells += value
		padding := max(m.contentWidth()-1-ansi.StringWidth(cells), 0)
		cells += m.styles.Selection.Render(strings.Repeat(" ", padding))
		return m.styles.Accent.Render(focusMarker) + cells
	}

	value := runewidth.Truncate(f.input.Value(), m.fieldsWidth, "...")
	line := "  " + m.styles.Description.Render(label) + "  " + m.styles.Command.Render(value)
	if counter != "" {
		line += m.styles.Dim.Render("  " + counter)
	}
	return line
}

// helpLine lists the keys that do something in this form. Tab and the arrow
// keys are conventional, so only cycling needs a hint. The optional hints are
// dropped on a narrow panel rather than wrapped.
func (m *form) helpLine() string {
	enter := cmp.Or(m.content.EnterHint, "run")
	insert := cmp.Or(m.content.InsertHint, "insert")

	for _, optional := range []bool{true, false} {
		keys := []string{m.hint("enter", enter)}
		if optional && insert != enter {
			keys = append(keys, m.hint("alt+enter", insert))
		}
		keys = append(keys, m.hint("esc", "cancel"))
		if optional && m.hasOptions() {
			keys = append([]string{m.hint("left/right", "change")}, keys...)
		}

		line := strings.Join(keys, "   ")
		if ansi.StringWidth(line) <= m.contentWidth() {
			return line
		}
	}

	// Even the two ways out do not fit, so cut the line instead.
	keys := []string{m.hint("enter", enter), m.hint("esc", "cancel")}
	return ansi.Truncate(strings.Join(keys, "   "), m.contentWidth(), "")
}

func (m *form) hasOptions() bool {
	for i := range m.fields {
		if len(m.fields[i].options) > 1 {
			return true
		}
	}
	return false
}

// hint prints a key and its action, matching the picker's status line.
func (m *form) hint(key, action string) string {
	return m.styles.Text.Render(key) + " " + m.styles.Dim.Render(action)
}

func padRight(s string, width int) string {
	if w := ansi.StringWidth(s); w < width {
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
	m.focusStyles()
}

// focusStyles dresses the focused field like the picker's cursor row, so the
// text and its padding carry the selection band. The cursor keeps the band
// while it blinks, too.
func (m *form) focusStyles() {
	for i := range m.fields {
		m.fields[i].input.Cursor.Style = m.styles.Selection
		m.fields[i].input.Cursor.TextStyle = m.styles.Selection
		m.fields[i].input.TextStyle = lipgloss.NewStyle()
	}
	if len(m.fields) > 0 {
		m.fields[m.focus].input.TextStyle = m.styles.Selection
	}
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

	initial := newForm(content, params, 0)
	// Size the first frame before bubbletea sends its own size event, so the
	// panel does not jump when the form opens.
	if file, ok := in.(*os.File); ok && term.IsTerminal(int(file.Fd())) {
		if width, height, err := term.GetSize(int(file.Fd())); err == nil {
			initial.resize(width)
			if height > 0 {
				initial.height = height
			}
		}
	}

	final, err := tea.NewProgram(initial,
		tea.WithAltScreen(), tea.WithInput(in), tea.WithOutput(out)).Run()
	if err != nil {
		return Result{}, fmt.Errorf("run parameter form: %w", err)
	}

	m, ok := final.(*form)
	if !ok {
		return Result{}, errors.New("unexpected form state")
	}

	if m.cancel {
		return Result{}, ErrCanceled
	}

	return Result{Command: Fill(content.Command, m.collect()), Insert: m.insert}, nil
}

// updateWidths sizes the value area to the panel content. One cell is left
// for the cursor, which the input draws past the end of its width.
func (m *form) updateWidths() {
	// The bar, a space, the label, the gap and the cursor cell.
	m.fieldsWidth = max(m.contentWidth()-m.labels-5, 10)
	for i := range m.fields {
		m.fields[i].input.Width = m.fieldsWidth
	}
}

// panelWidth keeps the popup narrow on a wide terminal.
func (m *form) panelWidth() int {
	return min(max(m.width-4, 20), 72)
}

// contentWidth is the room inside the panel's border and padding.
func (m *form) contentWidth() int {
	return max(m.panelWidth()-m.styles.Panel.GetHorizontalFrameSize(), 10)
}

// previewHeight is the number of command lines left after the border, the
// padding, the fields and the help line.
func (m *form) previewHeight() int {
	// The blank line before the help is always there. The fields add
	// themselves and the blank line above them.
	fixed := 2 + m.styles.Panel.GetVerticalFrameSize()
	if len(m.fields) > 0 {
		fixed += len(m.fields) + 1
	}
	if m.content.Description != "" {
		fixed++
	}
	return max(m.height-fixed, 1)
}

// counter returns the "(n/m)" hint of a field with several defaults.
func (m *form) counter(i int) string {
	f := &m.fields[i]
	if len(f.options) < 2 {
		return ""
	}
	return fmt.Sprintf("(%d/%d)", f.option+1, len(f.options))
}
