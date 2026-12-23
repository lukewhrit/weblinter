package accessibility

import (
	"context"

	"github.com/lukewhrit/weblinter/internal/lint"
)

func init() { lint.Register(imageAlt{}) }

// imageAlt implements accessibility/image-alt: Images must have alternative text.
//
// What to check: Flag <img>, <input type=image> and <area href> elements with
// no alt attribute. alt="" is valid for decorative images, and
// role=presentation or role=none also exempts an element. A non-empty
// aria-label, or aria-labelledby pointing at text, counts as a name.
//
// TODO: implement Check, fill in the test cases and
// docs/rules/accessibility/image-alt.md, then set Implemented to true.
// performance/page_weight.go is a complete example.
type imageAlt struct{}

func (imageAlt) Meta() lint.Meta {
	return lint.Meta{
		ID:              "accessibility/image-alt",
		Category:        lint.CategoryAccessibility,
		Description:     "Images must have alternative text",
		DocsURL:         lint.DocsURL("accessibility/image-alt"),
		DefaultSeverity: lint.SeverityError,
		Requires:        lint.RequiresStatic,
		Implemented:     false,
	}
}

func (imageAlt) Check(_ context.Context, _ *lint.PageContext) error {
	// rc.Page.Doc is the parsed HTML (golang.org/x/net/html) and
	// rc.Page.Assets its resolved stylesheets, scripts and images. Report with
	// rc.Report(lint.Diagnostic{Message: "...", Location: "..."}).
	return lint.ErrNotImplemented
}
