package seo

import (
	"context"

	"github.com/lukewhrit/weblinter/internal/lint"
)

func init() { lint.Register(brokenInternalLinks{}) }

// brokenInternalLinks implements seo/broken-internal-links: Internal links must point to existing pages.
//
// What to check: For every <a href> on every page that is relative or
// root-relative (skip external URLs, mailto:, tel:, javascript: and
// fragment-only links), resolve it against the page and check the target
// exists in rc.Site.FS, trying the path itself, path/index.html and
// path.html. Report on the linking page with the href as Location.
//
// Options: checkFragments (boolean, default false): also check that #fragment
// targets exist as an id on the target page.
//
// TODO: implement CheckSite, fill in the test cases and
// docs/rules/seo/broken-internal-links.md, then set Implemented to true.
// performance/page_weight.go is a complete example.
type brokenInternalLinks struct{}

func (brokenInternalLinks) Meta() lint.Meta {
	return lint.Meta{
		ID:              "seo/broken-internal-links",
		Category:        lint.CategorySEO,
		Description:     "Internal links must point to existing pages",
		DocsURL:         lint.DocsURL("seo/broken-internal-links"),
		DefaultSeverity: lint.SeverityError,
		Requires:        lint.RequiresStatic,
		Implemented:     false,
	}
}

func (brokenInternalLinks) CheckSite(_ context.Context, _ *lint.SiteContext) error {
	// rc.Site.Pages holds every parsed page; read other files (CSS, robots.txt)
	// with fs.ReadFile(rc.Site.FS, path). Report with
	// rc.Report(lint.Diagnostic{File: path, Message: "..."}).
	return lint.ErrNotImplemented
}
