//go:build windows

package cmd

import (
	"fmt"
	"os/exec"
	"slices"
	"strings"
	"syscall"
)

// newProcess builds the command that runs command. general.cmd replaces the
// shell when it is set, with command passed as one argument.
func newProcess(prefix []string, command string) (*exec.Cmd, error) {
	if len(prefix) > 0 {
		return exec.Command(prefix[0], slices.Concat(prefix[1:], []string{command})...), nil
	}

	process := exec.Command("cmd.exe")
	process.SysProcAttr = &syscall.SysProcAttr{CmdLine: fmt.Sprintf("/c \"%s\"", command)}
	return process, nil
}

func editorCommand(editor, file string, _ int) string {
	return editor + " " + quoteWindows(file)
}

func quoteWindows(s string) string {
	return `"` + strings.ReplaceAll(s, `"`, `""`) + `"`
}
