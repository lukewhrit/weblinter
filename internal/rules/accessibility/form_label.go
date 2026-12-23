package accessibility

import (
	"context"
	"strings"

	"golang.org/x/net/html"

	"github.com/lukewhrit/weblinter/internal/dom"
	"github.com/lukewhrit/weblinter/internal/lint"
)

func init() { lint.Register(formLabel{}) }

// formLabel implements accessibility/form-label: Form controls must have labels.
//
// <input> (except hidden, submit, reset, button and image), <select> and
// <textarea> need a <label for> matching their id, a wrapping <label>,
// aria-label, aria-labelledby or title. A placeholder alone does not count.
// Hidden controls are skipped.
type formLabel struct{}

func (formLabel) Meta() lint.Meta {
	return lint.Meta{
		ID:              "accessibility/form-label",
		Category:        lint.CategoryAccessibility,
		Description:     "Form controls must have labels",
		DocsURL:         lint.DocsURL("accessibility/form-label"),
		DefaultSeverity: lint.SeverityError,
		Requires:        lint.RequiresStatic,
		Implemented:     true,
	}
}

// unlabeledInputTypes are input types that are not labelled by a <label>:
// they have a value or alt text instead, or are not shown.
var unlabeledInputTypes = map[string]bool{"hidden": true, "submit": true, "reset": true, "button": true, "image": true}

func (formLabel) Check(_ context.Context, rc *lint.PageContext) error {
	ids := dom.IndexIDs(rc.Page.Doc)
	labelFor := map[string]bool{}
	for _, l := range dom.Elements(rc.Page.Doc, "label") {
		if f := dom.AttrVal(l, "for"); f != "" {
			labelFor[f] = true
		}
	}

	dom.Walk(rc.Page.Doc, func(n *html.Node) bool {
		if dom.IsHidden(n) {
			return false
		}
		switch {
		case dom.IsElement(n, "input"):
			if unlabeledInputTypes[strings.ToLower(dom.AttrVal(n, "type"))] {
				return true
			}
		case dom.IsElement(n, "select", "textarea"):
		default:
			return true
		}
		if id, ok := dom.Attr(n, "id"); ok && labelFor[id] {
			return true
		}
		if labelAttrs(n, ids) != "" || insideLabel(n) {
			return true
		}
		msg := "form control has no label"
		if dom.AttrVal(n, "placeholder") != "" {
			msg += "; a placeholder is not a label"
		}
		rc.Report(lint.Diagnostic{Message: msg, Location: dom.Describe(n)})
		return true
	})
	return nil
}

func insideLabel(n *html.Node) bool {
	for p := n.Parent; p != nil; p = p.Parent {
		if dom.IsElement(p, "label") {
			return true
		}
	}
	return false
}
