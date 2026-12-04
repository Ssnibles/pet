package path

import (
	"os"
	"path/filepath"
	"testing"
)

func TestExpand(t *testing.T) {
	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatalf("home directory: %v", err)
	}

	tests := []struct {
		name    string
		input   string
		want    string
		wantErr bool
	}{
		{"absolute is unchanged", filepath.Join(string(filepath.Separator), "var", "tmp"), filepath.Join(string(filepath.Separator), "var", "tmp"), false},
		{"absolute is cleaned", filepath.Join(string(filepath.Separator), "var", "..", "tmp"), filepath.Join(string(filepath.Separator), "tmp"), false},
		{"tilde", "~", home, false},
		{"tilde with subdirectory", "~/relative/path", filepath.Join(home, "relative", "path"), false},
		{"tilde with trailing slash", "~/", home, false},
		{"empty", "", "", true},
		{"bare relative path", "foo", "", true},
		{"dot", ".", "", true},
		{"dot dot", "..", "", true},
		{"tilde not at start", "/tmp/~/x", filepath.Join(string(filepath.Separator), "tmp", "~", "x"), false},
		{"tilde prefix without separator", "~foo", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Expand(tt.input)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("Expand(%q) = %q, want error", tt.input, got)
				}
				return
			}
			if err != nil {
				t.Fatalf("Expand(%q): %v", tt.input, err)
			}
			if got != tt.want {
				t.Errorf("Expand(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}
