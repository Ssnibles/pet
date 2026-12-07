package ui

import (
	"fmt"
	"io"
	"os"

	"golang.org/x/term"
)

// Terminal returns in as a terminal file, or an error naming the screen that
// needs one. bubbletea cannot read keys from a pipe, so a screen checks this
// first rather than reporting its internal reader error.
func Terminal(in io.Reader, screen string) (*os.File, error) {
	file, ok := in.(*os.File)
	if !ok || !IsTerminalReader(file) {
		return nil, fmt.Errorf("the %s needs a terminal", screen)
	}
	return file, nil
}

// Size returns the terminal size, or zero values when it cannot be read.
func Size(file *os.File) (width, height int) {
	width, height, err := term.GetSize(int(file.Fd()))
	if err != nil {
		return 0, 0
	}
	return width, height
}

// IsTerminal reports whether w is a terminal rather than a pipe or a file.
func IsTerminal(w io.Writer) bool {
	file, ok := w.(*os.File)
	return ok && term.IsTerminal(int(file.Fd()))
}

// IsTerminalReader reports whether in is a terminal rather than a pipe or a
// file.
func IsTerminalReader(in io.Reader) bool {
	file, ok := in.(*os.File)
	return ok && term.IsTerminal(int(file.Fd()))
}
