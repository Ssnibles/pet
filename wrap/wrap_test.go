package wrap

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
	"github.com/stretchr/testify/assert"
)

func TestWrapKeepsShortText(t *testing.T) {
	assert.Equal(t, "echo hi", Text("echo hi", 20))
}

func TestWrapBreaksAtSpaces(t *testing.T) {
	assert.Equal(t, "git log\n--author=Josh", Text("git log --author=Josh", 14))
}

func TestWrapKeepsFlagsWhole(t *testing.T) {
	// lipgloss wraps at a hyphen, so the preview would split "--grep" in two.
	assert.Equal(t, "git log\n--grep=fix", Text("git log --grep=fix", 10))
}

func TestWrapHardBreaksAWordThatCannotFit(t *testing.T) {
	got := Text(strings.Repeat("a", 25), 10)
	assert.Equal(t, strings.Repeat("a", 10)+"\n"+strings.Repeat("a", 10)+"\n"+"aaaaa", got)
}

func TestWrapKeepsNewlines(t *testing.T) {
	assert.Equal(t, "echo one\necho two", Text("echo one\necho two", 20))
}

func TestWrapKeepsStylingInsideTheWidth(t *testing.T) {
	styled := "\x1b[38;5;212m<name>\x1b[0m and more words here"

	got := Text(styled, 12)
	for _, line := range strings.Split(got, "\n") {
		assert.LessOrEqual(t, ansi.StringWidth(line), 12)
	}
	assert.Contains(t, got, "\x1b[38;5;212m")
	assert.Contains(t, ansi.Strip(got), "<name>")
}
