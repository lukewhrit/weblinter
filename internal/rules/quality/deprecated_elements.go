package quality

import (
	"context"

	"github.com/lukewhrit/weblinter/internal/lint"
)

func init() { lint.Register(deprecatedElements{}) }

// deprecatedElements implements quality/deprecated-elements: Pages should not use obsolete HTML elements.
//
// What to check: Flag elements the HTML standard lists as obsolete, such as
// <center>, <font>, <marquee>, <blink>, <big>, <strike>, <tt>, <frame>,
// <frameset>, <applet>, <acronym>, <basefont> and <dir>, and suggest the
// modern or CSS replacement in the message.
//
// TODO: implement Check, fill in the test cases and
// docs/rules/quality/deprecated-elements.md, then set Implemented to true.
// performance/page_weight.go is a complete example.
type deprecatedElements struct{}

func (deprecatedElements) Meta() lint.Meta {
	return lint.Meta{
		ID:              "quality/deprecated-elements",
		Category:        lint.CategoryQuality,
		Description:     "Pages should not use obsolete HTML elements",
		DocsURL:         lint.DocsURL("quality/deprecated-elements"),
		DefaultSeverity: lint.SeverityWarn,
		Requires:        lint.RequiresStatic,
		Implemented:     false,
	}
}

func (deprecatedElements) Check(_ context.Context, _ *lint.PageContext) error {
	// rc.Page.Doc is the parsed HTML (golang.org/x/net/html) and
	// rc.Page.Assets its resolved stylesheets, scripts and images. Report with
	// rc.Report(lint.Diagnostic{Message: "...", Location: "..."}).
	return lint.ErrNotImplemented
}
