package seo

import (
	"context"

	"github.com/lukewhrit/weblinter/internal/lint"
)

func init() { lint.Register(crawlableLinks{}) }

// crawlableLinks implements seo/crawlable-links: Links should be crawlable.
//
// What to check: Flag <a> elements whose href is a javascript: URL, href="#"
// used with an onclick handler, or no href at all with an onclick handler.
// Search engines only follow links with a resolvable href.
//
// TODO: implement Check, fill in the test cases and
// docs/rules/seo/crawlable-links.md, then set Implemented to true.
// performance/page_weight.go is a complete example.
type crawlableLinks struct{}

func (crawlableLinks) Meta() lint.Meta {
	return lint.Meta{
		ID:              "seo/crawlable-links",
		Category:        lint.CategorySEO,
		Description:     "Links should be crawlable",
		DocsURL:         lint.DocsURL("seo/crawlable-links"),
		DefaultSeverity: lint.SeverityWarn,
		Requires:        lint.RequiresStatic,
		Implemented:     false,
	}
}

func (crawlableLinks) Check(_ context.Context, _ *lint.PageContext) error {
	// rc.Page.Doc is the parsed HTML (golang.org/x/net/html) and
	// rc.Page.Assets its resolved stylesheets, scripts and images. Report with
	// rc.Report(lint.Diagnostic{Message: "...", Location: "..."}).
	return lint.ErrNotImplemented
}
