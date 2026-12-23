package bestpractices

import (
	"bytes"
	"context"
	"fmt"
	"regexp"
	"strings"

	"golang.org/x/net/html"

	"github.com/lukewhrit/weblinter/internal/dom"
	"github.com/lukewhrit/weblinter/internal/lint"
)

func init() { lint.Register(charset{}) }

// charset implements best-practices/charset: Pages must declare their character encoding early.
//
// A page needs <meta charset> (or <meta http-equiv="Content-Type"> with a
// charset) in <head>, ending within the first 1024 bytes of the file: that
// is as far as browsers look before guessing. A UTF-8 byte order mark also
// declares the encoding. The HTML standard requires UTF-8, so other
// encodings are reported too.
//
// Known limitations: a charset in the Content-Type HTTP header also counts
// in a browser, but weblinter cannot see server headers.
type charset struct{}

func (charset) Meta() lint.Meta {
	return lint.Meta{
		ID:              "best-practices/charset",
		Category:        lint.CategoryBestPractices,
		Description:     "Pages must declare their character encoding early",
		DocsURL:         lint.DocsURL("best-practices/charset"),
		DefaultSeverity: lint.SeverityError,
		Requires:        lint.RequiresStatic,
		Implemented:     true,
	}
}

// prescanBytes is how far into a document browsers look for a charset.
const prescanBytes = 1024

var (
	utf8BOM       = []byte("\xEF\xBB\xBF")
	charsetTagRe  = regexp.MustCompile(`(?is)<meta\b[^>]*\bcharset\s*=[^>]*>`)
	charsetValRe  = regexp.MustCompile(`(?i)charset\s*=\s*["']?\s*([\w.:-]+)`)
	utf8Labels    = map[string]bool{"utf-8": true, "utf8": true, "unicode-1-1-utf-8": true}
	addCharsetTip = `add <meta charset="utf-8"> as the first element in <head>`
)

func (charset) Check(_ context.Context, rc *lint.PageContext) error {
	if bytes.HasPrefix(rc.Page.Body, utf8BOM) {
		return nil
	}

	meta, value := findCharsetMeta(rc.Page.Doc)
	if meta == nil {
		rc.Report(lint.Diagnostic{Message: "page does not declare its character encoding; " + addCharsetTip})
		return nil
	}

	var problems []string
	if !inHead(meta) {
		problems = append(problems, "the charset declaration is not in <head>")
	}
	if loc := charsetTagRe.FindIndex(rc.Page.Body); loc != nil && loc[1] > prescanBytes {
		problems = append(problems, fmt.Sprintf(
			"the charset declaration ends at byte %d, after the first %d bytes browsers scan; move it to the top of <head>",
			loc[1], prescanBytes))
	}
	if !utf8Labels[strings.ToLower(value)] {
		problems = append(problems, fmt.Sprintf("the page declares charset %q; the HTML standard requires UTF-8", value))
	}
	if len(problems) > 0 {
		rc.Report(lint.Diagnostic{Message: strings.Join(problems, "; "), Location: dom.Describe(meta)})
	}
	return nil
}

// findCharsetMeta returns the first <meta> that declares a charset, and the
// declared value.
func findCharsetMeta(doc *html.Node) (*html.Node, string) {
	for _, m := range dom.Elements(doc, "meta") {
		if v, ok := dom.Attr(m, "charset"); ok {
			return m, strings.TrimSpace(v)
		}
		if strings.EqualFold(dom.AttrVal(m, "http-equiv"), "content-type") {
			if sub := charsetValRe.FindStringSubmatch(dom.AttrVal(m, "content")); sub != nil {
				return m, sub[1]
			}
		}
	}
	return nil, ""
}

func inHead(n *html.Node) bool {
	for p := n.Parent; p != nil; p = p.Parent {
		if dom.IsElement(p, "head") {
			return true
		}
	}
	return false
}
