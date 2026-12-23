package bestpractices

import (
	"context"

	"github.com/lukewhrit/weblinter/internal/lint"
)

func init() { lint.Register(mixedContent{}) }

// mixedContent implements best-practices/mixed-content: Pages should not load resources over plain HTTP.
//
// What to check: Flag subresources referenced with an http:// URL: scripts,
// stylesheets, images (including srcset), iframes, audio, video, source and
// track elements, and form actions. Links to other pages (<a
// href="http://...">) are fine. rc.Page.Assets covers scripts, stylesheets
// and images; walk the DOM for the rest.
//
// TODO: implement Check, fill in the test cases and
// docs/rules/best-practices/mixed-content.md, then set Implemented to true.
// performance/page_weight.go is a complete example.
type mixedContent struct{}

func (mixedContent) Meta() lint.Meta {
	return lint.Meta{
		ID:              "best-practices/mixed-content",
		Category:        lint.CategoryBestPractices,
		Description:     "Pages should not load resources over plain HTTP",
		DocsURL:         lint.DocsURL("best-practices/mixed-content"),
		DefaultSeverity: lint.SeverityError,
		Requires:        lint.RequiresStatic,
		Implemented:     false,
	}
}

func (mixedContent) Check(_ context.Context, _ *lint.PageContext) error {
	// rc.Page.Doc is the parsed HTML (golang.org/x/net/html) and
	// rc.Page.Assets its resolved stylesheets, scripts and images. Report with
	// rc.Report(lint.Diagnostic{Message: "...", Location: "..."}).
	return lint.ErrNotImplemented
}
