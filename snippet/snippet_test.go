package snippet

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func sn(description, command string, tags ...string) SnippetInfo {
	return SnippetInfo{Description: description, Command: command, Tag: tags, Output: "out-" + description}
}

func writeSnippets(t *testing.T, file string, list ...SnippetInfo) {
	t.Helper()
	s := &Snippets{Snippets: list}
	require.NoError(t, Store{File: file}.Save(s))
}

func TestLoad(t *testing.T) {
	dir := t.TempDir()
	mainFile := filepath.Join(dir, "snippets.toml")
	writeSnippets(t, mainFile, sn("first", "echo one", "test"), sn("second", "echo two", "test"))

	store := Store{File: mainFile}
	got, err := store.Load(false)
	require.NoError(t, err)

	assert.Len(t, got.Snippets, 2)
	assert.Equal(t, "first", got.Snippets[0].Description)
	assert.Equal(t, "echo one", got.Snippets[0].Command)
	assert.Equal(t, []string{"test"}, got.Snippets[0].Tag)
	assert.Equal(t, "out-first", got.Snippets[0].Output)
	assert.Equal(t, mainFile, got.Snippets[0].Filename)
}

func TestLoadPreparesSearchChars(t *testing.T) {
	file := filepath.Join(t.TempDir(), "snippets.toml")
	writeSnippets(t, file, sn("git status", "git status --short", "git"))

	got, err := Store{File: file}.Load(false)
	require.NoError(t, err)
	require.Len(t, got.Snippets, 1)

	want := got.Snippets[0].SearchText()
	assert.NotEmpty(t, want)
	assert.Equal(t, len([]rune(want)), got.Snippets[0].SearchChars.Length())
}

func TestSearchTextIncludesEveryField(t *testing.T) {
	s := sn("git status", "git status --short", "git", "work")
	assert.Equal(t, "git status git status --short git work", s.SearchText())
}

func TestSaveDoesNotWriteSearchChars(t *testing.T) {
	s := &Snippets{Snippets: []SnippetInfo{sn("git status", "git status --short", "git")}}
	s.PrepareSearch()

	got, err := s.TOML()
	require.NoError(t, err)
	assert.NotContains(t, got, "SearchChars")
	assert.NotContains(t, got, "searchchars")
}

func TestLoadMissingFile(t *testing.T) {
	store := Store{File: filepath.Join(t.TempDir(), "missing.toml")}
	_, err := store.Load(false)
	assert.ErrorContains(t, err, "snippet file not found")
}

func TestLoadWithoutMainFileFailsWithoutDirs(t *testing.T) {
	_, err := Store{}.Load(false)
	assert.ErrorContains(t, err, "no snippet file")
}

func TestLoadDoesNotReadTheMainFileTwice(t *testing.T) {
	dir := t.TempDir()
	mainFile := filepath.Join(dir, "snippets.toml")
	writeSnippets(t, mainFile, sn("main", "cmd"))

	store := Store{File: mainFile, Dirs: []string{dir}}
	got, err := store.Load(true)
	require.NoError(t, err)
	assert.Len(t, got.Snippets, 1, "the main file is also inside the snippet directory")
}

func TestLoadWithDirectories(t *testing.T) {
	dir := t.TempDir()
	mainFile := filepath.Join(dir, "snippets.toml")
	includeDir := filepath.Join(dir, "include")
	require.NoError(t, os.MkdirAll(includeDir, 0o755))

	writeSnippets(t, mainFile, sn("main-1", "cmd"), sn("main-2", "cmd"))
	writeSnippets(t, filepath.Join(includeDir, "a.toml"), sn("dir-a", "cmd"))
	writeSnippets(t, filepath.Join(includeDir, "b.toml"), sn("dir-b", "cmd"))
	require.NoError(t, os.WriteFile(filepath.Join(includeDir, "notes.txt"), []byte("ignored"), 0o600))

	store := Store{File: mainFile, Dirs: []string{includeDir}}
	got, err := store.Load(true)
	require.NoError(t, err)

	var descriptions []string
	for _, s := range got.Snippets {
		descriptions = append(descriptions, s.Description)
	}
	assert.Equal(t, []string{"main-1", "main-2", "dir-a", "dir-b"}, descriptions)

	assert.Equal(t, mainFile, got.Snippets[0].Filename)
	assert.Equal(t, filepath.Join(includeDir, "a.toml"), got.Snippets[2].Filename)
}

func TestLoadIgnoresDirectories(t *testing.T) {
	dir := t.TempDir()
	mainFile := filepath.Join(dir, "snippets.toml")
	includeDir := filepath.Join(dir, "include")
	require.NoError(t, os.MkdirAll(includeDir, 0o755))

	writeSnippets(t, mainFile, sn("main", "cmd"))
	writeSnippets(t, filepath.Join(includeDir, "a.toml"), sn("dir", "cmd"))

	got, err := Store{File: mainFile, Dirs: []string{includeDir}}.Load(false)
	require.NoError(t, err)
	assert.Len(t, got.Snippets, 1)
	assert.Equal(t, "main", got.Snippets[0].Description)
}

