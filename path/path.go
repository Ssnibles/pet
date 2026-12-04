package path

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Expand returns an absolute path. A leading "~" is expanded to the user's
// home directory. Relative paths other than "~" are rejected because pet
// resolves snippet and config paths against the home directory only.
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
