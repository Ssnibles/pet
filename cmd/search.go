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
			"Enter runs the chosen command, alt+enter prints it. With a shell " +
			"binding, enter runs on the terminal and alt+enter inserts the command.",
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
	hints := runHints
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

	// alt+enter, or --raw which skips the form: hand the command back to the
	// shell binding. On a terminal there is no buffer, so it is just printed.
	if picked.insert || o.flags.raw {
		fmt.Fprint(out, strings.Join(picked.commands, o.flags.delimiter))
		if terminal {
			fmt.Fprintln(out)
		}
		return nil
	}

	// A shell binding captures stdout. Run the command against the terminal
	// instead, otherwise its output would replace the prompt line.
	runOut := out
	if !terminal {
		runOut = os.Stderr
	}
	return o.runCommands(picked.commands, runOut)
}
