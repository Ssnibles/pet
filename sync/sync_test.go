package sync

import (
	"bytes"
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

	require.NoError(t, Sync(context.Background(), client, store, Options{}))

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

	require.NoError(t, Sync(context.Background(), client, store, Options{}))

	assert.Equal(t, 1, client.uploads)
	assert.Contains(t, client.uploaded, "Description = 'a'")
}

func TestSyncDoesNothingWhenTimesMatch(t *testing.T) {
	now := time.Now()
	store := newStore(t, "same", now)
	client := &fakeClient{remote: &Remote{Content: "same", UpdatedAt: now}}

	require.NoError(t, Sync(context.Background(), client, store, Options{}))

	assert.Equal(t, 0, client.uploads)
	got, err := os.ReadFile(store.File)
	require.NoError(t, err)
	assert.Equal(t, "same", string(got))
}

func TestSyncDownloadsWhenLocalIsMissing(t *testing.T) {
	dir := t.TempDir()
	store := snippet.Store{File: filepath.Join(dir, "snippet.toml")}
	client := &fakeClient{remote: &Remote{Content: "remote"}}

	require.NoError(t, Sync(context.Background(), client, store, Options{}))

	got, err := os.ReadFile(store.File)
	require.NoError(t, err)
	assert.Equal(t, "remote", string(got))
}

func TestSyncDownloadsWhenLocalIsEmpty(t *testing.T) {
	now := time.Now()
	store := newStore(t, "", now)
	client := &fakeClient{remote: &Remote{Content: "remote", UpdatedAt: now.Add(-time.Hour)}}

	require.NoError(t, Sync(context.Background(), client, store, Options{}))

	got, err := os.ReadFile(store.File)
	require.NoError(t, err)
	assert.Equal(t, "remote", string(got))
}

func TestSyncSkipsWhenRemoteIsEmpty(t *testing.T) {
	store := newStore(t, "local", time.Now().Add(-time.Hour))
	client := &fakeClient{remote: &Remote{UpdatedAt: time.Now()}}

	assert.ErrorContains(t, Sync(context.Background(), client, store, Options{}), "remote snippet is empty")
}

func TestSyncPropagatesClientError(t *testing.T) {
	store := newStore(t, "local", time.Now())
	want := errors.New("boom")
	client := &fakeClient{remoteErr: want}

	assert.ErrorIs(t, Sync(context.Background(), client, store, Options{}), want)
}

func TestSyncDoesNothingWhenBothSidesAreEmpty(t *testing.T) {
	store := newStore(t, "", time.Now())
	client := &fakeClient{remote: &Remote{}}

	require.NoError(t, Sync(context.Background(), client, store, Options{}))
	assert.Equal(t, 0, client.uploads)
}

func TestSyncDoesNothingWhenBothSidesAreMissing(t *testing.T) {
	store := snippet.Store{File: filepath.Join(t.TempDir(), "snippet.toml")}
	client := &fakeClient{remote: &Remote{}}

	require.NoError(t, Sync(context.Background(), client, store, Options{}))
	assert.Equal(t, 0, client.uploads)
}

