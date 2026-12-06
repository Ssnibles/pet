package cmd

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"

	"github.com/spf13/cobra"
)

func newExecCmd(o *options) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "exec",
		Short: "Run the selected commands",
		Long: "Run the selected commands directly.\n" +
			"Enter runs the chosen command, alt+enter prints it.",
		RunE: func(*cobra.Command, []string) error {
			return o.exec(os.Stdout)
		},
	}
	cmd.Flags().BoolVar(&o.flags.color, "color", false, "enable colorized output (only fzf)")
	cmd.Flags().BoolVarP(&o.flags.silent, "silent", "s", false,
		"do not print the command before running it")
	addQueryFlag(cmd, &o.flags)
	addTagFilterFlag(cmd, &o.flags)
	addDelimiterFlag(cmd, &o.flags)
	return cmd
}

func (o *options) exec(out io.Writer) error {
	picked, err := o.picker().commands(o.pickerOptions(), false, printHints)
	if err != nil {
		return err
	}
	if len(picked.commands) == 0 {
		return nil
	}

	if picked.insert {
		fmt.Fprintln(out, strings.Join(picked.commands, o.flags.delimiter))
		return nil
	}

	return o.runCommands(picked.commands, out)
}

// runCommands joins the commands and runs them through the configured shell.
func (o *options) runCommands(commands []string, out io.Writer) error {
	command := strings.Join(commands, o.flags.delimiter)
	if !o.flags.silent {
		fmt.Fprintf(out, "> %s\n", command)
	}

	err := o.runner().run(command, os.Stdin, out)

	// Adopt the status of the command rather than reporting it as a pet error.
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		return &ExitStatus{Code: exitErr.ExitCode()}
	}
	return err
}
