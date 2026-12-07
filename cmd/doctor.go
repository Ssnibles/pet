package cmd

import (
	"cmp"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/knqyf263/pet/config"
	"github.com/knqyf263/pet/snippet"
	petSync "github.com/knqyf263/pet/sync"
	"github.com/spf13/cobra"
)

func newDoctorCmd(o *options) *cobra.Command {
	return &cobra.Command{
		Use:   "doctor",
		Short: "Check the config and snippet files",
		Long: "Check the config, the snippet files, the theme, the editor and the sync\n" +
			"settings, and report what needs attention. Nothing is changed. The exit\n" +
			"status is 1 when a check fails.",
		// The checks read the config themselves: a check command must not
		// create a default config as a side effect.
		RunE: func(cmd *cobra.Command, _ []string) error {
			return o.runDoctor(cmd.OutOrStdout())
		},
	}
}

// doctor reports the checks and remembers whether any of them failed.
type doctor struct {
	out    io.Writer
	failed bool
}

func (d *doctor) report(level, format string, args ...any) {
	fmt.Fprintf(d.out, "%-5s %s\n", level, fmt.Sprintf(format, args...))
	if level == "fail" {
		d.failed = true
	}
}

func (o *options) runDoctor(out io.Writer) error {
	d := &doctor{out: out}

	if err := o.resolveConfigFile(); err != nil {
		return err
	}

	// A missing or broken config stops the checks that depend on it.
	data, err := os.ReadFile(o.configFile)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			d.report("fail", "config: %s not found, run 'pet configure'", o.configFile)
		} else {
			d.report("fail", "config: %v", err)
		}
		return d.result()
	}

	cfg, err := config.Load(o.configFile)
	if err != nil {
		d.report("fail", "config: %v", err)
		return d.result()
	}
	o.config = cfg
	d.report("ok", "config: %s", o.configFile)

	o.checkKeys(d, data)
	list := o.checkSnippets(d)
	o.checkUsage(d, list)
	checkTheme(d, data)
	o.checkEditor(d)
	o.checkBackend(d)

	return d.result()
}

// result turns the findings into an exit status. main exits with the status
// without printing an error, so the report is all the user sees.
func (d *doctor) result() error {
	if d.failed {
		return &ExitStatus{Code: 1}
	}
	return nil
}

// checkKeys reports keys that the config does not define. Older pet versions
// wrote keys that are now ignored, so this is a warning rather than a failure.
func (o *options) checkKeys(d *doctor, data []byte) {
	unknown, err := config.UnknownKeys(data)
	if err != nil {
		d.report("fail", "config keys: %v", err)
		return
	}
	if len(unknown) > 0 {
		d.report("warn", "config keys: unknown: %s", strings.Join(unknown, ", "))
		return
	}
	d.report("ok", "config keys")
}

// checkSnippets loads every configured file, which validates the paths and the
// TOML at once.
func (o *options) checkSnippets(d *doctor) *snippet.Snippets {
	list, err := o.store().Load(true)
	if err != nil {
		d.report("fail", "snippets: %v", err)
		return nil
	}
	d.report("ok", "snippets: %d loaded", len(list.Snippets))
	return list
}

// checkUsage reports counts for descriptions that no snippet has any more.
func (o *options) checkUsage(d *doctor, list *snippet.Snippets) {
	if list == nil {
		return
	}

	known := make(map[string]bool, len(list.Snippets))
	for _, s := range list.Snippets {
		known[s.Description] = true
	}

	var stale []string
	for description := range o.usage().Counts() {
		if !known[description] {
			stale = append(stale, description)
		}
	}

	slices.Sort(stale)
	if len(stale) > 0 {
		d.report("warn", "usage: counts for snippets that no longer exist: %s",
			strings.Join(stale, ", "))
		return
	}
	d.report("ok", "usage")
}

// checkTheme reports colours that pet cannot render. The picker is quiet about
// them, so a typo is easy to leave in.
func checkTheme(d *doctor, data []byte) {
	values, err := config.Table(data, "Theme")
	if err != nil {
		d.report("fail", "theme: %v", err)
		return
	}

	var invalid []string
	for name, value := range values {
		colour, ok := value.(string)
		if !ok || !validColour(colour) {
			invalid = append(invalid, fmt.Sprintf("%s = %v", name, value))
		}
	}

	slices.Sort(invalid)
	if len(invalid) > 0 {
		d.report("warn", "theme: not a colour: %s", strings.Join(invalid, ", "))
		return
	}
	d.report("ok", "theme")
}

// colourPattern matches the two forms the theme accepts: a hex colour and a
// 256-colour index.
var colourPattern = regexp.MustCompile(`^(#[0-9a-fA-F]{3}|#[0-9a-fA-F]{6}|\d{1,3})$`)

// validColour reports whether value is a hex colour or a 256-colour index.
func validColour(value string) bool {
	if !colourPattern.MatchString(value) {
		return false
	}
	if strings.HasPrefix(value, "#") {
		return true
	}
	index, _ := strconv.Atoi(value)
	return index <= 255
}

func (o *options) checkEditor(d *doctor) {
	editor := o.editor()
	name, _, _ := strings.Cut(editor, " ")
	if _, err := exec.LookPath(name); err != nil {
		d.report("warn", "editor: %q not found, set editor or $EDITOR", editor)
		return
	}
	d.report("ok", "editor: %s", editor)
}

// checkBackend validates the sync settings. A missing token only matters for
// pet sync, so it is a warning.
func (o *options) checkBackend(d *doctor) {
	backend := cmp.Or(o.config.General.Backend, config.DefaultBackend)

	_, err := petSync.NewClient(o.config)
	switch {
	case errors.Is(err, petSync.ErrNoToken):
		d.report("warn", "sync: %s, set access_token or the token environment variable", backend)
	case err != nil:
		d.report("fail", "sync: %v", err)
	default:
		d.report("ok", "sync: %s", backend)
	}
}
