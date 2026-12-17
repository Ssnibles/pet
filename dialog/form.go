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
	"github.com/knqyf263/pet/theme"
	"github.com/knqyf263/pet/ui"
	"github.com/knqyf263/pet/wrap"
)

// ErrCanceled is returned when the user leaves the form without filling it in.
var ErrCanceled = errors.New("canceled")

const (
	defaultWidth  = 60
	defaultHeight = 24
	focusMarker   = "▌"
	// maxCompletionRows keeps the popup from crowding out the preview.
	maxCompletionRows = 5
)

// Content is what the form shows above the fields: a title, an optional
// command that is previewed with the current values filled in, and the words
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

// Field is one labelled input in a form. It is a Parameter without the command
// placeholder meaning, for forms that ask for their own values, such as pet
// new.
type Field struct {
	Label string
	Value string
	// Required keeps the form open while the value is empty, moving the focus
	// to the field instead of committing.
	Required bool
	// Complete returns the suggestions for the current value. The returned
	// slice is not modified. A nil function means the field has no completion
	// popup.
	Complete func(string) []string
}

// field is one row of the form. A field with options is cycled with the arrow
// keys and remains editable.
type field struct {
	name        string
	options     []string
	option      int
	required    bool
	complete    func(string) []string
	suggestions []string
	suggestion  int
	input       textinput.Model
}

// form is the bubbletea model for the floating window.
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
	// validate refuses a commit with a message that the panel shows. It is
	// optional.
	validate func([]string) error
	err      string
}

// newForm builds the form. Colour for the styles comes from renderer, so it
// is detected from the stream the form is drawn on; a nil renderer uses the
// default one, as the tests do.
func newForm(content Content, fields []Field, width int, renderer *lipgloss.Renderer) *form {
	if width <= 0 {
		width = defaultWidth
	}

	m := &form{
		content: content,
		styles:  content.Theme.Styles(renderer),
		width:   width,
		height:  defaultHeight,
	}
	for _, spec := range fields {
		m.labels = max(m.labels, ui.Width(spec.Label))
	}

	for _, spec := range fields {
		options := Options(spec.Value)
		value := spec.Value
		if len(options) > 0 {
			value = options[0]
		}

		input := textinput.New()
		input.Prompt = ""
		ui.ConfigureInput(&input)
		input.SetValue(value)
		input.CursorEnd()

		m.fields = append(m.fields, field{
			name:     spec.Label,
			options:  options,
			required: spec.Required,
			complete: spec.Complete,
			input:    input,
		})
	}

	m.resize(width)
	if len(m.fields) > 0 {
		m.fields[0].input.Focus()
	}
	m.focusStyles()
	return m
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
		case "ctrl+c":
			m.cancel = true
			return m, tea.Quit
		case "esc":
			if m.completionOpen() {
				m.closeCompletion()
				return m, nil
			}
			m.cancel = true
			return m, tea.Quit
		case "enter":
			if m.completionOpen() {
				m.acceptCompletion()
				return m, nil
			}
			if ok, cmd := m.ready(); !ok {
				return m, cmd
			}
			if !m.valid() {
				return m, nil
			}
			m.done = true
			return m, tea.Quit
		case "alt+enter":
			if ok, cmd := m.ready(); !ok {
				return m, cmd
			}
			if !m.valid() {
				return m, nil
			}
			// Terminals send the same byte for enter and ctrl+enter, so the
			// second action is on a key that can be told apart.
			m.done = true
			m.insert = true
			return m, tea.Quit
		case "tab":
			if m.completionOpen() {
				m.acceptCompletion()
				return m, nil
			}
			cmd := m.move(1)
			return m, cmd
		case "down", "ctrl+j", "ctrl+n":
			if m.completionOpen() {
				m.moveSuggestion(1)
				return m, nil
			}
			cmd := m.move(1)
			return m, cmd
		case "up", "ctrl+k", "ctrl+p":
			if m.completionOpen() {
				m.moveSuggestion(-1)
				return m, nil
			}
			cmd := m.move(-1)
			return m, cmd
		case "shift+tab":
			cmd := m.move(-1)
			return m, cmd
		case "ctrl+@":
			m.refreshCompletion(true)
			return m, nil
		case "ctrl+r":
			cmd := m.clearFields()
			return m, cmd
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

	// A key that reaches a field means the user is changing it, so the last
	// complaint no longer applies. Blink messages must not clear it.
	if _, isKey := msg.(tea.KeyMsg); isKey {
		m.err = ""
	}

	before := m.fields[m.focus].input.Value()
	var cmd tea.Cmd
	m.fields[m.focus].input, cmd = m.fields[m.focus].input.Update(msg)
	if m.fields[m.focus].input.Value() != before {
		m.refreshCompletion(false)
	}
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

	if description := ui.Truncate(m.content.Description, m.contentWidth()); description != "" {
		lines = append(lines, m.styles.Description.Render(description))
	}
	lines = append(lines, m.previewLines()...)

	if len(m.fields) > 0 {
		lines = append(lines, "")
	}
	for i := range m.fields {
		lines = append(lines, m.fieldLine(i))
	}
	lines = append(lines, m.completionLines()...)

	if m.err != "" {
		// The accent marks what needs attention, as it does in the picker.
		lines = append(lines, m.styles.Accent.Render(ui.Truncate(m.err, m.contentWidth())))
	}

	help := m.helpLine()
	return append(lines, "", help)
}

