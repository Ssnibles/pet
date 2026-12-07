package ui

import (
	"strings"

	"github.com/knqyf263/pet/theme"
)

// Hint is one key and the action it performs.
type Hint struct {
	Key    string
	Action string
	// Optional hints are dropped first when the line is too narrow.
	Optional bool
}

// Hints renders key hints as one line. The picker's status bar and the
// parameter form's help line share it, so the screens stay consistent.
type Hints []Hint

// line renders every hint.
func (h Hints) line(styles theme.Styles) string {
	parts := make([]string, 0, len(h))
	for _, hint := range h {
		parts = append(parts, styles.Text.Render(hint.Key)+" "+styles.Dim.Render(hint.Action))
	}
	return strings.Join(parts, "   ")
}

// Fit renders the hints no wider than width. Optional hints are dropped from
// the end first; when none are left the line is cut.
func (h Hints) Fit(styles theme.Styles, width int) string {
	for {
		line := h.line(styles)
		if Width(line) <= width {
			return line
		}

		last := h.lastOptional()
		if last < 0 {
			return Truncate(line, width)
		}

		kept := make(Hints, 0, len(h)-1)
		for i, hint := range h {
			if i != last {
				kept = append(kept, hint)
			}
		}
		h = kept
	}
}

func (h Hints) lastOptional() int {
	for i := len(h) - 1; i >= 0; i-- {
		if h[i].Optional {
			return i
		}
	}
	return -1
}
