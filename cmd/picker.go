package cmd

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"regexp"
	"slices"
	"strings"

	"github.com/alessio/shellescape"
	"github.com/fatih/color"
	"github.com/knqyf263/pet/dialog"
	"github.com/knqyf263/pet/snippet"
	"golang.org/x/term"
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

// formHints label the two ways out of the parameter form.
type formHints struct {
	enter  string
	insert string
}

var (
	// captureHints are for search when its output is captured by the shell.
	// Both keys return the command, because running it here would hand the
	// caller the command's output instead of the command.
	captureHints = formHints{enter: "insert", insert: "insert"}
	// printHints are for a terminal, where there is no input buffer to insert
	// into, and for exec, which only ever prints the command.
	printHints = formHints{enter: "run", insert: "print"}
	// copyHints are for clip, where enter copies instead of running.
	copyHints = formHints{enter: "copy", insert: "print"}
)

// isTerminal reports whether w is a terminal rather than a pipe or a file.
func isTerminal(w io.Writer) bool {
	file, ok := w.(*os.File)
	return ok && term.IsTerminal(int(file.Fd()))
}

// selection is the outcome of the picker: the commands to act on, and whether
// the user asked for them as text rather than for them to be run.
type selection struct {
	commands []string
	insert   bool
}

// commands returns the picked commands. When a single snippet was picked and
// raw is false, the parameter form is shown first.
func (p picker) commands(args []string, raw bool, hints formHints) (selection, error) {
	picked, err := p.selected(true, args)
	if err != nil {
		return selection{}, err
	}

	if len(picked) == 1 && !raw {
		result, ok, err := p.options.fillParams(picked[0], hints)
		if err != nil {
			return selection{}, err
		}
		if ok {
			return selection{commands: []string{result.Command}, insert: result.Insert}, nil
		}
	}

	commands := make([]string, 0, len(picked))
	for _, s := range picked {
		commands = append(commands, s.Command)
	}
	return selection{commands: commands}, nil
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
	list, err := p.options.loadSnippets(includeDirs)
	if err != nil {
		return nil, err
	}

	if len(list.Snippets) == 0 {
		if tags := splitTags(p.options.flags.tag); len(tags) > 0 {
			return nil, fmt.Errorf("no snippets tagged %s", strings.Join(tags, ", "))
		}
		return nil, errors.New("no snippets yet, add one with 'pet new'")
	}

	return p.show(list, args)
}

func (p picker) show(list *snippet.Snippets, args []string) ([]snippet.SnippetInfo, error) {
	format := p.options.config.General.SnippetFormat()
	colour := p.options.flags.color || p.options.config.General.Color

	// The picker reads these lines through a pipe, so fatih/color's stdout
	// check would drop the codes even though fzf was asked to render them.
	if colour {
		previous := color.NoColor
		color.NoColor = false
		defer func() { color.NoColor = previous }()
	}

	plain := make([]string, 0, len(list.Snippets))
	var input strings.Builder
	for _, s := range list.Snippets {
		line := renderLine(s, format, colour)
		plain = append(plain, stripANSI(line))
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
		line = strings.TrimSuffix(line, "\r")
		if line == "" {
			continue
		}
		// Pickers that understand colour print the line without it, so match
		// on the plain text.
		if i := slices.Index(plain, stripANSI(line)); i >= 0 {
			picked = append(picked, list.Snippets[i])
		}
	}
	return picked, nil
}

var ansiPattern = regexp.MustCompile(`\x1b\[[0-9;?]*[a-zA-Z]`)

// stripANSI removes colour codes so a picker that drops them still matches the
// line pet sent it.
func stripANSI(line string) string {
	return ansiPattern.ReplaceAllString(line, "")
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
func (o *options) fillParams(s snippet.SnippetInfo, hints formHints) (dialog.Result, bool, error) {
	params := dialog.ParseParams(s.Command)
	if len(params) == 0 {
		return dialog.Result{}, false, nil
	}

	content := dialog.Content{
		Description: s.Description,
		Command:     s.Command,
		EnterHint:   hints.enter,
		InsertHint:  hints.insert,
	}
	result, err := dialog.Run(content, params, os.Stdin, os.Stderr)
	if errors.Is(err, dialog.ErrCanceled) {
		return dialog.Result{}, false, nil
	}
	if err != nil {
		return dialog.Result{}, false, err
	}
	return result, true, nil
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
