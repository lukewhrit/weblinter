package accessibility

import (
	"context"

	"github.com/lukewhrit/weblinter/internal/lint"
)

func init() { lint.Register(formLabel{}) }

// formLabel implements accessibility/form-label: Form controls must have labels.
//
// What to check: Flag <input> (except types hidden, submit, reset, button and
// image), <select> and <textarea> elements that have none of: a <label for>
// matching their id, a wrapping <label>, aria-label, aria-labelledby, or
// title. A placeholder alone does not count as a label.
//
// TODO: implement Check, fill in the test cases and
// docs/rules/accessibility/form-label.md, then set Implemented to true.
// performance/page_weight.go is a complete example.
type formLabel struct{}

func (formLabel) Meta() lint.Meta {
	return lint.Meta{
		ID:              "accessibility/form-label",
		Category:        lint.CategoryAccessibility,
		Description:     "Form controls must have labels",
		DocsURL:         lint.DocsURL("accessibility/form-label"),
		DefaultSeverity: lint.SeverityError,
		Requires:        lint.RequiresStatic,
		Implemented:     false,
	}
}

func (formLabel) Check(_ context.Context, _ *lint.PageContext) error {
	// rc.Page.Doc is the parsed HTML (golang.org/x/net/html) and
	// rc.Page.Assets its resolved stylesheets, scripts and images. Report with
	// rc.Report(lint.Diagnostic{Message: "...", Location: "..."}).
	return lint.ErrNotImplemented
}
