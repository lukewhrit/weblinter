// Package report formats lint results for output.
package report

import (
	"fmt"
	"io"
	"sort"
	"strings"

	"charm.land/lipgloss/v2"

	"github.com/lukewhrit/weblinter/internal/lint"
	"github.com/lukewhrit/weblinter/internal/ui"
)

// Formatter writes a lint result.
type Formatter interface {
	Format(w io.Writer, res lint.Result) error
}

// Names lists the available formats for --format.
var Names = []string{"stylish", "json", "github"}

// Options configure the human-readable formatters.
type Options struct {
	// Plain turns off colors and symbols.
	Plain bool
}

// New returns the formatter with the given name.
func New(name string, opts Options) (Formatter, error) {
	switch name {
	case "", "stylish":
		return Stylish{Plain: opts.Plain}, nil
	case "json":
		return JSON{}, nil
	case "github":
		return GitHub{Plain: opts.Plain}, nil
	}
	return nil, fmt.Errorf("unknown format %q (available: %s)", name, strings.Join(Names, ", "))
}

// Stylish is a human-readable formatter modeled on ESLint's default output:
// diagnostics grouped under the file they belong to. Colors are dropped
// automatically when the output is not a terminal; Plain also drops symbols.
type Stylish struct {
	Plain bool
}

func (s Stylish) Format(w io.Writer, res lint.Result) error {
	t := ui.NewTheme(s.Plain)
	w = t.Writer(w)

	// Line and severity columns line up across the report. Messages are not
	// padded: one long message would push every rule ID far to the right.
	var lineW, sevW int
	for _, d := range res.Diagnostics {
		lineW = max(lineW, len(lineCol(d)))
		sevW = max(sevW, lipgloss.Width(severityLabel(t, d.Severity)))
	}

	first := true
	for i, d := range res.Diagnostics {
		if first || d.File != res.Diagnostics[i-1].File {
			if !first {
				fmt.Fprintln(w)
			}
			first = false
			fmt.Fprintln(w, t.Render(t.Heading, displayFile(d.File)))
		}
		sevStyle := t.Warn
		if d.Severity == lint.SeverityError {
			sevStyle = t.Error
		}
		fmt.Fprint(w, "  ")
		if lineW > 0 {
			fmt.Fprint(w, t.Render(t.Faint, fmt.Sprintf("%*s", lineW, lineCol(d))), "  ")
		}
		fmt.Fprintf(w, "%s  %s  %s\n",
			t.Render(sevStyle, ui.Pad(severityLabel(t, d.Severity), sevW)),
			message(d),
			t.Render(t.Faint, d.RuleID))
	}
	if !first {
		fmt.Fprintln(w)
	}

	for _, id := range sortedKeys(res.RuleErrors) {
		fmt.Fprintln(w, t.Render(t.Error, t.Mark(t.ErrorMark,
			fmt.Sprintf("rule %s failed to run: %v", id, res.RuleErrors[id]))))
	}
	if n := len(res.NotImplemented); n > 0 {
		fmt.Fprintln(w, t.Render(t.Faint, t.Mark(t.InfoMark,
			fmt.Sprintf("%s not implemented yet and skipped: %s",
				plural(n, "enabled rule is", "enabled rules are"), strings.Join(res.NotImplemented, ", ")))))
	}
	if len(res.RuleErrors) > 0 || len(res.NotImplemented) > 0 {
		fmt.Fprintln(w)
	}

	errs, warns := res.ErrorCount(), res.WarningCount()
	pages := plural(res.PageCount, "page", "pages")
	switch {
	case errs+warns == 0:
		fmt.Fprintln(w, t.Render(t.OK.Bold(true), t.Mark(t.OKMark, pages+" checked, no problems found")))
	default:
		style, mark := t.Warn, t.WarnMark
		if errs > 0 {
			style, mark = t.Error, t.ErrorMark
		}
		fmt.Fprintln(w, t.Render(style.Bold(true), t.Mark(mark, fmt.Sprintf("%s checked, %s (%s, %s)",
			pages, plural(errs+warns, "problem", "problems"),
			plural(errs, "error", "errors"), plural(warns, "warning", "warnings")))))
	}
	return nil
}

func lineCol(d lint.Diagnostic) string {
	if d.Line > 0 {
		return fmt.Sprint(d.Line)
	}
	return ""
}

func severityLabel(t ui.Theme, s lint.Severity) string {
	if s == lint.SeverityError {
		return t.Mark(t.ErrorMark, s.String())
	}
	return t.Mark(t.WarnMark, s.String())
}

func message(d lint.Diagnostic) string {
	if d.Location != "" {
		return d.Message + " (" + d.Location + ")"
	}
	return d.Message
}

func plural(n int, one, many string) string {
	if n == 1 {
		return fmt.Sprintf("%d %s", n, one)
	}
	return fmt.Sprintf("%d %s", n, many)
}

func displayFile(f string) string {
	if f == "" {
		return "(site)"
	}
	return f
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
