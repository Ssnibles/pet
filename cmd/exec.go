package cmd

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/spf13/cobra"
)

func newExecCmd(o *options) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "exec",
		Short: "Run the selected commands",
		Long:  "Run the selected commands directly",
		RunE: func(*cobra.Command, []string) error {
			return o.exec(os.Stdin, os.Stdout)
		},
	}
	cmd.Flags().BoolVar(&o.flags.color, "color", false, "enable colorized output (only fzf)")
	cmd.Flags().BoolVarP(&o.flags.silent, "silent", "s", false, "suppress the command output")
	addQueryFlag(cmd, &o.flags)
	addTagFilterFlag(cmd, &o.flags)
	addDelimiterFlag(cmd, &o.flags)
	return cmd
}

func (o *options) exec(in io.ReadCloser, out io.Writer) error {
	picked, err := o.picker().commands(o.pickerOptions(), false, runHints)
	if err != nil {
		return err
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
	return o.runner().run(command, os.Stdin, out)
}
