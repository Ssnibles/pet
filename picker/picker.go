package picker

import (
	"cmp"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	fzfAlgo "github.com/junegunn/fzf/src/algo"
	fzfUtil "github.com/junegunn/fzf/src/util"
	"github.com/knqyf263/pet/dialog"
	"github.com/knqyf263/pet/snippet"
	"github.com/mattn/go-runewidth"
	"golang.org/x/term"
)

var (
	promptStyle      = lipgloss.NewStyle().Foreground(lipgloss.Color("212")).Bold(true)
	cursorStyle      = lipgloss.NewStyle().Foreground(lipgloss.Color("212")).Bold(true)
	markStyle        = lipgloss.NewStyle().Foreground(lipgloss.Color("75"))
	selectedStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("212")).Bold(true)
	dimStyle         = lipgloss.NewStyle().Faint(true)
	descriptionStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("114"))
	commandStyle     = lipgloss.NewStyle().Foreground(lipgloss.Color("214"))
	tagStyle         = lipgloss.NewStyle().Foreground(lipgloss.Color("44"))
	// Same pink as the parameter form's empty placeholders.
	placeholderStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("212"))
)

const (
	defaultWidth        = 80
	defaultHeight       = 24
	columnSeparator     = " │ "
	minCommandWidth     = 8
	minDescriptionWidth = len("Description")
)

// Options controls what the picker shows and where it reads and writes.
type Options struct {
	// Query is the initial search text.
	Query string
	// Color enables colour for the description, command and tags.
	Color bool
	// EnterHint and InsertHint label the two ways to leave the picker.
	EnterHint  string
	InsertHint string
	In         io.Reader
	Out        io.Writer
}

// Result is what the user committed to.
type Result struct {
	Snippets []snippet.SnippetInfo
	// Insert is set when the user asked for the commands as text rather than
	// for them to be run.
	Insert bool
}

type item struct {
	snippet     snippet.SnippetInfo
	description string
	command     string
	tags        string
	chars       fzfUtil.Chars
}

type match struct {
	index int
	score int
}

type model struct {
	items   []item
	matches []match
	slab    *fzfUtil.Slab
	input   textinput.Model
	opts    Options

	cursor int
	offset int
	width  int
	height int
	marked map[int]bool

	maxDescription   int
	descriptionWidth int
	commandWidth     int

	chosen []snippet.SnippetInfo
	done   bool
	insert bool
	cancel bool
}

// Run opens the picker and returns what the user chose. A cancelled picker
// returns an empty result and no error.
func Run(list []snippet.SnippetInfo, opts Options) (Result, error) {
	if opts.Out == nil {
		opts.Out = os.Stderr
	}
	if opts.In == nil {
		opts.In = os.Stdin
	}

	// bubbletea cannot read keys from a pipe, so fail with a plain message
	// instead of its internal reader error.
	file, ok := opts.In.(*os.File)
	if !ok || !term.IsTerminal(int(file.Fd())) {
		return Result{}, errors.New("the snippet picker needs a terminal")
	}

	// The picker is drawn on stderr when stdout is captured for a shell
	// binding. Detect colour from that stream, not from the captured one.
	lipgloss.SetColorProfile(lipgloss.NewRenderer(opts.Out).ColorProfile())

	initial := newModel(list, opts)
	// The first frame must already fit, before bubbletea sends its size event.
	if width, height, err := term.GetSize(int(file.Fd())); err == nil {
		initial.resize(width, height)
	}

	final, err := tea.NewProgram(initial,
		tea.WithAltScreen(), tea.WithInput(opts.In), tea.WithOutput(opts.Out)).Run()
	if err != nil {
		return Result{}, fmt.Errorf("run snippet picker: %w", err)
	}

	m, ok := final.(*model)
	if !ok {
		return Result{}, errors.New("unexpected picker state")
	}
	if m.cancel || !m.done {
		return Result{}, nil
	}
	return Result{Snippets: m.chosen, Insert: m.insert}, nil
}

