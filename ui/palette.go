package ui

import (
	"io"
	"os"

	"github.com/charmbracelet/lipgloss"
)

// Palette colours pet's plain output. Colour is detected from the stream it is
// written to, so a pipe gets plain text without escape codes.
type Palette struct {
	renderer *lipgloss.Renderer
}

// NewPalette returns a palette for w.
func NewPalette(w io.Writer) *Palette {
	return &Palette{renderer: lipgloss.NewRenderer(w)}
}

// Stdout is the palette for pet's normal output.
func Stdout() *Palette {
	return NewPalette(os.Stdout)
}

// Description colours a snippet description and its label.
func (p *Palette) Description(text string) string {
	return p.bold("10", text)
}

// Command colours a snippet command and its label.
func (p *Palette) Command(text string) string {
	return p.bold("11", text)
}

// Tag colours a snippet tag and its label.
func (p *Palette) Tag(text string) string {
	return p.bold("14", text)
}

// Output colours a saved snippet output and its label.
func (p *Palette) Output(text string) string {
	return p.bold("9", text)
}

// Filename colours the file a snippet came from.
func (p *Palette) Filename(text string) string {
	return p.renderer.NewStyle().Foreground(lipgloss.Color("1")).Render(text)
}

// Label colours a plain word before a value, such as a prompt.
func (p *Palette) Label(text string) string {
	return p.renderer.NewStyle().Foreground(lipgloss.Color("3")).Render(text)
}

func (p *Palette) bold(colour, text string) string {
	return p.renderer.NewStyle().Foreground(lipgloss.Color(colour)).Bold(true).Render(text)
}
