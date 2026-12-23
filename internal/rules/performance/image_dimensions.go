package performance

import (
	"context"
	"strings"

	"golang.org/x/net/html"

	"github.com/lukewhrit/weblinter/internal/dom"
	"github.com/lukewhrit/weblinter/internal/lint"
)

func init() { lint.Register(imageDimensions{}) }

// imageDimensions implements performance/image-dimensions: Images should have explicit width and height.
//
// Flags <img> elements whose width or height is set neither by an attribute
// nor by an inline style, unless the inline style sets aspect-ratio.
// Explicit dimensions let the browser reserve space before the image loads
// and avoid layout shift (CLS). Hidden images are skipped.
//
// Known limitations: sizes set in external stylesheets are not seen, so
// images sized purely by CSS are reported.
type imageDimensions struct{}

func (imageDimensions) Meta() lint.Meta {
	return lint.Meta{
		ID:              "performance/image-dimensions",
		Category:        lint.CategoryPerformance,
		Description:     "Images should have explicit width and height",
		DocsURL:         lint.DocsURL("performance/image-dimensions"),
		DefaultSeverity: lint.SeverityWarn,
		Requires:        lint.RequiresStatic,
		Implemented:     true,
	}
}

func (imageDimensions) Check(_ context.Context, rc *lint.PageContext) error {
	dom.Walk(rc.Page.Doc, func(n *html.Node) bool {
		if dom.IsHidden(n) {
			return false
		}
		if !dom.IsElement(n, "img") {
			return true
		}
		style := styleProps(dom.AttrVal(n, "style"))
		if style["aspect-ratio"] {
			return true
		}
		width := dom.AttrVal(n, "width") != "" || style["width"]
		height := dom.AttrVal(n, "height") != "" || style["height"]
		var missing string
		switch {
		case !width && !height:
			missing = "width and height"
		case !width:
			missing = "width"
		case !height:
			missing = "height"
		default:
			return true
		}
		rc.Report(lint.Diagnostic{
			Message:  "image has no explicit " + missing + "; the page will shift when it loads",
			Location: dom.Describe(n),
		})
		return true
	})
	return nil
}

// styleProps returns the property names set in an inline style attribute.
// Properties set to auto do not reserve space and are left out.
func styleProps(style string) map[string]bool {
	props := map[string]bool{}
	for decl := range strings.SplitSeq(style, ";") {
		name, value, ok := strings.Cut(decl, ":")
		if !ok {
			continue
		}
		value = strings.ToLower(strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(value), "!important")))
		if value == "" || value == "auto" {
			continue
		}
		props[strings.ToLower(strings.TrimSpace(name))] = true
	}
	return props
}
