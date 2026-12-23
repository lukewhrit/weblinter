package seo

import (
	"context"

	"github.com/lukewhrit/weblinter/internal/lint"
)

func init() { lint.Register(canonical{}) }

// canonical implements seo/canonical: Canonical links should be valid.
//
// What to check: If a page has <link rel=canonical>: flag more than one, an
// href that is relative or does not parse as an absolute URL, and hosts that
// differ from the other pages' canonical links. A missing canonical link is
// only reported when require is true.
//
// Options: require (boolean, default false): also report pages without a
// canonical link.
//
// TODO: implement Check, fill in the test cases and
// docs/rules/seo/canonical.md, then set Implemented to true.
// performance/page_weight.go is a complete example.
type canonical struct{}

func (canonical) Meta() lint.Meta {
	return lint.Meta{
		ID:              "seo/canonical",
		Category:        lint.CategorySEO,
		Description:     "Canonical links should be valid",
		DocsURL:         lint.DocsURL("seo/canonical"),
		DefaultSeverity: lint.SeverityWarn,
		Requires:        lint.RequiresStatic,
		Implemented:     false,
	}
}

func (canonical) Check(_ context.Context, _ *lint.PageContext) error {
	// rc.Page.Doc is the parsed HTML (golang.org/x/net/html) and
	// rc.Page.Assets its resolved stylesheets, scripts and images. Report with
	// rc.Report(lint.Diagnostic{Message: "...", Location: "..."}).
	return lint.ErrNotImplemented
}
