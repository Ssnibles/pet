package cmd

import (
	"os"

	"github.com/knqyf263/pet/snippet"
	"github.com/spf13/cobra"
)

func newEditCmd(o *options) *cobra.Command {
	cmd := &cobra.Command{
		Use:     "edit",
		Short:   "Edit snippet file",
		Long:    "Edit the snippet file in the configured editor.",
		PreRunE: o.loadConfig,
		RunE: func(*cobra.Command, []string) error {
			return o.runEdit()
		},
	}
	addQueryFlag(cmd, &o.edit.query)
	addTagFilterFlag(cmd, o, &o.edit.tag)
	return cmd
}

func (o *options) runEdit() error {
	mainFile, err := o.store().Path()
	if err != nil {
		return err
	}

	file := mainFile

	// With snippet directories there are several files to choose from.
	if len(o.config.General.SnippetDirs) > 0 {
		file, err = o.picker(pickOptions{query: o.edit.query, tag: o.edit.tag}).file(editHints)
		if err != nil {
			return err
		}
		if file == "" {
			return nil
		}
	}

	return o.editFile(file, 0)
}

// editSnippets opens the file of each chosen snippet in the editor at its
// block. The picker's ctrl+e uses it, so a snippet can be edited without
// leaving pet first.
func (o *options) editSnippets(list *snippet.Snippets, targets []snippet.SnippetInfo) error {
	for _, target := range targets {
		file := target.Filename
		if file == "" {
			var err error
			file, err = o.store().Path()
			if err != nil {
				return err
			}
		}

		line, err := snippetHeaderLine(file, snippetBlockLine(list, target))
		if err != nil {
			return err
		}
		if err := o.editFile(file, line); err != nil {
			return err
		}
	}
	return nil
}

// snippetBlockLine returns the position of target among the snippets in its
// file, which is the snippet header the editor should open at.
func snippetBlockLine(list *snippet.Snippets, target snippet.SnippetInfo) int {
	index := 0
	for _, s := range list.Snippets {
		if s.Same(target) {
			return index
		}
		if s.Filename == target.Filename {
			index++
		}
	}
	return 0
}

// editFile opens file in the editor. The main snippet file is synced when the
// editor changed it; snippet directories are not synced, by design.
func (o *options) editFile(file string, line int) error {
	mainFile, err := o.store().Path()
	if err != nil {
		return err
	}

	before, err := os.Stat(file)
	if err != nil {
		return err
	}

	if err := o.runner().edit(o.editor(), file, line); err != nil {
		return err
	}

	after, err := os.Stat(file)
	if err != nil {
		return err
	}
	if before.ModTime().Equal(after.ModTime()) && before.Size() == after.Size() {
		return nil
	}

	if file != mainFile {
		return nil
	}
	return o.autoSync()
}
