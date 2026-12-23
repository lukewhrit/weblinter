package bestpractices

import (
	"context"
	"fmt"
	"strings"

	"golang.org/x/net/html"

	"github.com/lukewhrit/weblinter/internal/dom"
	"github.com/lukewhrit/weblinter/internal/lint"
)

func init() { lint.Register(mixedContent{}) }

// mixedContent implements best-practices/mixed-content: Pages should not load resources over plain HTTP.
//
// Flags subresources referenced with an http:// URL: scripts, stylesheets
// and other loaded <link>s (icons, preloads, manifests), images (including
// srcset), iframes, audio, video (and posters), <source>, <track>, <object>,
// <embed> and form actions. Links to other pages (<a href="http://...">) are
// navigation, not mixed content, and are fine.
type mixedContent struct{}

func (mixedContent) Meta() lint.Meta {
	return lint.Meta{
		ID:              "best-practices/mixed-content",
		Category:        lint.CategoryBestPractices,
		Description:     "Pages should not load resources over plain HTTP",
		DocsURL:         lint.DocsURL("best-practices/mixed-content"),
		DefaultSeverity: lint.SeverityError,
		Requires:        lint.RequiresStatic,
		Implemented:     true,
	}
}

// urlAttrs lists, per element, the attributes that load a subresource.
var urlAttrs = map[string][]string{
	"script": {"src"},
	"img":    {"src", "srcset"},
	"iframe": {"src"},
	"audio":  {"src"},
	"video":  {"src", "poster"},
	"source": {"src", "srcset"},
	"track":  {"src"},
	"object": {"data"},
	"embed":  {"src"},
	"input":  {"src"}, // type=image
	"form":   {"action"},
}

// loadingRels are <link rel> values that make the browser fetch href.
var loadingRels = []string{"stylesheet", "icon", "apple-touch-icon", "preload", "modulepreload", "prefetch", "manifest", "mask-icon"}

func (mixedContent) Check(_ context.Context, rc *lint.PageContext) error {
	dom.Walk(rc.Page.Doc, func(n *html.Node) bool {
		if n.Type != html.ElementNode || n.Namespace != "" {
			return true
		}
		var candidates []string
		if n.Data == "link" {
			for _, rel := range loadingRels {
				if dom.HasToken(n, "rel", rel) {
					candidates = append(candidates, dom.AttrVal(n, "href"))
					break
				}
			}
		}
		for _, a := range urlAttrs[n.Data] {
			v := dom.AttrVal(n, a)
			if a == "srcset" {
				candidates = append(candidates, srcsetURLs(v)...)
			} else {
				candidates = append(candidates, v)
			}
		}
		for _, u := range candidates {
			if isHTTP(u) {
				rc.Report(lint.Diagnostic{
					Message:  fmt.Sprintf("<%s> loads a resource over plain HTTP; use https://", n.Data),
					Location: u,
				})
			}
		}
		return true
	})
	return nil
}

func isHTTP(u string) bool {
	return len(u) > 7 && strings.EqualFold(u[:7], "http://")
}

// srcsetURLs returns the URLs in a srcset value ("a.png 1x, b.png 2x").
func srcsetURLs(srcset string) []string {
	var out []string
	for c := range strings.SplitSeq(srcset, ",") {
		if f := strings.Fields(c); len(f) > 0 {
			out = append(out, f[0])
		}
	}
	return out
}
