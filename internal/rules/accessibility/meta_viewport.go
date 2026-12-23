package accessibility

import (
	"context"

	"github.com/lukewhrit/weblinter/internal/lint"
)

func init() { lint.Register(metaViewport{}) }

// metaViewport implements accessibility/meta-viewport: The viewport must not disable zooming.
//
// What to check: Parse <meta name=viewport content=...> and flag
// user-scalable=no (or 0) and maximum-scale below 5, which stop people with
// low vision from zooming.
//
// TODO: implement Check, fill in the test cases and
// docs/rules/accessibility/meta-viewport.md, then set Implemented to true.
// performance/page_weight.go is a complete example.
type metaViewport struct{}

func (metaViewport) Meta() lint.Meta {
	return lint.Meta{
		ID:              "accessibility/meta-viewport",
		Category:        lint.CategoryAccessibility,
		Description:     "The viewport must not disable zooming",
		DocsURL:         lint.DocsURL("accessibility/meta-viewport"),
		DefaultSeverity: lint.SeverityError,
		Requires:        lint.RequiresStatic,
		Implemented:     false,
	}
}

func (metaViewport) Check(_ context.Context, _ *lint.PageContext) error {
	// rc.Page.Doc is the parsed HTML (golang.org/x/net/html) and
	// rc.Page.Assets its resolved stylesheets, scripts and images. Report with
	// rc.Report(lint.Diagnostic{Message: "...", Location: "..."}).
	return lint.ErrNotImplemented
}
