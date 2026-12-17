package cmd

import (
	"cmp"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/ergochat/readline"
	"github.com/knqyf263/pet/dialog"
	"github.com/knqyf263/pet/path"
	"github.com/knqyf263/pet/snippet"
	"github.com/knqyf263/pet/ui"
	"github.com/spf13/cobra"
)

// errCancelled is returned when the user aborts a prompt. The form has its
// own ErrCanceled because a prompt and a form are separate interactions.
var errCancelled = errors.New("cancelled")

// fieldFiller opens the new-snippet form. Tests replace it with a function
// that fills the fields without a terminal.
type fieldFiller func(dialog.Content, []dialog.Field, func([]string) error, io.Reader, io.Writer) ([]string, error)

func newNewCmd(o *options) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "new [COMMAND]",
		Short: "Create a new snippet",
		Long: "Create a new snippet in a snippet file. The command can be given as\n" +
			"arguments or entered in the form, and the form can write it to any file.\n" +
			"With --description the snippet is written from the flags without asking.",
		PreRunE: o.loadConfig,
		RunE: func(cmd *cobra.Command, args []string) error {
			err := o.createSnippet(os.Stdin, cmd.OutOrStdout(), args)
			if errors.Is(err, errCancelled) {
				return nil
			}
			return err
		},
	}
	cmd.Flags().BoolVarP(&o.new.askTags, "ask-tag", "t", false,
		"ask for tags (delimiter: space)")
	// --tag was this flag before --tags was added for setting them.
	cmd.Flags().BoolVar(&o.new.askTags, "tag", false, "alias for --ask-tag")
	_ = cmd.Flags().MarkHidden("tag")
	cmd.Flags().BoolVarP(&o.new.multiLine, "multiline", "m", false,
		"enter a multiline snippet (press enter twice on an empty line to finish)")
	cmd.Flags().BoolVarP(&o.new.useEditor, "editor", "e", false,
		"create the snippet in the editor")
	cmd.Flags().StringVar(&o.new.description, "description", "",
		"set the description without prompting")
	cmd.Flags().StringVar(&o.new.tags, "tags", "",
		"set the tags without prompting (comma separated)")
	cmd.Flags().StringVar(&o.new.file, "file", "",
		"snippet file to add to (default is the configured snippet file)")
	_ = cmd.RegisterFlagCompletionFunc("tags", o.completeTags)

	// Everything after the first word belongs to the command, so
	// "pet new git log --oneline" works without a -- separator.
	cmd.Flags().SetInterspersed(false)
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
				return "", errCancelled
			}
		case errors.Is(err, io.EOF):
			return "", errCancelled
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

// createSnippet appends a snippet to the file chosen for it. With
// --description it takes the snippet from the flags, so it can be used from a
// script. Otherwise it asks in the floating window, or with plain prompts when
// there is no terminal.
func (o *options) createSnippet(in io.ReadCloser, out io.Writer, args []string) error {
	switch {
	case o.new.description != "":
		return o.createFromFlags(out, args)
	case o.new.useEditor && len(args) == 0:
		return o.createInEditor()
	case o.new.multiLine && len(args) == 0:
		return o.createFromPrompts(in, out, args)
	case o.canFillInAWindow(in, out):
		return o.createWithForm(in, out, args)
	default:
		return o.createFromPrompts(in, out, args)
	}
}

// target resolves the file a new snippet is written to. chosen is the value
// from the window; an empty value falls back to --file and then to the
// configured snippet file.
func (o *options) target(chosen string) (string, error) {
	file := cmp.Or(chosen, o.new.file, o.config.General.SnippetFile)
	if file == "" {
		return "", errors.New("no snippet file configured, set snippetfile or use --file")
	}
	return path.File(file)
}

// loadTarget returns the snippets already in file, or an empty list when the
// file does not exist yet.
func loadTarget(file string) (*snippet.Snippets, error) {
	if _, err := os.Stat(file); errors.Is(err, fs.ErrNotExist) {
		return &snippet.Snippets{}, nil
	}
	return snippet.Store{File: file}.Load(false)
}

// checkTarget reports whether file can be written, so the window can refuse a
// path that would only fail after it closes.
func checkTarget(file string) error {
	dir := filepath.Dir(file)

	info, err := os.Stat(dir)
	if err != nil {
		return fmt.Errorf("cannot write %s: %w", file, err)
	}
	if !info.IsDir() {
		return fmt.Errorf("%s is not a directory", dir)
	}

	if info, err := os.Stat(file); err == nil && info.IsDir() {
		return fmt.Errorf("%s is a directory", file)
	}
	return nil
}

