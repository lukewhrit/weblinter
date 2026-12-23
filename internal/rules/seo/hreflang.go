package seo

import (
	"context"

	"github.com/lukewhrit/weblinter/internal/lint"
)

func init() { lint.Register(hreflang{}) }

// hreflang implements seo/hreflang: hreflang links should be valid.
//
// What to check: For <link rel=alternate hreflang=...>: flag values that are
// neither a valid BCP 47 language tag nor x-default, hrefs that are not
// absolute URLs, and the same hreflang value used twice on one page.
//
// TODO: implement Check, fill in the test cases and
// docs/rules/seo/hreflang.md, then set Implemented to true.
// performance/page_weight.go is a complete example.
type hreflang struct{}

func (hreflang) Meta() lint.Meta {
	return lint.Meta{
		ID:              "seo/hreflang",
		Category:        lint.CategorySEO,
		Description:     "hreflang links should be valid",
		DocsURL:         lint.DocsURL("seo/hreflang"),
		DefaultSeverity: lint.SeverityWarn,
		Requires:        lint.RequiresStatic,
		Implemented:     false,
	}
}

func (hreflang) Check(_ context.Context, _ *lint.PageContext) error {
	// rc.Page.Doc is the parsed HTML (golang.org/x/net/html) and
	// rc.Page.Assets its resolved stylesheets, scripts and images. Report with
	// rc.Report(lint.Diagnostic{Message: "...", Location: "..."}).
	return lint.ErrNotImplemented
}
