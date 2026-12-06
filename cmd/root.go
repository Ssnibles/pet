package cmd

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/knqyf263/pet/config"
	"github.com/knqyf263/pet/path"
	"github.com/knqyf263/pet/snippet"
	petSync "github.com/knqyf263/pet/sync"
	"github.com/spf13/cobra"
)

// version is overridden at build time.
var version = "dev"

// options carries the state shared by the subcommands.
type options struct {
	configFile string
	config     *config.Config
	flags      flags
	// choose opens the picker. It is nil in normal use.
	choose chooser
}

// flags holds the command line flags. Every command binds the subset it uses.
type flags struct {
	debug       bool
	query       string
	tag         string
	delimiter   string
	color       bool
	raw         bool
	oneLine     bool
	silent      bool
	showCommand bool
	askTags     bool
	multiLine   bool
	useEditor   bool
}

// Execute runs pet.
func Execute() error {
	return NewRootCmd().Execute()
}

// NewRootCmd builds the command tree.
func NewRootCmd() *cobra.Command {
	o := &options{}

	root := &cobra.Command{
		Use:               "pet",
		Short:             "Simple command-line snippet manager.",
		Long:              "pet - Simple command-line snippet manager.",
		SilenceErrors:     true,
		SilenceUsage:      true,
		PersistentPreRunE: o.prepare,
	}

	root.PersistentFlags().StringVar(&o.configFile, "config", "",
		"config file (default is $HOME/.config/pet/config.toml)")
	root.PersistentFlags().BoolVar(&o.flags.debug, "debug", false,
		"show the snippet file in pet list")

	root.AddCommand(
		newVersionCmd(),
		newConfigureCmd(o),
		newListCmd(o),
		newSearchCmd(o),
		newClipCmd(o),
		newEditCmd(o),
		newNewCmd(o),
		newExecCmd(o),
		newSyncCmd(o),
	)

	return root
}

func newVersionCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print the version number",
		Long:  "Print the version number",
		Run: func(_ *cobra.Command, _ []string) {
			fmt.Printf("pet version %s\n", version)
		},
	}
}

// prepare loads the config for the commands that need it.
func (o *options) prepare(cmd *cobra.Command, _ []string) error {
	// Commands that only print text must work even when the config is broken,
	// and they should not create one as a side effect.
	if cmd.Name() == "version" || (cmd.Parent() != nil && cmd.Parent().Name() == "completion") {
		return nil
	}

	// configure must work when the file cannot be parsed, so that a broken
	// config can be repaired with pet itself.
	if cmd.Name() == "configure" {
		if err := o.resolveConfigFile(); err != nil {
			return err
		}
		cfg, err := config.Load(o.configFile)
		if err != nil {
			return nil
		}
		o.config = cfg
		return nil
	}

	return o.loadConfig()
}

// resolveConfigFile finds the config path and stores it in options.
func (o *options) resolveConfigFile() error {
	file := o.configFile
	if file == "" {
		dir, err := config.DefaultDir()
		if err != nil {
			return err
		}
		file = filepath.Join(dir, "config.toml")
	}

	file, err := path.File(file)
	if err != nil {
		return err
	}

	o.configFile = file
	return nil
}

// loadConfig resolves the config path and reads the config.
func (o *options) loadConfig() error {
	if err := o.resolveConfigFile(); err != nil {
		return err
	}

	cfg, err := config.Load(o.configFile)
	if err != nil {
		return err
	}

	o.config = cfg
	return nil
}

// store describes the snippet files the config points at.
func (o *options) store() snippet.Store {
	return snippet.Store{
		File:   o.config.General.SnippetFile,
		Dirs:   o.config.General.SnippetDirs,
		SortBy: o.config.General.SortBy,
	}
}

// loadSnippets loads the snippets and applies the tag filter.
func (o *options) loadSnippets(includeDirs bool) (*snippet.Snippets, error) {
	list, err := o.store().Load(includeDirs)
	if err != nil {
		return nil, err
	}
	if tags := splitTags(o.flags.tag); len(tags) > 0 {
		list = list.FilterByTags(tags)
	}
	return list, nil
}

// editor returns the configured editor, or the same fallback that a new
// config would use. It works before the config has been parsed.
func (o *options) editor() string {
	if o.config != nil && o.config.General.Editor != "" {
		return o.config.General.Editor
	}
	return config.DefaultEditor()
}

// autoSync pushes or pulls the main snippet file when auto_sync is on.
func (o *options) autoSync() error {
	if !o.autoSyncEnabled() {
		return nil
	}

	client, err := petSync.NewClient(o.config)
	if err != nil {
		return err
	}
	return petSync.Sync(context.Background(), client, o.store())
}

// autoSyncEnabled reads auto_sync from the backend that is in use.
func (o *options) autoSyncEnabled() bool {
	switch strings.ToLower(o.config.General.Backend) {
	case "gitlab":
		return o.config.GitLab.AutoSync
	case "ghe":
		return o.config.GHEGist.AutoSync
	default:
		return o.config.Gist.AutoSync
	}
}

func addQueryFlag(cmd *cobra.Command, f *flags) {
	cmd.Flags().StringVarP(&f.query, "query", "q", "", "initial value for the query")
}

func addTagFilterFlag(cmd *cobra.Command, f *flags) {
	cmd.Flags().StringVarP(&f.tag, "tag", "t", "", "filter by tag (comma separated)")
	// list has always called the flag --tags. Keep that spelling working
	// everywhere without showing two names for the same option.
	cmd.Flags().StringVar(&f.tag, "tags", "", "alias for --tag")
	_ = cmd.Flags().MarkHidden("tags")
}

func addDelimiterFlag(cmd *cobra.Command, f *flags) {
	cmd.Flags().StringVarP(&f.delimiter, "delimiter", "d", "; ", "delimiter between commands")
}
