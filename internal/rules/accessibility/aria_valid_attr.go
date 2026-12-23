package accessibility

import (
	"context"

	"github.com/lukewhrit/weblinter/internal/lint"
)

func init() { lint.Register(ariaValidAttr{}) }

// ariaValidAttr implements accessibility/aria-valid-attr: ARIA attributes must be valid.
//
// What to check: Flag aria-* attributes whose name is not defined in WAI-ARIA
// 1.2, and values that are invalid for the attribute's type (e.g.
// aria-hidden="yes"). Keep the attribute table in a shared file in this
// package so aria-valid-role can reuse it.
//
// TODO: implement Check, fill in the test cases and
// docs/rules/accessibility/aria-valid-attr.md, then set Implemented to true.
// performance/page_weight.go is a complete example.
type ariaValidAttr struct{}

func (ariaValidAttr) Meta() lint.Meta {
	return lint.Meta{
		ID:              "accessibility/aria-valid-attr",
		Category:        lint.CategoryAccessibility,
		Description:     "ARIA attributes must be valid",
		DocsURL:         lint.DocsURL("accessibility/aria-valid-attr"),
		DefaultSeverity: lint.SeverityError,
		Requires:        lint.RequiresStatic,
		Implemented:     false,
	}
}

func (ariaValidAttr) Check(_ context.Context, _ *lint.PageContext) error {
	// rc.Page.Doc is the parsed HTML (golang.org/x/net/html) and
	// rc.Page.Assets its resolved stylesheets, scripts and images. Report with
	// rc.Report(lint.Diagnostic{Message: "...", Location: "..."}).
	return lint.ErrNotImplemented
}
