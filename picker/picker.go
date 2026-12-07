package picker

import (
	"cmp"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"strconv"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	fzfAlgo "github.com/junegunn/fzf/src/algo"
	fzfUtil "github.com/junegunn/fzf/src/util"
	"github.com/knqyf263/pet/dialog"
	"github.com/knqyf263/pet/snippet"
	"github.com/knqyf263/pet/theme"
	"github.com/knqyf263/pet/ui"
	"github.com/knqyf263/pet/wrap"
)

const (
	defaultWidth        = 80
	defaultHeight       = 24
	columnGap           = "  "
	gutterWidth         = 3
	cursorBar           = "▌"
	markDot             = "●"
	previewLabel        = "Preview"
	scrollbarWidth      = 2 // a gap and the bar
	scrollTrack         = "│"
	scrollThumb         = "█"
	minCommandWidth     = 8
	minDescriptionWidth = len("DESCRIPTION")

	// The fzf matcher allocates its working memory from these slabs. The sizes
	// are the ones fzf uses for a single screen of candidates.
	slabSize  = 100 * 1024
	slabCount = 2048
)

// Options controls what the picker shows and where it reads and writes.
type Options struct {
	// Query is the initial search text.
	Query string
	// Color enables colour for the description, command and tags.
	Color bool
	// Theme is the colour palette. The zero value uses the default palette.
	Theme theme.Theme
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
	// Edit is set when the user asked to edit the snippet instead of choosing
	// it. No command was chosen in that case.
	Edit bool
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
	// description and command are the rune positions the query matched in
	// each column, or nil when there is nothing to highlight.
	description []int
	command     []int
}

type model struct {
	items   []item
	matches []match
	pattern []rune
	slab    *fzfUtil.Slab
	input   textinput.Model
	opts    Options
	styles  theme.Styles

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
	edit   bool
	cancel bool
}

