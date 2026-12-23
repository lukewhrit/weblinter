package seo

import (
	"context"

	"github.com/lukewhrit/weblinter/internal/lint"
)

func init() { lint.Register(linkText{}) }

// linkText implements seo/link-text: Links should have descriptive text.
//
// What to check: Flag <a href> elements whose text, trimmed and lowercased,
// is a generic phrase such as 'click here', 'here', 'read more', 'more',
// 'learn more' or 'link'. A descriptive aria-label overrides the text.
//
// Options: extra (list of strings): additional phrases to flag.
//
// TODO: implement Check, fill in the test cases and
// docs/rules/seo/link-text.md, then set Implemented to true.
// performance/page_weight.go is a complete example.
type linkText struct{}

func (linkText) Meta() lint.Meta {
	return lint.Meta{
		ID:              "seo/link-text",
		Category:        lint.CategorySEO,
		Description:     "Links should have descriptive text",
		DocsURL:         lint.DocsURL("seo/link-text"),
		DefaultSeverity: lint.SeverityWarn,
		Requires:        lint.RequiresStatic,
		Implemented:     false,
	}
}

func (linkText) Check(_ context.Context, _ *lint.PageContext) error {
	// rc.Page.Doc is the parsed HTML (golang.org/x/net/html) and
	// rc.Page.Assets its resolved stylesheets, scripts and images. Report with
	// rc.Report(lint.Diagnostic{Message: "...", Location: "..."}).
	return lint.ErrNotImplemented
}
