package cmd

import (
	"testing"

	"github.com/knqyf263/pet/sync"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSyncOptionsDefaultsToTheUpdateTimes(t *testing.T) {
	o := &options{}

	opts, err := o.syncOptions()
	require.NoError(t, err)
	assert.Equal(t, sync.Options{}, opts)
}

func TestSyncOptionsReadsTheFlags(t *testing.T) {
	o := &options{}
	o.sync.dryRun = true
	o.sync.forceDownload = true

	opts, err := o.syncOptions()
	require.NoError(t, err)
	assert.True(t, opts.DryRun)
	assert.Equal(t, sync.ForceDownload, opts.Force)
}

func TestSyncOptionsRejectsTwoDirections(t *testing.T) {
	o := &options{}
	o.sync.forceUpload = true
	o.sync.forceDownload = true

	_, err := o.syncOptions()
	assert.ErrorContains(t, err, "cannot be used together")
}
