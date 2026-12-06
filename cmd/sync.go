package cmd

import (
	"context"

	petSync "github.com/knqyf263/pet/sync"
	"github.com/spf13/cobra"
)

func newSyncCmd(o *options) *cobra.Command {
	return &cobra.Command{
		Use:   "sync",
		Short: "Sync snippets",
		Long:  "Sync snippets with a gist, a GitHub Enterprise gist or GitLab",
		RunE: func(*cobra.Command, []string) error {
			client, err := petSync.NewClient(o.config)
			if err != nil {
				return err
			}
			return petSync.Sync(context.Background(), client, o.store())
		},
	}
}
