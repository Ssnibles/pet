package cmd

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestInitPrintsTheBindingForEachShell(t *testing.T) {
	for _, shell := range shells() {
		t.Run(shell, func(t *testing.T) {
			var out bytes.Buffer
			cmd := NewRootCmd()
			cmd.SetOut(&out)
			cmd.SetArgs([]string{"init", shell})

			require.NoError(t, cmd.Execute())
			assert.Contains(t, out.String(), "pet search", "the binding runs pet search")
		})
	}
}

func TestInitRejectsAnUnknownShell(t *testing.T) {
	cmd := NewRootCmd()
	cmd.SetArgs([]string{"init", "tcsh"})

	assert.ErrorContains(t, cmd.Execute(), "tcsh")
}

func TestInitDefaultsToTheShellFromTheEnvironment(t *testing.T) {
	t.Setenv("SHELL", "/usr/bin/zsh")

	var out bytes.Buffer
	cmd := NewRootCmd()
	cmd.SetOut(&out)
	cmd.SetArgs([]string{"init"})

	require.NoError(t, cmd.Execute())
	assert.Contains(t, out.String(), "bindkey '^X^R' pet-select")
}

func TestInitWithoutAShellReportsWhatItKnows(t *testing.T) {
	t.Setenv("SHELL", "")

	cmd := NewRootCmd()
	cmd.SetArgs([]string{"init"})

	assert.ErrorContains(t, cmd.Execute(), "no shell integration")
}
