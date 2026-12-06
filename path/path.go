package path

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Expand returns an absolute path. A leading "~" is expanded to the user's
// home directory. Relative paths other than "~" are rejected because a
// snippet path in the config is not resolved against the current directory.
// Command line paths should use File instead.
func Expand(p string) (string, error) {
	if filepath.IsAbs(p) {
		return filepath.Clean(p), nil
	}

	if p != "~" && !strings.HasPrefix(p, "~/") {
		return "", fmt.Errorf("%q is not an absolute path or a path under ~", p)
	}

	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("resolve home directory: %w", err)
	}

	return filepath.Join(home, strings.TrimPrefix(p, "~")), nil
}

// File expands a path from the command line. A relative path is resolved
// against the current directory, which is what a shell user expects.
func File(p string) (string, error) {
	if p == "" {
		return "", fmt.Errorf("empty path")
	}
	if strings.HasPrefix(p, "~") {
		return Expand(p)
	}
	return filepath.Abs(p)
}
