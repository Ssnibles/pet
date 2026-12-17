package dialog

import (
	"os"
	"path/filepath"
	"strings"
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

	entries, err := os.ReadDir(expandPath(dirPart))
	if err != nil {
		return nil
	}

	var completions []string
	for _, entry := range entries {
		name := entry.Name()
		if strings.HasPrefix(name, ".") && !strings.HasPrefix(prefix, ".") {
			continue
		}
		if !strings.HasPrefix(name, prefix) {
			continue
		}

		completion := dirPart + name
		if entry.IsDir() {
			completion += string(filepath.Separator)
		}
		completions = append(completions, completion)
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
