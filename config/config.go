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

	"github.com/knqyf263/pet/theme"
	toml "github.com/pelletier/go-toml/v2"
)

const (
	// DefaultColumn is the width of the description column in pet list.
	DefaultColumn = 40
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
	Theme   theme.Theme
	Gist    Gist
	GitLab  GitLab
	GHEGist GHEGist
}

type General struct {
	SnippetFile string
	SnippetDirs []string
	Editor      string
	Column      int
	Backend     string
	SortBy      string
	Color       bool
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

// ColumnWidth returns the configured column width or the default one.
func (g General) ColumnWidth() int {
	if g.Column <= 0 {
		return DefaultColumn
	}
	return g.Column
}

// Load reads the config at filePath. It reads only: a missing file is an
// error, and nothing on disk changes.
func Load(filePath string) (*Config, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("read config: %w", err)
	}

	cfg := &Config{}
	if err := toml.Unmarshal(data, cfg); err != nil {
		return nil, fmt.Errorf("parse config %s: %w", filePath, err)
	}
	return cfg, nil
}

// Ensure returns the config at filePath, writing a default one and an empty
// snippet file on first use.
func Ensure(filePath string) (*Config, error) {
	_, err := os.Stat(filePath)
	switch {
	case err == nil:
		return Load(filePath)
	case errors.Is(err, fs.ErrNotExist):
		return create(filePath)
	default:
		return nil, fmt.Errorf("stat config: %w", err)
	}
}

// create writes a default config and the snippet file it points at. Both paths
// sit in the config file's directory, so a config kept elsewhere keeps its
// snippets with it.
func create(filePath string) (*Config, error) {
	dir := filepath.Dir(filePath)

	cfg := &Config{}
	cfg.General.SnippetFile = filepath.Join(dir, "snippet.toml")
	cfg.General.Editor = DefaultEditor()
	cfg.General.Column = DefaultColumn
	cfg.General.Backend = DefaultBackend
	cfg.Theme = theme.Default()
	cfg.Gist.FileName = DefaultRemoteFile
	cfg.GHEGist.FileName = DefaultRemoteFile
	cfg.GitLab.FileName = DefaultRemoteFile
	cfg.GitLab.Visibility = "private"

	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, fmt.Errorf("create config directory: %w", err)
	}

	createdSnippet, err := createFile(cfg.General.SnippetFile)
	if err != nil {
		return nil, err
	}

	if err := writeConfig(filePath, cfg); err != nil {
		// Do not leave a snippet file behind that no config points at.
		if createdSnippet {
			_ = os.Remove(cfg.General.SnippetFile)
		}
		return nil, err
	}

	return cfg, nil
}

// createFile creates an empty file when it is missing and reports whether it
// did. An existing snippet file is never truncated: a user who deletes only
// the config would lose every snippet otherwise.
func createFile(name string) (bool, error) {
	_, err := os.Stat(name)
	switch {
	case err == nil:
		return false, nil
	case !errors.Is(err, fs.ErrNotExist):
		return false, fmt.Errorf("stat snippet file: %w", err)
	}

	f, err := os.OpenFile(name, os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return false, fmt.Errorf("create snippet file: %w", err)
	}
	if err := f.Close(); err != nil {
		return true, fmt.Errorf("close snippet file: %w", err)
	}
	return true, nil
}

func writeConfig(filePath string, cfg *Config) error {
	var buf bytes.Buffer
	if err := toml.NewEncoder(&buf).Encode(cfg); err != nil {
		return fmt.Errorf("encode default config: %w", err)
	}
	if err := os.WriteFile(filePath, buf.Bytes(), 0o600); err != nil {
		return fmt.Errorf("write config: %w", err)
	}
	return nil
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
