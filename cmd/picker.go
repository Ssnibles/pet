package cmd

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"slices"
	"strings"

	"github.com/alessio/shellescape"
	"github.com/fatih/color"
	"github.com/knqyf263/pet/dialog"
	"github.com/knqyf263/pet/snippet"
)

// picker shows snippets in the configured select command.
type picker struct {
	options *options
}

func (o *options) picker() picker {
	return picker{options: o}
}

// pickerOptions turns the query flag into arguments for the select command.
// The whole command is a shell string, so the query must be quoted.
func (o *options) pickerOptions() []string {
	if o.flags.query == "" {
		return nil
	}
	return []string{"--query " + shellescape.Quote(o.flags.query)}
}

// commands returns the picked commands. When a single snippet was picked and
// raw is false, the parameter form is shown first.
func (p picker) commands(args []string, raw bool) ([]string, error) {
	picked, err := p.selected(true, args)
	if err != nil {
		return nil, err
	}

	if len(picked) == 1 && !raw {
		if filled, ok, err := fillParams(picked[0]); err != nil {
			return nil, err
		} else if ok {
			return []string{filled}, nil
		}
	}

	commands := make([]string, 0, len(picked))
	for _, s := range picked {
		commands = append(commands, s.Command)
	}
	return commands, nil
}

// file returns the snippet file of the picked snippet. Snippets from snippet
// directories report the file they came from.
func (p picker) file(args []string) (string, error) {
	picked, err := p.selected(true, args)
	if err != nil {
		return "", err
	}
	if len(picked) == 0 {
		return "", nil
	}
	return picked[0].Filename, nil
}

// selected loads the snippets and returns the ones the user picked, in
// selection order.
func (p picker) selected(includeDirs bool, args []string) ([]snippet.SnippetInfo, error) {
	list, err := p.options.store().Load(includeDirs)
	if err != nil {
		return nil, err
	}

	if tags := splitTags(p.options.flags.tag); len(tags) > 0 {
		list = list.FilterByTags(tags)
	}

	return p.show(list, args)
}

func (p picker) show(list *snippet.Snippets, args []string) ([]snippet.SnippetInfo, error) {
	format := p.options.config.General.SnippetFormat()
	colour := p.options.flags.color || p.options.config.General.Color

	lines := make([]string, 0, len(list.Snippets))
	var input strings.Builder
	for _, s := range list.Snippets {
		line := renderLine(s, format, colour)
		lines = append(lines, line)
		input.WriteString(line)
		input.WriteByte('\n')
	}

	command := strings.TrimSpace(
		p.options.config.General.SelectCommand() + " " + strings.Join(args, " "))

	var out bytes.Buffer
	if err := p.options.runner().run(command, strings.NewReader(input.String()), &out); err != nil {
		if isCancel(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("run %q: %w", command, err)
	}

	var picked []snippet.SnippetInfo
	for _, line := range strings.Split(strings.TrimSuffix(out.String(), "\n"), "\n") {
		if line == "" {
			continue
		}
		if i := slices.Index(lines, line); i >= 0 {
			picked = append(picked, list.Snippets[i])
		}
	}
	return picked, nil
}

func renderLine(s snippet.SnippetInfo, format string, colour bool) string {
	description, tags := s.Description, s.DisplayTags()
	if colour {
		description = color.HiRedString(description)
		tags = color.HiCyanString(tags)
	}
	return snippet.FormatLine(format, description, s.DisplayCommand(), tags)
}

// fillParams opens the parameter form. It reports false when the command has
// no placeholders or when the user cancels.
func fillParams(s snippet.SnippetInfo) (filled string, ok bool, err error) {
	params := dialog.ParseParams(s.Command)
	if len(params) == 0 {
		return "", false, nil
	}

	content := dialog.Content{Description: s.Description, Command: s.Command}
	filled, err = dialog.Run(content, params, os.Stdin, os.Stderr)
	if errors.Is(err, dialog.ErrCanceled) {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	return filled, true, nil
}

func splitTags(tag string) []string {
	var tags []string
	for _, t := range strings.Split(tag, ",") {
		if t = strings.TrimSpace(t); t != "" {
			tags = append(tags, t)
		}
	}
	return tags
}

// isCancel reports whether the select command ended because the user quit it
// or found no match. Both are normal and must not be treated as failures.
func isCancel(err error) bool {
	var exitErr *exec.ExitError
	if !errors.As(err, &exitErr) {
		return false
	}
	switch exitErr.ExitCode() {
	case 1, 130:
		return true
	default:
		return false
	}
}
