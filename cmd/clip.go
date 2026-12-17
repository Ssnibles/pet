package cmd

import (
	"fmt"
	"io"
	"strings"

	"github.com/atotto/clipboard"
	"github.com/knqyf263/pet/ui"
	"github.com/spf13/cobra"
)

func newClipCmd(o *options) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "clip",
		Short: "Copy the selected commands",
		Long: "Copy the selected commands to the clipboard.\n" +
			"Enter copies, alt+enter prints. --raw skips the parameter form.",
		PreRunE: o.loadConfig,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return o.runClip(cmd.OutOrStdout())
		},
	}
	cmd.Flags().BoolVar(&o.clip.raw, "raw", false,
		"copy the raw command without entering the parameter form")
	cmd.Flags().BoolVar(&o.clip.showCommand, "command", false,
		"print the selected command before copying it")
	addQueryFlag(cmd, &o.clip.query)
	addTagFilterFlag(cmd, o, &o.clip.tag)
	addDelimiterFlag(cmd, &o.clip.delimiter)
	return cmd
}

func (o *options) runClip(out io.Writer) error {
	picked, err := o.picker(pickOptions{query: o.clip.query, tag: o.clip.tag}).commands(o.clip.raw, copyHints)
	if err != nil {
		return err
	}
	if len(picked.commands) == 0 {
		return nil
	}

	command := strings.Join(picked.commands, o.clip.delimiter)

	// alt+enter in the form asks for the command as text, not a copy.
	if picked.insert {
		fmt.Fprintln(out, command)
		return nil
	}

	if o.clip.showCommand && command != "" {
		fmt.Fprintf(out, "%s: %s\n", ui.NewPalette(out).Label("Command"), command)
	}

	return clipboard.WriteAll(command)
}
