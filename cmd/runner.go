package cmd

import (
	"errors"
	"fmt"
	"io"
	"os"
)

// runner executes shell commands using the prefix from general.cmd.
type runner struct {
	prefix []string
}

func (o *options) runner() runner {
	if o.config == nil {
		return runner{}
	}
	return runner{prefix: o.config.General.Cmd}
}

func (r runner) run(command string, in io.Reader, out io.Writer) error {
	process, err := newProcess(r.prefix, command)
	if err != nil {
		return err
	}
	process.Stdin = in
	process.Stdout = out
	process.Stderr = os.Stderr
	return process.Run()
}

// edit opens file in the configured editor at the given line. A line of zero
// opens the file at the top.
func (r runner) edit(editor, file string, line int) error {
	if editor == "" {
		return errors.New("no editor configured, set editor in the config")
	}
	return r.run(editorCommand(editor, file, line), os.Stdin, os.Stdout)
}

// ExitStatus reports that a command pet ran exited non-zero. pet adopts the
// status and prints nothing, because the command has already explained itself.
type ExitStatus struct {
	Code int
}

func (e *ExitStatus) Error() string {
	return fmt.Sprintf("command exited with status %d", e.Code)
}