func newModel(list []snippet.SnippetInfo, opts Options) *model {
	m := &model{
		slab:   fzfUtil.MakeSlab(100*1024, 2048),
		opts:   opts,
		width:  defaultWidth,
		height: defaultHeight,
		marked: map[int]bool{},
	}

	m.items = make([]item, 0, len(list))
	for _, s := range list {
		chars := s.SearchChars
		if chars.Length() == 0 {
			// Snippets built by hand do not go through Store.Load.
			chars = fzfUtil.ToChars([]byte(s.SearchText()))
		}

		it := item{
			snippet:     s,
			description: s.Description,
			command:     s.DisplayCommand(),
			tags:        s.DisplayTags(),
			chars:       chars,
		}
		m.maxDescription = max(m.maxDescription, runewidth.StringWidth(it.description))
		m.items = append(m.items, it)
	}

	m.input = textinput.New()
	m.input.Prompt = "Snippets> "
	m.input.PromptStyle = promptStyle
	m.input.SetValue(opts.Query)
	m.input.CursorEnd()
	m.input.Focus()

	m.refilter()
	m.resize(m.width, m.height)
	return m
}

func (m *model) Init() tea.Cmd {
	return textinput.Blink
}

func (m *model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.resize(msg.Width, msg.Height)
		return m, nil

	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "esc":
			m.cancel = true
			return m, tea.Quit
		case "enter":
			m.commit(false)
			return m, tea.Quit
		case "alt+enter":
			// Terminals send the same byte for enter and ctrl+enter, so the
			// second action is on a key that can be told apart.
			m.commit(true)
			return m, tea.Quit
		case "up", "ctrl+k", "ctrl+p":
			m.move(-1)
			return m, nil
		case "down", "ctrl+j", "ctrl+n":
			m.move(1)
			return m, nil
		case "pgup":
			m.movePage(-1)
			return m, nil
		case "pgdown":
			m.movePage(1)
			return m, nil
		case "tab":
			m.toggle()
			m.move(1)
			return m, nil
		case "shift+tab":
			m.toggle()
			m.move(-1)
			return m, nil
		}
	}

	before := m.input.Value()
	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	if m.input.Value() != before {
		// A new query always starts again from the best match.
		m.cursor = 0
		m.offset = 0
	}
	m.refilter()
	return m, cmd
}

func (m *model) View() string {
	width := max(m.width, 1)
	height := max(m.height, 1)

	lines := make([]string, 0, height)
	lines = append(lines, m.inputLine(width))
	lines = append(lines, divider(width))
	lines = append(lines, m.headerLine(width))

	if len(m.matches) == 0 {
		lines = append(lines, dimStyle.Render(truncate("no matching snippets", width)))
	} else {
		visible := min(len(m.matches)-m.offset, m.listHeight())
		for i := range visible {
			lines = append(lines, m.row(m.offset+i, width))
		}
	}

	if len(m.matches) > 0 {
		if preview := m.previewHeight(); preview > 0 {
			lines = append(lines, divider(width))
			lines = append(lines, m.previewLines(preview, width)...)
		}
	}

	lines = append(lines, m.statusLine(width))

	if len(lines) > height {
		lines = lines[:height]
	}
	for len(lines) < height {
		lines = append(lines, "")
	}
	return strings.Join(lines, "\n")
}

func (m *model) inputLine(width int) string {
	count := m.matchCount()
	inputWidth := max(width-ansi.StringWidth(count)-1, 1)
	line := padCell(truncate(m.input.View(), inputWidth), inputWidth) +
		" " + dimStyle.Render(count)
	return truncate(line, width)
}

func (m *model) matchCount() string {
	return fmt.Sprintf("%d/%d", len(m.matches), len(m.items))
}

