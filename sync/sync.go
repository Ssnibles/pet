package sync

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"strings"
	"time"

	"github.com/knqyf263/pet/config"
	"github.com/knqyf263/pet/snippet"
)

// Client talks to the remote snippet store.
type Client interface {
	GetSnippet(ctx context.Context) (*Remote, error)
	UploadSnippet(ctx context.Context, content string) error
}

// Remote is the snippet as it is stored remotely.
type Remote struct {
	Content   string
	UpdatedAt time.Time
}

// ErrNoToken is returned when no access token is configured.
var ErrNoToken = errors.New("access token is empty")

// requestTimeout bounds a single request to the remote store, so a stalled
// connection cannot hang pet indefinitely.
const requestTimeout = 30 * time.Second

// NewClient returns the client for the configured backend.
func NewClient(cfg *config.Config) (Client, error) {
	switch strings.ToLower(cfg.General.Backend) {
	case "gitlab":
		return NewGitLabClient(GitLabOptions{
			Token:      firstNonEmpty(cfg.GitLab.AccessToken, os.Getenv(GitLabTokenEnv)),
			FileName:   cfg.GitLab.FileName,
			ID:         cfg.GitLab.ID,
			BaseURL:    cfg.GitLab.Url,
			Visibility: cfg.GitLab.Visibility,
			SkipSSL:    cfg.GitLab.SkipSSL,
			TokenEnv:   GitLabTokenEnv,
		})
	case "ghe":
		return NewGHEGistClient(GistOptions{
			Token:     firstNonEmpty(cfg.GHEGist.AccessToken, os.Getenv(GHEGistTokenEnv)),
			FileName:  cfg.GHEGist.FileName,
			GistID:    cfg.GHEGist.GistID,
			Public:    cfg.GHEGist.Public,
			BaseURL:   cfg.GHEGist.BaseUrl,
			UploadURL: cfg.GHEGist.UploadUrl,
			TokenEnv:  GHEGistTokenEnv,
		})
	case "", "gist":
		return NewGistClient(GistOptions{
			Token:    firstNonEmpty(cfg.Gist.AccessToken, os.Getenv(GistTokenEnv)),
			FileName: cfg.Gist.FileName,
			GistID:   cfg.Gist.GistID,
			Public:   cfg.Gist.Public,
			TokenEnv: GistTokenEnv,
		})
	default:
		return nil, fmt.Errorf("unknown sync backend %q, use gist, ghe or gitlab", cfg.General.Backend)
	}
}

// Force picks a side even when the update times say otherwise.
type Force int

const (
	// ForceNone lets the update times decide.
	ForceNone Force = iota
	// ForceUpload sends the local copy even when the remote copy is newer.
	ForceUpload
	// ForceDownload writes the remote copy even when the local copy is newer.
	ForceDownload
)

// Options control how Sync resolves the two sides.
type Options struct {
	// DryRun reports what would happen without changing anything.
	DryRun bool
	// Force overrides the update time comparison.
	Force Force
	// Out receives the progress messages. It defaults to os.Stdout.
	Out io.Writer
}

// out is where the progress messages go.
func (o Options) out() io.Writer {
	if o.Out == nil {
		return os.Stdout
	}
	return o.Out
}

// Sync makes the local snippet file and the remote copy agree. The file that
// changed most recently wins, unless the caller forces a side.
func Sync(ctx context.Context, client Client, store snippet.Store, opts Options) error {
	// A forced upload is the way out when the remote cannot be read, so it
	// does not fetch first.
	if opts.Force == ForceUpload {
		return upload(ctx, client, store, opts)
	}

	remote, err := client.GetSnippet(ctx)
	if err != nil {
		return err
	}

	if opts.Force == ForceDownload {
		return downloadOrNothing(store, remote.Content, opts)
	}

	file, err := store.Path()
	if err != nil {
		return err
	}

	fi, err := os.Stat(file)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return downloadOrNothing(store, remote.Content, opts)
		}
		return fmt.Errorf("stat snippet file: %w", err)
	}

	if fi.Size() == 0 {
		return downloadOrNothing(store, remote.Content, opts)
	}

	local := fi.ModTime().UTC().Truncate(time.Second)
	remoteTime := remote.UpdatedAt.UTC().Truncate(time.Second)

	switch {
	case local.After(remoteTime):
		return upload(ctx, client, store, opts)
	case remoteTime.After(local):
		return download(store, remote.Content, opts)
	default:
		return nil
	}
}

// upload sends the main snippet file to the remote store. Snippet directories
// are not synced.
func upload(ctx context.Context, client Client, store snippet.Store, opts Options) error {
	snippets, err := store.Load(false)
	if err != nil {
		return fmt.Errorf("load local snippets: %w", err)
	}

	body, err := snippets.TOML()
	if err != nil {
		return err
	}

	if opts.DryRun {
		fmt.Fprintln(opts.out(), "Would upload")
		return nil
	}

	if err := client.UploadSnippet(ctx, body); err != nil {
		return err
	}

	fmt.Fprintln(opts.out(), "Upload success")
	return nil
}

// downloadOrNothing downloads remote content, but treats an empty remote and
// an empty local file as already in sync. That is the state of a new install
// before any snippet has been added.
func downloadOrNothing(store snippet.Store, content string, opts Options) error {
	if content == "" {
		fmt.Fprintln(opts.out(), "Nothing to sync")
		return nil
	}
	return download(store, content, opts)
}

// download writes the remote content to the main snippet file. Any local work
// it replaces is kept beside it, because the mtime comparison cannot tell a
// clock-skewed machine from an idle one.
func download(store snippet.Store, content string, opts Options) error {
	if content == "" {
		return errors.New("remote snippet is empty")
	}

	file, err := store.Path()
	if err != nil {
		return err
	}
	current, err := os.ReadFile(file)
	if err == nil && string(current) == content {
		fmt.Fprintln(opts.out(), "Already up-to-date")
		return nil
	}
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("read snippet file: %w", err)
	}

	if opts.DryRun {
		fmt.Fprintln(opts.out(), "Would download")
		return nil
	}

	// An empty file has nothing worth keeping.
	if len(current) > 0 {
		if err := store.Backup(current); err != nil {
			return err
		}
		fmt.Fprintf(opts.out(), "Backup: %s.bak\n", file)
	}

	if err := store.Write([]byte(content)); err != nil {
		return err
	}

	fmt.Fprintln(opts.out(), "Download success")
	return nil
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}
	return ""
}
