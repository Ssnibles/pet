package cmd

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/spf13/cobra"
)

// deleteHints label the two ways out of the picker when removing. Both keys
// delete, so the status line shows one.
var deleteHints = formHints{enter: "delete", insert: "delete"}

func newRmCmd(o *options) *cobra.Command {
	cmd := &cobra.Command{
		Use:     "rm",
		Aliases: []string{"remove"},
		Short:   "Delete the selected snippets",
		Long: "Delete the selected snippets. Mark several with tab.\n" +
			"The snippets are removed from the file they came from.",
		PreRunE: o.loadConfig,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return o.runRm(cmd.InOrStdin(), cmd.OutOrStdout())
		},
	}
	cmd.Flags().BoolVar(&o.rm.force, "force", false, "delete without asking")
	addQueryFlag(cmd, &o.rm.query)
	addTagFilterFlag(cmd, o, &o.rm.tag)
	return cmd
}

func (o *options) runRm(in io.Reader, out io.Writer) error {
	p := o.picker(pickOptions{query: o.rm.query, tag: o.rm.tag})

	list, err := p.load(true)
	if err != nil {
		return err
	}

	result, err := p.chooseFrom(list, deleteHints)
	if err != nil {
		return err
	}
	if len(result.Snippets) == 0 {
		return nil
	}

	if !o.rm.force {
		question := fmt.Sprintf("Remove %d snippet(s)?", len(result.Snippets))
		ok, err := confirm(in, out, question)
		if err != nil {
			return err
		}
		if !ok {
			fmt.Fprintln(out, "Nothing removed")
			return nil
		}
	}

	if list.Remove(result.Snippets) == 0 {
		return nil
	}
	if err := o.store().Save(list); err != nil {
		return err
	}

	descriptions := make([]string, 0, len(result.Snippets))
	for _, s := range result.Snippets {
		fmt.Fprintf(out, "Removed: %s\n", s.Description)
		descriptions = append(descriptions, s.Description)
	}

	// A deleted snippet should not keep a usage count.
	_ = o.usage().Forget(descriptions)

	return o.autoSync()
}

// confirm asks a yes/no question and reports whether the answer was yes.
func confirm(in io.Reader, out io.Writer, question string) (bool, error) {
	fmt.Fprintf(out, "%s [y/N] ", question)

	line, err := bufio.NewReader(in).ReadString('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		return false, err
	}

	answer := strings.ToLower(strings.TrimSpace(line))
	return answer == "y" || answer == "yes", nil
}
