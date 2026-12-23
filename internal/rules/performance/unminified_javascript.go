package performance

import (
	"context"

	"github.com/lukewhrit/weblinter/internal/lint"
)

func init() { lint.Register(unminifiedJavascript{}) }

// unminifiedJavascript implements performance/unminified-javascript: JavaScript should be minified.
//
// What to check: For each local script and inline <script> block, estimate
// the saving from minification and report when it exceeds both minBytes and
// minPercent. Skip files that look already minified (very long lines,
// *.min.js). Report shared scripts once, not once per page.
//
// Options: minBytes (number, default 2048) and minPercent (number, default
// 10): both must be exceeded.
//
// TODO: implement CheckSite, fill in the test cases and
// docs/rules/performance/unminified-javascript.md, then set Implemented to true.
// performance/page_weight.go is a complete example.
type unminifiedJavascript struct{}

func (unminifiedJavascript) Meta() lint.Meta {
	return lint.Meta{
		ID:              "performance/unminified-javascript",
		Category:        lint.CategoryPerformance,
		Description:     "JavaScript should be minified",
		DocsURL:         lint.DocsURL("performance/unminified-javascript"),
		DefaultSeverity: lint.SeverityWarn,
		Requires:        lint.RequiresStatic,
		Implemented:     false,
	}
}

func (unminifiedJavascript) CheckSite(_ context.Context, _ *lint.SiteContext) error {
	// rc.Site.Pages holds every parsed page; read other files (CSS, robots.txt)
	// with fs.ReadFile(rc.Site.FS, path). Report with
	// rc.Report(lint.Diagnostic{File: path, Message: "..."}).
	return lint.ErrNotImplemented
}
