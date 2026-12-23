package accessibility

import (
	"context"

	"github.com/lukewhrit/weblinter/internal/lint"
)

func init() { lint.Register(headingOrder{}) }

// headingOrder implements accessibility/heading-order: Heading levels should only increase by one.
//
// What to check: Walk h1 to h6 elements in document order and flag a heading
// more than one level deeper than the previous heading (an h2 followed by an
// h4). Going back up (h4 to h2) is fine.
//
// TODO: implement Check, fill in the test cases and
// docs/rules/accessibility/heading-order.md, then set Implemented to true.
// performance/page_weight.go is a complete example.
type headingOrder struct{}

func (headingOrder) Meta() lint.Meta {
	return lint.Meta{
		ID:              "accessibility/heading-order",
		Category:        lint.CategoryAccessibility,
		Description:     "Heading levels should only increase by one",
		DocsURL:         lint.DocsURL("accessibility/heading-order"),
		DefaultSeverity: lint.SeverityWarn,
		Requires:        lint.RequiresStatic,
		Implemented:     false,
	}
}

func (headingOrder) Check(_ context.Context, _ *lint.PageContext) error {
	// rc.Page.Doc is the parsed HTML (golang.org/x/net/html) and
	// rc.Page.Assets its resolved stylesheets, scripts and images. Report with
	// rc.Report(lint.Diagnostic{Message: "...", Location: "..."}).
	return lint.ErrNotImplemented
}
