package accessibility

import (
	"context"

	"golang.org/x/net/html"

	"github.com/lukewhrit/weblinter/internal/dom"
	"github.com/lukewhrit/weblinter/internal/lint"
)

func init() { lint.Register(linkName{}) }

// linkName implements accessibility/link-name: Links must have an accessible name.
//
// An <a href> needs a name from its text content (hidden descendants
// ignored), the alt text of an image inside it, an SVG <title>, aria-label,
// aria-labelledby or title. Hidden links are skipped.
type linkName struct{}

func (linkName) Meta() lint.Meta {
	return lint.Meta{
		ID:              "accessibility/link-name",
		Category:        lint.CategoryAccessibility,
		Description:     "Links must have an accessible name",
		DocsURL:         lint.DocsURL("accessibility/link-name"),
		DefaultSeverity: lint.SeverityError,
		Requires:        lint.RequiresStatic,
		Implemented:     true,
	}
}

func (linkName) Check(_ context.Context, rc *lint.PageContext) error {
	ids := dom.IndexIDs(rc.Page.Doc)
	dom.Walk(rc.Page.Doc, func(n *html.Node) bool {
		if dom.IsHidden(n) {
			return false
		}
		if dom.IsElement(n, "a") && dom.Has(n, "href") && dom.AccessibleName(n, ids) == "" {
			rc.Report(lint.Diagnostic{
				Message:  `link has no accessible name; screen readers announce it as just "link"`,
				Location: dom.Describe(n),
			})
		}
		return true
	})
	return nil
}