// Run opens the picker and returns what the user chose. A cancelled picker
// returns an empty result and no error.
func Run(list []snippet.SnippetInfo, opts Options) (Result, error) {
	if opts.Out == nil {
		// The picker is drawn on stderr so a shell binding can capture stdout.
		opts.Out = os.Stderr
	}
	if opts.In == nil {
		opts.In = os.Stdin
	}

	// bubbletea cannot read keys from a pipe, so fail with a plain message
	// instead of its internal reader error.
	file, err := ui.Terminal(opts.In, "snippet picker")
	if err != nil {
		return Result{}, err
	}

	initial := newModel(list, opts)
	// The first frame must already fit, before bubbletea sends its size event.
	if width, height := ui.Size(file); width > 0 {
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
	return Result{Snippets: m.chosen, Insert: m.insert, Edit: m.edit}, nil
}

func newModel(list []snippet.SnippetInfo, opts Options) *model {
	// Colour is detected from the stream the picker is drawn on. A model built
	// without one, as the tests do, uses the default renderer.
	var renderer *lipgloss.Renderer
	if opts.Out != nil {
		renderer = lipgloss.NewRenderer(opts.Out)
	}

	m := &model{
		slab:   fzfUtil.MakeSlab(slabSize, slabCount),
		opts:   opts,
		styles: opts.Theme.Styles(renderer),
		width:  defaultWidth,
		height: defaultHeight,
		marked: map[int]bool{},
	}

	m.items = make([]item, 0, len(list))
	for _, s := range list {
		chars := s.SearchChars
		if chars.Length() == 0 {
			// Snippets built by hand do not go through Store.Load.
			s.PrepareSearch()
			chars = s.SearchChars
		}

		it := item{
			snippet:     s,
			description: s.Description,
			command:     s.DisplayCommand(),
			tags:        s.DisplayTags(),
			chars:       chars,
		}
		m.maxDescription = max(m.maxDescription, ui.Width(it.description))
		m.items = append(m.items, it)
	}

	m.input = textinput.New()
	ui.ConfigureInput(&m.input)
	// Bind the caret to the picker's renderer. The default style detects
	// colour from stdout, which a shell binding captures, leaving no caret.
	m.input.Cursor.Style = m.styles.Selection
	m.input.Prompt = "Snippets> "
	m.input.PromptStyle = m.styles.Accent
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
		case "ctrl+e":
			m.commitEdit()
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
		case "ctrl+r":
			m.clearQuery()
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
	lines = append(lines, m.styles.Dim.Render(divider(width)))
	lines = append(lines, "")
	lines = append(lines, m.headerLine(width))

	if len(m.matches) == 0 {
		message := strings.Repeat(" ", gutterWidth) + "no matching snippets"
		lines = append(lines, m.styles.Muted.Render(ui.Truncate(message, width)))
	} else {
		bar := m.scrollbar()
		visible := min(len(m.matches)-m.offset, m.listHeight())
		for i := range visible {
			line := m.row(m.offset+i, width)
			if bar != nil {
				line += bar[i]
			}
			lines = append(lines, line)
		}
	}

	if len(m.matches) > 0 {
		if preview := m.previewHeight(); preview > 0 {
			lines = append(lines, "", m.styles.Muted.Render(previewLabel))
			lines = append(lines, m.previewLines(preview, width)...)
		}
	}

	lines = append(lines, "", m.statusLine(width))

	if len(lines) > height {
		lines = lines[:height]
	}
	for len(lines) < height {
		lines = append(lines, "")
	}
	return strings.Join(lines, "\n")
}

func (m *model) inputLine(width int) string {
	count := fmt.Sprintf("%d/%d", len(m.matches), len(m.items))
	inputWidth := max(width-ui.Width(count)-1, 1)
	line := ui.Pad(m.input.View(), inputWidth) +
		" " + m.styles.Muted.Render(count)
	return ui.Truncate(line, width)
}

func (m *model) headerLine(width int) string {
	// The header shares the row gutter so both columns stay aligned while the
	// terminal is resized.
	description := m.styles.Muted.Render(ui.Pad("DESCRIPTION", m.descriptionWidth))
	command := m.styles.Muted.Render(strings.TrimRight(ui.Pad("COMMAND", m.commandWidth), " "))
	return ui.Truncate(strings.Repeat(" ", gutterWidth)+description+columnGap+command, width)
}

func (m *model) row(pos, width int) string {
	match := m.matches[pos]
	it := m.items[match.index]
	marked := m.marked[match.index]

	descPositions := m.matchPositions(it.description, match.description)
	cmdPositions := m.matchPositions(it.command, match.command)

	if pos == m.cursor {
		// The band runs through the gutter and both cells, so the row reads
		// as one block instead of coloured text.
		mark := " "
		if marked {
			mark = markDot
		}
		band := m.styles.Selection
		description := highlight(it.description, descPositions, band, m.styles.MatchSelected)
		command := highlight(it.command, cmdPositions, band, m.styles.MatchSelected)
		cells := band.Render(mark+" ") +
			ui.PadStyled(description, m.descriptionWidth, band) +
			band.Render(columnGap) +
			ui.PadStyled(command, m.commandWidth, band)
		return ui.Truncate(m.styles.Accent.Render(cursorBar)+cells, width)
	}

	description, command := it.description, it.command
	if m.opts.Color {
		description = highlight(description, descPositions, m.styles.Description, m.styles.Accent)
		command = highlight(command, cmdPositions, m.styles.Command, m.styles.Accent)
	}

	gutter := strings.Repeat(" ", gutterWidth)
	if marked {
		gutter = " " + m.styles.Muted.Render(markDot) + " "
	}
	return ui.Truncate(gutter+ui.Pad(description, m.descriptionWidth)+columnGap+
		ui.Pad(command, m.commandWidth), width)
}

// matchPositions returns every plain occurrence of the query in text. When
// the query is not a substring of the text, it falls back to the positions
// fzf chose for its fuzzy alignment.
func (m *model) matchPositions(text string, fuzzy []int) []int {
	if !m.opts.Color {
		return nil
	}
	if positions := occurrences(text, m.pattern); len(positions) > 0 {
		return positions
	}
	return fuzzy
}

// occurrences returns the rune positions of every case-insensitive match of
// pattern in text.
func occurrences(text string, pattern []rune) []int {
	if len(pattern) == 0 {
		return nil
	}

	runes := []rune(strings.ToLower(text))
	var positions []int
	for i := 0; i+len(pattern) <= len(runes); {
		if !slices.Equal(runes[i:i+len(pattern)], pattern) {
			i++
			continue
		}
		for j := 0; j < len(pattern); j++ {
			positions = append(positions, i+j)
		}
		i += len(pattern)
	}
	return positions
}

// highlight styles the runs of text between the matched positions, so a match
// is shown in the accent colour without breaking the cursor row's band.
func highlight(text string, positions []int, base, match lipgloss.Style) string {
	if len(positions) == 0 {
		return base.Render(text)
	}

	runes := []rune(text)
	marked := make(map[int]bool, len(positions))
	for _, pos := range positions {
		if pos >= 0 && pos < len(runes) {
			marked[pos] = true
		}
	}

	var out strings.Builder
	for i := 0; i < len(runes); {
		end := i
		hit := marked[i]
		for end < len(runes) && marked[end] == hit {
			end++
		}
		style := base
		if hit {
			style = match
		}
		out.WriteString(style.Render(string(runes[i:end])))
		i = end
	}
	return out.String()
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
		// Spread the tags out so they read as separate labels.
		tags = ui.Truncate(strings.ReplaceAll(it.tags, " ", "  "), width)
		if m.opts.Color {
			tags = m.styles.Tag.Render(tags)
		}
	}

	lines := m.previewBlock(it.snippet.Command, commandHeight, width, m.highlightParams)

	// The saved output fills whatever the command left, so it stays visible
	// without pushing the command out of the preview.
	if room := commandHeight - len(lines); it.snippet.Output != "" && room > 0 {
		lines = append(lines, m.previewBlock(it.snippet.Output, room, width, m.muted)...)
	}

	if tags != "" {
		lines = append(lines, tags)
	}
	return lines
}

