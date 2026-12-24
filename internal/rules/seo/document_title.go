package seo

import (
	"context"
	"fmt"

	"github.com/lukewhrit/weblinter/internal/dom"
	"github.com/lukewhrit/weblinter/internal/lint"
)

func init() { lint.Register(documentTitle{}) }

// documentTitle implements seo/document-title: Pages must have a non-empty <title>.
//
// Flags pages with no <title> element, an empty one, or more than one. Titles
// inside inline SVG are not document titles and are ignored.
type documentTitle struct{}

func (documentTitle) Meta() lint.Meta {
	return lint.Meta{
		ID:              "seo/document-title",
		Category:        lint.CategorySEO,
		Description:     "Pages must have a non-empty <title>",
		DocsURL:         lint.DocsURL("seo/document-title"),
		DefaultSeverity: lint.SeverityError,
		Requires:        lint.RequiresStatic,
		Implemented:     true,
	}
}

func (documentTitle) Check(_ context.Context, rc *lint.PageContext) error {
	title, count := dom.Title(rc.Page.Doc)
	switch {
	case count == 0:
		rc.Report(lint.Diagnostic{Message: "page has no <title>"})
	case count > 1:
		rc.Report(lint.Diagnostic{Message: fmt.Sprintf("page has %d <title> elements; browsers and search engines use only the first", count)})
	case title == "":
		rc.Report(lint.Diagnostic{Message: "<title> is empty"})
	}
	return nil
}
