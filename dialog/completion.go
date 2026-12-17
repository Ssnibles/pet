package dialog

import (
	"cmp"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unicode"
)

// CompletePath returns filesystem paths that continue value. Directories end
// in a separator, so accepting one lists its contents next.
func CompletePath(value string) []string {
	dirPart, prefix := splitPath(value)

	// A directory without a trailing separator opens itself, so completing "."
	// or "src" lists what is inside.
	if value != "" && !isDirCompletion(value) {
		if info, err := os.Stat(expandPath(value)); err == nil && info.IsDir() {
			dirPart = value + string(filepath.Separator)
			prefix = ""
		}
	}

	dir := expandPath(dirPart)
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	fold := caseInsensitiveDir(dir, entries)

	type candidate struct {
		value string
		name  string
		dir   bool
	}

	var matches []candidate
	for _, entry := range entries {
		name := entry.Name()
		if strings.HasPrefix(name, ".") && !strings.HasPrefix(prefix, ".") {
			continue
		}
		if !matchesPrefix(name, prefix, fold) {
			continue
		}

		isDir := entry.IsDir() || entryPointsToDir(dir, entry)
		completion := dirPart + name
		if isDir {
			completion += string(filepath.Separator)
		}
		matches = append(matches, candidate{value: completion, name: name, dir: isDir})
	}

	slices.SortFunc(matches, func(a, b candidate) int {
		if a.dir != b.dir {
			if a.dir {
				return -1
			}
			return 1
		}
		if c := cmp.Compare(strings.ToLower(a.name), strings.ToLower(b.name)); c != 0 {
			return c
		}
		return cmp.Compare(a.name, b.name)
	})

	completions := make([]string, len(matches))
	for i, match := range matches {
		completions[i] = match.value
	}
	return completions
}

func splitPath(value string) (dirPart, prefix string) {
	if i := strings.LastIndexAny(value, `/\`); i >= 0 {
		return value[:i+1], value[i+1:]
	}
	return "", value
}

func expandPath(p string) string {
	if p == "" {
		return "."
	}
	if !strings.HasPrefix(p, "~") {
		return p
	}
	if len(p) > 1 && p[1] != '/' && p[1] != '\\' {
		return ""
	}

	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	if len(p) == 1 {
		return home
	}
	return filepath.Join(home, p[2:])
}

func isDirCompletion(s string) bool {
	return strings.HasSuffix(s, "/") || strings.HasSuffix(s, string(filepath.Separator))
}

func entryPointsToDir(dir string, entry os.DirEntry) bool {
	if entry.Type()&os.ModeSymlink == 0 {
		return false
	}
	info, err := os.Stat(filepath.Join(dir, entry.Name()))
	return err == nil && info.IsDir()
}

func matchesPrefix(name, prefix string, fold bool) bool {
	if fold {
		return strings.HasPrefix(strings.ToLower(name), strings.ToLower(prefix))
	}
	return strings.HasPrefix(name, prefix)
}

// caseInsensitiveDir checks whether a differently cased name resolves to the
// same entry, which keeps completion case-insensitive only where the filesystem
// is.
func caseInsensitiveDir(dir string, entries []os.DirEntry) bool {
	for _, entry := range entries {
		name := entry.Name()
		toggled := toggleCase(name)
		if toggled == name {
			continue
		}

		original, err := os.Stat(filepath.Join(dir, name))
		if err != nil {
			continue
		}
		other, err := os.Stat(filepath.Join(dir, toggled))
		if err == nil && os.SameFile(original, other) {
			return true
		}
		return false
	}
	return false
}

func toggleCase(name string) string {
	runes := []rune(name)
	for i, r := range runes {
		if unicode.IsUpper(r) {
			runes[i] = unicode.ToLower(r)
			return string(runes)
		}
		if unicode.IsLower(r) {
			runes[i] = unicode.ToUpper(r)
			return string(runes)
		}
	}
	return name
}

// looksLikePath reports whether value already reads as a filesystem path, so a
// snippet does not need a path-like parameter name to get completion.
func looksLikePath(value string) bool {
	value = strings.TrimSpace(value)
	if value == "" || strings.Contains(value, "://") {
		return false
	}
	if value == "." || value == ".." || value == "~" ||
		strings.HasPrefix(value, "~/") || strings.HasPrefix(value, "./") ||
		strings.HasPrefix(value, "../") {
		return true
	}
	return strings.ContainsAny(value, `/\`)
}

// isPathField guesses from a parameter name whether its value is a file or
// directory. It covers the names commands commonly use without asking every
// snippet to declare its parameter types.
func isPathField(name string) bool {
	name = strings.ToLower(strings.TrimSpace(name))
	switch name {
	case "in", "out", "input", "output", "src", "source", "dst", "dest", "destination",
		"target", "file", "filename", "path", "dir", "dirname", "directory", "folder":
		return true
	}
	return strings.HasSuffix(name, "file") ||
		strings.HasSuffix(name, "path") ||
		strings.HasSuffix(name, "dir")
}