// muted styles secondary preview text such as the saved output.
func (m *model) muted(text string) string {
	return m.styles.Muted.Render(text)
}

// previewBlock wraps text to the preview, cuts it to height and styles each
// line. The cut line is marked with an ellipsis.
func (m *model) previewBlock(text string, height, width int, style func(string) string) []string {
	lines := strings.Split(wrap.Text(text, width), "\n")
	if len(lines) > height {
		lines = append(lines[:height-1], ui.Truncate(lines[height-1], width))
	}
	for i := range lines {
		lines[i] = style(lines[i])
	}
	return lines
}

func (m *model) highlightParams(line string) string {
	return dialog.HighlightParams(line,
		func(match string) string { return m.styles.Accent.Render(match) },
		func(text string) string { return text })
}

func (m *model) statusLine(width int) string {
	var hints ui.Hints
	if len(m.marked) > 0 {
		hints = append(hints, ui.Hint{
			Key:      fmt.Sprintf("%d", len(m.marked)),
			Action:   "selected",
			Optional: true,
		})
	}

	enter := cmp.Or(m.opts.EnterHint, "select")
	insert := cmp.Or(m.opts.InsertHint, "print")

	hints = append(hints, ui.Hint{Key: "enter", Action: enter})
	if insert != enter {
		hints = append(hints, ui.Hint{Key: "alt+enter", Action: insert, Optional: true})
	}
	hints = append(hints,
		ui.Hint{Key: "tab", Action: "mark", Optional: true},
		ui.Hint{Key: "ctrl+e", Action: "edit", Optional: true},
		ui.Hint{Key: "esc", Action: "cancel"},
	)

	return hints.Fit(m.styles, width)
}

