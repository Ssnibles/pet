package snippet

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/junegunn/fzf/src/util"
	"github.com/knqyf263/pet/path"
	toml "github.com/pelletier/go-toml/v2"
)

type Snippets struct {
	Snippets []SnippetInfo

	// files are the files the snippets were loaded from. Saving after a removal
	// uses them to empty a file that has no snippets left, which the snippets
	// themselves no longer mention.
	files []string
}

type SnippetInfo struct {
	Filename    string   `toml:"-" json:"filename"`
	Description string   `json:"description"`
	Command     string   `toml:"command,multiline" json:"command"`
	Tag         []string `json:"tag"`
	Output      string   `json:"output"`

	// SearchChars holds the searchable text as fzf runes. It is filled when
	// snippets are loaded so filtering does not rebuild it on every keystroke.
	SearchChars util.Chars `toml:"-" json:"-"`
}

// Store describes where snippets are read from and how they are ordered.
type Store struct {
	File   string
	Dirs   []string
	SortBy string
	// Usage holds the run counts by description, for the usage sort orders.
	Usage map[string]int
}

// Load reads the main snippet file and, if includeDirs is set, every TOML
// file below the configured snippet directories.
func (st Store) Load(includeDirs bool) (*Snippets, error) {
	files, err := st.files(includeDirs)
	if err != nil {
		return nil, err
	}

	snippets := &Snippets{}
	for _, file := range files {
		list, err := loadFile(file)
		if err != nil {
			return nil, err
		}
		snippets.Snippets = append(snippets.Snippets, list...)
		snippets.files = append(snippets.files, file)
	}

	snippets.Sort(st.SortBy, st.Usage)
	snippets.PrepareSearch()
	return snippets, nil
}

func (st Store) files(includeDirs bool) ([]string, error) {
	var files []string
	// The main file may also sit below one of the snippet directories, so
	// guard against reading and showing it twice.
	seen := map[string]bool{}
	add := func(file string) {
		if !seen[file] {
			seen[file] = true
			files = append(files, file)
		}
	}

	if st.File != "" {
		abs, err := path.Expand(st.File)
		if err != nil {
			return nil, err
		}
		if _, err := os.Stat(abs); err != nil {
			if os.IsNotExist(err) {
				return nil, fmt.Errorf(
					"snippet file not found: %s\nRun 'pet configure' and set a correct path, "+
						"or set snippetdirs only", st.File)
			}
			return nil, fmt.Errorf("stat snippet file: %w", err)
		}
		add(abs)
	}

	if st.File == "" && len(st.Dirs) == 0 {
		return nil, errors.New("no snippet file or snippet directory configured")
	}

	if !includeDirs {
		return files, nil
	}

	for _, dir := range st.Dirs {
		abs, err := path.Expand(dir)
		if err != nil {
			return nil, err
		}
		if _, err := os.Stat(abs); err != nil {
			if os.IsNotExist(err) {
				return nil, fmt.Errorf("snippet directory not found: %s", dir)
			}
			return nil, fmt.Errorf("stat snippet directory: %w", err)
		}
		dirFiles, err := tomlFiles(abs)
		if err != nil {
			return nil, err
		}
		for _, file := range dirFiles {
			add(file)
		}
	}

	return files, nil
}

func loadFile(file string) ([]SnippetInfo, error) {
	data, err := os.ReadFile(file)
	if err != nil {
		return nil, fmt.Errorf("read snippet file: %w", err)
	}

	var parsed Snippets
	if err := toml.Unmarshal(data, &parsed); err != nil {
		return nil, fmt.Errorf("parse snippet file %s: %w", file, err)
	}

	for i := range parsed.Snippets {
		parsed.Snippets[i].Filename = file
	}

	return parsed.Snippets, nil
}

// Save writes each snippet back to the file it came from. Snippets without a
// filename go to the store's main file, which is rewritten even when no
// snippet is left so that removing the last one leaves an empty file.
func (st Store) Save(s *Snippets) error {
	abs, err := st.Path()
	if err != nil {
		return err
	}

	byFile := map[string][]SnippetInfo{abs: nil}
	for _, file := range s.files {
		if _, ok := byFile[file]; !ok {
			byFile[file] = nil
		}
	}
	for _, sn := range s.Snippets {
		file := abs
		if sn.Filename != "" {
			var err error
			file, err = path.Expand(sn.Filename)
			if err != nil {
				return err
			}
		}
		byFile[file] = append(byFile[file], sn)
	}

	files := make([]string, 0, len(byFile))
	for file := range byFile {
		files = append(files, file)
	}
	slices.Sort(files)

	for _, file := range files {
		var data []byte
		if len(byFile[file]) > 0 {
			var buf bytes.Buffer
			if err := toml.NewEncoder(&buf).Encode(Snippets{Snippets: byFile[file]}); err != nil {
				return fmt.Errorf("encode snippets for %s: %w", file, err)
			}
			data = buf.Bytes()
		}
		if err := writeFile(file, data); err != nil {
			return err
		}
	}

	return nil
}

// Path returns the absolute path of the main snippet file.
func (st Store) Path() (string, error) {
	if st.File == "" {
		return "", errors.New("no snippet file configured")
	}
	return path.Expand(st.File)
}

// Write replaces the main snippet file with data.
func (st Store) Write(data []byte) error {
	file, err := st.Path()
	if err != nil {
		return err
	}
	return writeFile(file, data)
}

// Backup writes data to the main snippet file's .bak neighbour, so a download
// that replaces local work can be undone.
func (st Store) Backup(data []byte) error {
	file, err := st.Path()
	if err != nil {
		return err
	}
	return writeFile(file+".bak", data)
}

