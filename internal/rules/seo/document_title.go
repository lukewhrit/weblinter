package seo

import (
	"context"

	"github.com/lukewhrit/weblinter/internal/lint"
)

func init() { lint.Register(documentTitle{}) }

// documentTitle implements seo/document-title: Pages must have a non-empty <title>.
//
// What to check: Flag pages with no <title> element, one that is empty after
// trimming whitespace, or more than one.
//
// TODO: implement Check, fill in the test cases and
// docs/rules/seo/document-title.md, then set Implemented to true.
// performance/page_weight.go is a complete example.
type documentTitle struct{}

func (documentTitle) Meta() lint.Meta {
	return lint.Meta{
		ID:              "seo/document-title",
		Category:        lint.CategorySEO,
		Description:     "Pages must have a non-empty <title>",
		DocsURL:         lint.DocsURL("seo/document-title"),
		DefaultSeverity: lint.SeverityError,
		Requires:        lint.RequiresStatic,
		Implemented:     false,
	}
}

func (documentTitle) Check(_ context.Context, _ *lint.PageContext) error {
	// rc.Page.Doc is the parsed HTML (golang.org/x/net/html) and
	// rc.Page.Assets its resolved stylesheets, scripts and images. Report with
	// rc.Report(lint.Diagnostic{Message: "...", Location: "..."}).
	return lint.ErrNotImplemented
}
