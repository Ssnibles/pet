// Package theme holds the colours shared by the picker and the parameter form.
package theme

import (
	"cmp"

	"github.com/charmbracelet/lipgloss"
)

// Theme is the colour palette from the [Theme] config section. A value is a
// 256-colour index ("212") or a hex colour ("#ff79c6"). An empty value keeps
// the default, so an old config without the section still looks right.
//
// A new colour needs a field here, a value in Default and a style in Styles.
// The three lists are kept explicit because a table of field pointers would be
// harder to read than the fields themselves.
type Theme struct {
	// Accent marks the prompt, the cursor bar, the parameters and query matches.
	Accent string
	// Text is the selected row and the key hints.
	Text string
	// Description colours the description column, the form title and its labels.
	Description string
	// Command colours the command column and the form preview.
	Command string
	// Tag colours the tags in the preview.
	Tag string
	// Muted is for the column headers, the match count and the preview label.
	Muted string
	// Dim is for dividers, the panel border and the hint text.
	Dim string
	// Selection is the background of the cursor row and the focused field.
	Selection string
}

// Default is the palette used for any colour the config leaves out.
func Default() Theme {
	return Theme{
		Accent:      "212",
		Text:        "252",
		Description: "245",
		Command:     "252",
		Tag:         "245",
		Muted:       "245",
		Dim:         "240",
		Selection:   "237",
	}
}

// Styles are the palette as lipgloss styles. Build them once per model rather
// than for every frame.
type Styles struct {
	Accent      lipgloss.Style
	Text        lipgloss.Style
	Description lipgloss.Style
	Command     lipgloss.Style
	Tag         lipgloss.Style
	Muted       lipgloss.Style
	Dim         lipgloss.Style
	Selection   lipgloss.Style
	// MatchSelected marks the characters a query matched on the cursor row.
	MatchSelected lipgloss.Style
	// Panel frames the narrow popups, such as the parameter form.
	Panel lipgloss.Style
}

// Styles builds the styles through r, so colour is detected from the stream
// the screen is drawn on rather than from the process default. A nil renderer
// uses the default one, which is what tests that render to strings want.
func (t Theme) Styles(r *lipgloss.Renderer) Styles {
	if r == nil {
		r = lipgloss.DefaultRenderer()
	}
	t = t.withDefaults()

	colour := func(value string) lipgloss.Style {
		return r.NewStyle().Foreground(lipgloss.Color(value))
	}

	return Styles{
		Accent:      colour(t.Accent).Bold(true),
		Text:        colour(t.Text),
		Description: colour(t.Description),
		Command:     colour(t.Command),
		Tag:         colour(t.Tag),
		Muted:       colour(t.Muted),
		Dim:         colour(t.Dim),
		Selection:   r.NewStyle().Background(lipgloss.Color(t.Selection)).Foreground(lipgloss.Color(t.Text)),
		MatchSelected: r.NewStyle().
			Foreground(lipgloss.Color(t.Accent)).
			Background(lipgloss.Color(t.Selection)).
			Bold(true),
		Panel: r.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color(t.Dim)).
			Padding(1, 2),
	}
}

func (t Theme) withDefaults() Theme {
	d := Default()
	return Theme{
		Accent:      cmp.Or(t.Accent, d.Accent),
		Text:        cmp.Or(t.Text, d.Text),
		Description: cmp.Or(t.Description, d.Description),
		Command:     cmp.Or(t.Command, d.Command),
		Tag:         cmp.Or(t.Tag, d.Tag),
		Muted:       cmp.Or(t.Muted, d.Muted),
		Dim:         cmp.Or(t.Dim, d.Dim),
		Selection:   cmp.Or(t.Selection, d.Selection),
	}
}
