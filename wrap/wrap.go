// Package wrap formats text for the terminal.
package wrap

import (
	"strings"

	"github.com/charmbracelet/x/ansi"
)

// Text breaks text at spaces so no line is wider than width. A word is only
// split when it cannot fit on a line of its own. Styling and explicit newlines
// are kept.
func Text(s string, width int) string {
	width = max(width, 1)

	lines := make([]string, 0, strings.Count(s, "\n")+1)
	for _, line := range strings.Split(s, "\n") {
		lines = append(lines, wrapLine(line, width)...)
	}
	return strings.Join(lines, "\n")
}

func wrapLine(line string, width int) []string {
	if ansi.StringWidth(line) <= width {
		return []string{line}
	}

	var lines []string
	var current strings.Builder
	currentWidth := 0

	flush := func() {
		if current.Len() == 0 {
			return
		}
		lines = append(lines, strings.TrimRight(current.String(), " "))
		current.Reset()
		currentWidth = 0
	}

	addSpace := func() {
		if currentWidth > 0 && currentWidth < width {
			current.WriteByte(' ')
			currentWidth++
		}
	}

	addWord := func(word string) {
		wordWidth := ansi.StringWidth(word)
		if wordWidth > width {
			// Neither the word nor the current line can grow any further.
			pieces := strings.Split(ansi.Hardwrap(word, width, false), "\n")
			flush()
			lines = append(lines, pieces[:len(pieces)-1]...)
			current.WriteString(pieces[len(pieces)-1])
			currentWidth = ansi.StringWidth(pieces[len(pieces)-1])
			return
		}

		if currentWidth > 0 && currentWidth+wordWidth > width {
			flush()
		}
		current.WriteString(word)
		currentWidth += wordWidth
	}

	for i, word := range strings.Split(line, " ") {
		// Splitting ate the spaces between the words, so put them back.
		if i > 0 {
			addSpace()
		}
		if word != "" {
			addWord(word)
		}
	}
	flush()
	return lines
}