func (m *form) completionOpen() bool {
	return len(m.fields) > 0 && len(m.fields[m.focus].suggestions) > 0
}

func (m *form) closeCompletion() {
	for i := range m.fields {
		m.fields[i].suggestions = nil
		m.fields[i].suggestion = 0
	}
}

// refreshCompletion reloads the focused field's suggestions. Unless keepExact
// is set, a suggestion equal to the typed value is dropped so the popup closes
// once a path is complete.
func (m *form) refreshCompletion(keepExact bool) {
	if len(m.fields) == 0 {
		return
	}
	f := &m.fields[m.focus]
	f.suggestion = 0
	if f.complete == nil {
		f.suggestions = nil
		return
	}

	value := f.input.Value()
	suggestions := f.complete(value)
	if !keepExact {
		kept := make([]string, 0, len(suggestions))
		for _, s := range suggestions {
			if s != value {
				kept = append(kept, s)
			}
		}
		suggestions = kept
	}
	f.suggestions = suggestions
}

func (m *form) moveSuggestion(delta int) {
	f := &m.fields[m.focus]
	f.suggestion = (f.suggestion + delta + len(f.suggestions)) % len(f.suggestions)
}

func (m *form) acceptCompletion() {
	if !m.completionOpen() {
		return
	}
	f := &m.fields[m.focus]
	choice := f.suggestions[f.suggestion]
	f.input.SetValue(choice)
	f.input.CursorEnd()
	f.suggestion = 0
	if isDirCompletion(choice) {
		m.refreshCompletion(false)
		return
	}
	m.closeCompletion()
}

func (m *form) completionWindow() (start, end int) {
	f := &m.fields[m.focus]
	rows := min(len(f.suggestions), maxCompletionRows)
	start = f.suggestion - rows/2
	if start < 0 {
		start = 0
	}
	if start+rows > len(f.suggestions) {
		start = len(f.suggestions) - rows
	}
	return start, start + rows
}

func (m *form) completionRowCount() int {
	if !m.completionOpen() {
		return 0
	}
	start, end := m.completionWindow()
	rows := end - start
	if start > 0 {
		rows++
	}
	if end < len(m.fields[m.focus].suggestions) {
		rows++
	}
	return rows
}

// completionLines renders the visible slice of suggestions under the focused
// field, keeping the selected row in view and marking rows above or below.
func (m *form) completionLines() []string {
	if !m.completionOpen() {
		return nil
	}
	f := &m.fields[m.focus]
	start, end := m.completionWindow()

	rows := end - start
	if start > 0 {
		rows++
	}
	if end < len(f.suggestions) {
		rows++
	}
	lines := make([]string, 0, rows)

	if start > 0 {
		more := fmt.Sprintf("  %d more above", start)
		lines = append(lines, m.styles.Muted.Render(ui.Truncate(more, m.contentWidth())))
	}
	for i := start; i < end; i++ {
		text := ui.Truncate(f.suggestions[i], max(m.contentWidth()-4, 1))
		if i == f.suggestion {
			cells := m.styles.Selection.Render(" " + text)
			padding := max(m.contentWidth()-1-ui.Width(cells), 0)
			cells += m.styles.Selection.Render(strings.Repeat(" ", padding))
			lines = append(lines, m.styles.Accent.Render(focusMarker)+cells)
			continue
		}
		lines = append(lines, m.styles.Muted.Render("  "+text))
	}
	if end < len(f.suggestions) {
		more := fmt.Sprintf("  %d more below", len(f.suggestions)-end)
		lines = append(lines, m.styles.Muted.Render(ui.Truncate(more, m.contentWidth())))
	}
	return lines
}

