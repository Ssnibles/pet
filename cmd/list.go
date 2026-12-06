package cmd

import (
	"fmt"
	"strings"

	"github.com/fatih/color"
	"github.com/knqyf263/pet/snippet"
	"github.com/mattn/go-runewidth"
	"github.com/spf13/cobra"
)

func newListCmd(o *options) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "Show all snippets",
		Long: "Show all snippets. Use --oneline for one line per snippet " +
			"and --tag to filter.",
		RunE: func(*cobra.Command, []string) error {
			return o.runList()
		},
	}
	cmd.Flags().BoolVar(&o.flags.oneLine, "oneline", false, "display snippets in one line")
	addTagFilterFlag(cmd, &o.flags)
	return cmd
}

func (o *options) runList() error {
	list, err := o.loadSnippets(true)
	if err != nil {
		return err
	}

	width := o.config.General.ColumnWidth()
	for _, s := range list.Snippets {
		if o.flags.oneLine {
			printOneLine(s, width)
			continue
		}
		printSnippet(s, o.flags.debug)
	}
	return nil
}

func printOneLine(s snippet.SnippetInfo, width int) {
	description := runewidth.FillRight(runewidth.Truncate(s.Description, width, "..."), width)
	fmt.Fprintf(color.Output, "%s : %s\n",
		color.HiGreenString(description), color.HiYellowString(s.DisplayCommand()))
}

func printSnippet(s snippet.SnippetInfo, debug bool) {
	if debug {
		fmt.Fprintf(color.Output, "%12s %s\n", color.RedString("   Filename:"), s.Filename)
	}
	fmt.Fprintf(color.Output, "%12s %s\n",
		color.HiGreenString("Description:"), s.Description)

	lines := strings.Split(s.Command, "\n")
	fmt.Fprintf(color.Output, "%12s %s\n", color.HiYellowString("    Command:"), lines[0])
	for _, line := range lines[1:] {
		fmt.Fprintf(color.Output, "%12s %s\n", "", line)
	}

	if len(s.Tag) > 0 {
		fmt.Fprintf(color.Output, "%12s %s\n",
			color.HiCyanString("        Tag:"), strings.Join(s.Tag, " "))
	}
	if s.Output != "" {
		output := strings.ReplaceAll(s.Output, "\n", "\n             ")
		fmt.Fprintf(color.Output, "%12s %s\n", color.HiRedString("     Output:"), output)
	}

	fmt.Println(strings.Repeat("-", 30))
}
