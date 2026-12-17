package cmd

import (
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/knqyf263/pet/dialog"
	"github.com/knqyf263/pet/snippet"
	"github.com/spf13/cobra"
)

func newPrintCmd(o *options) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "print [query]",
		Short: "Print the command for a snippet",
		Long: "Print the command for a snippet without opening the picker, so a\n" +
			"snippet can be used from a script or an alias. One snippet must match,\n" +
			"or --all prints every match. Parameters are filled with their defaults;\n" +
			"--raw keeps the placeholders.",
		ValidArgsFunction: o.completeFirstDescription,
		PreRunE:           o.loadConfig,
		RunE: func(cmd *cobra.Command, args []string) error {
			return o.runPrint(args, cmd.OutOrStdout())
		},
	}
	cmd.Flags().BoolVar(&o.print.all, "all", false, "print every matching snippet")
	cmd.Flags().BoolVar(&o.print.raw, "raw", false,
		"print the command with its parameter placeholders")
	addTagFilterFlag(cmd, o, &o.print.tag)
	return cmd
}

func (o *options) runPrint(args []string, out io.Writer) error {
	list, err := o.loadSnippets(true, splitTags(o.print.tag))
	if err != nil {
		return err
	}

	query := strings.TrimSpace(strings.Join(args, " "))
	if query == "" && !o.print.all {
		return errors.New("give a query to match a snippet, or --all to print every snippet")
	}

	matches := list.Snippets
	if query != "" {
		matches = matchingSnippets(list.Snippets, query)
	}

	switch {
	case len(matches) == 0:
		return fmt.Errorf("no snippets match %q", query)
	case len(matches) > 1 && !o.print.all:
		return fmt.Errorf("%d snippets match %q: %s\nUse a narrower query, or --all to print them all",
			len(matches), query, describe(matches))
	}

	for _, s := range matches {
		fmt.Fprintln(out, o.printCommand(s.Command))
	}
	return nil
}

// printCommand fills the parameter placeholders with their defaults, unless
// the user asked for the raw command.
func (o *options) printCommand(command string) string {
	if o.print.raw {
		return command
	}
	return dialog.Fill(command, dialog.ParseParams(command))
}

// matchingSnippets returns the snippets whose searchable text contains query,
// ignoring case.
func matchingSnippets(list []snippet.SnippetInfo, query string) []snippet.SnippetInfo {
	query = strings.ToLower(query)

	var matches []snippet.SnippetInfo
	for _, s := range list {
		if strings.Contains(strings.ToLower(s.SearchText()), query) {
			matches = append(matches, s)
		}
	}
	return matches
}

// describe names the snippets for an ambiguity error.
func describe(list []snippet.SnippetInfo) string {
	names := make([]string, 0, len(list))
	for _, s := range list {
		names = append(names, fmt.Sprintf("%q", s.Description))
	}
	return strings.Join(names, ", ")
}
