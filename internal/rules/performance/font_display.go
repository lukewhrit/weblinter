package performance

import (
	"context"

	"github.com/lukewhrit/weblinter/internal/lint"
)

func init() { lint.Register(fontDisplay{}) }

// fontDisplay implements performance/font-display: Web fonts should set font-display.
//
// What to check: Parse @font-face blocks in local stylesheets and inline
// <style> elements; flag any without a font-display descriptor or with
// font-display: block or auto, which hide text while the font loads. Report
// each stylesheet once.
//
// TODO: implement CheckSite, fill in the test cases and
// docs/rules/performance/font-display.md, then set Implemented to true.
// performance/page_weight.go is a complete example.
type fontDisplay struct{}

func (fontDisplay) Meta() lint.Meta {
	return lint.Meta{
		ID:              "performance/font-display",
		Category:        lint.CategoryPerformance,
		Description:     "Web fonts should set font-display",
		DocsURL:         lint.DocsURL("performance/font-display"),
		DefaultSeverity: lint.SeverityWarn,
		Requires:        lint.RequiresStatic,
		Implemented:     false,
	}
}

func (fontDisplay) CheckSite(_ context.Context, _ *lint.SiteContext) error {
	// rc.Site.Pages holds every parsed page; read other files (CSS, robots.txt)
	// with fs.ReadFile(rc.Site.FS, path). Report with
	// rc.Report(lint.Diagnostic{File: path, Message: "..."}).
	return lint.ErrNotImplemented
}