func (m *model) refilter() {
	pattern := []rune(strings.ToLower(strings.TrimSpace(m.input.Value())))
	m.pattern = pattern

	m.matches = m.matches[:0]
	for i := range m.items {
		score := 0
		var description, command []int
		if len(pattern) > 0 {
			result, positions := fzfAlgo.FuzzyMatchV2(false, true, true,
				&m.items[i].chars, pattern, m.opts.Color, m.slab)
			if result.Start < 0 {
				continue
			}
			score = result.Score
			if positions != nil {
				description, command = splitPositions(&m.items[i], *positions)
			}
		}
		m.matches = append(m.matches, match{
			index:       i,
			score:       score,
			description: description,
			command:     command,
		})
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

// splitPositions maps the positions the query matched in the search text to
// the description and command columns.
func splitPositions(it *item, positions []int) (description, command []int) {
	length := len([]rune(it.description))
	start := length + 1
	raw := []rune(it.snippet.Command)

	for _, pos := range positions {
		switch {
		case pos < length:
			description = append(description, pos)
		case pos >= start && pos < start+len(raw):
			command = append(command, displayIndex(raw, pos-start))
		}
	}
	return description, command
}

// displayIndex maps a position in the command to the column, where each
// newline is written as \n.
func displayIndex(command []rune, pos int) int {
	index := pos
	for i := 0; i < pos; i++ {
		if command[i] == '\n' {
			index++
		}
	}
	return index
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

	m.chosen = m.chosenSnippets()
}

// chosenSnippets returns the marked snippets in list order, or the hovered one
// when nothing is marked.
func (m *model) chosenSnippets() []snippet.SnippetInfo {
	if len(m.marked) > 0 {
		indices := make([]int, 0, len(m.marked))
		for index := range m.marked {
			indices = append(indices, index)
		}
		slices.Sort(indices)

		chosen := make([]snippet.SnippetInfo, 0, len(indices))
		for _, index := range indices {
			chosen = append(chosen, m.items[index].snippet)
		}
		return chosen
	}

	if len(m.matches) == 0 {
		return nil
	}
	return []snippet.SnippetInfo{m.items[m.matches[m.cursor].index].snippet}
}

// commitEdit asks the caller to open the chosen snippets in the editor. Marked
// snippets are all edited, one after another.
func (m *model) commitEdit() {
	chosen := m.chosenSnippets()
	if len(chosen) == 0 {
		return
	}
	m.done = true
	m.edit = true
	m.chosen = chosen
}

func (m *model) resize(width, height int) {
	if width > 0 {
		m.width = width
	}
	if height > 0 {
		m.height = height
	}

	// The match count is written as "matches/total", with two counts of equal
	// width.
	countWidth := 2*len(strconv.Itoa(len(m.items))) + 1
	promptWidth := ui.Width(m.input.Prompt)
	m.input.Width = max(m.width-promptWidth-countWidth-2, 1)
	m.layout()
	m.scroll()
}

// layout sizes the columns to the terminal. The command gets the space that
// is left, so it stays readable as the window narrows.
func (m *model) layout() {
	content := max(m.width-gutterWidth-scrollbarWidth, 1)

	description := min(max(m.maxDescription, minDescriptionWidth),
		max(content*2/5, minDescriptionWidth))

	gap := len(columnGap)
	command := content - description - gap
	if command < minCommandWidth {
		description = max(content-gap-minCommandWidth, 4)
		command = content - description - gap
	}

	m.descriptionWidth = description
	m.commandWidth = max(command, 1)
}

// scrollbar returns one cell per list row, or nil when every match fits. The
// bar sits in the last column, with a gap before it.
func (m *model) scrollbar() []string {
	rows := m.listHeight()
	total := len(m.matches)
	if rows <= 0 || total <= rows {
		return nil
	}

	// The thumb covers the visible share of the track, and the space left
	// carries it from the top to the bottom as the offset grows.
	thumbSize := min(max(rows*rows/total, 1), rows)
	pos := (rows - thumbSize) * m.offset / (total - rows)

	track := " " + m.styles.Dim.Render(scrollTrack)
	thumb := " " + m.styles.Muted.Render(scrollThumb)

	bar := make([]string, rows)
	for i := range bar {
		bar[i] = track
		if i >= pos && i < pos+thumbSize {
			bar[i] = thumb
		}
	}
	return bar
}

func (m *model) listHeight() int {
	preview := m.previewHeight()
	// Input, its divider, two blank lines, the header and the status are
	// always present. The preview adds a blank line and its label.
	reserved := 6
	if preview > 0 {
		reserved += 2
	}
	return max(m.height-preview-reserved, 1)
}

func (m *model) previewHeight() int {
	height := max(m.height, 1)
	// The preview needs room for its blank line and label, plus at least one
	// row of the list above it. Short terminals drop the preview instead.
	available := height - 9
	if available < 2 {
		return 0
	}
	return min(max(height/4, 2), min(available, 6))
}

func divider(width int) string {
	return strings.Repeat("─", max(width, 1))
}

// clearQuery empties the search line and shows every snippet again.
func (m *model) clearQuery() {
	m.input.SetValue("")
	m.input.CursorEnd()
	m.cursor = 0
	m.offset = 0
	m.refilter()
}
