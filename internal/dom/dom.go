// Package dom holds helpers for inspecting parsed HTML (golang.org/x/net/html
// nodes) that many rules share: attribute lookup, tree walking, text content
// and accessible names.
package dom

import (
	"fmt"
	"slices"
	"strings"

	"golang.org/x/net/html"
)

// Attr returns the value of attribute key on n and whether it is present.
// The value is returned as written; keys are matched exactly (the parser
// lowercases them).
func Attr(n *html.Node, key string) (string, bool) {
	for _, a := range n.Attr {
		if a.Namespace == "" && a.Key == key {
			return a.Val, true
		}
	}
	return "", false
}

// AttrVal returns the trimmed value of attribute key on n, or "" if absent.
func AttrVal(n *html.Node, key string) string {
	v, _ := Attr(n, key)
	return strings.TrimSpace(v)
}

// Has reports whether n has attribute key.
func Has(n *html.Node, key string) bool {
	_, ok := Attr(n, key)
	return ok
}

// HasToken reports whether the space-separated attribute key on n contains
// tok, ignoring case (for rel, role and similar attributes).
func HasToken(n *html.Node, key, tok string) bool {
	for f := range strings.FieldsSeq(AttrVal(n, key)) {
		if strings.EqualFold(f, tok) {
			return true
		}
	}
	return false
}

// IsElement reports whether n is an HTML (not SVG or MathML) element with
// one of the given tag names.
func IsElement(n *html.Node, tags ...string) bool {
	if n == nil || n.Type != html.ElementNode || n.Namespace != "" {
		return false
	}
	return slices.Contains(tags, n.Data)
}

// Walk calls fn for n and its descendants in document order. If fn returns
// false, n's children are skipped. The contents of <template> elements are
// inert and never visited.
func Walk(n *html.Node, fn func(*html.Node) bool) {
	if !fn(n) || IsElement(n, "template") {
		return
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		Walk(c, fn)
	}
}

// Elements returns the HTML elements under n with one of the given tag
// names, in document order.
func Elements(n *html.Node, tags ...string) []*html.Node {
	var out []*html.Node
	Walk(n, func(c *html.Node) bool {
		if IsElement(c, tags...) {
			out = append(out, c)
		}
		return true
	})
	return out
}

// First returns the first HTML element under n with the given tag name, or nil.
func First(n *html.Node, tag string) *html.Node {
	var found *html.Node
	Walk(n, func(c *html.Node) bool {
		if found != nil {
			return false
		}
		if IsElement(c, tag) {
			found = c
			return false
		}
		return true
	})
	return found
}

// IsHidden reports whether n is hidden from assistive technology by itself:
// it has aria-hidden="true" or the hidden attribute.
func IsHidden(n *html.Node) bool {
	return n.Type == html.ElementNode &&
		(strings.EqualFold(AttrVal(n, "aria-hidden"), "true") || Has(n, "hidden"))
}

// InHidden reports whether n or one of its ancestors is hidden (see IsHidden).
func InHidden(n *html.Node) bool {
	for ; n != nil; n = n.Parent {
		if IsHidden(n) {
			return true
		}
	}
	return false
}

// Text returns the text content of n with whitespace collapsed. Script,
// style and hidden subtrees are skipped.
func Text(n *html.Node) string {
	var b strings.Builder
	Walk(n, func(c *html.Node) bool {
		switch {
		case c.Type == html.TextNode:
			b.WriteString(c.Data)
			b.WriteByte(' ')
		case c != n && IsHidden(c), IsElement(c, "script", "style", "noscript"):
			return false
		}
		return true
	})
	return Collapse(b.String())
}

