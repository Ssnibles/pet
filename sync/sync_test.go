package sync

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/knqyf263/pet/config"
	"github.com/knqyf263/pet/snippet"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type fakeClient struct {
	remote    *Remote
	remoteErr error
	uploaded  string
	uploads   int
	gets      int
}

func (f *fakeClient) GetSnippet(context.Context) (*Remote, error) {
	f.gets++
	return f.remote, f.remoteErr
}

func (f *fakeClient) UploadSnippet(_ context.Context, content string) error {
	f.uploads++
	f.uploaded = content
	return nil
}

func newStore(t *testing.T, content string, mtime time.Time) snippet.Store {
	t.Helper()
	file := filepath.Join(t.TempDir(), "snippet.toml")
	require.NoError(t, os.WriteFile(file, []byte(content), 0o600))
	if !mtime.IsZero() {
		require.NoError(t, os.Chtimes(file, mtime, mtime))
	}
	return snippet.Store{File: file}
}

func TestSyncDownloadsWhenRemoteIsNewer(t *testing.T) {
	now := time.Now()
	store := newStore(t, "old", now.Add(-time.Hour))
	client := &fakeClient{remote: &Remote{Content: "new", UpdatedAt: now}}

	require.NoError(t, Sync(context.Background(), client, store))

	got, err := os.ReadFile(store.File)
	require.NoError(t, err)
	assert.Equal(t, "new", string(got))
	assert.Equal(t, 0, client.uploads)
}

func TestSyncUploadsWhenLocalIsNewer(t *testing.T) {
	now := time.Now()
	store := newStore(t, "", now)
	require.NoError(t, os.WriteFile(store.File, []byte("[[Snippets]]\n  Description = \"a\"\n"), 0o600))
	require.NoError(t, os.Chtimes(store.File, now, now))
	client := &fakeClient{remote: &Remote{Content: "old", UpdatedAt: now.Add(-time.Hour)}}

	require.NoError(t, Sync(context.Background(), client, store))

	assert.Equal(t, 1, client.uploads)
	assert.Contains(t, client.uploaded, "Description = 'a'")
}

func TestSyncDoesNothingWhenTimesMatch(t *testing.T) {
	now := time.Now()
	store := newStore(t, "same", now)
	client := &fakeClient{remote: &Remote{Content: "same", UpdatedAt: now}}

	require.NoError(t, Sync(context.Background(), client, store))

	assert.Equal(t, 0, client.uploads)
	got, err := os.ReadFile(store.File)
	require.NoError(t, err)
	assert.Equal(t, "same", string(got))
}

func TestSyncDownloadsWhenLocalIsMissing(t *testing.T) {
	dir := t.TempDir()
	store := snippet.Store{File: filepath.Join(dir, "snippet.toml")}
	client := &fakeClient{remote: &Remote{Content: "remote"}}

	require.NoError(t, Sync(context.Background(), client, store))

	got, err := os.ReadFile(store.File)
	require.NoError(t, err)
	assert.Equal(t, "remote", string(got))
}

func TestSyncDownloadsWhenLocalIsEmpty(t *testing.T) {
	now := time.Now()
	store := newStore(t, "", now)
	client := &fakeClient{remote: &Remote{Content: "remote", UpdatedAt: now.Add(-time.Hour)}}

	require.NoError(t, Sync(context.Background(), client, store))

	got, err := os.ReadFile(store.File)
	require.NoError(t, err)
	assert.Equal(t, "remote", string(got))
}

func TestSyncSkipsWhenRemoteIsEmpty(t *testing.T) {
	store := newStore(t, "local", time.Now().Add(-time.Hour))
	client := &fakeClient{remote: &Remote{UpdatedAt: time.Now()}}

	assert.ErrorContains(t, Sync(context.Background(), client, store), "remote snippet is empty")
}

func TestSyncPropagatesClientError(t *testing.T) {
	store := newStore(t, "local", time.Now())
	want := errors.New("boom")
	client := &fakeClient{remoteErr: want}

	assert.ErrorIs(t, Sync(context.Background(), client, store), want)
}

func TestSyncDoesNothingWhenBothSidesAreEmpty(t *testing.T) {
	store := newStore(t, "", time.Now())
	client := &fakeClient{remote: &Remote{}}

	require.NoError(t, Sync(context.Background(), client, store))
	assert.Equal(t, 0, client.uploads)
}

