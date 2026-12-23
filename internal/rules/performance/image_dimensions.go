package performance

import (
	"context"

	"github.com/lukewhrit/weblinter/internal/lint"
)

func init() { lint.Register(imageDimensions{}) }

// imageDimensions implements performance/image-dimensions: Images should have explicit width and height.
//
// What to check: Flag <img> elements missing a width or height attribute,
// unless an inline style sets both width and height or an aspect-ratio.
// Explicit dimensions let the browser reserve space and avoid layout shift
// (CLS).
//
// Known limitations: Sizes set in external stylesheets are not seen, so
// images sized purely by CSS are reported.
//
// TODO: implement Check, fill in the test cases and
// docs/rules/performance/image-dimensions.md, then set Implemented to true.
// performance/page_weight.go is a complete example.
type imageDimensions struct{}

func (imageDimensions) Meta() lint.Meta {
	return lint.Meta{
		ID:              "performance/image-dimensions",
		Category:        lint.CategoryPerformance,
		Description:     "Images should have explicit width and height",
		DocsURL:         lint.DocsURL("performance/image-dimensions"),
		DefaultSeverity: lint.SeverityWarn,
		Requires:        lint.RequiresStatic,
		Implemented:     false,
	}
}

func (imageDimensions) Check(_ context.Context, _ *lint.PageContext) error {
	// rc.Page.Doc is the parsed HTML (golang.org/x/net/html) and
	// rc.Page.Assets its resolved stylesheets, scripts and images. Report with
	// rc.Report(lint.Diagnostic{Message: "...", Location: "..."}).
	return lint.ErrNotImplemented
}
