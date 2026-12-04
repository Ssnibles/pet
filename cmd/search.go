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
		Long:  "Search snippets interactively (default filtering tool: fzf)",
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

	// alt+enter in the form, or --raw: hand the command back for the shell.
	if picked.insert {
		fmt.Fprint(out, strings.Join(picked.commands, o.flags.delimiter))
		if file, ok := out.(*os.File); ok && term.IsTerminal(int(file.Fd())) {
			fmt.Fprintln(out)
		}
		return nil
	}

	return o.runCommands(picked.commands, out)
}
