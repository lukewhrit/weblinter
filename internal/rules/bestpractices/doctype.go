package bestpractices

import (
	"context"
	"strings"

	"golang.org/x/net/html"

	"github.com/lukewhrit/weblinter/internal/dom"
	"github.com/lukewhrit/weblinter/internal/lint"
)

func init() { lint.Register(doctype{}) }

// doctype implements best-practices/doctype: Pages must start with <!DOCTYPE html>.
//
// Flags pages whose first node (comments aside) is not a doctype, and
// doctypes other than the HTML5 form: name html with no public identifier,
// and no system identifier except "about:legacy-compat". Anything else puts
// browsers in quirks or limited-quirks mode.
type doctype struct{}

func (doctype) Meta() lint.Meta {
	return lint.Meta{
		ID:              "best-practices/doctype",
		Category:        lint.CategoryBestPractices,
		Description:     "Pages must start with <!DOCTYPE html>",
		DocsURL:         lint.DocsURL("best-practices/doctype"),
		DefaultSeverity: lint.SeverityError,
		Requires:        lint.RequiresStatic,
		Implemented:     true,
	}
}

func (doctype) Check(_ context.Context, rc *lint.PageContext) error {
	first := rc.Page.Doc.FirstChild
	for first != nil && first.Type == html.CommentNode {
		first = first.NextSibling
	}
	if first == nil || first.Type != html.DoctypeNode {
		rc.Report(lint.Diagnostic{Message: "page does not start with <!DOCTYPE html>; browsers render it in quirks mode"})
		return nil
	}

	public, hasPublic := dom.Attr(first, "public")
	system, hasSystem := dom.Attr(first, "system")
	if !strings.EqualFold(first.Data, "html") || (hasPublic && public != "") ||
		(hasSystem && system != "" && system != "about:legacy-compat") {
		rc.Report(lint.Diagnostic{
			Message:  "doctype is not the HTML5 form <!DOCTYPE html>; legacy doctypes can trigger quirks mode",
			Location: renderDoctype(first),
		})
	}
	return nil
}

func renderDoctype(n *html.Node) string {
	var b strings.Builder
	html.Render(&b, n) //nolint:errcheck // writing to a strings.Builder cannot fail
	return b.String()
}