// Collapse trims s and replaces runs of whitespace with a single space.
func Collapse(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

// IDs indexes the elements of a document by id; the first element wins.
type IDs map[string]*html.Node

// IndexIDs builds an IDs index for the tree rooted at doc.
func IndexIDs(doc *html.Node) IDs {
	ids := IDs{}
	Walk(doc, func(n *html.Node) bool {
		if n.Type == html.ElementNode {
			if id, ok := Attr(n, "id"); ok && id != "" {
				if _, dup := ids[id]; !dup {
					ids[id] = n
				}
			}
		}
		return true
	})
	return ids
}

// LabelledBy returns the text of the elements listed in n's aria-labelledby
// attribute, or "" if there are none or they have no text.
func LabelledBy(n *html.Node, ids IDs) string {
	var parts []string
	for id := range strings.FieldsSeq(AttrVal(n, "aria-labelledby")) {
		if ref, ok := ids[id]; ok {
			if t := contentName(ref, true); t != "" {
				parts = append(parts, t)
			}
		}
	}
	return strings.Join(parts, " ")
}

// AccessibleName approximates the accessible name of an element from its
// own markup: aria-labelledby, aria-label, then its content (text, image alt
// text, nested labels and SVG titles), then title. It returns "" when the
// element has no name. It does not apply CSS, so text hidden by a stylesheet
// still counts.
func AccessibleName(n *html.Node, ids IDs) string {
	if t := LabelledBy(n, ids); t != "" {
		return t
	}
	if t := Collapse(AttrVal(n, "aria-label")); t != "" {
		return t
	}
	if t := contentName(n, false); t != "" {
		return t
	}
	return Collapse(AttrVal(n, "title"))
}

// contentName is the name an element gets from its content. Hidden
// descendants are skipped; when includeHidden is true (names referenced by
// aria-labelledby) the root itself may be hidden.
func contentName(root *html.Node, includeHidden bool) string {
	var parts []string
	Walk(root, func(n *html.Node) bool {
		if n.Type == html.TextNode {
			parts = append(parts, n.Data)
			return true
		}
		if n.Type != html.ElementNode {
			return true
		}
		if (n != root || !includeHidden) && IsHidden(n) {
			return false
		}
		if n == root {
			return true
		}
		if IsElement(n, "script", "style", "noscript") {
			return false
		}
		if l := Collapse(AttrVal(n, "aria-label")); l != "" {
			parts = append(parts, l)
			return false
		}
		switch {
		case IsElement(n, "img", "area"), IsElement(n, "input") && strings.EqualFold(AttrVal(n, "type"), "image"):
			parts = append(parts, AttrVal(n, "alt"))
			return false
		case n.Type == html.ElementNode && n.Namespace == "svg" && n.Data == "svg":
			for c := n.FirstChild; c != nil; c = c.NextSibling {
				if c.Type == html.ElementNode && c.Data == "title" {
					parts = append(parts, Text(c))
				}
			}
			return false
		}
		return true
	})
	return Collapse(strings.Join(parts, " "))
}

// Describe returns a short, recognizable rendering of an element's start tag
// for messages, e.g. `<input type="email" name="contact">`. Only identifying
// attributes are included, and long values are shortened.
func Describe(n *html.Node) string {
	var b strings.Builder
	b.WriteString("<")
	b.WriteString(n.Data)
	for _, key := range []string{"id", "type", "name", "role", "href", "src"} {
		if v, ok := Attr(n, key); ok {
			fmt.Fprintf(&b, " %s=%q", key, shorten(strings.TrimSpace(v), 60))
		}
	}
	b.WriteString(">")
	return b.String()
}

func shorten(s string, limit int) string {
	r := []rune(s)
	if len(r) <= limit {
		return s
	}
	return string(r[:limit-1]) + "…"
}

// Title returns the trimmed text of the document's first <title> element and
// the number of <title> elements (SVG titles are not counted).
func Title(doc *html.Node) (string, int) {
	titles := Elements(doc, "title")
	if len(titles) == 0 {
		return "", 0
	}
	return titleText(titles[0]), len(titles)
}

// titleText is the text of a <title>, which holds raw text only.
func titleText(n *html.Node) string {
	var b strings.Builder
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if c.Type == html.TextNode {
			b.WriteString(c.Data)
		}
	}
	return Collapse(b.String())
}

// Meta returns the content of the first <meta name=...> with the given name
// (matched case-insensitively) and whether one exists.
func Meta(doc *html.Node, name string) (string, bool) {
	for _, m := range Elements(doc, "meta") {
		if strings.EqualFold(AttrVal(m, "name"), name) {
			return AttrVal(m, "content"), true
		}
	}
	return "", false
}

// IsRedirect reports whether the document is a redirect stub: it has a
// <meta http-equiv="refresh"> whose content includes a URL.
func IsRedirect(doc *html.Node) bool {
	for _, m := range Elements(doc, "meta") {
		if strings.EqualFold(AttrVal(m, "http-equiv"), "refresh") &&
			strings.Contains(strings.ToLower(AttrVal(m, "content")), "url") {
			return true
		}
	}
	return false
}

// IsNoindex reports whether a robots meta tag asks search engines not to
// index the page.
func IsNoindex(doc *html.Node) bool {
	for _, name := range []string{"robots", "googlebot"} {
		content, ok := Meta(doc, name)
		if !ok {
			continue
		}
		for f := range strings.FieldsFuncSeq(strings.ToLower(content), func(r rune) bool { return r == ',' || r == ' ' }) {
			if f == "noindex" || f == "none" {
				return true
			}
		}
	}
	return false
}
