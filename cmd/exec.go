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
		PreRunE: o.loadConfig,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return o.runExec(cmd.OutOrStdout())
		},
	}
	cmd.Flags().BoolVar(&o.exec.color, "color", false, "colour the snippet list")
	cmd.Flags().BoolVarP(&o.exec.silent, "silent", "s", false,
		"do not print the command before running it")
	addQueryFlag(cmd, &o.exec.query)
	addTagFilterFlag(cmd, o, &o.exec.tag)
	addDelimiterFlag(cmd, &o.exec.delimiter)
	return cmd
}

func (o *options) runExec(out io.Writer) error {
	picked, err := o.picker(pickOptions{query: o.exec.query, tag: o.exec.tag}).commands(false, printHints)
	if err != nil {
		return err
	}
	if len(picked.commands) == 0 {
		return nil
	}

	if picked.insert {
		fmt.Fprintln(out, strings.Join(picked.commands, o.exec.delimiter))
		return nil
	}

	o.recordUsage(picked.descriptions)
	return o.runCommands(picked.commands, o.exec.delimiter, o.exec.silent, out)
}

// runCommands joins the commands with delimiter and runs them through the
// configured shell. silent hides the echoed command.
func (o *options) runCommands(commands []string, delimiter string, silent bool, out io.Writer) error {
	command := strings.Join(commands, delimiter)
	if !silent {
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
