package performance

import (
	"context"

	"github.com/lukewhrit/weblinter/internal/lint"
)

func init() { lint.Register(renderBlockingResources{}) }

// renderBlockingResources implements performance/render-blocking-resources: Scripts and stylesheets in <head> should not block first paint.
//
// What to check: Flag <script src> in <head> without async, defer or
// type=module, and <link rel=stylesheet> in <head> whose media attribute
// matches all screens (absent, all or screen). Use the asset path as
// Location.
//
// TODO: implement Check, fill in the test cases and
// docs/rules/performance/render-blocking-resources.md, then set Implemented to true.
// performance/page_weight.go is a complete example.
type renderBlockingResources struct{}

func (renderBlockingResources) Meta() lint.Meta {
	return lint.Meta{
		ID:              "performance/render-blocking-resources",
		Category:        lint.CategoryPerformance,
		Description:     "Scripts and stylesheets in <head> should not block first paint",
		DocsURL:         lint.DocsURL("performance/render-blocking-resources"),
		DefaultSeverity: lint.SeverityWarn,
		Requires:        lint.RequiresStatic,
		Implemented:     false,
	}
}

func (renderBlockingResources) Check(_ context.Context, _ *lint.PageContext) error {
	// rc.Page.Doc is the parsed HTML (golang.org/x/net/html) and
	// rc.Page.Assets its resolved stylesheets, scripts and images. Report with
	// rc.Report(lint.Diagnostic{Message: "...", Location: "..."}).
	return lint.ErrNotImplemented
}
