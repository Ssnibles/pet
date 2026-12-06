package cmd

import (
	"fmt"
	"strings"

	"github.com/atotto/clipboard"
	"github.com/fatih/color"
	"github.com/spf13/cobra"
)

func newClipCmd(o *options) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "clip",
		Short: "Copy the selected commands",
		Long: "Copy the selected commands to the clipboard.\n" +
			"Enter copies, alt+enter prints. --raw skips the parameter form.",
		RunE: func(*cobra.Command, []string) error {
			return o.runClip()
		},
	}
	cmd.Flags().BoolVar(&o.flags.raw, "raw", false,
		"copy the raw command without entering the parameter form")
	cmd.Flags().BoolVar(&o.flags.showCommand, "command", false,
		"print the selected command before copying it")
	addQueryFlag(cmd, &o.flags)
	addTagFilterFlag(cmd, &o.flags)
	addDelimiterFlag(cmd, &o.flags)
	return cmd
}

func (o *options) runClip() error {
	picked, err := o.picker().commands(o.pickerOptions(), o.flags.raw, copyHints)
	if err != nil {
		return err
	}
	if len(picked.commands) == 0 {
		return nil
	}

	command := strings.Join(picked.commands, o.flags.delimiter)

	// alt+enter in the form asks for the command as text, not a copy.
	if picked.insert {
		fmt.Println(command)
		return nil
	}

	if o.flags.showCommand && command != "" {
		fmt.Printf("%s: %s\n", color.YellowString("Command"), command)
	}

	return clipboard.WriteAll(command)
}
