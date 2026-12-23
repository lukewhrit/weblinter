package performance

import (
	"context"

	"github.com/lukewhrit/weblinter/internal/lint"
)

func init() { lint.Register(domSize{}) }

// domSize implements performance/dom-size: Pages should not have an excessive DOM size.
//
// What to check: Count element nodes, the maximum nesting depth and the most
// children of any single element in rc.Page.Doc; report each figure that
// exceeds its limit. Lighthouse warns above 800 elements and fails above
// 1,400.
//
// Options: maxElements (number, default 1400), maxDepth (number, default 32),
// maxChildren (number, default 60).
//
// Known limitations: Elements added by JavaScript are not counted.
//
// TODO: implement Check, fill in the test cases and
// docs/rules/performance/dom-size.md, then set Implemented to true.
// performance/page_weight.go is a complete example.
type domSize struct{}

func (domSize) Meta() lint.Meta {
	return lint.Meta{
		ID:              "performance/dom-size",
		Category:        lint.CategoryPerformance,
		Description:     "Pages should not have an excessive DOM size",
		DocsURL:         lint.DocsURL("performance/dom-size"),
		DefaultSeverity: lint.SeverityWarn,
		Requires:        lint.RequiresStatic,
		Implemented:     false,
	}
}

func (domSize) Check(_ context.Context, _ *lint.PageContext) error {
	// rc.Page.Doc is the parsed HTML (golang.org/x/net/html) and
	// rc.Page.Assets its resolved stylesheets, scripts and images. Report with
	// rc.Report(lint.Diagnostic{Message: "...", Location: "..."}).
	return lint.ErrNotImplemented
}
