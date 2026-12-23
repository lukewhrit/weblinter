package report_test

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/lukewhrit/weblinter/internal/lint"
	"github.com/lukewhrit/weblinter/internal/report"
)

var result = lint.Result{
	Root:      "dist",
	PageCount: 2,
	Diagnostics: []lint.Diagnostic{
		{RuleID: "seo/robots-txt", Severity: lint.SeverityWarn, Message: "no robots.txt"},
		{RuleID: "seo/document-title", Severity: lint.SeverityError, File: "blog/index.html", Line: 3, Message: "missing title, really: yes"},
	},
	NotImplemented: []string{"seo/canonical"},
}

func format(t *testing.T, name string) string {
	t.Helper()
	f, err := report.New(name, report.Options{Plain: true})
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	if err := f.Format(&buf, result); err != nil {
		t.Fatal(err)
	}
	return buf.String()
}

func TestStylish(t *testing.T) {
	out := format(t, "stylish")
	for _, want := range []string{"(site)", "blog/index.html", "1 enabled rule is not implemented yet and skipped: seo/canonical", "2 pages checked, 2 problems (1 error, 1 warning)"} {
		if !strings.Contains(out, want) {
			t.Errorf("output missing %q:\n%s", want, out)
		}
	}
}

func TestJSON(t *testing.T) {
	var got struct {
		ErrorCount  int `json:"errorCount"`
		Diagnostics []struct {
			Severity string `json:"severity"`
			File     string `json:"file"`
		} `json:"diagnostics"`
	}
	if err := json.Unmarshal([]byte(format(t, "json")), &got); err != nil {
		t.Fatal(err)
	}
	if got.ErrorCount != 1 || len(got.Diagnostics) != 2 || got.Diagnostics[1].Severity != "error" {
		t.Errorf("unexpected JSON: %+v", got)
	}
}

func TestGitHub(t *testing.T) {
	out := format(t, "github")
	want := "::error title=seo/document-title,file=dist/blog/index.html,line=3::missing title, really: yes\n"
	if !strings.Contains(out, want) {
		t.Errorf("missing annotation %q in:\n%s", want, out)
	}
	if !strings.Contains(out, "::warning title=seo/robots-txt::no robots.txt\n") {
		t.Errorf("missing site-level annotation in:\n%s", out)
	}
}

func TestUnknownFormat(t *testing.T) {
	if _, err := report.New("xml", report.Options{}); err == nil {
		t.Fatal("want error")
	}
}

// TestStylishStyled checks that the styled output adds symbols but drops
// colors when the writer is not a terminal.
func TestStylishStyled(t *testing.T) {
	var buf bytes.Buffer
	if err := (report.Stylish{}).Format(&buf, result); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	if strings.Contains(out, "\x1b[") {
		t.Errorf("non-terminal output has escape codes:\n%q", out)
	}
	for _, want := range []string{"✖ error", "▲ warn", "✖ 2 pages checked"} {
		if !strings.Contains(out, want) {
			t.Errorf("output missing %q:\n%s", want, out)
		}
	}
}

func TestStylishPlainHasNoSymbols(t *testing.T) {
	out := format(t, "stylish")
	if strings.ContainsAny(out, "✖▲✔○") {
		t.Errorf("plain output has symbols:\n%s", out)
	}
}
