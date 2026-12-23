// Package report formats lint results for output.
package report

import (
	"fmt"
	"io"
	"sort"
	"strings"

	"github.com/lukewhrit/weblinter/internal/lint"
)

// Formatter writes a lint result.
type Formatter interface {
	Format(w io.Writer, res lint.Result) error
}

// Names lists the available formats for --format.
var Names = []string{"stylish", "json", "github"}

// New returns the formatter with the given name.
func New(name string) (Formatter, error) {
	switch name {
	case "", "stylish":
		return Stylish{}, nil
	case "json":
		return JSON{}, nil
	case "github":
		return GitHub{}, nil
	}
	return nil, fmt.Errorf("unknown format %q (available: %s)", name, strings.Join(Names, ", "))
}

// Stylish is a plain-text formatter modeled on ESLint's default output:
// diagnostics grouped under the file they belong to.
type Stylish struct{}

func (Stylish) Format(w io.Writer, res lint.Result) error {
	first := true
	file := ""
	for _, d := range res.Diagnostics {
		if first || d.File != file {
			if !first {
				fmt.Fprintln(w)
			}
			first = false
			file = d.File
			fmt.Fprintln(w, displayFile(file))
		}
		line := ""
		if d.Line > 0 {
			line = fmt.Sprint(d.Line)
		}
		msg := d.Message
		if d.Location != "" {
			msg += " (" + d.Location + ")"
		}
		fmt.Fprintf(w, "  %4s  %-5s  %s  %s\n", line, d.Severity, msg, d.RuleID)
	}
	if !first {
		fmt.Fprintln(w)
	}

	for _, id := range sortedKeys(res.RuleErrors) {
		fmt.Fprintf(w, "rule %s failed to run: %v\n", id, res.RuleErrors[id])
	}
	if len(res.NotImplemented) > 0 {
		fmt.Fprintf(w, "%d enabled rules are not implemented yet and were skipped: %s\n",
			len(res.NotImplemented), strings.Join(res.NotImplemented, ", "))
	}
	if len(res.RuleErrors) > 0 || len(res.NotImplemented) > 0 {
		fmt.Fprintln(w)
	}

	errs, warns := res.ErrorCount(), res.WarningCount()
	if errs+warns == 0 {
		fmt.Fprintf(w, "%d pages checked, no problems found\n", res.PageCount)
		return nil
	}
	fmt.Fprintf(w, "%d pages checked, %d problems (%d errors, %d warnings)\n",
		res.PageCount, errs+warns, errs, warns)
	return nil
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
