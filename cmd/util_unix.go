//go:build !windows

package cmd

import (
	"os/exec"
	"slices"
	"strconv"

	"github.com/alessio/shellescape"
)

// newProcess builds the command that runs command. general.cmd replaces the
// shell when it is set, with command passed as one argument.
func newProcess(prefix []string, command string) (*exec.Cmd, error) {
	if len(prefix) > 0 {
		return exec.Command(prefix[0], slices.Concat(prefix[1:], []string{command})...), nil
	}
	return exec.Command("sh", "-c", command), nil
}

func editorCommand(editor, file string, line int) string {
	file = shellescape.Quote(file)
	if line <= 0 {
		return editor + " " + file
	}
	// vim, nano and most editors accept +LINE.
	return editor + " +" + strconv.Itoa(line) + " " + file
}
