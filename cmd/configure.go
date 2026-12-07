package cmd

import (
	"github.com/spf13/cobra"
)

func newConfigureCmd(o *options) *cobra.Command {
	return &cobra.Command{
		Use:     "configure",
		Short:   "Edit config file",
		Long:    "Edit config file in the configured editor.",
		PreRunE: o.loadConfigForEditing,
		RunE: func(*cobra.Command, []string) error {
			return o.runner().edit(o.editor(), o.configFile, 0)
		},
	}
}