// previewLines renders the command with the values typed so far, showing the
// name of any parameter that is still empty. It wraps, and stops before the
// panel would grow past the terminal.
func (m *form) previewLines() []string {
	// A form without a command to preview, such as pet new, starts at the
	// fields.
	if m.content.Command == "" {
		return nil
	}

	width := m.contentWidth()
	preview := fill(m.content.Command, m.collect(), func(name string) string {
		return m.styles.Accent.Render("<" + name + ">")
	}, func(s string) string { return m.styles.Accent.Render(s) }, m.commandText)
	wrapped := strings.Split(wrap.Text(preview, width), "\n")

	limit := m.previewHeight()
	if len(wrapped) <= limit {
		return wrapped
	}

	// Truncating the last visible line has to keep the styling intact.
	last := ui.Cut(wrapped[limit-1], max(width-3, 1))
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
	label := ui.Pad(f.name, m.labels)
	counter := m.counter(i)

	if i == m.focus {
		value := f.input.View()
		if counter != "" {
			value = strings.TrimRight(value, " ") + m.styles.Selection.Render("  "+counter)
		}

		cells := m.styles.Selection.Render(" " + label + "  ")
		cells += value
		padding := max(m.contentWidth()-1-ui.Width(cells), 0)
		cells += m.styles.Selection.Render(strings.Repeat(" ", padding))
		return m.styles.Accent.Render(focusMarker) + cells
	}

	value := ui.Truncate(f.input.Value(), m.fieldsWidth)
	line := "  " + m.styles.Description.Render(label) + "  " + m.styles.Command.Render(value)
	if counter != "" {
		line += m.styles.Dim.Render("  " + counter)
	}
	return line
}

// helpLine lists the keys that do something in this form. The optional hints
// are dropped on a narrow panel rather than wrapped.
func (m *form) helpLine() string {
	enter := cmp.Or(m.content.EnterHint, "run")
	insert := cmp.Or(m.content.InsertHint, "insert")

	var hints ui.Hints
	if m.completionOpen() {
		hints = append(hints, ui.Hint{Key: "up/down", Action: "choose", Optional: true})
	} else if len(m.fields) > 0 && m.fields[m.focus].complete != nil {
		hints = append(hints, ui.Hint{Key: "ctrl+space", Action: "complete", Optional: true})
	}
	if m.hasOptions() {
		hints = append(hints, ui.Hint{Key: "left/right", Action: "change", Optional: true})
	}
	enterAction := enter
	if m.completionOpen() {
		enterAction = "complete"
	}
	hints = append(hints, ui.Hint{Key: "enter", Action: enterAction})
	if insert != enter {
		hints = append(hints, ui.Hint{Key: "alt+enter", Action: insert, Optional: true})
	}
	escAction := "cancel"
	if m.completionOpen() {
		escAction = "close"
	}
	hints = append(hints,
		ui.Hint{Key: "ctrl+r", Action: "clear", Optional: true},
		ui.Hint{Key: "esc", Action: escAction},
	)

	return hints.Fit(m.styles, m.contentWidth())
}

func (m *form) hasOptions() bool {
	for i := range m.fields {
		if len(m.fields[i].options) > 1 {
			return true
		}
	}
	return false
}

// resize keeps the values inside the terminal. The label column takes the rest.
func (m *form) resize(width int) {
	if width <= 0 {
		return
	}

	m.width = width
	m.updateWidths()
}