func (m *model) headerLine(width int) string {
	// Keep the header aligned with the two-cell gutter of the rows. Style the
	// cells, not the whole line, so the column separator stays unstyled.
	description := dimStyle.Render(padCell("Description", m.descriptionWidth))
	command := dimStyle.Render(strings.TrimRight(padCell("Command", m.commandWidth), " "))
	return truncate("  "+description+columnSeparator+command, width)
}

func (m *model) row(pos, width int) string {
	match := m.matches[pos]
	it := m.items[match.index]
	marked := m.marked[match.index]

	gutter := "  "
	if pos == m.cursor {
		gutter = cursorStyle.Render(">")
		if marked {
			gutter += markStyle.Render("*")
		} else {
			gutter += " "
		}
	} else if marked {
		gutter = markStyle.Render(" *")
	}

	description := padCell(it.description, m.descriptionWidth)
	command := padCell(it.command, m.commandWidth)

	if pos == m.cursor {
		// Style the cells, not the whole line, so the column separator keeps
		// its own colour instead of picking up the selection colour.
		line := selectedStyle.Render(description) + columnSeparator +
			selectedStyle.Render(command)
		return truncate(gutter+line, width)
	}

	if m.opts.Color {
		description = descriptionStyle.Render(description)
		command = commandStyle.Render(command)
	}
	return truncate(gutter+description+columnSeparator+command, width)
}

func (m *model) previewLines(height, width int) []string {
	if len(m.matches) == 0 || height <= 0 {
		return nil
	}

	it := m.items[m.matches[m.cursor].index]
	commandHeight := height
	tags := ""
	if it.tags != "" && height > 1 {
		commandHeight--
		tags = truncate(it.tags, width)
		if m.opts.Color {
			tags = tagStyle.Render(tags)
		}
	}

	lines := strings.Split(wrap(it.snippet.Command, width), "\n")

	// Keep the last visible line on one row and mark that it was cut.
	if len(lines) > commandHeight {
		last := runewidth.Truncate(lines[commandHeight-1], max(width-3, 1), "")
		lines = append(lines[:commandHeight-1], last+"...")
	}

	for i := range lines {
		lines[i] = m.colorCommand(lines[i])
	}
	if tags != "" {
		lines = append(lines, tags)
	}
	return lines
}

func (m *model) colorCommand(line string) string {
	return dialog.HighlightParams(line,
		func(match string) string { return placeholderStyle.Render(match) },
		func(text string) string {
			if text == "" || !m.opts.Color {
				return text
			}
			return commandStyle.Render(text)
		})
}

func (m *model) statusLine(width int) string {
	var parts []string
	if len(m.marked) > 0 {
		parts = append(parts, fmt.Sprintf("%d selected", len(m.marked)))
	}

	enter := cmp.Or(m.opts.EnterHint, "select")
	insert := cmp.Or(m.opts.InsertHint, "print")
	parts = append(parts, "enter "+enter)
	if insert != enter {
		parts = append(parts, "alt+enter "+insert)
	}
	parts = append(parts, "tab select", "esc cancel")

	return dimStyle.Render(truncate(strings.Join(parts, "  "), width))
}

func (m *model) refilter() {
	pattern := []rune(strings.ToLower(strings.TrimSpace(m.input.Value())))

	m.matches = m.matches[:0]
	for i := range m.items {
		score := 0
		if len(pattern) > 0 {
			result, _ := fzfAlgo.FuzzyMatchV2(false, true, true,
				&m.items[i].chars, pattern, false, m.slab)
			if result.Start < 0 {
				continue
			}
			score = result.Score
		}
		m.matches = append(m.matches, match{index: i, score: score})
	}

	if len(pattern) > 0 {
		slices.SortStableFunc(m.matches, func(a, b match) int {
			return b.score - a.score
		})
	}

	if m.cursor >= len(m.matches) {
		m.cursor = max(len(m.matches)-1, 0)
	}
	m.scroll()
}

