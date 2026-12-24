package accessibility

import (
	"context"
	"strings"

	"golang.org/x/net/html"

	"github.com/lukewhrit/weblinter/internal/dom"
	"github.com/lukewhrit/weblinter/internal/lint"
)

func init() { lint.Register(buttonName{}) }

// buttonName implements accessibility/button-name: Buttons must have an accessible name.
//
// <button>, role=button and <input type=button> need a name from their
// content, aria-label, aria-labelledby or title; an input's value also
// counts. Submit and reset inputs have default names and pass. Hidden
// buttons are skipped.
type buttonName struct{}

func (buttonName) Meta() lint.Meta {
	return lint.Meta{
		ID:              "accessibility/button-name",
		Category:        lint.CategoryAccessibility,
		Description:     "Buttons must have an accessible name",
		DocsURL:         lint.DocsURL("accessibility/button-name"),
		DefaultSeverity: lint.SeverityError,
		Requires:        lint.RequiresStatic,
		Implemented:     true,
	}
}

func (buttonName) Check(_ context.Context, rc *lint.PageContext) error {
	ids := dom.IndexIDs(rc.Page.Doc)
	dom.Walk(rc.Page.Doc, func(n *html.Node) bool {
		if dom.IsHidden(n) {
			return false
		}
		var name string
		switch {
		case dom.IsElement(n, "input"):
			switch strings.ToLower(dom.AttrVal(n, "type")) {
			case "submit", "reset":
				return true
			case "button":
				name = dom.AttrVal(n, "value")
			default:
				if !dom.HasToken(n, "role", "button") {
					return true
				}
			}
			if name == "" {
				name = labelAttrs(n, ids)
			}
		case dom.IsElement(n, "button"), n.Type == html.ElementNode && dom.HasToken(n, "role", "button"):
			name = dom.AccessibleName(n, ids)
		default:
			return true
		}
		if name == "" {
			rc.Report(lint.Diagnostic{
				Message:  `button has no accessible name; screen readers announce it as just "button"`,
				Location: dom.Describe(n),
			})
		}
		return true
	})
	return nil
}
