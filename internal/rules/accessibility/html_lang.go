package accessibility

import (
	"context"

	"github.com/lukewhrit/weblinter/internal/lint"
)

func init() { lint.Register(htmlLang{}) }

// htmlLang implements accessibility/html-lang: The <html> element must have a valid lang attribute.
//
// What to check: Flag a missing or empty lang attribute on <html>, and values
// that are not well-formed BCP 47 language tags
// (golang.org/x/text/language.Parse can validate them).
//
// TODO: implement Check, fill in the test cases and
// docs/rules/accessibility/html-lang.md, then set Implemented to true.
// performance/page_weight.go is a complete example.
type htmlLang struct{}

func (htmlLang) Meta() lint.Meta {
	return lint.Meta{
		ID:              "accessibility/html-lang",
		Category:        lint.CategoryAccessibility,
		Description:     "The <html> element must have a valid lang attribute",
		DocsURL:         lint.DocsURL("accessibility/html-lang"),
		DefaultSeverity: lint.SeverityError,
		Requires:        lint.RequiresStatic,
		Implemented:     false,
	}
}

func (htmlLang) Check(_ context.Context, _ *lint.PageContext) error {
	// rc.Page.Doc is the parsed HTML (golang.org/x/net/html) and
	// rc.Page.Assets its resolved stylesheets, scripts and images. Report with
	// rc.Report(lint.Diagnostic{Message: "...", Location: "..."}).
	return lint.ErrNotImplemented
}
