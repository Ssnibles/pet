package ui

import (
	"testing"

	"github.com/charmbracelet/x/ansi"
	"github.com/knqyf263/pet/theme"
	"github.com/stretchr/testify/assert"
)

func testStyles() theme.Styles {
	return theme.Theme{}.Styles(nil)
}

func TestHintsFitDropsOptionalHintsFromTheEnd(t *testing.T) {
	hints := Hints{
		{Key: "a", Action: "one"},
		{Key: "b", Action: "two", Optional: true},
		{Key: "c", Action: "three", Optional: true},
		{Key: "d", Action: "four"},
	}

	assert.Equal(t, "a one   b two   c three   d four",
		ansi.Strip(hints.Fit(testStyles(), 80)), "everything fits")

	assert.Equal(t, "a one   b two   d four",
		ansi.Strip(hints.Fit(testStyles(), 24)), "the last optional goes first")

	assert.Equal(t, "a one   d four",
		ansi.Strip(hints.Fit(testStyles(), 20)), "the required hints stay")
}

func TestHintsFitCutsWhenNothingIsOptional(t *testing.T) {
	hints := Hints{
		{Key: "enter", Action: "run"},
		{Key: "esc", Action: "cancel"},
	}

	line := hints.Fit(testStyles(), 10)
	assert.LessOrEqual(t, Width(line), 10)
}
