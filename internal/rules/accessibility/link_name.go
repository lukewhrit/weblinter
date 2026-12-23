package accessibility

import (
	"context"

	"github.com/lukewhrit/weblinter/internal/lint"
)

func init() { lint.Register(linkName{}) }

// linkName implements accessibility/link-name: Links must have an accessible name.
//
// What to check: Flag <a href> elements with no accessible name: no text
// content (ignoring aria-hidden descendants), no alt text on a contained
// image, and no aria-label, aria-labelledby or title.
//
// TODO: implement Check, fill in the test cases and
// docs/rules/accessibility/link-name.md, then set Implemented to true.
// performance/page_weight.go is a complete example.
type linkName struct{}

func (linkName) Meta() lint.Meta {
	return lint.Meta{
		ID:              "accessibility/link-name",
		Category:        lint.CategoryAccessibility,
		Description:     "Links must have an accessible name",
		DocsURL:         lint.DocsURL("accessibility/link-name"),
		DefaultSeverity: lint.SeverityError,
		Requires:        lint.RequiresStatic,
		Implemented:     false,
	}
}

func (linkName) Check(_ context.Context, _ *lint.PageContext) error {
	// rc.Page.Doc is the parsed HTML (golang.org/x/net/html) and
	// rc.Page.Assets its resolved stylesheets, scripts and images. Report with
	// rc.Report(lint.Diagnostic{Message: "...", Location: "..."}).
	return lint.ErrNotImplemented
}
