package cmd

import (
	"context"
	"errors"
	"time"

	petSync "github.com/knqyf263/pet/sync"
	"github.com/spf13/cobra"
)

// syncTimeout bounds a sync, in the same way requestTimeout bounds a single
// remote request, so a stalled network cannot leave pet waiting.
const syncTimeout = 30 * time.Second

func newSyncCmd(o *options) *cobra.Command {
	cmd := &cobra.Command{
		Use:     "sync",
		Short:   "Sync snippets",
		Long:    "Sync snippets with a gist, a GitHub Enterprise gist or GitLab",
		PreRunE: o.loadConfig,
		RunE: func(cmd *cobra.Command, _ []string) error {
			opts, err := o.syncOptions()
			if err != nil {
				return err
			}
			opts.Out = cmd.OutOrStdout()
			client, err := petSync.NewClient(o.config)
			if err != nil {
				return err
			}
			ctx, cancel := context.WithTimeout(context.Background(), syncTimeout)
			defer cancel()
			return petSync.Sync(ctx, client, o.store(), opts)
		},
	}
	cmd.Flags().BoolVar(&o.sync.dryRun, "dry-run", false,
		"report what would change without changing anything")
	cmd.Flags().BoolVar(&o.sync.forceUpload, "force-upload", false,
		"upload even when the remote copy is newer")
	cmd.Flags().BoolVar(&o.sync.forceDownload, "force-download", false,
		"download even when the local copy is newer")
	return cmd
}

// syncOptions turns the flags into sync options.
func (o *options) syncOptions() (petSync.Options, error) {
	opts := petSync.Options{DryRun: o.sync.dryRun}
	switch {
	case o.sync.forceUpload && o.sync.forceDownload:
		return petSync.Options{}, errors.New(
			"--force-upload and --force-download cannot be used together")
	case o.sync.forceUpload:
		opts.Force = petSync.ForceUpload
	case o.sync.forceDownload:
		opts.Force = petSync.ForceDownload
	}
	return opts, nil
}