func TestLoadWithMissingDirectory(t *testing.T) {
	dir := t.TempDir()
	mainFile := filepath.Join(dir, "snippets.toml")
	writeSnippets(t, mainFile, sn("main", "cmd"))

	store := Store{File: mainFile, Dirs: []string{filepath.Join(dir, "nope")}}
	_, err := store.Load(true)
	assert.ErrorContains(t, err, "snippet directory not found")
}

func TestLoadDirsWithoutMainFile(t *testing.T) {
	includeDir := t.TempDir()
	writeSnippets(t, filepath.Join(includeDir, "a.toml"), sn("dir", "cmd"))

	got, err := Store{Dirs: []string{includeDir}}.Load(true)
	require.NoError(t, err)
	assert.Len(t, got.Snippets, 1)
}

func TestSaveThenLoadRoundTrips(t *testing.T) {
	file := filepath.Join(t.TempDir(), "snippets.toml")
	writeSnippets(t, file, sn("multiline", "echo a\necho b", "one", "two"))

	got, err := Store{File: file}.Load(false)
	require.NoError(t, err)
	require.Len(t, got.Snippets, 1)
	assert.Equal(t, "echo a\necho b", got.Snippets[0].Command)
	assert.Equal(t, []string{"one", "two"}, got.Snippets[0].Tag)
}

func TestSaveWritesAllFiles(t *testing.T) {
	dir := t.TempDir()
	mainFile := filepath.Join(dir, "snippets.toml")
	otherFile := filepath.Join(dir, "other.toml")

	s := &Snippets{Snippets: []SnippetInfo{
		sn("main", "cmd"),
		{Filename: otherFile, Description: "other", Command: "cmd"},
	}}
	require.NoError(t, Store{File: mainFile}.Save(s))

	mainGot, err := Store{File: mainFile}.Load(false)
	require.NoError(t, err)
	require.Len(t, mainGot.Snippets, 1)
	assert.Equal(t, "main", mainGot.Snippets[0].Description)

	otherGot, err := Store{File: otherFile}.Load(false)
	require.NoError(t, err)
	require.Len(t, otherGot.Snippets, 1)
	assert.Equal(t, "other", otherGot.Snippets[0].Description)
}

func TestSaveExpandsTildeInAFilename(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)

	mainFile := filepath.Join(home, "main.toml")
	s := &Snippets{Snippets: []SnippetInfo{
		{Filename: "~/other.toml", Description: "other", Command: "cmd"},
	}}
	require.NoError(t, Store{File: mainFile}.Save(s))

	got, err := Store{File: filepath.Join(home, "other.toml")}.Load(false)
	require.NoError(t, err)
	require.Len(t, got.Snippets, 1)
	assert.Equal(t, "other", got.Snippets[0].Description)
}

func TestSaveEmptiesTheMainFileWhenNoSnippetsRemain(t *testing.T) {
	file := filepath.Join(t.TempDir(), "snippets.toml")
	writeSnippets(t, file, sn("removed", "cmd"))

	require.NoError(t, Store{File: file}.Save(&Snippets{}))

	data, err := os.ReadFile(file)
	require.NoError(t, err)
	assert.Empty(t, data)
}

func TestSaveRejectsEmptyMainFile(t *testing.T) {
	s := &Snippets{Snippets: []SnippetInfo{sn("x", "cmd")}}
	assert.ErrorContains(t, Store{}.Save(s), "no snippet file configured")
}

func TestSaveCreatesOwnerOnlyFile(t *testing.T) {
	file := filepath.Join(t.TempDir(), "snippets.toml")
	writeSnippets(t, file, sn("x", "cmd"))

	fi, err := os.Stat(file)
	require.NoError(t, err)
	assert.Equal(t, os.FileMode(0o600), fi.Mode().Perm())
}

func TestSaveKeepsExistingPermissions(t *testing.T) {
	file := filepath.Join(t.TempDir(), "snippets.toml")
	require.NoError(t, os.WriteFile(file, []byte(""), 0o640))

	writeSnippets(t, file, sn("x", "cmd"))

	fi, err := os.Stat(file)
	require.NoError(t, err)
	assert.Equal(t, os.FileMode(0o640), fi.Mode().Perm())
}

func TestTOML(t *testing.T) {
	s := &Snippets{Snippets: []SnippetInfo{sn("x", "echo hi", "tag")}}
	got, err := s.TOML()
	require.NoError(t, err)
	assert.Contains(t, got, "Description = 'x'")
	assert.Contains(t, got, "command = 'echo hi'")
}