// createWithForm asks for the snippet in the same floating window as the
// parameter form, including the file to write it to.
func (o *options) createWithForm(in io.Reader, out io.Writer, args []string) error {
	content := dialog.Content{
		Description: "New snippet",
		EnterHint:   "create",
		InsertHint:  "create",
		Theme:       o.config.Theme,
	}

	// Each field and the snippet member it fills travel together, so adding a
	// field cannot put the values out of step with it.
	type input struct {
		field dialog.Field
		set   func(string)
	}

	var newSnippet snippet.SnippetInfo
	var chosenFile string
	var inputs []input

	if len(args) > 0 {
		// The command came from the arguments, so show it as a preview and ask
		// for the rest.
		newSnippet.Command = strings.Join(args, " ")
		content.Command = newSnippet.Command
	} else {
		inputs = append(inputs, input{
			field: dialog.Field{Label: "Command", Required: true},
			set:   func(value string) { newSnippet.Command = value },
		})
	}

	inputs = append(inputs, input{
		field: dialog.Field{Label: "Description", Required: true},
		set:   func(value string) { newSnippet.Description = value },
	})
	descriptionIndex := len(inputs) - 1

	if o.new.askTags {
		tags := o.tagNames()
		inputs = append(inputs, input{
			field: dialog.Field{Label: "Tag", Complete: func(value string) []string {
				return completeTagWord(tags, value)
			}},
			set: func(value string) { newSnippet.Tag = strings.Fields(value) },
		})
	}

	inputs = append(inputs, input{
		field: dialog.Field{
			Label:    "File",
			Value:    cmp.Or(o.new.file, o.config.General.SnippetFile),
			Complete: dialog.CompletePath,
		},
		set: func(value string) { chosenFile = value },
	})
	fileIndex := len(inputs) - 1

	fields := make([]dialog.Field, 0, len(inputs))
	for _, in := range inputs {
		fields = append(fields, in.field)
	}

	fill := o.fillForm
	if fill == nil {
		fill = dialog.RunFields
	}

	validate := func(values []string) error {
		target, err := o.target(values[fileIndex])
		if err != nil {
			return err
		}
		if err := checkTarget(target); err != nil {
			return err
		}
		return o.checkDuplicateDescription(target, values[descriptionIndex])
	}

	values, err := fill(content, fields, validate, in, out)
	if errors.Is(err, dialog.ErrCanceled) {
		return errCancelled
	}
	if err != nil {
		return err
	}

	for i, value := range values {
		inputs[i].set(value)
	}

	target, err := o.target(chosenFile)
	if err != nil {
		return err
	}
	list, err := loadTarget(target)
	if err != nil {
		return err
	}
	return o.addSnippet(target, list, out, newSnippet)
}

// canFillInAWindow reports whether the floating window can be drawn. Without a
// terminal for input and output, pet new falls back to plain prompts so it can
// still be scripted.
func (o *options) canFillInAWindow(in io.Reader, out io.Writer) bool {
	return o.fillForm != nil || (ui.IsTerminalReader(in) && ui.IsTerminal(out))
}

// createFromPrompts asks for the snippet one line at a time. It is the fallback
// when there is no terminal, and the only mode for --multiline.
func (o *options) createFromPrompts(in io.ReadCloser, out io.Writer, args []string) error {
	prompts, err := newPrompter(out, in)
	if err != nil {
		return err
	}
	defer prompts.Close()

	palette := ui.NewPalette(out)
	var newSnippet snippet.SnippetInfo

	if len(args) > 0 {
		newSnippet.Command = strings.Join(args, " ")
		fmt.Fprintf(out, "%s %s\n", palette.Command("Command>"), newSnippet.Command)
	} else {
		if o.new.multiLine {
			newSnippet.Command, err = prompts.askMultiline(
				palette.Label("Command> "), palette.Label(".......> "))
		} else {
			newSnippet.Command, err = prompts.ask(palette.Command("Command> "), false)
		}
		if err != nil {
			return err
		}
	}

	newSnippet.Description, err = prompts.ask(palette.Description("Description> "), false)
	if err != nil {
		return err
	}

	if o.new.askTags {
		tags, err := prompts.ask(palette.Tag("Tag> "), true)
		if err != nil {
			return err
		}
		newSnippet.Tag = strings.Fields(tags)
	}

	target, err := o.target("")
	if err != nil {
		return err
	}
	list, err := loadTarget(target)
	if err != nil {
		return err
	}
	return o.addSnippet(target, list, out, newSnippet)
}

// createFromFlags builds the snippet from --description, --tags and the command
// arguments, so pet new can be used without a prompt.
func (o *options) createFromFlags(out io.Writer, args []string) error {
	if len(args) == 0 {
		return errors.New("give the command after --description, for example: " +
			"pet new --description \"list files\" ls -la")
	}
	if o.new.useEditor {
		return errors.New("--editor and --description are different ways of writing a snippet; use one")
	}

	target, err := o.target("")
	if err != nil {
		return err
	}
	list, err := loadTarget(target)
	if err != nil {
		return err
	}

	return o.addSnippet(target, list, out, snippet.SnippetInfo{
		Command:     strings.Join(args, " "),
		Description: o.new.description,
		Tag:         splitTags(o.new.tags),
	})
}

