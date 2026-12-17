package cmd

import (
	"maps"
	"slices"
	"strings"

	"github.com/knqyf263/pet/config"
	"github.com/knqyf263/pet/snippet"
	"github.com/spf13/cobra"
)

// completionSnippets loads the snippets for completion. A missing or broken
// config yields no suggestions instead of an error or a new config.
func (o *options) completionSnippets() []snippet.SnippetInfo {
	if err := o.resolveConfigFile(); err != nil {
		return nil
	}

	cfg, err := config.Load(o.configFile)
	if err != nil {
		return nil
	}
	o.config = cfg

	list, err := o.store().Load(true)
	if err != nil {
		return nil
	}
	return list.Snippets
}

// tagNames returns the tags in use, sorted.
func (o *options) tagNames() []string {
	tags := map[string]bool{}
	for _, s := range o.completionSnippets() {
		for _, tag := range s.Tag {
			tags[tag] = true
		}
	}
	return slices.Sorted(maps.Keys(tags))
}

// completeTags suggests tags in use. A comma in toComplete keeps the tags
// already chosen before it.
func (o *options) completeTags(_ *cobra.Command, _ []string, toComplete string) ([]cobra.Completion, cobra.ShellCompDirective) {
	prefix := ""
	chosen := map[string]bool{}
	if i := strings.LastIndex(toComplete, ","); i >= 0 {
		prefix = toComplete[:i+1]
		for _, tag := range strings.Split(toComplete[:i], ",") {
			chosen[strings.TrimSpace(tag)] = true
		}
	}

	return completeTagChoices(o.tagNames(), prefix, "", chosen), cobra.ShellCompDirectiveNoFileComp
}

// completeTagWord suggests tags for the space-separated tag field in pet new.
func completeTagWord(tags []string, value string) []string {
	head, word := "", value
	if i := strings.LastIndexAny(value, " \t"); i >= 0 {
		head, word = value[:i+1], value[i+1:]
	}

	chosen := map[string]bool{}
	for _, tag := range strings.Fields(value) {
		chosen[tag] = true
	}

	return completeTagChoices(tags, head, word, chosen)
}

func completeTagChoices(tags []string, head, word string, chosen map[string]bool) []string {
	var completions []string
	for _, tag := range tags {
		if chosen[tag] || !strings.HasPrefix(tag, word) {
			continue
		}
		completions = append(completions, head+tag)
	}
	return completions
}

// completeFirstDescription suggests snippet descriptions for the first
// argument only, since later arguments are either a new name or a query
// continuation.
func (o *options) completeFirstDescription(_ *cobra.Command, args []string, _ string) ([]cobra.Completion, cobra.ShellCompDirective) {
	if len(args) > 0 {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}

	var completions []cobra.Completion
	for _, s := range o.completionSnippets() {
		if s.Description != "" {
			completions = append(completions, s.Description)
		}
	}
	return completions, cobra.ShellCompDirectiveNoFileComp
}
