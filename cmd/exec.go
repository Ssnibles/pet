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
	commands, err := o.picker().commands(o.pickerOptions(), false)
	if err != nil {
		return err
	}

	command := strings.Join(commands, o.flags.delimiter)
	if !o.flags.silent {
		fmt.Fprintf(out, "> %s\n", command)
	}

	return o.runner().run(command, in, out)
}
