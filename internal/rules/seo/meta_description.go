package seo

import (
	"context"

	"github.com/lukewhrit/weblinter/internal/lint"
)

func init() { lint.Register(metaDescription{}) }

// metaDescription implements seo/meta-description: Pages should have a meta description.
//
// What to check: Flag pages with no <meta name=description>, or one whose
// content is empty after trimming.
//
// TODO: implement Check, fill in the test cases and
// docs/rules/seo/meta-description.md, then set Implemented to true.
// performance/page_weight.go is a complete example.
type metaDescription struct{}

func (metaDescription) Meta() lint.Meta {
	return lint.Meta{
		ID:              "seo/meta-description",
		Category:        lint.CategorySEO,
		Description:     "Pages should have a meta description",
		DocsURL:         lint.DocsURL("seo/meta-description"),
		DefaultSeverity: lint.SeverityWarn,
		Requires:        lint.RequiresStatic,
		Implemented:     false,
	}
}

func (metaDescription) Check(_ context.Context, _ *lint.PageContext) error {
	// rc.Page.Doc is the parsed HTML (golang.org/x/net/html) and
	// rc.Page.Assets its resolved stylesheets, scripts and images. Report with
	// rc.Report(lint.Diagnostic{Message: "...", Location: "..."}).
	return lint.ErrNotImplemented
}
