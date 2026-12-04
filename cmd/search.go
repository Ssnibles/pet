package cmd

import (
	"fmt"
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
			return o.runSearch()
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

func (o *options) runSearch() error {
	commands, err := o.picker().commands(o.pickerOptions(), o.flags.raw)
	if err != nil {
		return err
	}

	fmt.Fprint(os.Stdout, strings.Join(commands, o.flags.delimiter))
	if term.IsTerminal(int(os.Stdout.Fd())) {
		fmt.Fprintln(os.Stdout)
	}
	return nil
}
