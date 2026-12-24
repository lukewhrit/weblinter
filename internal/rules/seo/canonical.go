package seo

import (
	"context"
	"fmt"
	"net/url"
	"sort"
	"strings"

	"github.com/lukewhrit/weblinter/internal/dom"
	"github.com/lukewhrit/weblinter/internal/lint"
)

func init() { lint.Register(canonical{}) }

// canonical implements seo/canonical: Canonical links should be valid.
//
// For each page with <link rel=canonical>, flags more than one canonical
// link and an href that is not an absolute http(s) URL. Across the site,
// flags pages whose canonical host differs from the one most pages use,
// which usually means a staging or old domain leaked into the build.
//
// Options:
//   - require (boolean, default false): also report pages without a
//     canonical link (redirect stubs excepted).
type canonical struct{}

func (canonical) Meta() lint.Meta {
	return lint.Meta{
		ID:              "seo/canonical",
		Category:        lint.CategorySEO,
		Description:     "Canonical links should be valid",
		DocsURL:         lint.DocsURL("seo/canonical"),
		DefaultSeverity: lint.SeverityWarn,
		Requires:        lint.RequiresStatic,
		Implemented:     true,
	}
}

func (canonical) CheckSite(_ context.Context, rc *lint.SiteContext) error {
	require, err := rc.OptionBool("require", false)
	if err != nil {
		return err
	}

	type pageHost struct{ page, host, href string }
	var hosts []pageHost
	hostCount := map[string]int{}

	for _, p := range rc.Site.Pages {
		var hrefs []string
		for _, l := range dom.Elements(p.Doc, "link") {
			if dom.HasToken(l, "rel", "canonical") {
				hrefs = append(hrefs, dom.AttrVal(l, "href"))
			}
		}
		switch {
		case len(hrefs) == 0:
			if require && !dom.IsRedirect(p.Doc) {
				rc.Report(lint.Diagnostic{File: p.Path, Message: `page has no <link rel="canonical">`})
			}
			continue
		case len(hrefs) > 1:
			rc.Report(lint.Diagnostic{
				File:    p.Path,
				Message: fmt.Sprintf("page has %d canonical links; search engines may ignore all of them", len(hrefs)),
			})
			continue
		}

		href := hrefs[0]
		u, err := url.Parse(href)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
			rc.Report(lint.Diagnostic{
				File:     p.Path,
				Message:  "canonical link must be an absolute http(s) URL",
				Location: href,
			})
			continue
		}
		host := strings.ToLower(u.Host)
		hosts = append(hosts, pageHost{p.Path, host, href})
		hostCount[host]++
	}

	if len(hostCount) < 2 {
		return nil
	}
	main := mostCommon(hostCount)
	for _, h := range hosts {
		if h.host != main {
			rc.Report(lint.Diagnostic{
				File: h.page,
				Message: fmt.Sprintf("canonical link points at %s, but %d other pages use %s",
					h.host, hostCount[main], main),
				Location: h.href,
			})
		}
	}
	return nil
}

// mostCommon returns the key with the highest count; ties go to the
// alphabetically first key so results are deterministic.
func mostCommon(counts map[string]int) string {
	keys := make([]string, 0, len(counts))
	for k := range counts {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	best := keys[0]
	for _, k := range keys[1:] {
		if counts[k] > counts[best] {
			best = k
		}
	}
	return best
}
