package ui

import (
	"github.com/charmbracelet/bubbles/cursor"
	"github.com/charmbracelet/bubbles/textinput"
)

// ConfigureInput sets pet's editing keys on a text input and keeps the caret
// visible instead of blinking, so it can be seen while it moves.
//
// ctrl+j and ctrl+k move the caret left and right, and ctrl+backspace deletes
// the word before it. Most terminals send ctrl+backspace as ctrl+h, so that
// spelling is bound as well. ctrl+k can no longer delete to the end of the
// line, because it is the caret key now.
func ConfigureInput(input *textinput.Model) {
	input.KeyMap.CharacterBackward.SetKeys("left", "ctrl+b", "ctrl+j")
	input.KeyMap.CharacterForward.SetKeys("right", "ctrl+f", "ctrl+k")
	input.KeyMap.DeleteWordBackward.SetKeys("alt+backspace", "ctrl+w", "ctrl+h")
	input.KeyMap.DeleteAfterCursor.SetKeys()

	input.Cursor.SetMode(cursor.CursorStatic)
}
