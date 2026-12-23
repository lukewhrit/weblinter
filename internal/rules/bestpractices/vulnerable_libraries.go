package bestpractices

import (
	"context"

	"github.com/lukewhrit/weblinter/internal/lint"
)

func init() { lint.Register(vulnerableLibraries{}) }

// vulnerableLibraries implements best-practices/vulnerable-libraries: Bundled JavaScript libraries should not have known vulnerabilities.
//
// What to check: Detect well-known libraries and their versions in local
// scripts (version banners such as '/*! jQuery v3.4.1'), then compare against
// a table of vulnerable version ranges kept in this package. Start with
// jQuery, Lodash, Moment, Bootstrap and AngularJS. Report the library,
// version and advisory IDs, once per script file.
//
// Known limitations: Only libraries with a recognizable banner are detected,
// and the vulnerability table is maintained by hand.
//
// TODO: implement CheckSite, fill in the test cases and
// docs/rules/best-practices/vulnerable-libraries.md, then set Implemented to true.
// performance/page_weight.go is a complete example.
type vulnerableLibraries struct{}

func (vulnerableLibraries) Meta() lint.Meta {
	return lint.Meta{
		ID:              "best-practices/vulnerable-libraries",
		Category:        lint.CategoryBestPractices,
		Description:     "Bundled JavaScript libraries should not have known vulnerabilities",
		DocsURL:         lint.DocsURL("best-practices/vulnerable-libraries"),
		DefaultSeverity: lint.SeverityWarn,
		Requires:        lint.RequiresStatic,
		Implemented:     false,
	}
}

func (vulnerableLibraries) CheckSite(_ context.Context, _ *lint.SiteContext) error {
	// rc.Site.Pages holds every parsed page; read other files (CSS, robots.txt)
	// with fs.ReadFile(rc.Site.FS, path). Report with
	// rc.Report(lint.Diagnostic{File: path, Message: "..."}).
	return lint.ErrNotImplemented
}
