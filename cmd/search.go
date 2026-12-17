package cmd

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/knqyf263/pet/ui"
	"github.com/spf13/cobra"
)

func newSearchCmd(o *options) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "search",
		Short: "Search snippets",
		Long: "Search snippets interactively.\n" +
			"Enter runs the chosen command, alt+enter prints it. With a shell " +
			"binding, enter runs on the terminal and alt+enter inserts the command.",
		PreRunE: o.loadConfig,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return o.runSearch(cmd.OutOrStdout())
		},
	}
	cmd.Flags().BoolVar(&o.search.raw, "raw", false,
		"output the raw command without entering the parameter form")
	cmd.Flags().BoolVar(&o.search.color, "color", false, "colour the snippet list")
	addQueryFlag(cmd, &o.search.query)
	addTagFilterFlag(cmd, o, &o.search.tag)
	addDelimiterFlag(cmd, &o.search.delimiter)
	return cmd
}

func (o *options) runSearch(out io.Writer) error {
	terminal := ui.IsTerminal(out)
	hints := runHints
	if terminal {
		hints = printHints
	}

	picked, err := o.picker(pickOptions{query: o.search.query, tag: o.search.tag, color: o.search.color}).commands(o.search.raw, hints)
	if err != nil {
		return err
	}
	if len(picked.commands) == 0 {
		return nil
	}

	// alt+enter, or --raw which skips the form: hand the command back to the
	// shell binding. On a terminal there is no buffer, so it is just printed.
	if picked.insert || o.search.raw {
		fmt.Fprint(out, strings.Join(picked.commands, o.search.delimiter))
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
	o.recordUsage(picked.descriptions)
	return o.runCommands(picked.commands, o.search.delimiter, false, runOut)
}
