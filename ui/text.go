// Package ui holds the terminal handling and text fitting shared by pet's
// interactive screens and its plain output.
package ui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

// Width is the number of terminal cells text takes, ignoring styling.
func Width(text string) int {
	return ansi.StringWidth(text)
}

// Truncate cuts text to width cells, marking the cut with "...". Styling is
// kept, so the result can sit inside a styled row.
func Truncate(text string, width int) string {
	return ansi.Truncate(text, max(width, 1), "...")
}

// Pad truncates text to width and fills the rest with spaces.
func Pad(text string, width int) string {
	return PadStyled(text, width, lipgloss.NewStyle())
}

// PadStyled truncates text to width and fills the rest with style, so a cursor
// row's band stays unbroken.
func PadStyled(text string, width int, style lipgloss.Style) string {
	if width <= 0 {
		return ""
	}
	text = Truncate(text, width)
	if padding := width - Width(text); padding > 0 {
		return text + style.Render(strings.Repeat(" ", padding))
	}
	return text
}

// Cut hard-truncates text to width cells without marking the cut, for callers
// that add their own ellipsis.
func Cut(text string, width int) string {
	return ansi.Truncate(text, max(width, 1), "")
}
