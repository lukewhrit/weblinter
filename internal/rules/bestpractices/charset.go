package bestpractices

import (
	"context"

	"github.com/lukewhrit/weblinter/internal/lint"
)

func init() { lint.Register(charset{}) }

// charset implements best-practices/charset: Pages must declare their character encoding early.
//
// What to check: Flag pages without <meta charset> (or <meta
// http-equiv=Content-Type> with a charset) in <head>, or where the
// declaration starts after the first 1024 bytes of the file. Mention in the
// message when the charset is not UTF-8.
//
// TODO: implement Check, fill in the test cases and
// docs/rules/best-practices/charset.md, then set Implemented to true.
// performance/page_weight.go is a complete example.
type charset struct{}

func (charset) Meta() lint.Meta {
	return lint.Meta{
		ID:              "best-practices/charset",
		Category:        lint.CategoryBestPractices,
		Description:     "Pages must declare their character encoding early",
		DocsURL:         lint.DocsURL("best-practices/charset"),
		DefaultSeverity: lint.SeverityError,
		Requires:        lint.RequiresStatic,
		Implemented:     false,
	}
}

func (charset) Check(_ context.Context, _ *lint.PageContext) error {
	// rc.Page.Doc is the parsed HTML (golang.org/x/net/html) and
	// rc.Page.Assets its resolved stylesheets, scripts and images. Report with
	// rc.Report(lint.Diagnostic{Message: "...", Location: "..."}).
	return lint.ErrNotImplemented
}
