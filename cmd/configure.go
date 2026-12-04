package cmd

import (
	"github.com/spf13/cobra"
)

func newConfigureCmd(o *options) *cobra.Command {
	return &cobra.Command{
		Use:   "configure",
		Short: "Edit config file",
		Long:  "Edit config file (default: opened by vim)",
		RunE: func(*cobra.Command, []string) error {
			return o.runner().edit(o.config.General.Editor, o.configFile, 0)
		},
	}
}