func TestSyncDoesNothingWhenBothSidesAreMissing(t *testing.T) {
	store := snippet.Store{File: filepath.Join(t.TempDir(), "snippet.toml")}
	client := &fakeClient{remote: &Remote{}}

	require.NoError(t, Sync(context.Background(), client, store))
	assert.Equal(t, 0, client.uploads)
}

func TestSyncRequiresSnippetFile(t *testing.T) {
	client := &fakeClient{remote: &Remote{Content: "remote"}}
	err := Sync(context.Background(), client, snippet.Store{})
	assert.ErrorContains(t, err, "no snippet file configured")
}

func TestNewClientSelectsBackend(t *testing.T) {
	tests := []struct {
		name    string
		cfg     *config.Config
		wantErr string
	}{
		{
			name: "gist token from config",
			cfg: &config.Config{
				General: config.General{Backend: "gist"},
				Gist:    config.Gist{AccessToken: "token"},
			},
		},
		{
			name: "gist token from environment",
			cfg: &config.Config{
				General: config.General{Backend: ""},
				Gist:    config.Gist{AccessToken: ""},
			},
			wantErr: "access token is empty",
		},
		{
			name: "gitlab",
			cfg: &config.Config{
				General: config.General{Backend: "gitlab"},
				GitLab:  config.GitLab{AccessToken: "token", ID: "12", Visibility: "private"},
			},
		},
		{
			name: "gitlab with a bad id",
			cfg: &config.Config{
				General: config.General{Backend: "gitlab"},
				GitLab:  config.GitLab{AccessToken: "token", ID: "not-a-number"},
			},
			wantErr: "invalid GitLab snippet ID",
		},
		{
			name: "ghe",
			cfg: &config.Config{
				General: config.General{Backend: "ghe"},
				GHEGist: config.GHEGist{
					AccessToken: "token",
					BaseUrl:     "https://ghe.example.com/api/v3",
					UploadUrl:   "https://ghe.example.com/uploads",
				},
			},
		},
		{
			name: "ghe with bad urls",
			cfg: &config.Config{
				General: config.General{Backend: "ghe"},
				GHEGist: config.GHEGist{AccessToken: "token", BaseUrl: "not a url"},
			},
			wantErr: "invalid base_url",
		},
		{
			name: "backend is case-insensitive",
			cfg: &config.Config{
				General: config.General{Backend: "GitLab"},
				GitLab:  config.GitLab{AccessToken: "token"},
			},
		},
		{
			name:    "unknown backend",
			cfg:     &config.Config{General: config.General{Backend: "gti"}},
			wantErr: "unknown sync backend",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client, err := NewClient(tt.cfg)
			if tt.wantErr != "" {
				assert.ErrorContains(t, err, tt.wantErr)
				return
			}
			require.NoError(t, err)
			assert.NotNil(t, client)
		})
	}
}

func TestNewClientUsesEnvironmentToken(t *testing.T) {
	t.Setenv(GistTokenEnv, "from-env")

	client, err := NewClient(&config.Config{General: config.General{Backend: "gist"}})
	require.NoError(t, err)
	assert.NotNil(t, client)
}

func TestClientsFillRemoteDefaults(t *testing.T) {
	gist, err := NewGistClient(GistOptions{Token: "token"})
	require.NoError(t, err)
	assert.Equal(t, config.DefaultRemoteFile, gist.(*gistClient).fileName)

	ghe, err := NewGHEGistClient(GistOptions{Token: "token"})
	require.NoError(t, err)
	assert.Equal(t, config.DefaultRemoteFile, ghe.(*gistClient).fileName)

	gl, err := NewGitLabClient(GitLabOptions{Token: "token"})
	require.NoError(t, err)
	assert.Equal(t, config.DefaultRemoteFile, gl.(*gitlabClient).fileName)
	assert.Equal(t, "private", gl.(*gitlabClient).visibility)
}

func TestFirstNonEmpty(t *testing.T) {
	assert.Equal(t, "b", firstNonEmpty("", "b", "c"))
	assert.Equal(t, "", firstNonEmpty("", ""))
}
