package seo

import (
	"context"

	"github.com/lukewhrit/weblinter/internal/lint"
)

func init() { lint.Register(metaRobotsNoindex{}) }

// metaRobotsNoindex implements seo/meta-robots-noindex: Pages should not block indexing by accident.
//
// What to check: Flag <meta name=robots> or <meta name=googlebot> whose
// content includes noindex or none.
//
// Options: allow (list of strings): page path globs where noindex is
// expected, e.g. "404.html".
//
// TODO: implement Check, fill in the test cases and
// docs/rules/seo/meta-robots-noindex.md, then set Implemented to true.
// performance/page_weight.go is a complete example.
type metaRobotsNoindex struct{}

func (metaRobotsNoindex) Meta() lint.Meta {
	return lint.Meta{
		ID:              "seo/meta-robots-noindex",
		Category:        lint.CategorySEO,
		Description:     "Pages should not block indexing by accident",
		DocsURL:         lint.DocsURL("seo/meta-robots-noindex"),
		DefaultSeverity: lint.SeverityWarn,
		Requires:        lint.RequiresStatic,
		Implemented:     false,
	}
}

func (metaRobotsNoindex) Check(_ context.Context, _ *lint.PageContext) error {
	// rc.Page.Doc is the parsed HTML (golang.org/x/net/html) and
	// rc.Page.Assets its resolved stylesheets, scripts and images. Report with
	// rc.Report(lint.Diagnostic{Message: "...", Location: "..."}).
	return lint.ErrNotImplemented
}
