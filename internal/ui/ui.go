// Package ui holds the terminal styling shared by the CLI's log messages,
// reports and listings. Styled output uses color and Unicode symbols; plain
// output uses neither, for logs, pipes and terminals that render them badly.
package ui

import (
	"io"
	"os"
	"strings"

	"charm.land/lipgloss/v2"
	"charm.land/log/v2"
	"github.com/charmbracelet/colorprofile"
)

// Theme is a set of styles and symbols. The zero value is plain.
type Theme struct {
	Plain bool

	Error, Warn, OK, Faint, Bold, Heading lipgloss.Style

	// Symbols are empty in a plain theme.
	ErrorMark, WarnMark, OKMark, InfoMark string
}

// NewTheme returns the styled theme, or the plain one.
func NewTheme(plain bool) Theme {
	if plain {
		return Theme{Plain: true}
	}
	return Theme{
		Error:     lipgloss.NewStyle().Foreground(lipgloss.Color("1")),
		Warn:      lipgloss.NewStyle().Foreground(lipgloss.Color("3")),
		OK:        lipgloss.NewStyle().Foreground(lipgloss.Color("2")),
		Faint:     lipgloss.NewStyle().Faint(true),
		Bold:      lipgloss.NewStyle().Bold(true),
		Heading:   lipgloss.NewStyle().Bold(true).Underline(true),
		ErrorMark: "✖",
		WarnMark:  "▲",
		OKMark:    "✔",
		InfoMark:  "○",
	}
}

// Render applies style s, leaving text untouched in a plain theme.
func (t Theme) Render(s lipgloss.Style, text string) string {
	if t.Plain || text == "" {
		return text
	}
	return s.Render(text)
}

// Mark prefixes text with a symbol and a space; in a plain theme, or when the
// symbol is empty, it returns text unchanged.
func (t Theme) Mark(symbol, text string) string {
	if t.Plain || symbol == "" {
		return text
	}
	return symbol + " " + text
}

// Writer wraps w so that colors are downgraded to what it supports: removed
// when w is not a terminal or NO_COLOR is set, and always in a plain theme.
func (t Theme) Writer(w io.Writer) io.Writer {
	cw := colorprofile.NewWriter(w, os.Environ())
	if t.Plain {
		cw.Profile = colorprofile.NoTTY
	}
	return cw
}

// Pad right-pads text to width columns, measuring only visible characters.
func Pad(text string, width int) string {
	if n := width - lipgloss.Width(text); n > 0 {
		return text + strings.Repeat(" ", n)
	}
	return text
}

// ConfigureLogger styles the default logger: symbols and colored levels, no
// timestamps. In a plain theme levels read "error:", "warn:" and so on.
func ConfigureLogger(t Theme) {
	log.SetReportTimestamp(false)

	st := log.DefaultStyles()
	level := func(l log.Level, mark string, color lipgloss.Style) lipgloss.Style {
		if t.Plain {
			return lipgloss.NewStyle().SetString(l.String() + ":")
		}
		return color.Bold(true).SetString(Pad(mark+" "+l.String(), 7))
	}
	st.Levels = map[log.Level]lipgloss.Style{
		log.DebugLevel: level(log.DebugLevel, "•", t.Faint),
		log.InfoLevel:  level(log.InfoLevel, "●", lipgloss.NewStyle().Foreground(lipgloss.Color("4"))),
		log.WarnLevel:  level(log.WarnLevel, t.WarnMark, t.Warn),
		log.ErrorLevel: level(log.ErrorLevel, t.ErrorMark, t.Error),
		log.FatalLevel: level(log.FatalLevel, t.ErrorMark, t.Error),
	}
	log.SetStyles(st)
	if t.Plain {
		log.SetColorProfile(colorprofile.NoTTY)
	}
}
