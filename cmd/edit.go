package cmd

import (
	"os"

	"github.com/spf13/cobra"
)

func newEditCmd(o *options) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "edit",
		Short: "Edit snippet file",
		Long:  "Edit the snippet file in the configured editor.",
		RunE: func(*cobra.Command, []string) error {
			return o.runEdit()
		},
	}
	addQueryFlag(cmd, &o.flags)
	addTagFilterFlag(cmd, &o.flags)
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
		file, err = o.picker().file(o.pickerOptions())
		if err != nil {
			return err
		}
		if file == "" {
			return nil
		}
	}

	before, err := os.Stat(file)
	if err != nil {
		return err
	}

	if err := o.runner().edit(o.config.General.Editor, file, 0); err != nil {
		return err
	}

	after, err := os.Stat(file)
	if err != nil {
		return err
	}
	if before.ModTime().Equal(after.ModTime()) && before.Size() == after.Size() {
		return nil
	}

	// Snippet directories are not synced, by design.
	if file != mainFile {
		return nil
	}
	return o.autoSync()
}