func TestSort(t *testing.T) {
	list := func() *Snippets {
		return &Snippets{Snippets: []SnippetInfo{
			{Description: "b", Command: "2", Output: "y"},
			{Description: "a", Command: "3", Output: "x"},
			{Description: "c", Command: "1", Output: "z"},
		}}
	}
	descriptions := func(s *Snippets) []string {
		var out []string
		for _, sn := range s.Snippets {
			out = append(out, sn.Description)
		}
		return out
	}

	tests := []struct {
		sortBy string
		want   []string
	}{
		{"", []string{"b", "a", "c"}},
		{"recency", []string{"b", "a", "c"}},
		{"+recency", []string{"b", "a", "c"}},
		{"-recency", []string{"c", "a", "b"}},
		{"description", []string{"c", "b", "a"}},
		{"+description", []string{"c", "b", "a"}},
		{"-description", []string{"a", "b", "c"}},
		{"command", []string{"a", "b", "c"}},
		{"-command", []string{"c", "b", "a"}},
		{"output", []string{"c", "b", "a"}},
		{"-output", []string{"a", "b", "c"}},
		{"unknown", []string{"b", "a", "c"}},
	}

	for _, tt := range tests {
		t.Run(tt.sortBy, func(t *testing.T) {
			s := list()
			s.Sort(tt.sortBy, nil)
			assert.Equal(t, tt.want, descriptions(s))
		})
	}
}

func TestFilterByTags(t *testing.T) {
	s := &Snippets{Snippets: []SnippetInfo{
		{Description: "none"},
		{Description: "one", Tag: []string{"test"}},
		{Description: "two", Tag: []string{"test", "test2"}},
		{Description: "three", Tag: []string{"test2"}},
	}}

	got := s.FilterByTags([]string{"test"})
	assert.Len(t, got.Snippets, 2)
	assert.Equal(t, "one", got.Snippets[0].Description)
	assert.Equal(t, "two", got.Snippets[1].Description)

	got = s.FilterByTags([]string{"test", "test2"})
	assert.Len(t, got.Snippets, 3)

	got = s.FilterByTags([]string{"missing"})
	assert.Empty(t, got.Snippets)
}

func TestFindByDescription(t *testing.T) {
	s := &Snippets{Snippets: []SnippetInfo{{Description: "a"}, {Description: "b", Command: "cmd"}}}

	got, ok := s.FindByDescription("b")
	assert.True(t, ok)
	assert.Equal(t, "cmd", got.Command)

	_, ok = s.FindByDescription("missing")
	assert.False(t, ok)
}

func TestDisplayHelpers(t *testing.T) {
	s := SnippetInfo{Command: "echo a\necho b", Tag: []string{"one", "two"}}
	assert.Equal(t, `echo a\necho b`, s.DisplayCommand())
	assert.Equal(t, "#one #two", s.DisplayTags())
}

func TestSortIsStable(t *testing.T) {
	s := &Snippets{Snippets: []SnippetInfo{
		{Description: "same", Command: "first"},
		{Description: "same", Command: "second"},
		{Description: "same", Command: "third"},
	}}

	s.Sort("description", nil)

	assert.Equal(t, "first", s.Snippets[0].Command)
	assert.Equal(t, "second", s.Snippets[1].Command)
	assert.Equal(t, "third", s.Snippets[2].Command)
}

func TestPrepareSearchLowercasesTheText(t *testing.T) {
	s := sn("Search TODO/FIXME", "rg -n 'TODO|FIXME'", "Git")

	s.PrepareSearch()
	assert.Equal(t, "search todo/fixme rg -n 'todo|fixme' git", s.SearchChars.ToString())
}

func TestSaveEmptiesAFileWhoseSnippetsWereAllRemoved(t *testing.T) {
	dir := t.TempDir()
	mainFile := filepath.Join(dir, "snippets.toml")
	otherFile := filepath.Join(dir, "other.toml")
	writeSnippets(t, mainFile, sn("main", "cmd"))
	require.NoError(t, Store{File: otherFile}.Save(&Snippets{Snippets: []SnippetInfo{sn("other", "cmd")}}))

	store := Store{File: mainFile, Dirs: []string{dir}}
	list, err := store.Load(true)
	require.NoError(t, err)
	require.Len(t, list.Snippets, 2)

	removed := list.Remove([]SnippetInfo{{Filename: otherFile, Description: "other", Command: "cmd"}})
	require.Equal(t, 1, removed)
	require.NoError(t, store.Save(list))

	data, err := os.ReadFile(otherFile)
	require.NoError(t, err)
	assert.Empty(t, data, "the emptied file is rewritten, not left behind")

	mainLeft, err := Store{File: mainFile}.Load(false)
	require.NoError(t, err)
	assert.Len(t, mainLeft.Snippets, 1)
}