// ready reports whether every required field has a value. When one does not,
// it takes the focus and returns the command that starts that cursor blinking.
func (m *form) ready() (bool, tea.Cmd) {
	for i := range m.fields {
		if m.fields[i].required && strings.TrimSpace(m.fields[i].input.Value()) == "" {
			return false, m.focusOn(i)
		}
	}
	return true, nil
}

func (m *form) move(delta int) tea.Cmd {
	if len(m.fields) == 0 {
		return nil
	}
	return m.focusOn((m.focus + delta + len(m.fields)) % len(m.fields))
}

// focusOn moves the focus and returns the command that starts the new
// cursor blinking.
func (m *form) focusOn(i int) tea.Cmd {
	m.fields[m.focus].input.Blur()
	m.focus = i
	m.closeCompletion()
	cmd := m.fields[m.focus].input.Focus()
	m.focusStyles()
	return cmd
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
	m.closeCompletion()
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
	m, err := runForm(content, fieldsOf(params), nil, in, out)
	if err != nil {
		return Result{}, err
	}

	return Result{Command: Fill(content.Command, m.collect()), Insert: m.insert}, nil
}

// fieldsOf turns parameters into form fields. Parameters named like paths or
// already holding a path get filesystem completion.
func fieldsOf(params []Parameter) []Field {
	fields := make([]Field, len(params))
	for i, p := range params {
		field := Field{Label: p.Name, Value: p.Value}
		if isPathField(p.Name) || looksLikePath(p.Value) {
			field.Complete = CompletePath
		}
		fields[i] = field
	}
	return fields
}

// RunFields opens the same floating window for fields that are not command
// parameters, such as the ones pet new asks for, and returns their values in
// order. validate may refuse a commit; its message is shown in the window.
// It returns ErrCanceled when the user quits.
func RunFields(content Content, fields []Field, validate func([]string) error, in io.Reader, out io.Writer) ([]string, error) {
	m, err := runForm(content, fields, validate, in, out)
	if err != nil {
		return nil, err
	}

	values := make([]string, 0, len(fields))
	for _, p := range m.collect() {
		values = append(values, p.Value)
	}
	return values, nil
}

// runForm opens the window and returns the model the user left it in.
func runForm(content Content, fields []Field, validate func([]string) error, in io.Reader, out io.Writer) (*form, error) {
	if out == nil {
		// The form is drawn on stderr so a shell binding can capture stdout.
		out = os.Stderr
	}
	if in == nil {
		in = os.Stdin
	}

	// bubbletea cannot read keys from a pipe, so fail with a plain message
	// instead of its internal reader error.
	file, err := ui.Terminal(in, "form")
	if err != nil {
		return nil, err
	}

	initial := newForm(content, fields, 0, lipgloss.NewRenderer(out))
	initial.validate = validate
	// Size the first frame before bubbletea sends its own size event, so the
	// panel does not jump when the form opens.
	if width, height := ui.Size(file); width > 0 {
		initial.resize(width)
		if height > 0 {
			initial.height = height
		}
	}

	final, err := tea.NewProgram(initial,
		tea.WithAltScreen(), tea.WithInput(in), tea.WithOutput(out)).Run()
	if err != nil {
		return nil, fmt.Errorf("run form: %w", err)
	}

	m, ok := final.(*form)
	if !ok {
		return nil, errors.New("unexpected form state")
	}

	if m.cancel {
		return nil, ErrCanceled
	}

	return m, nil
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
	fixed += m.completionRowCount()
	if m.content.Description != "" {
		fixed++
	}
	if m.err != "" {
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

// valid reports whether the values pass the optional validator. Its message
// stays in the model so the panel can show it.
func (m *form) valid() bool {
	if m.validate == nil {
		return true
	}

	values := make([]string, 0, len(m.fields))
	for _, p := range m.collect() {
		values = append(values, p.Value)
	}

	if err := m.validate(values); err != nil {
		m.err = err.Error()
		return false
	}
	m.err = ""
	return true
}

// clearFields empties every field and puts the focus back on the first, so the
// form can be started again without closing it.
func (m *form) clearFields() tea.Cmd {
	for i := range m.fields {
		m.fields[i].input.SetValue("")
		m.fields[i].option = 0
	}
	m.err = ""

	if len(m.fields) > 0 {
		return m.focusOn(0)
	}
	m.closeCompletion()
	return nil
}
