package accessibility

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"golang.org/x/net/html"

	"github.com/lukewhrit/weblinter/internal/dom"
	"github.com/lukewhrit/weblinter/internal/lint"
)

func init() { lint.Register(duplicateID{}) }

// duplicateID implements accessibility/duplicate-id: id attributes must be unique on a page.
//
// Reports each id value used by more than one element, once, with the count.
// The message says when the id is referenced by aria-labelledby,
// aria-describedby, aria-controls or <label for>, since those references
// become ambiguous.
type duplicateID struct{}

func (duplicateID) Meta() lint.Meta {
	return lint.Meta{
		ID:              "accessibility/duplicate-id",
		Category:        lint.CategoryAccessibility,
		Description:     "id attributes must be unique on a page",
		DocsURL:         lint.DocsURL("accessibility/duplicate-id"),
		DefaultSeverity: lint.SeverityError,
		Requires:        lint.RequiresStatic,
		Implemented:     true,
	}
}

var idRefAttrs = []string{"aria-labelledby", "aria-describedby", "aria-controls"}

func (duplicateID) Check(_ context.Context, rc *lint.PageContext) error {
	var order []string
	counts := map[string]int{}
	refs := map[string][]string{} // id → attributes that reference it
	addRef := func(id, by string) {
		if !slices.Contains(refs[id], by) {
			refs[id] = append(refs[id], by)
		}
	}
	dom.Walk(rc.Page.Doc, func(n *html.Node) bool {
		if n.Type != html.ElementNode {
			return true
		}
		if id, ok := dom.Attr(n, "id"); ok && id != "" {
			if counts[id] == 0 {
				order = append(order, id)
			}
			counts[id]++
		}
		for _, a := range idRefAttrs {
			for ref := range strings.FieldsSeq(dom.AttrVal(n, a)) {
				addRef(ref, a)
			}
		}
		if dom.IsElement(n, "label") {
			if f := dom.AttrVal(n, "for"); f != "" {
				addRef(f, "label for")
			}
		}
		return true
	})

	for _, id := range order {
		if counts[id] < 2 {
			continue
		}
		msg := fmt.Sprintf("id %q is used by %d elements", id, counts[id])
		if r := refs[id]; len(r) > 0 {
			msg += fmt.Sprintf("; it is referenced by %s, which can only point at one of them", strings.Join(r, ", "))
		}
		rc.Report(lint.Diagnostic{Message: msg, Location: "#" + id})
	}
	return nil
}