func (m *model) move(delta int) {
	if len(m.matches) == 0 {
		return
	}
	m.cursor = (m.cursor + delta) % len(m.matches)
	if m.cursor < 0 {
		m.cursor += len(m.matches)
	}
	m.scroll()
}

func (m *model) movePage(direction int) {
	if len(m.matches) == 0 {
		return
	}
	m.cursor = min(max(m.cursor+direction*m.listHeight(), 0), len(m.matches)-1)
	m.scroll()
}

func (m *model) scroll() {
	rows := m.listHeight()
	if len(m.matches) == 0 {
		m.cursor = 0
		m.offset = 0
		return
	}

	if m.cursor < m.offset {
		m.offset = m.cursor
	}
	if m.cursor >= m.offset+rows {
		m.offset = m.cursor - rows + 1
	}
	m.offset = min(max(m.offset, 0), max(len(m.matches)-rows, 0))
}

func (m *model) toggle() {
	if len(m.matches) == 0 {
		return
	}
	index := m.matches[m.cursor].index
	if m.marked[index] {
		delete(m.marked, index)
		return
	}
	m.marked[index] = true
}

func (m *model) commit(insert bool) {
	m.done = true
	m.insert = insert

	if len(m.marked) > 0 {
		indices := make([]int, 0, len(m.marked))
		for index := range m.marked {
			indices = append(indices, index)
		}
		slices.Sort(indices)
		for _, index := range indices {
			m.chosen = append(m.chosen, m.items[index].snippet)
		}
		return
	}

	if len(m.matches) == 0 {
		return
	}
	m.chosen = []snippet.SnippetInfo{m.items[m.matches[m.cursor].index].snippet}
}

func (m *model) resize(width, height int) {
	if width > 0 {
		m.width = width
	}
	if height > 0 {
		m.height = height
	}

	countWidth := len(fmt.Sprintf("%d/%d", len(m.items), len(m.items)))
	promptWidth := runewidth.StringWidth(m.input.Prompt)
	m.input.Width = max(m.width-promptWidth-countWidth-2, 1)
	m.layout()
	m.scroll()
}

// layout sizes the columns to the terminal. The command gets the space that
// is left, so it stays readable as the window narrows.
func (m *model) layout() {
	content := max(m.width-2, 1)

	description := min(max(m.maxDescription, minDescriptionWidth),
		max(content*2/5, minDescriptionWidth))

	gap := ansi.StringWidth(columnSeparator)
	command := content - description - gap
	if command < minCommandWidth {
		description = max(content-gap-minCommandWidth, 4)
		command = content - description - gap
	}

	m.descriptionWidth = description
	m.commandWidth = max(command, 1)
}

func (m *model) listHeight() int {
	preview := m.previewHeight()
	// Input, its divider, the header and the status are always present. The
	// preview adds another divider.
	reserved := 4
	if preview > 0 {
		reserved++
	}
	return max(m.height-preview-reserved, 1)
}

func (m *model) previewHeight() int {
	height := max(m.height, 1)
	preview := min(max(height/4, 2), 6)
	if height-preview-5 < 1 {
		preview = max(height-6, 0)
	}
	return preview
}

func divider(width int) string {
	return strings.Repeat("─", max(width, 1))
}

func padCell(text string, width int) string {
	if width <= 0 {
		return ""
	}
	text = truncate(text, width)
	if padding := width - ansi.StringWidth(text); padding > 0 {
		return text + strings.Repeat(" ", padding)
	}
	return text
}

// wrap breaks text at the given width so a long command does not rely on the
// terminal to wrap it, which would desynchronise the renderer.
func wrap(text string, width int) string {
	rendered := lipgloss.NewStyle().Width(max(width, 1)).Render(text)

	lines := strings.Split(rendered, "\n")
	for i := range lines {
		lines[i] = strings.TrimRight(lines[i], " ")
	}
	return strings.Join(lines, "\n")
}

func truncate(text string, width int) string {
	return ansi.Truncate(text, max(width, 1), "...")
}
