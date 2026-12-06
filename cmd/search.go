package cmd

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/spf13/cobra"
	"golang.org/x/term"
)

func newSearchCmd(o *options) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "search",
		Short: "Search snippets",
		Long: "Search snippets interactively (default filtering tool: fzf).\n" +
			"Enter runs the chosen command, alt+enter prints it.",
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
	picked, err := o.picker().commands(o.pickerOptions(), o.flags.raw, runHints)
	if err != nil {
		return err
	}
	if len(picked.commands) == 0 {
		return nil
	}

	// alt+enter in the form, or --raw which skips the form: hand the
	// command back for the shell.
	if picked.insert || o.flags.raw {
		fmt.Fprint(out, strings.Join(picked.commands, o.flags.delimiter))
		if file, ok := out.(*os.File); ok && term.IsTerminal(int(file.Fd())) {
			fmt.Fprintln(out)
		}
		return nil
	}

	return o.runCommands(picked.commands, out)
}
