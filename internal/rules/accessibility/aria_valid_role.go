package accessibility

import (
	"context"

	"github.com/lukewhrit/weblinter/internal/lint"
)

func init() { lint.Register(ariaValidRole{}) }

// ariaValidRole implements accessibility/aria-valid-role: ARIA roles must be valid.
//
// What to check: Flag role attributes where none of the space-separated
// tokens is a concrete WAI-ARIA 1.2 role. Abstract roles such as widget or
// landmark are not valid in markup.
//
// TODO: implement Check, fill in the test cases and
// docs/rules/accessibility/aria-valid-role.md, then set Implemented to true.
// performance/page_weight.go is a complete example.
type ariaValidRole struct{}

func (ariaValidRole) Meta() lint.Meta {
	return lint.Meta{
		ID:              "accessibility/aria-valid-role",
		Category:        lint.CategoryAccessibility,
		Description:     "ARIA roles must be valid",
		DocsURL:         lint.DocsURL("accessibility/aria-valid-role"),
		DefaultSeverity: lint.SeverityError,
		Requires:        lint.RequiresStatic,
		Implemented:     false,
	}
}

func (ariaValidRole) Check(_ context.Context, _ *lint.PageContext) error {
	// rc.Page.Doc is the parsed HTML (golang.org/x/net/html) and
	// rc.Page.Assets its resolved stylesheets, scripts and images. Report with
	// rc.Report(lint.Diagnostic{Message: "...", Location: "..."}).
	return lint.ErrNotImplemented
}
