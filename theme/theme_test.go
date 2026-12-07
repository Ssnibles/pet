package theme

import (
	"io"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
	"github.com/stretchr/testify/assert"
)

func setProfile(t *testing.T, profile termenv.Profile) {
	t.Helper()
	previous := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(profile)
	t.Cleanup(func() { lipgloss.SetColorProfile(previous) })
}

func TestStylesUseTheDefaultPalette(t *testing.T) {
	setProfile(t, termenv.ANSI256)

	styles := Theme{}.Styles(nil)
	assert.Equal(t, "\x1b[1;38;5;212mtext\x1b[0m", styles.Accent.Render("text"))
	assert.Equal(t, "\x1b[38;5;245mtext\x1b[0m", styles.Description.Render("text"))
	assert.Equal(t, "\x1b[38;5;252;48;5;237mtext\x1b[0m", styles.Selection.Render("text"))
	assert.Equal(t, "\x1b[1;38;5;212;48;5;237mtext\x1b[0m", styles.MatchSelected.Render("text"))
}

func TestPartialThemeKeepsTheOtherDefaults(t *testing.T) {
	setProfile(t, termenv.ANSI256)

	styles := Theme{Accent: "45"}.Styles(nil)
	assert.Equal(t, "\x1b[1;38;5;45mtext\x1b[0m", styles.Accent.Render("text"))
	assert.Equal(t, "\x1b[38;5;245mtext\x1b[0m", styles.Tag.Render("text"))
}

func TestStylesAcceptHexColours(t *testing.T) {
	setProfile(t, termenv.TrueColor)

	styles := Theme{Accent: "#ff0000"}.Styles(nil)
	assert.Equal(t, "\x1b[1;38;2;255;0;0mtext\x1b[0m", styles.Accent.Render("text"))
}

func TestStylesFollowTheRenderer(t *testing.T) {
	renderer := lipgloss.NewRenderer(io.Discard)
	renderer.SetColorProfile(termenv.ANSI256)

	styles := Theme{}.Styles(renderer)
	assert.Equal(t, "\x1b[1;38;5;212mtext\x1b[0m", styles.Accent.Render("text"))
}
