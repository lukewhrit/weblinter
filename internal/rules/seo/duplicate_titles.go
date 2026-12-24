package seo

import (
	"context"
	"fmt"
	"strings"

	"github.com/lukewhrit/weblinter/internal/dom"
	"github.com/lukewhrit/weblinter/internal/lint"
)

func init() { lint.Register(duplicateTitles{}) }

// duplicateTitles implements seo/duplicate-titles: Pages should have unique titles.
//
// Groups pages by their <title> text (whitespace collapsed) and reports every
// page in a group of two or more, naming the others. Pages without a title
// are left to seo/document-title. Redirect stubs and pages marked noindex
// are skipped: they never show up in search results.
type duplicateTitles struct{}

func (duplicateTitles) Meta() lint.Meta {
	return lint.Meta{
		ID:              "seo/duplicate-titles",
		Category:        lint.CategorySEO,
		Description:     "Pages should have unique titles",
		DocsURL:         lint.DocsURL("seo/duplicate-titles"),
		DefaultSeverity: lint.SeverityWarn,
		Requires:        lint.RequiresStatic,
		Implemented:     true,
	}
}

// maxNamed is how many other pages a message lists before summarizing.
const maxNamed = 3

func (duplicateTitles) CheckSite(_ context.Context, rc *lint.SiteContext) error {
	byTitle := map[string][]string{}
	var order []string
	for _, p := range rc.Site.Pages {
		if dom.IsRedirect(p.Doc) || dom.IsNoindex(p.Doc) {
			continue
		}
		title, _ := dom.Title(p.Doc)
		if title == "" {
			continue
		}
		if byTitle[title] == nil {
			order = append(order, title)
		}
		byTitle[title] = append(byTitle[title], p.Path)
	}

	for _, title := range order {
		pages := byTitle[title]
		if len(pages) < 2 {
			continue
		}
		for _, p := range pages {
			var others []string
			for _, o := range pages {
				if o != p {
					others = append(others, o)
				}
			}
			rc.Report(lint.Diagnostic{
				File:     p,
				Message:  fmt.Sprintf("title is also used by %s", listPages(others)),
				Location: title,
			})
		}
	}
	return nil
}

func listPages(pages []string) string {
	if len(pages) <= maxNamed {
		return strings.Join(pages, ", ")
	}
	return fmt.Sprintf("%s and %d more pages", strings.Join(pages[:maxNamed], ", "), len(pages)-maxNamed)
}
