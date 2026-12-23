package report

import (
	"fmt"
	"io"
	"path"
	"path/filepath"
	"strings"

	"github.com/lukewhrit/weblinter/internal/lint"
)

// GitHub emits GitHub Actions workflow commands, which show up as inline
// annotations on pull requests. File paths are joined with the site root so
// they are relative to the repository when weblinter runs from its root.
type GitHub struct {
	// Plain is passed on to the summary printed after the annotations.
	Plain bool
}

func (g GitHub) Format(w io.Writer, res lint.Result) error {
	for _, d := range res.Diagnostics {
		level := "warning"
		if d.Severity == lint.SeverityError {
			level = "error"
		}
		props := []string{"title=" + escapeProperty(d.RuleID)}
		if d.File != "" {
			root := filepath.ToSlash(res.Root)
			props = append(props, "file="+escapeProperty(path.Join(root, d.File)))
			if d.Line > 0 {
				props = append(props, fmt.Sprintf("line=%d", d.Line))
			}
		}
		msg := d.Message
		if d.Location != "" {
			msg += " (" + d.Location + ")"
		}
		fmt.Fprintf(w, "::%s %s::%s\n", level, strings.Join(props, ","), escapeData(msg))
	}
	for _, id := range sortedKeys(res.RuleErrors) {
		fmt.Fprintf(w, "::error title=%s::%s\n", escapeProperty(id),
			escapeData("rule failed to run: "+res.RuleErrors[id].Error()))
	}
	// Also print the human summary so the job log is readable.
	return Stylish{Plain: g.Plain}.Format(w, lint.Result{
		PageCount:      res.PageCount,
		Diagnostics:    res.Diagnostics,
		NotImplemented: res.NotImplemented,
	})
}

// Escaping rules from the GitHub Actions toolkit (core/command.ts).
func escapeData(s string) string {
	return strings.NewReplacer("%", "%25", "\r", "%0D", "\n", "%0A").Replace(s)
}

func escapeProperty(s string) string {
	return strings.NewReplacer("%", "%25", "\r", "%0D", "\n", "%0A", ":", "%3A", ",", "%2C").Replace(s)
}
