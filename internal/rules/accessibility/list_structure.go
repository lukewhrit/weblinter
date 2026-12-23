package accessibility

import (
	"context"

	"github.com/lukewhrit/weblinter/internal/lint"
)

func init() { lint.Register(listStructure{}) }

// listStructure implements accessibility/list-structure: Lists must be structured correctly.
//
// What to check: Flag <ul> and <ol> elements with direct children other than
// <li>, <script> or <template> (whitespace text is fine); <li> elements whose
// parent is not <ul>, <ol> or <menu>; and <dl> elements with children other
// than <dt>, <dd>, <div>, <script> or <template>.
//
// TODO: implement Check, fill in the test cases and
// docs/rules/accessibility/list-structure.md, then set Implemented to true.
// performance/page_weight.go is a complete example.
type listStructure struct{}

func (listStructure) Meta() lint.Meta {
	return lint.Meta{
		ID:              "accessibility/list-structure",
		Category:        lint.CategoryAccessibility,
		Description:     "Lists must be structured correctly",
		DocsURL:         lint.DocsURL("accessibility/list-structure"),
		DefaultSeverity: lint.SeverityError,
		Requires:        lint.RequiresStatic,
		Implemented:     false,
	}
}

func (listStructure) Check(_ context.Context, _ *lint.PageContext) error {
	// rc.Page.Doc is the parsed HTML (golang.org/x/net/html) and
	// rc.Page.Assets its resolved stylesheets, scripts and images. Report with
	// rc.Report(lint.Diagnostic{Message: "...", Location: "..."}).
	return lint.ErrNotImplemented
}