// TOML returns the snippets as a TOML document.
func (s *Snippets) TOML() (string, error) {
	var buf bytes.Buffer
	if err := toml.NewEncoder(&buf).Encode(s); err != nil {
		return "", fmt.Errorf("convert snippets to TOML: %w", err)
	}
	return buf.String(), nil
}

// Sort orders snippets by the configured key. A leading "-" reverses the
// order. Unknown or empty keys leave the order untouched. The usage key
// compares the run counts, which the store passes in.
func (s *Snippets) Sort(sortBy string, usage map[string]int) {
	key := strings.TrimPrefix(strings.TrimPrefix(sortBy, "-"), "+")

	var cmp func(a, b SnippetInfo) int
	switch key {
	case "command":
		cmp = func(a, b SnippetInfo) int { return strings.Compare(a.Command, b.Command) }
	case "description":
		cmp = func(a, b SnippetInfo) int { return strings.Compare(a.Description, b.Description) }
	case "output":
		cmp = func(a, b SnippetInfo) int { return strings.Compare(a.Output, b.Output) }
	case "usage":
		cmp = func(a, b SnippetInfo) int { return usage[a.Description] - usage[b.Description] }
	case "recency", "":
		if sortBy == "-recency" {
			slices.Reverse(s.Snippets)
		}
		return
	default:
		return
	}

	// A bare key sorts descending, which is what pet has always done. The
	// sort is stable so snippets that compare equal keep their file order.
	descending := !strings.HasPrefix(sortBy, "-")
	slices.SortStableFunc(s.Snippets, func(a, b SnippetInfo) int {
		if descending {
			return cmp(b, a)
		}
		return cmp(a, b)
	})
}

// FilterByTags returns the snippets that carry at least one of the tags.
func (s *Snippets) FilterByTags(tags []string) *Snippets {
	filtered := &Snippets{}
	for _, sn := range s.Snippets {
		for _, tag := range tags {
			if slices.Contains(sn.Tag, tag) {
				filtered.Snippets = append(filtered.Snippets, sn)
				break
			}
		}
	}
	return filtered
}

// FindByDescription returns the first snippet with the given description.
func (s *Snippets) FindByDescription(description string) (SnippetInfo, bool) {
	for _, sn := range s.Snippets {
		if sn.Description == description {
			return sn, true
		}
	}
	return SnippetInfo{}, false
}

// Remove drops the snippets that match the given ones by file, description and
// command, and reports how many it removed.
func (s *Snippets) Remove(targets []SnippetInfo) int {
	kept := make([]SnippetInfo, 0, len(s.Snippets))
	for _, sn := range s.Snippets {
		if !slices.ContainsFunc(targets, func(t SnippetInfo) bool { return t.Same(sn) }) {
			kept = append(kept, sn)
		}
	}

	removed := len(s.Snippets) - len(kept)
	s.Snippets = kept
	return removed
}

// Same reports whether two entries are the same snippet. The command is part of
// the identity so that removing one of two snippets that share a description
// removes only the chosen one.
func (s SnippetInfo) Same(other SnippetInfo) bool {
	return s.Filename == other.Filename && s.Description == other.Description && s.Command == other.Command
}

// SearchText is the text the picker matches against.
func (s SnippetInfo) SearchText() string {
	return s.Description + " " + s.Command + " " + strings.Join(s.Tag, " ")
}

// PrepareSearch builds the fzf character data for one snippet. The matcher is
// given a lowercase pattern, so the text has to be lowercase too.
func (s *SnippetInfo) PrepareSearch() {
	s.SearchChars = util.ToChars([]byte(strings.ToLower(s.SearchText())))
}

// PrepareSearch builds the fzf character data for every snippet.
func (s *Snippets) PrepareSearch() {
	for i := range s.Snippets {
		s.Snippets[i].PrepareSearch()
	}
}

// DisplayCommand returns the command with newlines escaped so it fits on one
// line.
func (s SnippetInfo) DisplayCommand() string {
	return strings.ReplaceAll(s.Command, "\n", `\n`)
}

// DisplayTags returns the tags as a "#tag" list.
func (s SnippetInfo) DisplayTags() string {
	tags := make([]string, 0, len(s.Tag))
	for _, tag := range s.Tag {
		tags = append(tags, "#"+tag)
	}
	return strings.Join(tags, " ")
}

// writeFile replaces name atomically and keeps the existing permissions. The
// snippet file can hold tokens, so a new file is only readable by its owner.
func writeFile(name string, data []byte) error {
	mode := os.FileMode(0o600)
	if fi, err := os.Stat(name); err == nil {
		mode = fi.Mode().Perm()
	}

	dir := filepath.Dir(name)
	f, err := os.CreateTemp(dir, ".pet-*")
	if err != nil {
		return fmt.Errorf("create temporary file: %w", err)
	}
	tmp := f.Name()
	defer os.Remove(tmp)

	if err := f.Chmod(mode); err != nil {
		_ = f.Close()
		return fmt.Errorf("set permissions on %s: %w", tmp, err)
	}
	if _, err := f.Write(data); err != nil {
		_ = f.Close()
		return fmt.Errorf("write %s: %w", tmp, err)
	}
	if err := f.Sync(); err != nil {
		_ = f.Close()
		return fmt.Errorf("sync %s: %w", tmp, err)
	}
	if err := f.Close(); err != nil {
		return fmt.Errorf("close %s: %w", tmp, err)
	}

	if err := os.Rename(tmp, name); err != nil {
		return fmt.Errorf("replace %s: %w", name, err)
	}
	return nil
}
