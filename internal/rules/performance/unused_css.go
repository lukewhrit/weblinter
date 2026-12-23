package performance

import (
	"context"

	"github.com/lukewhrit/weblinter/internal/lint"
)

func init() { lint.Register(unusedCSS{}) }

// unusedCSS implements performance/unused-css: Stylesheets should not ship rules that match no elements.
//
// What to check: Parse every local stylesheet referenced by any page
// (site.KindStylesheet assets, read via rc.Site.FS) and match each selector
// against every page's DOM, e.g. with github.com/andybalholm/cascadia. Strip
// pseudo-classes and pseudo-elements (:hover, ::before) before matching.
// Report each stylesheet whose unused fraction exceeds the threshold, with
// the estimated unused bytes.
//
// Options: ignore (list of strings): selectors or class-name patterns to
// treat as used, for classes added by JavaScript. threshold (number, default
// 0.5): minimum unused fraction before reporting.
//
// Known limitations: Classes added only at runtime by JavaScript look unused.
// Rules inside @media and @supports are matched as if the condition applies.
//
// TODO: implement CheckSite, fill in the test cases and
// docs/rules/performance/unused-css.md, then set Implemented to true.
// performance/page_weight.go is a complete example.
type unusedCSS struct{}

func (unusedCSS) Meta() lint.Meta {
	return lint.Meta{
		ID:              "performance/unused-css",
		Category:        lint.CategoryPerformance,
		Description:     "Stylesheets should not ship rules that match no elements",
		DocsURL:         lint.DocsURL("performance/unused-css"),
		DefaultSeverity: lint.SeverityWarn,
		Requires:        lint.RequiresStatic,
		Implemented:     false,
	}
}

func (unusedCSS) CheckSite(_ context.Context, _ *lint.SiteContext) error {
	// rc.Site.Pages holds every parsed page; read other files (CSS, robots.txt)
	// with fs.ReadFile(rc.Site.FS, path). Report with
	// rc.Report(lint.Diagnostic{File: path, Message: "..."}).
	return lint.ErrNotImplemented
}
