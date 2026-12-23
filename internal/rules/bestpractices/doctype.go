package bestpractices

import (
	"context"

	"github.com/lukewhrit/weblinter/internal/lint"
)

func init() { lint.Register(doctype{}) }

// doctype implements best-practices/doctype: Pages must start with <!DOCTYPE html>.
//
// What to check: Flag pages whose first node (ignoring comments and
// whitespace) is not a doctype, or whose doctype is not the HTML5 form (name
// html, no public or system identifier). Anything else puts browsers in
// quirks mode.
//
// TODO: implement Check, fill in the test cases and
// docs/rules/best-practices/doctype.md, then set Implemented to true.
// performance/page_weight.go is a complete example.
type doctype struct{}

func (doctype) Meta() lint.Meta {
	return lint.Meta{
		ID:              "best-practices/doctype",
		Category:        lint.CategoryBestPractices,
		Description:     "Pages must start with <!DOCTYPE html>",
		DocsURL:         lint.DocsURL("best-practices/doctype"),
		DefaultSeverity: lint.SeverityError,
		Requires:        lint.RequiresStatic,
		Implemented:     false,
	}
}

func (doctype) Check(_ context.Context, _ *lint.PageContext) error {
	// rc.Page.Doc is the parsed HTML (golang.org/x/net/html) and
	// rc.Page.Assets its resolved stylesheets, scripts and images. Report with
	// rc.Report(lint.Diagnostic{Message: "...", Location: "..."}).
	return lint.ErrNotImplemented
}
