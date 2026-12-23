package seo

import (
	"context"

	"github.com/lukewhrit/weblinter/internal/lint"
)

func init() { lint.Register(duplicateTitles{}) }

// duplicateTitles implements seo/duplicate-titles: Pages should have unique titles.
//
// What to check: Group pages by their trimmed <title> text and report every
// page in a group of two or more, naming the other pages in the message.
// Pages without a title are left to seo/document-title.
//
// TODO: implement CheckSite, fill in the test cases and
// docs/rules/seo/duplicate-titles.md, then set Implemented to true.
// performance/page_weight.go is a complete example.
type duplicateTitles struct{}

func (duplicateTitles) Meta() lint.Meta {
	return lint.Meta{
		ID:              "seo/duplicate-titles",
		Category:        lint.CategorySEO,
		Description:     "Pages should have unique titles",
		DocsURL:         lint.DocsURL("seo/duplicate-titles"),
		DefaultSeverity: lint.SeverityWarn,
		Requires:        lint.RequiresStatic,
		Implemented:     false,
	}
}

func (duplicateTitles) CheckSite(_ context.Context, _ *lint.SiteContext) error {
	// rc.Site.Pages holds every parsed page; read other files (CSS, robots.txt)
	// with fs.ReadFile(rc.Site.FS, path). Report with
	// rc.Report(lint.Diagnostic{File: path, Message: "..."}).
	return lint.ErrNotImplemented
}
