package bestpractices

import (
	"strings"
	"testing"

	"github.com/lukewhrit/weblinter/internal/lint/linttest"
)

func TestCharset(t *testing.T) {
	padding := "<!-- " + strings.Repeat("x", 1100) + " -->"
	valid := []string{
		`<!doctype html><head><meta charset="utf-8"><title>x</title></head>`,
		`<head><meta charset=UTF-8></head>`,
		`<head><meta http-equiv="Content-Type" content="text/html; charset=utf-8"></head>`,
		"\xEF\xBB\xBF<!doctype html><title>BOM declares UTF-8</title>",
		`<head><meta charset="utf-8">` + padding + `</head>`,
	}
	invalid := []struct {
		html string
		msg  string // substring the message must contain
	}{
		{`<!doctype html><title>x</title>`, "does not declare"},
		{`<head><meta http-equiv="Content-Type" content="text/html"></head>`, "does not declare"},
		{`<head>` + padding + `<meta charset="utf-8"></head>`, "after the first 1024 bytes"},
		{`<head><meta charset="iso-8859-1"></head>`, "requires UTF-8"},
		{`<head><title>x</title></head><body><p>text</p><meta charset="utf-8"></body>`, "not in <head>"},
	}

	for _, html := range valid {
		if got := linttest.Run(t, charset{}, linttest.Page(html), nil); len(got) != 0 {
			t.Errorf("valid: %.80q\ngot %d diagnostics: %+v", html, len(got), got)
		}
	}
	for _, tc := range invalid {
		got := linttest.Run(t, charset{}, linttest.Page(tc.html), nil)
		if len(got) != 1 || !strings.Contains(got[0].Message, tc.msg) {
			t.Errorf("invalid: %.80q\nwant 1 diagnostic containing %q, got %+v", tc.html, tc.msg, got)
		}
	}
}
