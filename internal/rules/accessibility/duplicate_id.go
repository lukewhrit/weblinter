package accessibility

import (
	"context"

	"github.com/lukewhrit/weblinter/internal/lint"
)

func init() { lint.Register(duplicateID{}) }

// duplicateID implements accessibility/duplicate-id: id attributes must be unique on a page.
//
// What to check: Flag every id value used by more than one element, once per
// duplicated value with the count. Mention in the message when the id is
// referenced by aria-labelledby, aria-describedby, aria-controls or <label
// for>, since those references then become ambiguous.
//
// TODO: implement Check, fill in the test cases and
// docs/rules/accessibility/duplicate-id.md, then set Implemented to true.
// performance/page_weight.go is a complete example.
type duplicateID struct{}

func (duplicateID) Meta() lint.Meta {
	return lint.Meta{
		ID:              "accessibility/duplicate-id",
		Category:        lint.CategoryAccessibility,
		Description:     "id attributes must be unique on a page",
		DocsURL:         lint.DocsURL("accessibility/duplicate-id"),
		DefaultSeverity: lint.SeverityError,
		Requires:        lint.RequiresStatic,
		Implemented:     false,
	}
}

func (duplicateID) Check(_ context.Context, _ *lint.PageContext) error {
	// rc.Page.Doc is the parsed HTML (golang.org/x/net/html) and
	// rc.Page.Assets its resolved stylesheets, scripts and images. Report with
	// rc.Report(lint.Diagnostic{Message: "...", Location: "..."}).
	return lint.ErrNotImplemented
}
