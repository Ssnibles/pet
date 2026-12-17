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
	// debug is the root --debug flag, which only list uses.
	debug bool
	// choose opens the picker. It is nil in normal use.
	choose chooser
	// fillForm opens the new-snippet form. It is nil in normal use.
	fillForm fieldFiller
	// runForm opens the parameter form. It is nil in normal use.
	runForm dialogRunner

	// Each command owns the flags it binds, so a flag added to one command
	// cannot be seen by another.
	list   listFlags
	search searchFlags
	clip   clipFlags
	edit   editFlags
	exec   execFlags
	// runCounts is loaded once per process, lazily, by usage().
	runCounts *snippet.Usage

	new   newFlags
	print printFlags
	rm    rmFlags
	tags  tagsFlags
	sync  syncFlags
}

type listFlags struct {
	oneLine bool
	format  string
	tag     string
}

type searchFlags struct {
	query     string
	tag       string
	delimiter string
	color     bool
	raw       bool
}

type clipFlags struct {
	query       string
	tag         string
	delimiter   string
	raw         bool
	showCommand bool
}

type editFlags struct {
	query string
	tag   string
}

type execFlags struct {
	query     string
	tag       string
	delimiter string
	color     bool
	silent    bool
}

type newFlags struct {
	askTags     bool
	multiLine   bool
	useEditor   bool
	description string
	file        string
	tags        string
}

type printFlags struct {
	tag string
	all bool
	raw bool
}

type rmFlags struct {
	query string
	tag   string
	force bool
}

type syncFlags struct {
	dryRun        bool
	forceUpload   bool
	forceDownload bool
}

type tagsFlags struct {
	format string
}

// Execute runs pet.
func Execute() error {
	return NewRootCmd().Execute()
}

// NewRootCmd builds the command tree.
func NewRootCmd() *cobra.Command {
	o := &options{}

	root := &cobra.Command{
		Use:           "pet",
		Short:         "Simple command-line snippet manager.",
		Long:          "pet - Simple command-line snippet manager.",
		SilenceErrors: true,
		SilenceUsage:  true,
	}

	root.PersistentFlags().StringVar(&o.configFile, "config", "",
		"config file (default is $HOME/.config/pet/config.toml)")
	root.PersistentFlags().BoolVar(&o.debug, "debug", false,
		"show the snippet file in pet list")

	root.AddCommand(
		newVersionCmd(),
		newInitCmd(),
		newConfigureCmd(o),
		newListCmd(o),
		newSearchCmd(o),
		newClipCmd(o),
		newEditCmd(o),
		newNewCmd(o),
		newPrintCmd(o),
		newRmCmd(o),
		newMvCmd(o),
		newTagsCmd(o),
		newDoctorCmd(o),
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
		Run: func(cmd *cobra.Command, _ []string) {
			fmt.Fprintf(cmd.OutOrStdout(), "pet version %s\n", version)
		},
	}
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

// requireConfig resolves the config path and loads the config, writing a
// default one on first use.
func (o *options) requireConfig() error {
	if err := o.resolveConfigFile(); err != nil {
		return err
	}

	cfg, err := config.Ensure(o.configFile)
	if err != nil {
		return err
	}

	o.config = cfg
	return nil
}

// loadConfig is the PreRunE hook for the commands that need the config.
func (o *options) loadConfig(*cobra.Command, []string) error {
	return o.requireConfig()
}

// loadConfigForEditing is the PreRunE hook for configure. It loads what it can
// of the config and leaves a malformed file alone, so that the editor can
// repair it.
func (o *options) loadConfigForEditing(*cobra.Command, []string) error {
	if err := o.resolveConfigFile(); err != nil {
		return err
	}

	cfg, err := config.Ensure(o.configFile)
	if err != nil {
		// Leave the config empty rather than refusing to open the editor.
		return nil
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
		Usage:  o.usage().Counts(),
	}
}

// usage returns the run counts, loading them on first use. They sit beside the
// config file, so they follow --config and PET_CONFIG_DIR.
func (o *options) usage() *snippet.Usage {
	if o.runCounts == nil {
		o.runCounts = snippet.LoadUsage(filepath.Join(filepath.Dir(o.configFile), "usage.toml"))
	}
	return o.runCounts
}

// recordUsage adds a run for each snippet. A failure is ignored: the counts are
// a convenience, and losing them must not fail the command it just ran.
func (o *options) recordUsage(descriptions []string) {
	_ = o.usage().Record(descriptions)
}

// loadSnippets loads the snippets and keeps those carrying any of the tags.
func (o *options) loadSnippets(includeDirs bool, tags []string) (*snippet.Snippets, error) {
	list, err := o.store().Load(includeDirs)
	if err != nil {
		return nil, err
	}
	if len(tags) > 0 {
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
	ctx, cancel := context.WithTimeout(context.Background(), syncTimeout)
	defer cancel()
	return petSync.Sync(ctx, client, o.store(), petSync.Options{})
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

func addQueryFlag(cmd *cobra.Command, query *string) {
	cmd.Flags().StringVarP(query, "query", "q", "", "initial value for the query")
}

func addTagFilterFlag(cmd *cobra.Command, o *options, tag *string) {
	cmd.Flags().StringVarP(tag, "tag", "t", "", "filter by tag (comma separated)")
	// list has always called the flag --tags. Keep that spelling working
	// everywhere without showing two names for the same option.
	cmd.Flags().StringVar(tag, "tags", "", "alias for --tag")
	_ = cmd.Flags().MarkHidden("tags")
	_ = cmd.RegisterFlagCompletionFunc("tag", o.completeTags)
	_ = cmd.RegisterFlagCompletionFunc("tags", o.completeTags)
}

func addDelimiterFlag(cmd *cobra.Command, delimiter *string) {
	cmd.Flags().StringVarP(delimiter, "delimiter", "d", defaultDelimiter, "delimiter between commands")
}

// defaultDelimiter joins the commands picked in one session.
const defaultDelimiter = "; "