func TestSyncRequiresSnippetFile(t *testing.T) {
	client := &fakeClient{remote: &Remote{Content: "remote"}}
	err := Sync(context.Background(), client, snippet.Store{}, Options{})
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

func TestSyncKeepsABackupBeforeOverwriting(t *testing.T) {
	now := time.Now()
	store := newStore(t, "local work", now.Add(-time.Hour))
	client := &fakeClient{remote: &Remote{Content: "remote", UpdatedAt: now}}

	require.NoError(t, Sync(context.Background(), client, store, Options{}))

	backup, err := os.ReadFile(store.File + ".bak")
	require.NoError(t, err)
	assert.Equal(t, "local work", string(backup))
}

func TestSyncWritesNoBackupForAnEmptyFile(t *testing.T) {
	store := newStore(t, "", time.Now())
	client := &fakeClient{remote: &Remote{Content: "remote", UpdatedAt: time.Now()}}

	require.NoError(t, Sync(context.Background(), client, store, Options{}))

	_, err := os.Stat(store.File + ".bak")
	assert.True(t, os.IsNotExist(err), "an empty file has nothing worth keeping")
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

func TestSyncDryRunChangesNothing(t *testing.T) {
	now := time.Now()
	store := newStore(t, "local work", now.Add(-time.Hour))
	client := &fakeClient{remote: &Remote{Content: "remote", UpdatedAt: now}}

	require.NoError(t, Sync(context.Background(), client, store, Options{DryRun: true}))

	got, err := os.ReadFile(store.File)
	require.NoError(t, err)
	assert.Equal(t, "local work", string(got), "the local file is left alone")
	assert.Equal(t, 0, client.uploads)

	_, err = os.Stat(store.File + ".bak")
	assert.True(t, os.IsNotExist(err), "a dry run writes no backup")
}

func TestSyncDryRunSkipsTheUpload(t *testing.T) {
	now := time.Now()
	store := newStore(t, "[[Snippets]]\n  Description = \"a\"\n", now)
	client := &fakeClient{remote: &Remote{Content: "old", UpdatedAt: now.Add(-time.Hour)}}

	require.NoError(t, Sync(context.Background(), client, store, Options{DryRun: true}))
	assert.Equal(t, 0, client.uploads)
}

func TestSyncForceUploadIgnoresTheRemoteTime(t *testing.T) {
	now := time.Now()
	store := newStore(t, "[[Snippets]]\n  Description = \"a\"\n", now.Add(-time.Hour))
	client := &fakeClient{remote: &Remote{Content: "newer", UpdatedAt: now}}

	require.NoError(t, Sync(context.Background(), client, store, Options{Force: ForceUpload}))

	assert.Equal(t, 1, client.uploads, "the local copy is sent anyway")
	assert.Contains(t, client.uploaded, "Description = 'a'")

	got, err := os.ReadFile(store.File)
	require.NoError(t, err)
	assert.Equal(t, "[[Snippets]]\n  Description = \"a\"\n", string(got), "the local file is left alone")
}

func TestSyncForceDownloadIgnoresTheLocalTime(t *testing.T) {
	now := time.Now()
	store := newStore(t, "local work", now)
	client := &fakeClient{remote: &Remote{Content: "remote", UpdatedAt: now.Add(-time.Hour)}}

	require.NoError(t, Sync(context.Background(), client, store, Options{Force: ForceDownload}))

	got, err := os.ReadFile(store.File)
	require.NoError(t, err)
	assert.Equal(t, "remote", string(got))
	assert.Equal(t, 0, client.uploads)

	backup, err := os.ReadFile(store.File + ".bak")
	require.NoError(t, err)
	assert.Equal(t, "local work", string(backup), "a forced overwrite keeps the backup")
}

func TestSyncForceDownloadWithAnEmptyRemoteChangesNothing(t *testing.T) {
	store := newStore(t, "local work", time.Now())
	client := &fakeClient{remote: &Remote{}}

	require.NoError(t, Sync(context.Background(), client, store, Options{Force: ForceDownload}))

	got, err := os.ReadFile(store.File)
	require.NoError(t, err)
	assert.Equal(t, "local work", string(got))
}

func TestSyncForceUploadDoesNotReadTheRemote(t *testing.T) {
	store := newStore(t, "[[Snippets]]\n  Description = \"a\"\n", time.Now())
	client := &fakeClient{remoteErr: errors.New("remote is down")}

	require.NoError(t, Sync(context.Background(), client, store, Options{Force: ForceUpload}))
	assert.Equal(t, 1, client.uploads)
	assert.Equal(t, 0, client.gets, "a forced upload does not depend on the remote")
}

func TestSyncWritesItsMessagesToOut(t *testing.T) {
	now := time.Now()
	store := newStore(t, "local work", now.Add(-time.Hour))
	client := &fakeClient{remote: &Remote{Content: "remote", UpdatedAt: now}}

	var out bytes.Buffer
	require.NoError(t, Sync(context.Background(), client, store, Options{DryRun: true, Out: &out}))
	assert.Contains(t, out.String(), "Would download")
}

func TestSyncReportsTheBackupOnOut(t *testing.T) {
	now := time.Now()
	store := newStore(t, "local work", now.Add(-time.Hour))
	client := &fakeClient{remote: &Remote{Content: "remote", UpdatedAt: now}}

	var out bytes.Buffer
	require.NoError(t, Sync(context.Background(), client, store, Options{Out: &out}))
	assert.Contains(t, out.String(), "Backup: ")
	assert.Contains(t, out.String(), "Download success")
}
