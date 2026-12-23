package quality

import (
	"context"

	"github.com/lukewhrit/weblinter/internal/lint"
)

func init() { lint.Register(inlineEventHandlers{}) }

// inlineEventHandlers implements quality/inline-event-handlers: Pages should not use inline event handler attributes.
//
// What to check: Flag on* attributes (onclick, onload, ...) on any element.
// They need 'unsafe-inline' in a Content-Security-Policy and mix behavior
// into markup.
//
// TODO: implement Check, fill in the test cases and
// docs/rules/quality/inline-event-handlers.md, then set Implemented to true.
// performance/page_weight.go is a complete example.
type inlineEventHandlers struct{}

func (inlineEventHandlers) Meta() lint.Meta {
	return lint.Meta{
		ID:              "quality/inline-event-handlers",
		Category:        lint.CategoryQuality,
		Description:     "Pages should not use inline event handler attributes",
		DocsURL:         lint.DocsURL("quality/inline-event-handlers"),
		DefaultSeverity: lint.SeverityWarn,
		Requires:        lint.RequiresStatic,
		Implemented:     false,
	}
}

func (inlineEventHandlers) Check(_ context.Context, _ *lint.PageContext) error {
	// rc.Page.Doc is the parsed HTML (golang.org/x/net/html) and
	// rc.Page.Assets its resolved stylesheets, scripts and images. Report with
	// rc.Report(lint.Diagnostic{Message: "...", Location: "..."}).
	return lint.ErrNotImplemented
}
