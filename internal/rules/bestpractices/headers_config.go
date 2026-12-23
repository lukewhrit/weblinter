package bestpractices

import (
	"context"

	"github.com/lukewhrit/weblinter/internal/lint"
)

func init() { lint.Register(headersConfig{}) }

// headersConfig implements best-practices/headers-config: Hosting config should set security and caching headers.
//
// What to check: If the build contains a host config file (_headers for
// Netlify or Cloudflare Pages, vercel.json, netlify.toml, firebase.json,
// staticwebapp.config.json), parse its header rules and flag a missing
// Content-Security-Policy, Strict-Transport-Security and
// X-Content-Type-Options, and missing long-lived Cache-Control on
// fingerprinted assets. Report nothing when no host config file is present.
//
// Options: require (list of strings): header names to require, replacing the
// default set.
//
// Known limitations: Headers added by a CDN, reverse proxy or server at
// runtime are not visible, and config files outside the build directory are
// not read yet.
//
// TODO: implement CheckSite, fill in the test cases and
// docs/rules/best-practices/headers-config.md, then set Implemented to true.
// performance/page_weight.go is a complete example.
type headersConfig struct{}

func (headersConfig) Meta() lint.Meta {
	return lint.Meta{
		ID:              "best-practices/headers-config",
		Category:        lint.CategoryBestPractices,
		Description:     "Hosting config should set security and caching headers",
		DocsURL:         lint.DocsURL("best-practices/headers-config"),
		DefaultSeverity: lint.SeverityWarn,
		Requires:        lint.RequiresStatic,
		Implemented:     false,
	}
}

func (headersConfig) CheckSite(_ context.Context, _ *lint.SiteContext) error {
	// rc.Site.Pages holds every parsed page; read other files (CSS, robots.txt)
	// with fs.ReadFile(rc.Site.FS, path). Report with
	// rc.Report(lint.Diagnostic{File: path, Message: "..."}).
	return lint.ErrNotImplemented
}
