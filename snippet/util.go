package snippet

import (
	"fmt"
	"io/fs"
	"path/filepath"
)

// tomlFiles returns every TOML file below dir, sorted.
func tomlFiles(dir string) ([]string, error) {
	var files []string
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		if filepath.Ext(d.Name()) == ".toml" {
			files = append(files, p)
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("scan snippet directory: %w", err)
	}
	return files, nil
}
