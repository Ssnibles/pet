package cmd

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/knqyf263/pet/dialog"
	snippetpicker "github.com/knqyf263/pet/picker"
	"github.com/knqyf263/pet/snippet"
)

// chooser opens the picker. Tests replace it with a function that picks
// without a terminal.
type chooser func([]snippet.SnippetInfo, snippetpicker.Options) (snippetpicker.Result, error)

// dialogRunner opens the parameter form. Tests replace it with a function that
// fills the values without a terminal.
type dialogRunner func(dialog.Content, []dialog.Parameter, io.Reader, io.Writer) (dialog.Result, error)

// pickOptions are the parts of a command's flags that shape the picker.
type pickOptions struct {
	query string
	tag   string
	color bool
}

// picker connects the snippet store to the interactive picker.
type picker struct {
	options *options
	choose  chooser
	pick    pickOptions
}

func (o *options) picker(pick pickOptions) picker {
	choose := o.choose
	if choose == nil {
		choose = snippetpicker.Run
	}
	return picker{options: o, choose: choose, pick: pick}
}

// formHints label the two ways out of the parameter form.
type formHints struct {
	enter  string
	insert string
}

var (
	// runHints are for a captured search: enter runs, alt+enter inserts.
	runHints = formHints{enter: "run", insert: "insert"}
	// printHints are for a terminal, where there is no input buffer to insert
	// into, and for exec, which only ever prints the command.
	printHints = formHints{enter: "run", insert: "print"}
	// copyHints are for clip, where enter copies instead of running.
	copyHints = formHints{enter: "copy", insert: "print"}
	// editHints are for choosing the file to edit. Both keys select it.
	editHints = formHints{enter: "edit", insert: "edit"}
)

// selection is the outcome of the picker: the commands to act on, and whether
// the user asked for them as text rather than for them to be run.
type selection struct {
	commands []string
	// descriptions identify the chosen snippets, for the usage counts.
	descriptions []string
	insert       bool
}

// commands returns the picked commands. When a single snippet was picked and
// raw is false, the parameter form is shown first.
func (p picker) commands(raw bool, hints formHints) (selection, error) {
	// The list is kept so an edit can open the snippet's own block.
	list, err := p.load(true)
	if err != nil {
		return selection{}, err
	}

	result, err := p.chooseFrom(list, hints)
	if err != nil {
		return selection{}, err
	}
	if result.Edit {
		return selection{}, p.options.editSnippets(list, result.Snippets)
	}

	picked := result.Snippets
	if len(picked) == 0 {
		return selection{}, nil
	}

	// alt+enter at the picker asks for the raw commands, so it skips the form.
	skipForms := raw || result.Insert
	insert := result.Insert

	commands := make([]string, 0, len(picked))
	descriptions := make([]string, 0, len(picked))
	for _, s := range picked {
		command := s.Command

		// Fill the parameters of every picked snippet, one form at a time,
		// so a marked set runs with real values instead of placeholders.
		if !skipForms {
			if params := dialog.ParseParams(s.Command); len(params) > 0 {
				form, ok, err := p.options.fillParams(s, params, hints)
				if err != nil {
					return selection{}, err
				}
				if !ok {
					// The user left a form without filling it in.
					return selection{}, nil
				}
				command = form.Command
				insert = insert || form.Insert
			}
		}

		commands = append(commands, command)
		descriptions = append(descriptions, s.Description)
	}
	return selection{commands: commands, descriptions: descriptions, insert: insert}, nil
}

// file returns the snippet file of the picked snippet. Snippets from snippet
// directories report the file they came from.
func (p picker) file(hints formHints) (string, error) {
	result, err := p.selected(true, hints)
	if err != nil {
		return "", err
	}
	if len(result.Snippets) == 0 {
		return "", nil
	}
	return result.Snippets[0].Filename, nil
}

// selected loads the snippets and returns the ones the user picked.
func (p picker) selected(includeDirs bool, hints formHints) (snippetpicker.Result, error) {
	list, err := p.load(includeDirs)
	if err != nil {
		return snippetpicker.Result{}, err
	}
	return p.chooseFrom(list, hints)
}

// load returns the snippets to choose from, or an error explaining why there
// are none.
func (p picker) load(includeDirs bool) (*snippet.Snippets, error) {
	tags := splitTags(p.pick.tag)

	list, err := p.options.loadSnippets(includeDirs, tags)
	if err != nil {
		return nil, err
	}

	if len(list.Snippets) == 0 {
		if len(tags) > 0 {
			return nil, fmt.Errorf("no snippets tagged %s", strings.Join(tags, ", "))
		}
		return nil, errors.New("no snippets yet, add one with 'pet new'")
	}

	return list, nil
}

// chooseFrom opens the picker for an already loaded list.
func (p picker) chooseFrom(list *snippet.Snippets, hints formHints) (snippetpicker.Result, error) {
	return p.choose(list.Snippets, snippetpicker.Options{
		Query:      p.pick.query,
		Color:      p.pick.color || p.options.config.General.Color,
		Theme:      p.options.config.Theme,
		EnterHint:  hints.enter,
		InsertHint: hints.insert,
		In:         os.Stdin,
		Out:        os.Stderr,
	})
}

// fillParams opens the parameter form. It reports false when the user
// cancels without filling it in.
func (o *options) fillParams(s snippet.SnippetInfo, params []dialog.Parameter, hints formHints) (dialog.Result, bool, error) {
	content := dialog.Content{
		Description: s.Description,
		Command:     s.Command,
		EnterHint:   hints.enter,
		InsertHint:  hints.insert,
		Theme:       o.config.Theme,
	}
	run := dialog.Run
	if o.runForm != nil {
		run = o.runForm
	}

	result, err := run(content, params, os.Stdin, os.Stderr)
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
