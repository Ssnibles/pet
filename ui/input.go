package ui

import "github.com/charmbracelet/bubbles/textinput"

// ConfigureInput sets pet's editing keys on a text input, following vim: ctrl+h
// and ctrl+l move the caret left and right, and ctrl+w deletes the word before
// it. Backspace deletes a single character. ctrl+j and ctrl+k belong to the
// screen, which moves between fields or down the list with them.
func ConfigureInput(input *textinput.Model) {
	input.KeyMap.CharacterBackward.SetKeys("left", "ctrl+b", "ctrl+h")
	input.KeyMap.CharacterForward.SetKeys("right", "ctrl+f", "ctrl+l")
	input.KeyMap.DeleteWordBackward.SetKeys("alt+backspace", "ctrl+w")
	input.KeyMap.DeleteCharacterBackward.SetKeys("backspace")
	input.KeyMap.DeleteAfterCursor.SetKeys()
}
