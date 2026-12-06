package config

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"

	toml "github.com/pelletier/go-toml/v2"
)

const (
	// DefaultColumn is the width of the description column in pet list.
	DefaultColumn = 40
	// DefaultFormat is the snippet display format used when none is set.
	DefaultFormat = "[$description]: $command $tags"
	// DefaultSelectCmd is the interactive picker pet ships with.
	DefaultSelectCmd = "fzf --ansi --layout=reverse --border --height=90% --pointer=* --cycle --no-scrollbar --prompt=Snippets:"
	// DefaultRemoteFile is the file name used for remote snippets.
	DefaultRemoteFile = "pet-snippet.toml"
	// DefaultBackend is the sync backend used when none is set.
	DefaultBackend = "gist"
)

// Config mirrors config.toml. Field names are the on-disk keys, and the
// decoder matches them case-insensitively, so adding toml tags here would
// break configs written with different capitalisation.
type Config struct {
	General General
	Gist    Gist
	GitLab  GitLab
	GHEGist GHEGist
}

type General struct {
	SnippetFile string
	SnippetDirs []string
	Editor      string
	Column      int
	SelectCmd   string
	Backend     string
	SortBy      string
	Color       bool
	Format      string
	Cmd         []string
}

type Gist struct {
	FileName    string `toml:"file_name"`
	AccessToken string `toml:"access_token"`
	GistID      string `toml:"gist_id"`
	Public      bool
	AutoSync    bool `toml:"auto_sync"`
}

type GitLab struct {
	FileName    string `toml:"file_name"`
	AccessToken string `toml:"access_token"`
	Url         string
	ID          string
	Visibility  string
	AutoSync    bool `toml:"auto_sync"`
	SkipSSL     bool `toml:"skip_ssl"`
}

type GHEGist struct {
	BaseUrl     string `toml:"base_url"`
	UploadUrl   string `toml:"upload_url"`
	FileName    string `toml:"file_name"`
	AccessToken string `toml:"access_token"`
	GistID      string `toml:"gist_id"`
	Public      bool
	AutoSync    bool `toml:"auto_sync"`
}

// SnippetFormat returns the configured display format or the default one.
func (g General) SnippetFormat() string {
	if g.Format == "" {
		return DefaultFormat
	}
	return g.Format
}

// ColumnWidth returns the configured column width or the default one.
func (g General) ColumnWidth() int {
	if g.Column <= 0 {
		return DefaultColumn
	}
	return g.Column
}

// SelectCommand returns the configured picker command or the default one.
func (g General) SelectCommand() string {
	if g.SelectCmd == "" {
		return DefaultSelectCmd
	}
	return g.SelectCmd
}

// Load reads the config at filePath. When the file does not exist it writes a
// default config and creates the main snippet file.
func Load(filePath string) (*Config, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		if !errors.Is(err, fs.ErrNotExist) {
			return nil, fmt.Errorf("read config: %w", err)
		}
		return create(filePath)
	}

	cfg := &Config{}
	if err := toml.Unmarshal(data, cfg); err != nil {
		return nil, fmt.Errorf("parse config %s: %w", filePath, err)
	}
	return cfg, nil
}

func create(filePath string) (*Config, error) {
	dir, err := DefaultDir()
	if err != nil {
		return nil, err
	}

	cfg := &Config{}
	cfg.General.SnippetFile = filepath.Join(dir, "snippet.toml")
	cfg.General.Editor = DefaultEditor()
	cfg.General.Column = DefaultColumn
	cfg.General.SelectCmd = DefaultSelectCmd
	cfg.General.Backend = DefaultBackend
	cfg.General.Format = DefaultFormat
	cfg.Gist.FileName = DefaultRemoteFile
	cfg.GHEGist.FileName = DefaultRemoteFile
	cfg.GitLab.FileName = DefaultRemoteFile
	cfg.GitLab.Visibility = "private"

	// Never truncate an existing snippet file: a user who deletes only the
	// config would lose every snippet otherwise.
	if _, err := os.Stat(cfg.General.SnippetFile); errors.Is(err, fs.ErrNotExist) {
		f, err := os.OpenFile(cfg.General.SnippetFile, os.O_CREATE|os.O_WRONLY, 0o600)
		if err != nil {
			return nil, fmt.Errorf("create snippet file: %w", err)
		}
		_ = f.Close()
	}

	var buf bytes.Buffer
	if err := toml.NewEncoder(&buf).Encode(cfg); err != nil {
		return nil, fmt.Errorf("encode default config: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(filePath), 0o700); err != nil {
		return nil, fmt.Errorf("create config directory: %w", err)
	}
	if err := os.WriteFile(filePath, buf.Bytes(), 0o600); err != nil {
		return nil, fmt.Errorf("write config: %w", err)
	}

	return cfg, nil
}

// DefaultEditor returns the editor to use when the config has none.
func DefaultEditor() string {
	if editor := os.Getenv("EDITOR"); editor != "" {
		return editor
	}
	if runtime.GOOS == "windows" {
		return "notepad"
	}
	if isCommandAvailable("sensible-editor") {
		return "sensible-editor"
	}
	return "vim"
}

// DefaultDir returns the directory pet keeps its configuration in. It is
// overridable with PET_CONFIG_DIR.
func DefaultDir() (string, error) {
	dir := os.Getenv("PET_CONFIG_DIR")
	if dir == "" {
		if runtime.GOOS == "windows" {
			base, err := os.UserConfigDir()
			if err != nil {
				return "", fmt.Errorf("resolve config directory: %w", err)
			}
			dir = filepath.Join(base, "pet")
		} else {
			home, err := os.UserHomeDir()
			if err != nil {
				return "", fmt.Errorf("resolve home directory: %w", err)
			}
			// macOS keeps ~/.config/pet so existing installs keep working.
			dir = filepath.Join(home, ".config", "pet")
		}
	}

	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", fmt.Errorf("create config directory: %w", err)
	}
	return filepath.Abs(dir)
}

func isCommandAvailable(name string) bool {
	_, err := exec.LookPath(name)
	return err == nil
}
