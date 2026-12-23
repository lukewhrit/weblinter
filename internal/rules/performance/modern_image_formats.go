package performance

import (
	"context"

	"github.com/lukewhrit/weblinter/internal/lint"
)

func init() { lint.Register(modernImageFormats{}) }

// modernImageFormats implements performance/modern-image-formats: Large images should use WebP or AVIF.
//
// What to check: For each local JPEG, PNG or GIF image referenced by any page
// and larger than minBytes, report that a modern format would be smaller. An
// <img> inside a <picture> that offers a WebP or AVIF <source> counts as
// compliant. Report once per image file, not once per page.
//
// Options: minBytes (number, default 10240): smaller images are not reported.
//
// TODO: implement CheckSite, fill in the test cases and
// docs/rules/performance/modern-image-formats.md, then set Implemented to true.
// performance/page_weight.go is a complete example.
type modernImageFormats struct{}

func (modernImageFormats) Meta() lint.Meta {
	return lint.Meta{
		ID:              "performance/modern-image-formats",
		Category:        lint.CategoryPerformance,
		Description:     "Large images should use WebP or AVIF",
		DocsURL:         lint.DocsURL("performance/modern-image-formats"),
		DefaultSeverity: lint.SeverityWarn,
		Requires:        lint.RequiresStatic,
		Implemented:     false,
	}
}

func (modernImageFormats) CheckSite(_ context.Context, _ *lint.SiteContext) error {
	// rc.Site.Pages holds every parsed page; read other files (CSS, robots.txt)
	// with fs.ReadFile(rc.Site.FS, path). Report with
	// rc.Report(lint.Diagnostic{File: path, Message: "..."}).
	return lint.ErrNotImplemented
}
