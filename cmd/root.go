package cmd

import (
	"context"
	"fmt"
	"path/filepath"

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
		Use:           "pet",
		Short:         "Simple command-line snippet manager.",
		Long:          "pet - Simple command-line snippet manager.",
		SilenceErrors: true,
		SilenceUsage:  true,
		PersistentPreRunE: func(*cobra.Command, []string) error {
			return o.loadConfig()
		},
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

// loadConfig resolves the config path and reads the config.
func (o *options) loadConfig() error {
	file := o.configFile
	if file == "" {
		dir, err := config.DefaultDir()
		if err != nil {
			return err
		}
		file = filepath.Join(dir, "config.toml")
	}

	file, err := path.Expand(file)
	if err != nil {
		return err
	}

	cfg, err := config.Load(file)
	if err != nil {
		return err
	}

	o.configFile = file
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

// autoSync pushes or pulls the main snippet file when auto_sync is on.
func (o *options) autoSync() error {
	if !o.config.Gist.AutoSync {
		return nil
	}

	client, err := petSync.NewClient(o.config)
	if err != nil {
		return err
	}
	return petSync.AutoSync(context.Background(), client, o.store())
}

func addQueryFlag(cmd *cobra.Command, f *flags) {
	cmd.Flags().StringVarP(&f.query, "query", "q", "", "initial value for the query")
}

func addTagFilterFlag(cmd *cobra.Command, f *flags) {
	cmd.Flags().StringVarP(&f.tag, "tag", "t", "", "filter by tag (comma separated)")
}

func addDelimiterFlag(cmd *cobra.Command, f *flags) {
	cmd.Flags().StringVarP(&f.delimiter, "delimiter", "d", "; ", "delimiter between commands")
}
