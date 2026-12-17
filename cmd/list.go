package cmd

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/knqyf263/pet/snippet"
	"github.com/knqyf263/pet/ui"
	"github.com/spf13/cobra"
)

// defaultFormat is the format of the plain output.
const defaultFormat = "text"

func newListCmd(o *options) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "Show all snippets",
		Long: "Show all snippets. Use --oneline for one line per snippet, " +
			"--tag to filter, and --format for machine-readable output.",
		PreRunE: o.loadConfig,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return o.runList(cmd.OutOrStdout())
		},
	}
	cmd.Flags().BoolVar(&o.list.oneLine, "oneline", false, "display snippets in one line")
	cmd.Flags().StringVar(&o.list.format, "format", defaultFormat,
		"output format: text, json or toml")
	addTagFilterFlag(cmd, o, &o.list.tag)
	_ = cmd.RegisterFlagCompletionFunc("format", cobra.FixedCompletions(
		[]cobra.Completion{"text", "json", "toml"}, cobra.ShellCompDirectiveNoFileComp))
	return cmd
}

func (o *options) runList(out io.Writer) error {
	if o.list.oneLine && cmp.Or(o.list.format, defaultFormat) != defaultFormat {
		return errors.New("--oneline describes the text output, so it cannot be used with --format")
	}

	list, err := o.loadSnippets(true, splitTags(o.list.tag))
	if err != nil {
		return err
	}

	switch cmp.Or(o.list.format, defaultFormat) {
	case "text":
		palette := ui.NewPalette(out)
		width := o.config.General.ColumnWidth()
		for _, s := range list.Snippets {
			if o.list.oneLine {
				printOneLine(out, palette, s, width)
				continue
			}
			printSnippet(out, palette, s, o.debug)
		}
		return nil
	case "json":
		return writeJSON(out, normaliseTags(list.Snippets))
	case "toml":
		document, err := list.TOML()
		if err != nil {
			return err
		}
		_, err = io.WriteString(out, document)
		return err
	default:
		return fmt.Errorf("unknown format %q, use text, json or toml", o.list.format)
	}
}

// writeJSON writes value as indented JSON, followed by a newline.
func writeJSON(out io.Writer, value any) error {
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return fmt.Errorf("convert to JSON: %w", err)
	}
	_, err = fmt.Fprintln(out, string(data))
	return err
}

// normaliseTags gives every snippet an empty tag list, so the JSON shape does
// not depend on whether the file wrote a Tag key. An empty list stays a list.
func normaliseTags(list []snippet.SnippetInfo) []snippet.SnippetInfo {
	if list == nil {
		return []snippet.SnippetInfo{}
	}
	for i := range list {
		if list[i].Tag == nil {
			list[i].Tag = []string{}
		}
	}
	return list
}

func printOneLine(out io.Writer, palette *ui.Palette, s snippet.SnippetInfo, width int) {
	fmt.Fprintf(out, "%s : %s\n",
		palette.Description(ui.Pad(s.Description, width)),
		palette.Command(s.DisplayCommand()))
}

func printSnippet(out io.Writer, palette *ui.Palette, s snippet.SnippetInfo, debug bool) {
	if debug {
		fmt.Fprintf(out, "%12s %s\n", palette.Filename("   Filename:"), s.Filename)
	}
	fmt.Fprintf(out, "%12s %s\n",
		palette.Description("Description:"), s.Description)

	lines := strings.Split(s.Command, "\n")
	fmt.Fprintf(out, "%12s %s\n", palette.Command("    Command:"), lines[0])
	for _, line := range lines[1:] {
		fmt.Fprintf(out, "%12s %s\n", "", line)
	}

	if len(s.Tag) > 0 {
		fmt.Fprintf(out, "%12s %s\n",
			palette.Tag("        Tag:"), strings.Join(s.Tag, " "))
	}
	if s.Output != "" {
		output := strings.ReplaceAll(s.Output, "\n", "\n             ")
		fmt.Fprintf(out, "%12s %s\n", palette.Output("     Output:"), output)
	}

	fmt.Fprintln(out, strings.Repeat("-", 30))
}
