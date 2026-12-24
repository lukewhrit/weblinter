package accessibility

import (
	"context"
	"strings"

	"golang.org/x/net/html"

	"github.com/lukewhrit/weblinter/internal/dom"
	"github.com/lukewhrit/weblinter/internal/lint"
)

func init() { lint.Register(imageAlt{}) }

// imageAlt implements accessibility/image-alt: Images must have alternative text.
//
// An <img> passes with any alt attribute (alt="" marks it decorative), with
// role=presentation or role=none, or with a name from aria-label,
// aria-labelledby or title. Image buttons (<input type=image>) and image map
// areas (<area href>) are controls, so they need a non-empty name. Elements
// hidden with aria-hidden or the hidden attribute are skipped.
type imageAlt struct{}

func (imageAlt) Meta() lint.Meta {
	return lint.Meta{
		ID:              "accessibility/image-alt",
		Category:        lint.CategoryAccessibility,
		Description:     "Images must have alternative text",
		DocsURL:         lint.DocsURL("accessibility/image-alt"),
		DefaultSeverity: lint.SeverityError,
		Requires:        lint.RequiresStatic,
		Implemented:     true,
	}
}

func (imageAlt) Check(_ context.Context, rc *lint.PageContext) error {
	ids := dom.IndexIDs(rc.Page.Doc)
	dom.Walk(rc.Page.Doc, func(n *html.Node) bool {
		if dom.IsHidden(n) {
			return false
		}
		var msg string
		switch {
		case dom.IsElement(n, "img"):
			if dom.Has(n, "alt") || dom.HasToken(n, "role", "presentation") || dom.HasToken(n, "role", "none") {
				return true
			}
			msg = `image has no alt attribute; use alt="" if it is decorative`
		case dom.IsElement(n, "input") && strings.EqualFold(dom.AttrVal(n, "type"), "image"):
			msg = "image button has no alternative text"
		case dom.IsElement(n, "area") && dom.Has(n, "href"):
			msg = "image map area has no alternative text"
		default:
			return true
		}
		if dom.AttrVal(n, "alt") != "" || labelAttrs(n, ids) != "" {
			return true
		}
		rc.Report(lint.Diagnostic{Message: msg, Location: dom.Describe(n)})
		return true
	})
	return nil
}

// labelAttrs is the name an element gets from aria-labelledby, aria-label or
// title, ignoring its content.
func labelAttrs(n *html.Node, ids dom.IDs) string {
	if t := dom.LabelledBy(n, ids); t != "" {
		return t
	}
	if t := dom.Collapse(dom.AttrVal(n, "aria-label")); t != "" {
		return t
	}
	return dom.Collapse(dom.AttrVal(n, "title"))
}
