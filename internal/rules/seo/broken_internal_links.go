package seo

import (
	"context"
	"fmt"
	"io/fs"
	"net/url"
	"path"
	"strings"

	"golang.org/x/net/html"

	"github.com/lukewhrit/weblinter/internal/dom"
	"github.com/lukewhrit/weblinter/internal/lint"
	"github.com/lukewhrit/weblinter/internal/site"
)

func init() { lint.Register(brokenInternalLinks{}) }

// brokenInternalLinks implements seo/broken-internal-links: Internal links
// must point to existing pages.
//
// Every <a href> and <area href> that stays on the site is resolved the way a
// browser would, against the URL the page is served at, and looked up in the
// build. A target matches the file itself, path/index.html or path.html, so
// clean URLs ("/about" for about.html or about/index.html) work. Lookups are
// case-sensitive, like most hosting, even on a case-insensitive disk.
//
// Options:
//   - basePath (string, default ""): the path the site is served under, e.g.
//     "/docs". Root-relative links outside it are not checked.
//   - checkFragments (boolean, default false): also check that #fragment
//     targets exist as an id (or <a name>) on the target page.
type brokenInternalLinks struct{}

func (brokenInternalLinks) Meta() lint.Meta {
	return lint.Meta{
		ID:              "seo/broken-internal-links",
		Category:        lint.CategorySEO,
		Description:     "Internal links must point to existing pages",
		DocsURL:         lint.DocsURL("seo/broken-internal-links"),
		DefaultSeverity: lint.SeverityError,
		Requires:        lint.RequiresStatic,
		Implemented:     true,
	}
}

func (brokenInternalLinks) CheckSite(ctx context.Context, rc *lint.SiteContext) error {
	basePath, err := rc.OptionString("basePath", "")
	if err != nil {
		return err
	}
	basePath = "/" + strings.Trim(basePath, "/")
	if basePath != "/" {
		basePath += "/"
	}
	checkFragments, err := rc.OptionBool("checkFragments", false)
	if err != nil {
		return err
	}

	files, err := listFiles(rc.Site.FS)
	if err != nil {
		return err
	}
	c := &linkChecker{
		basePath:  basePath,
		files:     files,
		pages:     map[string]*site.Page{},
		anchors:   map[string]map[string]bool{},
		fragments: checkFragments,
	}
	for _, p := range rc.Site.Pages {
		c.pages[p.Path] = p
	}

	for _, p := range rc.Site.Pages {
		if err := ctx.Err(); err != nil {
			return err
		}
		c.checkPage(rc, p)
	}
	return nil
}

type linkChecker struct {
	basePath  string                     // "/" or "/docs/"
	files     map[string]bool            // every file in the build, exact case
	pages     map[string]*site.Page      // by path
	anchors   map[string]map[string]bool // page path → ids and <a name>s, built lazily
	fragments bool
}

func (c *linkChecker) checkPage(rc *lint.SiteContext, p *site.Page) {
	// The URL the page is served at; relative links resolve against it.
	pageURL := &url.URL{Path: c.basePath + p.Path}

	// A <base href> changes how relative links resolve. Honor a local one;
	// with an external one, only root-relative links can be checked.
	externalBase := false
	if b := dom.First(p.Doc, "base"); b != nil && dom.Has(b, "href") {
		bu, err := url.Parse(dom.AttrVal(b, "href"))
		switch {
		case err != nil || bu.Scheme != "" || bu.Host != "":
			externalBase = true
		default:
			pageURL = pageURL.ResolveReference(bu)
		}
	}

	reported := map[string]bool{}
	dom.Walk(p.Doc, func(n *html.Node) bool {
		if !dom.IsElement(n, "a", "area") || !dom.Has(n, "href") {
			return true
		}
		href := dom.AttrVal(n, "href")
		if reported[href] {
			return true
		}
		if msg := c.check(p, pageURL, href, externalBase); msg != "" {
			reported[href] = true
			rc.Report(lint.Diagnostic{File: p.Path, Message: msg, Location: href})
		}
		return true
	})
}

// check returns a problem description for href on page p, or "" if the link
// is fine or cannot be checked offline.
func (c *linkChecker) check(p *site.Page, pageURL *url.URL, href string, externalBase bool) string {
	if href == "" {
		return ""
	}
	u, err := url.Parse(href)
	if err != nil || u.Scheme != "" || u.Host != "" || u.Opaque != "" {
		return "" // external, mailto:, tel:, javascript:, or unparseable
	}

	// Fragment-only link: a target on this page.
	if u.Path == "" && u.RawQuery == "" {
		if c.fragments && !c.hasAnchor(p, u.Fragment) {
			return fmt.Sprintf("no element with id %q on this page", u.Fragment)
		}
		return ""
	}
	if externalBase && !strings.HasPrefix(u.Path, "/") {
		return ""
	}

	resolved := pageURL.ResolveReference(u).Path
	rel, ok := strings.CutPrefix(resolved, c.basePath)
	if !ok {
		if resolved+"/" == c.basePath {
			rel = ""
		} else {
			return "" // outside the site's base path
		}
	}

	target, ok := c.lookup(rel)
	if !ok {
		if resolved == u.Path {
			return "link target does not exist in the build"
		}
		return fmt.Sprintf("link target does not exist in the build (resolves to %s)", resolved)
	}
	if c.fragments && u.Fragment != "" {
		if tp, isPage := c.pages[target]; isPage && !c.hasAnchor(tp, u.Fragment) {
			return fmt.Sprintf("%s has no element with id %q", target, u.Fragment)
		}
	}
	return ""
}

// lookup maps a decoded URL path (relative to the site root) to the file
// that would be served for it.
func (c *linkChecker) lookup(rel string) (string, bool) {
	var candidates []string
	switch {
	case rel == "":
		candidates = []string{"index.html", "index.htm"}
	case strings.HasSuffix(rel, "/"):
		candidates = []string{rel + "index.html", rel + "index.htm"}
	default:
		candidates = []string{rel, rel + "/index.html", rel + ".html", rel + "/index.htm", rel + ".htm"}
	}
	for _, f := range candidates {
		if c.files[f] {
			return f, true
		}
	}
	return "", false
}

// hasAnchor reports whether fragment names an element on page p. The empty
// fragment and "top" always scroll to the top of the page.
func (c *linkChecker) hasAnchor(p *site.Page, fragment string) bool {
	if fragment == "" || strings.EqualFold(fragment, "top") {
		return true
	}
	ids, ok := c.anchors[p.Path]
	if !ok {
		ids = map[string]bool{}
		dom.Walk(p.Doc, func(n *html.Node) bool {
			if n.Type == html.ElementNode {
				if id, ok := dom.Attr(n, "id"); ok {
					ids[id] = true
				}
				if dom.IsElement(n, "a") {
					if name, ok := dom.Attr(n, "name"); ok {
						ids[name] = true
					}
				}
			}
			return true
		})
		c.anchors[p.Path] = ids
	}
	return ids[fragment]
}

// listFiles returns every regular file in fsys by its exact path.
func listFiles(fsys fs.FS) (map[string]bool, error) {
	files := map[string]bool{}
	err := fs.WalkDir(fsys, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if d.Name() == "node_modules" {
				return fs.SkipDir
			}
			return nil
		}
		files[path.Clean(p)] = true
		return nil
	})
	return files, err
}
