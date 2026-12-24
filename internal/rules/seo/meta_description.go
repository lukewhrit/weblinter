package seo

import (
	"context"

	"github.com/lukewhrit/weblinter/internal/dom"
	"github.com/lukewhrit/weblinter/internal/lint"
)

func init() { lint.Register(metaDescription{}) }

// metaDescription implements seo/meta-description: Pages should have a meta description.
//
// Flags pages with no <meta name="description">, or one whose content is
// empty. Redirect stubs (<meta http-equiv="refresh">) are skipped.
type metaDescription struct{}

func (metaDescription) Meta() lint.Meta {
	return lint.Meta{
		ID:              "seo/meta-description",
		Category:        lint.CategorySEO,
		Description:     "Pages should have a meta description",
		DocsURL:         lint.DocsURL("seo/meta-description"),
		DefaultSeverity: lint.SeverityWarn,
		Requires:        lint.RequiresStatic,
		Implemented:     true,
	}
}

func (metaDescription) Check(_ context.Context, rc *lint.PageContext) error {
	if dom.IsRedirect(rc.Page.Doc) {
		return nil
	}
	content, ok := dom.Meta(rc.Page.Doc, "description")
	switch {
	case !ok:
		rc.Report(lint.Diagnostic{Message: `page has no <meta name="description">`})
	case content == "":
		rc.Report(lint.Diagnostic{Message: "meta description is empty"})
	}
	return nil
}
