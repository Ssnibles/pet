package cmd

import (
	"fmt"
	"io"

	"github.com/knqyf263/pet/snippet"
	"github.com/spf13/cobra"
)

func newMvCmd(o *options) *cobra.Command {
	return &cobra.Command{
		Use:     "mv <old> <new>",
		Aliases: []string{"rename"},
		Short:   "Rename a snippet description",
		Long: "Rename a snippet by its exact description. The new description must\n" +
			"not already be in use.",
		Args:              cobra.ExactArgs(2),
		ValidArgsFunction: o.completeFirstDescription,
		PreRunE:           o.loadConfig,
		RunE: func(cmd *cobra.Command, args []string) error {
			return o.runMv(args[0], args[1], cmd.OutOrStdout())
		},
	}
}

func (o *options) runMv(from, to string, out io.Writer) error {
	list, err := o.store().Load(true)
	if err != nil {
		return err
	}

	index, matches := findDescription(list, from)
	switch {
	case matches == 0:
		return fmt.Errorf("no snippet is called %q", from)
	case matches > 1:
		return fmt.Errorf("%d snippets are called %q, remove the duplicate first", matches, from)
	case from == to:
		return fmt.Errorf("the new description is the same as the old one")
	}

	if _, exists := list.FindByDescription(to); exists {
		return fmt.Errorf("a snippet with the description %q already exists", to)
	}

	list.Snippets[index].Description = to
	if err := o.store().Save(list); err != nil {
		return err
	}

	// A renamed snippet keeps its place in the usage order.
	_ = o.usage().Rename(from, to)

	fmt.Fprintf(out, "Renamed: %s -> %s\n", from, to)
	return o.autoSync()
}

// findDescription returns the index of the first snippet with the description
// and how many snippets carry it.
func findDescription(list *snippet.Snippets, description string) (index, matches int) {
	index = -1
	for i, s := range list.Snippets {
		if s.Description != description {
			continue
		}
		matches++
		if index < 0 {
			index = i
		}
	}
	return index, matches
}