// addSnippet appends a snippet to target and syncs it when it is the main file
// and auto-sync is on.
func (o *options) addSnippet(target string, list *snippet.Snippets, out io.Writer, newSnippet snippet.SnippetInfo) error {
	if err := o.checkDuplicateDescription(target, newSnippet.Description); err != nil {
		return err
	}

	store := snippet.Store{File: target}
	list.Snippets = append(list.Snippets, newSnippet)
	if err := store.Save(list); err != nil {
		return err
	}

	fmt.Fprintf(out, "Added: %s\n", newSnippet.Description)
	if !o.configured(target) {
		fmt.Fprintf(out, "Note: %s is not in snippetfile or snippetdirs, so pet will not list it\n", target)
	}

	return o.syncNew(target)
}

// checkDuplicateDescription looks through every snippet source and the target
// file, because the description is how a snippet is named everywhere it is
// shown.
func (o *options) checkDuplicateDescription(target, description string) error {
	configured, err := o.store().Load(true)
	if err != nil {
		return err
	}
	inTarget, err := loadTarget(target)
	if err != nil {
		return err
	}

	for _, list := range []*snippet.Snippets{configured, inTarget} {
		if existing, ok := list.FindByDescription(description); ok {
			return fmt.Errorf("a snippet with the description %q already exists", existing.Description)
		}
	}
	return nil
}

// configured reports whether file is one of the snippet sources pet reads,
// which are the main file and the files below snippetdirs.
func (o *options) configured(file string) bool {
	if mainFile, err := o.store().Path(); err == nil && file == mainFile {
		return true
	}

	for _, dir := range o.config.General.SnippetDirs {
		abs, err := path.Expand(dir)
		if err != nil {
			continue
		}
		if strings.HasPrefix(file, abs+string(filepath.Separator)) {
			return true
		}
	}
	return false
}

// syncNew syncs the main snippet file when the new snippet went into it. Other
// files are not synced.
func (o *options) syncNew(target string) error {
	mainFile, err := o.store().Path()
	if err != nil || target != mainFile {
		return nil
	}
	return o.autoSync()
}

// createInEditor appends an empty snippet and opens the file at that block so
// the user can fill it in.
func (o *options) createInEditor() error {
	target, err := o.target("")
	if err != nil {
		return err
	}
	list, err := loadTarget(target)
	if err != nil {
		return err
	}

	store := snippet.Store{File: target}
	list.Snippets = append(list.Snippets, snippet.SnippetInfo{})
	if err := store.Save(list); err != nil {
		return err
	}

	line, err := lastSnippetLine(target)
	if err != nil {
		return err
	}

	editErr := o.runner().edit(o.editor(), target, line)

	// Remove the placeholder even when the editor failed, so quitting without
	// writing anything leaves the file as it was.
	if err := o.dropEmptySnippets(target); err != nil {
		return err
	}
	if editErr != nil {
		return editErr
	}
	return o.syncNew(target)
}

// dropEmptySnippets removes the blocks that an editor session left blank, so
// quitting without writing anything does not add junk to the file.
func (o *options) dropEmptySnippets(target string) error {
	store := snippet.Store{File: target}
	list, err := store.Load(false)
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
	return store.Save(list)
}

// snippetHeader matches a [[Snippets]] table header in any case and spacing,
// so a hand-edited file still opens at its last snippet.
var snippetHeader = regexp.MustCompile(`(?i)^\s*\[\[\s*snippets\s*\]\]\s*$`)

// snippetHeaderLines returns the line of every snippet table header in file.
func snippetHeaderLines(file string) ([]int, error) {
	data, err := os.ReadFile(file)
	if err != nil {
		return nil, fmt.Errorf("read snippet file: %w", err)
	}

	var lines []int
	for i, text := range strings.Split(string(data), "\n") {
		if snippetHeader.MatchString(text) {
			lines = append(lines, i+1)
		}
	}
	return lines, nil
}

// lastSnippetLine returns the line of the last snippet header, which is where
// a new snippet goes.
func lastSnippetLine(file string) (int, error) {
	lines, err := snippetHeaderLines(file)
	if err != nil {
		return 0, err
	}
	if len(lines) == 0 {
		return 0, nil
	}
	return lines[len(lines)-1], nil
}

// snippetHeaderLine returns the line of the nth snippet header, or 0 when the
// file has fewer blocks.
func snippetHeaderLine(file string, index int) (int, error) {
	lines, err := snippetHeaderLines(file)
	if err != nil {
		return 0, err
	}
	if index < 0 || index >= len(lines) {
		return 0, nil
	}
	return lines[index], nil
}
