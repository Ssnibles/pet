package ui

import "github.com/charmbracelet/bubbles/textinput"

// EditingKeys adds pet's editing keys to a text input: ctrl+j and ctrl+k move
// the caret left and right, and ctrl+backspace deletes the word before it.
//
// Most terminals send ctrl+backspace as ctrl+h, so that spelling is bound as
// well. ctrl+k can no longer delete to the end of the line, because it is the
// caret key now.
func EditingKeys(input *textinput.Model) {
	input.KeyMap.CharacterBackward.SetKeys("left", "ctrl+b", "ctrl+j")
	input.KeyMap.CharacterForward.SetKeys("right", "ctrl+f", "ctrl+k")
	input.KeyMap.DeleteWordBackward.SetKeys("alt+backspace", "ctrl+w", "ctrl+h")
	input.KeyMap.DeleteAfterCursor.SetKeys()
}
