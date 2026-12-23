package accessibility

import (
	"context"

	"github.com/lukewhrit/weblinter/internal/lint"
)

func init() { lint.Register(buttonName{}) }

// buttonName implements accessibility/button-name: Buttons must have an accessible name.
//
// What to check: Flag <button>, elements with role=button, and <input
// type=button> with no accessible name: no text content (ignoring aria-hidden
// descendants), aria-label, aria-labelledby resolving to text, title, or
// value. <input type=submit> and type=reset have default names and pass.
//
// TODO: implement Check, fill in the test cases and
// docs/rules/accessibility/button-name.md, then set Implemented to true.
// performance/page_weight.go is a complete example.
type buttonName struct{}

func (buttonName) Meta() lint.Meta {
	return lint.Meta{
		ID:              "accessibility/button-name",
		Category:        lint.CategoryAccessibility,
		Description:     "Buttons must have an accessible name",
		DocsURL:         lint.DocsURL("accessibility/button-name"),
		DefaultSeverity: lint.SeverityError,
		Requires:        lint.RequiresStatic,
		Implemented:     false,
	}
}

func (buttonName) Check(_ context.Context, _ *lint.PageContext) error {
	// rc.Page.Doc is the parsed HTML (golang.org/x/net/html) and
	// rc.Page.Assets its resolved stylesheets, scripts and images. Report with
	// rc.Report(lint.Diagnostic{Message: "...", Location: "..."}).
	return lint.ErrNotImplemented
}
