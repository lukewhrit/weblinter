// Package site loads a built website from disk (e.g. a dist/ directory) so
// rules can inspect it without running a server or touching the network.
package site

import (
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"path"
	"sort"
	"strings"

	"golang.org/x/net/html"
)

// AssetKind is what an HTML reference points at.
type AssetKind string

const (
	KindStylesheet AssetKind = "stylesheet"
	KindScript     AssetKind = "script"
	KindImage      AssetKind = "image"
)

// Asset is a resource referenced by a page.
type Asset struct {
	Kind AssetKind
	Ref  string // as written in the HTML
	// Path is the slash-separated path relative to the site root. Empty for
	// external and missing assets.
	Path     string
	Size     int64
	External bool // absolute http(s) or protocol-relative URL; not measurable offline
	Missing  bool // local reference that does not exist in the build
}

// Page is one HTML document in the build.
type Page struct {
	Path   string // slash-separated, relative to the site root, e.g. "blog/index.html"
	Body   []byte
	Doc    *html.Node
	Assets []Asset
}

// Site is a loaded build directory. It is read-only once returned from Load.
type Site struct {
	Root  string // as given by the user, for display
	FS    fs.FS  // rooted at Root; rules may read other files (robots.txt, CSS) through it
	Pages []*Page
}

// Load reads every HTML file under dir.
func Load(dir string) (*Site, error) {
	info, err := os.Stat(dir)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("%s is not a directory", dir)
	}
	s, err := LoadFS(os.DirFS(dir))
	if err != nil {
		return nil, err
	}
	s.Root = dir
	return s, nil
}

// LoadFS reads every HTML file in fsys. Tests can pass an fstest.MapFS.
func LoadFS(fsys fs.FS) (*Site, error) {
	s := &Site{FS: fsys}

	err := fs.WalkDir(fsys, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if p != "." && (d.Name() == "node_modules" || strings.HasPrefix(d.Name(), ".")) {
				return fs.SkipDir
			}
			return nil
		}
		ext := strings.ToLower(path.Ext(p))
		if ext != ".html" && ext != ".htm" {
			return nil
		}
		pg, err := loadPage(fsys, p)
		if err != nil {
			return fmt.Errorf("%s: %w", p, err)
		}
		s.Pages = append(s.Pages, pg)
		return nil
	})
	if err != nil {
		return nil, err
	}
	if len(s.Pages) == 0 {
		return nil, fmt.Errorf("no HTML files found")
	}
	sort.Slice(s.Pages, func(i, j int) bool { return s.Pages[i].Path < s.Pages[j].Path })
	return s, nil
}

func loadPage(fsys fs.FS, p string) (*Page, error) {
	body, err := fs.ReadFile(fsys, p)
	if err != nil {
		return nil, err
	}
	doc, err := html.Parse(bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("parse html: %w", err)
	}
	pg := &Page{Path: p, Body: body, Doc: doc}
	for _, ref := range collectRefs(doc) {
		pg.Assets = append(pg.Assets, resolve(fsys, p, ref.kind, ref.url))
	}
	return pg, nil
}

type ref struct {
	kind AssetKind
	url  string
}

// collectRefs finds stylesheet, script and image references.
// TODO: srcset, <source>, preloads, CSS url()/@import.
func collectRefs(n *html.Node) []ref {
	var refs []ref
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.ElementNode {
			switch n.Data {
			case "link":
				if hasToken(attr(n, "rel"), "stylesheet") && attr(n, "href") != "" {
					refs = append(refs, ref{KindStylesheet, attr(n, "href")})
				}
			case "script":
				if src := attr(n, "src"); src != "" {
					refs = append(refs, ref{KindScript, src})
				}
			case "img":
				if src := attr(n, "src"); src != "" {
					refs = append(refs, ref{KindImage, src})
				}
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(n)
	return refs
}

// resolve maps a reference in pagePath to a file in fsys.
func resolve(fsys fs.FS, pagePath string, kind AssetKind, raw string) Asset {
	a := Asset{Kind: kind, Ref: raw}

	lower := strings.ToLower(raw)
	switch {
	case strings.HasPrefix(lower, "http://"), strings.HasPrefix(lower, "https://"), strings.HasPrefix(raw, "//"):
		a.External = true
		return a
	case strings.HasPrefix(lower, "data:"):
		a.Size = int64(len(raw)) // inlined: the bytes are already in the document
		return a
	}

	u := raw
	if i := strings.IndexAny(u, "?#"); i >= 0 {
		u = u[:i]
	}
	var p string
	if abs, ok := strings.CutPrefix(u, "/"); ok {
		p = path.Clean(abs)
	} else {
		p = path.Join(path.Dir(pagePath), u)
	}

	// fs.ValidPath rejects paths escaping the root ("../..").
	info, err := fs.Stat(fsys, p)
	if !fs.ValidPath(p) || err != nil || info.IsDir() {
		a.Missing = true
		return a
	}
	a.Path = p
	a.Size = info.Size()
	return a
}

func attr(n *html.Node, key string) string {
	for _, a := range n.Attr {
		if a.Key == key {
			return strings.TrimSpace(a.Val)
		}
	}
	return ""
}

func hasToken(list, tok string) bool {
	for f := range strings.FieldsSeq(strings.ToLower(list)) {
		if f == tok {
			return true
		}
	}
	return false
}
