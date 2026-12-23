package seo

import (
	"context"

	"github.com/lukewhrit/weblinter/internal/lint"
)

func init() { lint.Register(robotsTxt{}) }

// robotsTxt implements seo/robots-txt: robots.txt should be valid.
//
// What to check: If robots.txt exists at the site root, parse it line by line
// and flag unknown directives, Allow or Disallow lines before any User-agent,
// Sitemap URLs that are not absolute, and a blanket 'Disallow: /' for
// 'User-agent: *', which blocks the whole site. A missing robots.txt is only
// reported when require is true.
//
// Options: require (boolean, default false): report a missing robots.txt.
//
// TODO: implement CheckSite, fill in the test cases and
// docs/rules/seo/robots-txt.md, then set Implemented to true.
// performance/page_weight.go is a complete example.
type robotsTxt struct{}

func (robotsTxt) Meta() lint.Meta {
	return lint.Meta{
		ID:              "seo/robots-txt",
		Category:        lint.CategorySEO,
		Description:     "robots.txt should be valid",
		DocsURL:         lint.DocsURL("seo/robots-txt"),
		DefaultSeverity: lint.SeverityWarn,
		Requires:        lint.RequiresStatic,
		Implemented:     false,
	}
}

func (robotsTxt) CheckSite(_ context.Context, _ *lint.SiteContext) error {
	// rc.Site.Pages holds every parsed page; read other files (CSS, robots.txt)
	// with fs.ReadFile(rc.Site.FS, path). Report with
	// rc.Report(lint.Diagnostic{File: path, Message: "..."}).
	return lint.ErrNotImplemented
}
