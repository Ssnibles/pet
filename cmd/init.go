package cmd

import (
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/spf13/cobra"
)

// shellBindings holds the recommended key binding for each shell. They run
// pet search at the prompt and put the chosen command on the command line, so
// the user decides whether to run it. All three use ctrl+x ctrl+r, a key that
// is free in a default bash, zsh and fish.
var shellBindings = map[string]string{
	"bash": `pet-select() {
  local buffer
  buffer=$(pet search --query "$READLINE_LINE")
  READLINE_LINE=$buffer
  READLINE_POINT=${#buffer}
}
bind -x '"\C-x\C-r": pet-select'`,

	"zsh": `pet-select() {
  local buffer
  buffer=$(pet search --query "$LBUFFER")
  BUFFER=$buffer
  CURSOR=${#buffer}
  zle redisplay
}
zle -N pet-select
bindkey '^X^R' pet-select`,

	"fish": `function pet-select
    set -l command (pet search --query (commandline -b) | string collect)
    if test -n "$command"
        commandline -r -- $command
    end
    commandline -f repaint
end
bind \cx\cr pet-select
bind -M insert \cx\cr pet-select`,
}

// shells lists the shells pet init knows, sorted.
func shells() []string {
	return slices.Sorted(maps.Keys(shellBindings))
}

func newInitCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "init <shell>",
		Short: "Print the shell integration for a shell",
		Long: "Print the function and key binding that run pet search at the prompt.\n" +
			"Add 'eval \"$(pet init bash)\"' to your shell startup file, with the shell you use.",
		Args:      cobra.MatchAll(cobra.MaximumNArgs(1), cobra.OnlyValidArgs),
		ValidArgs: shells(),
		RunE: func(cmd *cobra.Command, args []string) error {
			shell := filepath.Base(os.Getenv("SHELL"))
			if len(args) > 0 {
				shell = args[0]
			}

			binding, ok := shellBindings[shell]
			if !ok {
				return fmt.Errorf("no shell integration for %q, use one of: %s",
					shell, strings.Join(shells(), ", "))
			}

			_, err := fmt.Fprintln(cmd.OutOrStdout(), strings.TrimSpace(binding))
			return err
		},
	}
}
