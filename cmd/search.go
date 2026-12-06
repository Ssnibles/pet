package cmd

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/spf13/cobra"
)

func newSearchCmd(o *options) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "search",
		Short: "Search snippets",
		Long: "Search snippets interactively (default filtering tool: fzf).\n" +
			"Enter runs the chosen command, alt+enter prints it. When the output " +
			"is captured by a shell binding, both keys insert the command.",
		RunE: func(*cobra.Command, []string) error {
			return o.runSearch(os.Stdout)
		},
	}
	cmd.Flags().BoolVar(&o.flags.raw, "raw", false,
		"output the raw command without entering the parameter form")
	cmd.Flags().BoolVar(&o.flags.color, "color", false, "enable colorized output (only fzf)")
	addQueryFlag(cmd, &o.flags)
	addTagFilterFlag(cmd, &o.flags)
	addDelimiterFlag(cmd, &o.flags)
	return cmd
}

func (o *options) runSearch(out io.Writer) error {
	terminal := isTerminal(out)
	hints := captureHints
	if terminal {
		hints = printHints
	}

	picked, err := o.picker().commands(o.pickerOptions(), o.flags.raw, hints)
	if err != nil {
		return err
	}
	if len(picked.commands) == 0 {
		return nil
	}

	// A shell binding captures stdout, so hand back the command rather than
	// the output of running it. On a terminal, alt+enter asks for the command.
	if picked.insert || o.flags.raw || !terminal {
		fmt.Fprint(out, strings.Join(picked.commands, o.flags.delimiter))
		if terminal {
			fmt.Fprintln(out)
		}
		return nil
	}

	return o.runCommands(picked.commands, out)
}
