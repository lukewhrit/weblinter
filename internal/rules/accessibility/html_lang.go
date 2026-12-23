package accessibility

import (
	"context"
	"fmt"

	"golang.org/x/text/language"

	"github.com/lukewhrit/weblinter/internal/dom"
	"github.com/lukewhrit/weblinter/internal/lint"
)

func init() { lint.Register(htmlLang{}) }

// htmlLang implements accessibility/html-lang: The <html> element must have a valid lang attribute.
//
// Flags a missing or empty lang attribute on <html>, and values that are not
// valid BCP 47 language tags.
type htmlLang struct{}

func (htmlLang) Meta() lint.Meta {
	return lint.Meta{
		ID:              "accessibility/html-lang",
		Category:        lint.CategoryAccessibility,
		Description:     "The <html> element must have a valid lang attribute",
		DocsURL:         lint.DocsURL("accessibility/html-lang"),
		DefaultSeverity: lint.SeverityError,
		Requires:        lint.RequiresStatic,
		Implemented:     true,
	}
}

func (htmlLang) Check(_ context.Context, rc *lint.PageContext) error {
	root := dom.First(rc.Page.Doc, "html")
	if root == nil {
		return nil // the parser always creates one
	}
	lang := dom.AttrVal(root, "lang")
	switch {
	case !dom.Has(root, "lang"):
		rc.Report(lint.Diagnostic{Message: `<html> has no lang attribute, e.g. lang="en"`})
	case lang == "":
		rc.Report(lint.Diagnostic{Message: "<html> has an empty lang attribute"})
	default:
		if _, err := language.Parse(lang); err != nil {
			rc.Report(lint.Diagnostic{
				Message:  fmt.Sprintf("<html lang=%q> is not a valid BCP 47 language tag", lang),
				Location: lang,
			})
		}
	}
	return nil
}
