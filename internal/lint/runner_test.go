package lint_test

import (
	"context"
	"errors"
	"testing"
	"testing/fstest"

	"github.com/lukewhrit/weblinter/internal/lint"
	"github.com/lukewhrit/weblinter/internal/site"
)

// fakePage reports one diagnostic per page.
type fakePage struct{ err error }

func (fakePage) Meta() lint.Meta {
	return lint.Meta{ID: "quality/fake-page", Category: lint.CategoryQuality, Description: "x", Requires: lint.RequiresStatic}
}

func (f fakePage) Check(_ context.Context, rc *lint.PageContext) error {
	if f.err != nil {
		return f.err
	}
	rc.Report(lint.Diagnostic{Message: "page problem"})
	return nil
}

// fakeSite reports one site-level diagnostic.
type fakeSite struct{ err error }

func (fakeSite) Meta() lint.Meta {
	return lint.Meta{ID: "quality/fake-site", Category: lint.CategoryQuality, Description: "x", Requires: lint.RequiresStatic}
}

func (f fakeSite) CheckSite(_ context.Context, rc *lint.SiteContext) error {
	if f.err != nil {
		return f.err
	}
	rc.Report(lint.Diagnostic{Message: "site problem"})
	return nil
}

func loadSite(t *testing.T) *site.Site {
	t.Helper()
	s, err := site.LoadFS(fstest.MapFS{
		"a.html": {Data: []byte("<p>a</p>")},
		"b.html": {Data: []byte("<p>b</p>")},
	})
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestRunRules(t *testing.T) {
	s := loadSite(t)
	res, err := lint.RunRules(context.Background(), s, []lint.Enabled{
		{Rule: fakePage{}, Config: lint.RuleConfig{Severity: lint.SeverityWarn}},
		{Rule: fakeSite{}, Config: lint.RuleConfig{Severity: lint.SeverityError}},
	})
	if err != nil {
		t.Fatal(err)
	}

	want := []lint.Diagnostic{
		{RuleID: "quality/fake-site", Severity: lint.SeverityError, Message: "site problem"},
		{RuleID: "quality/fake-page", Severity: lint.SeverityWarn, File: "a.html", Message: "page problem"},
		{RuleID: "quality/fake-page", Severity: lint.SeverityWarn, File: "b.html", Message: "page problem"},
	}
	if len(res.Diagnostics) != len(want) {
		t.Fatalf("got %+v", res.Diagnostics)
	}
	for i := range want {
		if res.Diagnostics[i] != want[i] {
			t.Errorf("diagnostic %d = %+v, want %+v", i, res.Diagnostics[i], want[i])
		}
	}
	if res.ErrorCount() != 1 || res.WarningCount() != 2 || res.PageCount != 2 {
		t.Errorf("counts: errors=%d warnings=%d pages=%d", res.ErrorCount(), res.WarningCount(), res.PageCount)
	}
}

func TestRunRulesErrors(t *testing.T) {
	s := loadSite(t)
	boom := errors.New("boom")
	res, err := lint.RunRules(context.Background(), s, []lint.Enabled{
		{Rule: fakePage{err: lint.ErrNotImplemented}, Config: lint.RuleConfig{Severity: lint.SeverityError}},
		{Rule: fakeSite{err: boom}, Config: lint.RuleConfig{Severity: lint.SeverityError}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Diagnostics) != 0 {
		t.Errorf("want no diagnostics, got %+v", res.Diagnostics)
	}
	if len(res.NotImplemented) != 1 || res.NotImplemented[0] != "quality/fake-page" {
		t.Errorf("NotImplemented = %v", res.NotImplemented)
	}
	if !errors.Is(res.RuleErrors["quality/fake-site"], boom) {
		t.Errorf("RuleErrors = %v", res.RuleErrors)
	}
}

func TestRunUnknownRule(t *testing.T) {
	_, err := lint.Run(context.Background(), loadSite(t), map[string]lint.RuleConfig{
		"seo/does-not-exist": {Severity: lint.SeverityWarn},
	})
	if err == nil {
		t.Fatal("want error for unknown rule")
	}
}
