package performance

import (
	"context"

	"github.com/lukewhrit/weblinter/internal/lint"
)

func init() { lint.Register(unminifiedCSS{}) }

// unminifiedCSS implements performance/unminified-css: CSS should be minified.
//
// What to check: For each local stylesheet and inline <style> block, estimate
// the saving from minification (remove comments and collapsible whitespace,
// e.g. with github.com/tdewolff/minify) and report when it exceeds both
// minBytes and minPercent. Report shared stylesheets once, not once per page.
//
// Options: minBytes (number, default 2048) and minPercent (number, default
// 10): both must be exceeded.
//
// TODO: implement CheckSite, fill in the test cases and
// docs/rules/performance/unminified-css.md, then set Implemented to true.
// performance/page_weight.go is a complete example.
type unminifiedCSS struct{}

func (unminifiedCSS) Meta() lint.Meta {
	return lint.Meta{
		ID:              "performance/unminified-css",
		Category:        lint.CategoryPerformance,
		Description:     "CSS should be minified",
		DocsURL:         lint.DocsURL("performance/unminified-css"),
		DefaultSeverity: lint.SeverityWarn,
		Requires:        lint.RequiresStatic,
		Implemented:     false,
	}
}

func (unminifiedCSS) CheckSite(_ context.Context, _ *lint.SiteContext) error {
	// rc.Site.Pages holds every parsed page; read other files (CSS, robots.txt)
	// with fs.ReadFile(rc.Site.FS, path). Report with
	// rc.Report(lint.Diagnostic{File: path, Message: "..."}).
	return lint.ErrNotImplemented
}
