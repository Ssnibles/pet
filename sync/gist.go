package sync

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"time"

	"github.com/briandowns/spinner"
	"github.com/google/go-github/v74/github"
	"github.com/knqyf263/pet/config"
	"golang.org/x/oauth2"
	"golang.org/x/term"
)

const (
	// GistTokenEnv is read when the gist access token is not in the config.
	GistTokenEnv = "PET_GITHUB_ACCESS_TOKEN"
	// GHEGistTokenEnv is read when the GHE access token is not in the config.
	GHEGistTokenEnv = "PET_GHE_ACCESS_TOKEN"
)

// GistOptions configures a gist client. GHE only differs in the base URLs.
type GistOptions struct {
	Token     string
	FileName  string
	GistID    string
	Public    bool
	BaseURL   string
	UploadURL string
	TokenEnv  string
}

type gistClient struct {
	client   *github.Client
	id       string
	fileName string
	public   bool
	backend  string
}

// NewGistClient returns a client for a gist on github.com.
func NewGistClient(o GistOptions) (Client, error) {
	if o.FileName == "" {
		o.FileName = config.DefaultRemoteFile
	}
	if o.Token == "" {
		return nil, fmt.Errorf("%w: create a token at "+
			"https://github.com/settings/tokens/new (gist scope), set access_token "+
			"in the config, or export $%s", ErrNoToken, o.TokenEnv)
	}

	client, err := githubClient(o.Token, "", "")
	if err != nil {
		return nil, err
	}

	return &gistClient{
		client:   client,
		id:       o.GistID,
		fileName: o.FileName,
		public:   o.Public,
		backend:  "Gist",
	}, nil
}

// NewGHEGistClient returns a client for a gist on GitHub Enterprise.
func NewGHEGistClient(o GistOptions) (Client, error) {
	if o.FileName == "" {
		o.FileName = config.DefaultRemoteFile
	}
	if o.Token == "" {
		return nil, fmt.Errorf("%w: create a token on your GitHub Enterprise host "+
			"(gist scope), set access_token in the config, or export $%s",
			ErrNoToken, o.TokenEnv)
	}

	client, err := githubClient(o.Token, o.BaseURL, o.UploadURL)
	if err != nil {
		return nil, err
	}

	return &gistClient{
		client:   client,
		id:       o.GistID,
		fileName: o.FileName,
		public:   o.Public,
		backend:  "GHE Gist",
	}, nil
}

func (g *gistClient) GetSnippet(ctx context.Context) (*Remote, error) {
	if g.id == "" {
		return &Remote{}, nil
	}

	var gist *github.Gist
	var res *github.Response
	err := withSpinner("Getting "+g.backend+"...", func() error {
		var err error
		gist, res, err = g.client.Gists.Get(ctx, g.id)
		return err
	})
	if err != nil {
		if res != nil && res.StatusCode == http.StatusNotFound {
			return nil, fmt.Errorf("no gist with ID %s: %w", g.id, err)
		}
		return nil, fmt.Errorf("get %s: %w", g.backend, err)
	}

	file, ok := gist.Files[github.GistFilename(g.fileName)]
	if !ok || file.Content == nil || *file.Content == "" {
		return nil, fmt.Errorf("%s is missing or empty", g.fileName)
	}

	return &Remote{
		Content:   *file.Content,
		UpdatedAt: gist.GetUpdatedAt().Time,
	}, nil
}

// UploadSnippet replaces the remote file with content.
func (g *gistClient) UploadSnippet(ctx context.Context, content string) error {
	gist := &github.Gist{
		Description: github.Ptr("description"),
		Public:      github.Ptr(g.public),
		Files: map[github.GistFilename]github.GistFile{
			github.GistFilename(g.fileName): {Content: github.Ptr(content)},
		},
	}

	if g.id != "" {
		return withSpinner("Updating "+g.backend+"...", func() error {
			if _, _, err := g.client.Gists.Edit(ctx, g.id, gist); err != nil {
				return fmt.Errorf("update %s: %w", g.backend, err)
			}
			return nil
		})
	}

	var created *github.Gist
	if err := withSpinner("Creating "+g.backend+"...", func() error {
		var err error
		created, _, err = g.client.Gists.Create(ctx, gist)
		return err
	}); err != nil {
		return fmt.Errorf("create %s: %w", g.backend, err)
	}

	fmt.Printf("%s ID: %s\n", g.backend, created.GetID())
	return nil
}

// githubClient returns a client for github.com, or for a GitHub Enterprise
// host when baseURL is set.
func githubClient(token, baseURL, uploadURL string) (*github.Client, error) {
	httpClient := oauth2.NewClient(context.Background(),
		oauth2.StaticTokenSource(&oauth2.Token{AccessToken: token}))
	httpClient.Timeout = requestTimeout

	if baseURL == "" {
		return github.NewClient(httpClient), nil
	}

	if err := validateURL(baseURL); err != nil {
		return nil, fmt.Errorf("invalid base_url %q: %w", baseURL, err)
	}
	if uploadURL == "" {
		uploadURL = baseURL
	}
	if err := validateURL(uploadURL); err != nil {
		return nil, fmt.Errorf("invalid upload_url %q: %w", uploadURL, err)
	}

	client, err := github.NewClient(httpClient).WithEnterpriseURLs(baseURL, uploadURL)
	if err != nil {
		return nil, fmt.Errorf("create GitHub Enterprise client: %w", err)
	}
	return client, nil
}

func validateURL(raw string) error {
	u, err := url.Parse(raw)
	if err != nil {
		return err
	}
	if u.Scheme == "" || u.Host == "" {
		return errors.New("missing scheme or host")
	}
	return nil
}

// withSpinner runs fn behind a spinner so slow network calls show progress.
// Progress is skipped when stdout is not a terminal, where the escape codes
// would corrupt captured output.
func withSpinner(suffix string, fn func() error) error {
	if !term.IsTerminal(int(os.Stdout.Fd())) {
		return fn()
	}

	s := spinner.New(spinner.CharSets[14], 100*time.Millisecond)
	s.Suffix = " " + suffix
	s.Start()
	defer s.Stop()
	return fn()
}
