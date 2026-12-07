package ui

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestWidthCountsCellsNotBytes(t *testing.T) {
	assert.Equal(t, 3, Width("abc"))
	assert.Equal(t, 4, Width("\x1b[1mbold\x1b[0m"), "styling takes no cells")
	assert.Equal(t, 6, Width("日本語"), "wide characters take two cells")
}

func TestTruncateMarksTheCut(t *testing.T) {
	assert.Equal(t, "abcdef", Truncate("abcdef", 6), "text that fits is untouched")
	assert.Equal(t, "abc...", Truncate("abcdefgh", 6), "the marker is part of the width")
	assert.Equal(t, "\x1b[1ma...\x1b[0m", Truncate("\x1b[1mabcdef\x1b[0m", 4),
		"styling survives the cut")
	assert.Equal(t, "", Truncate("abc", 1), "a marker that does not fit leaves nothing")
}

func TestCutDoesNotMarkTheCut(t *testing.T) {
	assert.Equal(t, "abc", Cut("abcdef", 3))
	assert.Equal(t, "abc", Cut("abc", 5), "text that fits is untouched")
}

func TestPadFillsToTheWidth(t *testing.T) {
	assert.Equal(t, "ab  ", Pad("ab", 4))
	assert.Equal(t, "a...", Pad("abcdef", 4), "a long value is cut before it is filled")
	assert.Equal(t, "", Pad("abcdef", 0))
}
