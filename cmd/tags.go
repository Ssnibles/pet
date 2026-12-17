package cmd

import (
	"cmp"
	"fmt"
	"io"
	"maps"
	"slices"

	"github.com/knqyf263/pet/ui"
	"github.com/spf13/cobra"
)

func newTagsCmd(o *options) *cobra.Command {
	cmd := &cobra.Command{
		Use:     "tags",
		Short:   "List the tags in use",
		Long:    "List every tag with the number of snippets that carry it, most used first.",
		PreRunE: o.loadConfig,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return o.runTags(cmd.OutOrStdout())
		},
	}
	cmd.Flags().StringVar(&o.tags.format, "format", defaultFormat,
		"output format: text or json")
	_ = cmd.RegisterFlagCompletionFunc("format", cobra.FixedCompletions(
		[]cobra.Completion{"text", "json"}, cobra.ShellCompDirectiveNoFileComp))
	return cmd
}

// tagCount is one row of the JSON output.
type tagCount struct {
	Tag   string `json:"tag"`
	Count int    `json:"count"`
}

func (o *options) runTags(out io.Writer) error {
	list, err := o.loadSnippets(true, nil)
	if err != nil {
		return err
	}

	counts := map[string]int{}
	for _, s := range list.Snippets {
		for _, tag := range s.Tag {
			counts[tag]++
		}
	}

	tags := slices.Sorted(maps.Keys(counts))
	slices.SortStableFunc(tags, func(a, b string) int {
		return counts[b] - counts[a]
	})

	switch cmp.Or(o.tags.format, defaultFormat) {
	case "text":
		width := 0
		for _, tag := range tags {
			width = max(width, ui.Width(tag))
		}
		for _, tag := range tags {
			fmt.Fprintf(out, "%s  %d\n", ui.Pad(tag, width), counts[tag])
		}
		return nil
	case "json":
		rows := make([]tagCount, 0, len(tags))
		for _, tag := range tags {
			rows = append(rows, tagCount{Tag: tag, Count: counts[tag]})
		}
		return writeJSON(out, rows)
	default:
		return fmt.Errorf("unknown format %q, use text or json", o.tags.format)
	}
}
