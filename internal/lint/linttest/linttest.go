// Package linttest runs a single rule against an in-memory site, so rule
// tests stay short. See internal/rules/performance/page_weight_test.go.
package linttest

import (
	"context"
	"testing"
	"testing/fstest"

	"github.com/lukewhrit/weblinter/internal/lint"
	"github.com/lukewhrit/weblinter/internal/site"
)

// Page returns a site containing a single index.html with the given markup.
func Page(html string) fstest.MapFS {
	return fstest.MapFS{"index.html": {Data: []byte(html)}}
}

// Run loads fsys as a site and runs rule against it at error severity with
// the given options (nil for none). It fails the test if the site cannot be
// loaded or the rule returns an error, and skips it if the rule returns
// lint.ErrNotImplemented.
func Run(t testing.TB, rule lint.Rule, fsys fstest.MapFS, opts map[string]any) []lint.Diagnostic {
	t.Helper()

	s, err := site.LoadFS(fsys)
	if err != nil {
		t.Fatalf("load site: %v", err)
	}
	s.Root = "testsite"

	res, err := lint.RunRules(context.Background(), s, []lint.Enabled{{
		Rule:   rule,
		Config: lint.RuleConfig{Severity: lint.SeverityError, Options: opts},
	}})
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if len(res.NotImplemented) > 0 {
		t.Skipf("%s is not implemented yet", rule.Meta().ID)
	}
	for id, err := range res.RuleErrors {
		t.Fatalf("rule %s failed: %v", id, err)
	}
	return res.Diagnostics
}

// RunErr is like Run but returns the rule's error instead of failing, for
// testing option validation.
func RunErr(t testing.TB, rule lint.Rule, fsys fstest.MapFS, opts map[string]any) error {
	t.Helper()

	s, err := site.LoadFS(fsys)
	if err != nil {
		t.Fatalf("load site: %v", err)
	}
	res, err := lint.RunRules(context.Background(), s, []lint.Enabled{{
		Rule:   rule,
		Config: lint.RuleConfig{Severity: lint.SeverityError, Options: opts},
	}})
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	return res.RuleErrors[rule.Meta().ID]
}
