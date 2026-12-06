package cmd

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/ergochat/readline"
	"github.com/fatih/color"
	"github.com/knqyf263/pet/path"
	"github.com/knqyf263/pet/snippet"
	"github.com/spf13/cobra"
)

// errCanceled is returned when the user aborts a prompt.
var errCanceled = errors.New("canceled")

func newNewCmd(o *options) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "new COMMAND",
		Short: "Create a new snippet",
		Long:  "Create a new snippet (default: $HOME/.config/pet/snippet.toml)",
		RunE: func(_ *cobra.Command, args []string) error {
			err := o.createSnippet(os.Stdin, os.Stdout, args)
			if errors.Is(err, errCanceled) {
				return nil
			}
			return err
		},
	}
	cmd.Flags().BoolVarP(&o.flags.askTags, "tag", "t", false,
		"display the tag prompt (delimiter: space)")
	cmd.Flags().BoolVarP(&o.flags.multiLine, "multiline", "m", false,
		"enter a multiline snippet (press enter twice on an empty line to finish)")
	cmd.Flags().BoolVarP(&o.flags.useEditor, "editor", "e", false,
		"create the snippet in the editor")
	return cmd
}

// prompter reads answers from the terminal. One instance is reused for all
// questions so that the input is buffered once.
type prompter struct {
	line *readline.Instance
}

func newPrompter(out io.Writer, in io.ReadCloser) (*prompter, error) {
	line, err := readline.NewEx(&readline.Config{
		Stdin:             in,
		Stdout:            out,
		InterruptPrompt:   "^C",
		EOFPrompt:         "exit",
		HistorySearchFold: true,
	})
	if err != nil {
		return nil, err
	}
	return &prompter{line: line}, nil
}

func (p *prompter) Close() error {
	return p.line.Close()
}

// readline reads one line. A ctrl+c that leaves text on the line asks again;
// one on an empty line cancels.
func (p *prompter) readline() (string, error) {
	for {
		text, err := p.line.Readline()
		switch {
		case errors.Is(err, readline.ErrInterrupt):
			if text == "" {
				return "", errCanceled
			}
		case errors.Is(err, io.EOF):
			return "", errCanceled
		case err != nil:
			return "", err
		default:
			return text, nil
		}
	}
}

// ask reads one line. An empty answer is asked again unless allowEmpty is set,
// in which case it ends the question.
func (p *prompter) ask(message string, allowEmpty bool) (string, error) {
	p.line.SetPrompt(message)

	for {
		text, err := p.readline()
		if err != nil {
			return "", err
		}

		text = strings.TrimSpace(text)
		if text == "" && !allowEmpty {
			continue
		}
		return text, nil
	}
}

// The multiline prompt ends when the user enters two blank lines in a row.
const (
	readingFirstLine = iota
	readingLines
	readingTerminator
)

func (p *prompter) askMultiline(message, continuation string) (string, error) {
	p.line.SetPrompt(message)

	var command strings.Builder
	state := readingFirstLine

	for {
		text, err := p.readline()
		if err != nil {
			return "", err
		}

		switch state {
		case readingFirstLine:
			if text == "" {
				continue
			}
			command.WriteString(text)
			state = readingLines
			p.line.SetPrompt(continuation)
		case readingLines:
			if text == "" {
				state = readingTerminator
				continue
			}
			command.WriteString("\n" + text)
		case readingTerminator:
			if text == "" {
				return command.String(), nil
			}
			command.WriteString("\n" + text)
			state = readingLines
		}
	}
}

// createSnippet prompts for a snippet and appends it to the main snippet file.
func (o *options) createSnippet(in io.ReadCloser, out io.Writer, args []string) error {
	list, err := o.store().Load(false)
	if err != nil {
		return err
	}

	prompts, err := newPrompter(out, in)
	if err != nil {
		return err
	}
	defer prompts.Close()

	var newSnippet snippet.SnippetInfo

	if len(args) > 0 {
		newSnippet.Command = strings.Join(args, " ")
		fmt.Fprintf(out, "%s %s\n", color.HiYellowString("Command>"), newSnippet.Command)
	} else {
		switch {
		case o.flags.multiLine:
			newSnippet.Command, err = prompts.askMultiline(
				color.YellowString("Command> "), color.YellowString(".......> "))
		case o.flags.useEditor:
			return o.createInEditor(list)
		default:
			newSnippet.Command, err = prompts.ask(color.HiYellowString("Command> "), false)
		}
		if err != nil {
			return err
		}
	}

	newSnippet.Description, err = prompts.ask(color.HiGreenString("Description> "), false)
	if err != nil {
		return err
	}

	if o.flags.askTags {
		tags, err := prompts.ask(color.HiCyanString("Tag> "), true)
		if err != nil {
			return err
		}
		newSnippet.Tag = strings.Fields(tags)
	}

	if existing, ok := list.FindByDescription(newSnippet.Description); ok {
		return fmt.Errorf("a snippet with the description %q already exists", existing.Description)
	}

	// An empty filename means the main snippet file, which Save expands.
	list.Snippets = append(list.Snippets, newSnippet)
	if err := list.Save(o.config.General.SnippetFile); err != nil {
		return err
	}

	fmt.Fprintf(out, "Added: %s\n", newSnippet.Description)

	return o.autoSync()
}

// createInEditor appends an empty snippet and opens the snippet file at that
// block so the user can fill it in.
func (o *options) createInEditor(list *snippet.Snippets) error {
	list.Snippets = append(list.Snippets, snippet.SnippetInfo{})
	if err := list.Save(o.config.General.SnippetFile); err != nil {
		return err
	}

	file, err := path.Expand(o.config.General.SnippetFile)
	if err != nil {
		return err
	}

	line, err := lastSnippetLine(file)
	if err != nil {
		return err
	}

	editErr := o.runner().edit(o.config.General.Editor, file, line)

	// Remove the placeholder even when the editor failed, so quitting without
	// writing anything leaves the file as it was.
	if err := o.dropEmptySnippets(); err != nil {
		return err
	}
	if editErr != nil {
		return editErr
	}
	return o.autoSync()
}

// dropEmptySnippets removes the blocks that an editor session left blank, so
// quitting without writing anything does not add junk to the file.
func (o *options) dropEmptySnippets() error {
	list, err := o.store().Load(false)
	if err != nil {
		return err
	}

	kept := make([]snippet.SnippetInfo, 0, len(list.Snippets))
	for _, s := range list.Snippets {
		if s.Description != "" || s.Command != "" {
			kept = append(kept, s)
		}
	}

	if len(kept) == len(list.Snippets) {
		return nil
	}

	list.Snippets = kept
	return list.Save(o.config.General.SnippetFile)
}

// lastSnippetLine returns the line number of the last [[Snippets]] header.
func lastSnippetLine(file string) (int, error) {
	data, err := os.ReadFile(file)
	if err != nil {
		return 0, fmt.Errorf("read snippet file: %w", err)
	}

	line := 0
	for i, text := range strings.Split(string(data), "\n") {
		if strings.TrimSpace(text) == "[[Snippets]]" {
			line = i + 1
		}
	}
	return line, nil
}
