package ui

import "github.com/charmbracelet/bubbles/textinput"

// ConfigureInput sets pet's editing keys on a text input, following vim: ctrl+h
// and ctrl+l move the caret left and right, and Backspace deletes one
// character. ctrl+j and ctrl+k belong to the screen, which moves between fields
// or down the list with them, and ctrl+r clears the field.
//
// There is no word deletion. A word is hard to pick on the command lines pet
// edits, and ctrl+r clears the field without guessing.
func ConfigureInput(input *textinput.Model) {
	input.KeyMap.CharacterBackward.SetKeys("left", "ctrl+b", "ctrl+h")
	input.KeyMap.CharacterForward.SetKeys("right", "ctrl+f", "ctrl+l")
	input.KeyMap.DeleteWordBackward.SetKeys()
	input.KeyMap.DeleteCharacterBackward.SetKeys("backspace")
	// ctrl+k belongs to the screen (next or previous row), so it cannot also
	// delete to the end of the line.
	input.KeyMap.DeleteAfterCursor.SetKeys()
}
