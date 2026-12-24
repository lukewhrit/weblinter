package bestpractices

import (
	"testing"

	"github.com/lukewhrit/weblinter/internal/lint/linttest"
)

func TestMixedContent(t *testing.T) {
	valid := []string{
		`<script src="https://cdn.example.com/a.js"></script><link rel="stylesheet" href="/a.css">`,
		`<a href="http://example.com/">plain HTTP links are navigation, not mixed content</a>`,
		`<link rel="canonical" href="http://example.com/"><link rel="alternate" href="http://example.com/feed.xml">`,
		`<img src="//cdn.example.com/a.png" srcset="a.png 1x, https://cdn.example.com/b.png 2x">`,
		`<form action="/search"></form>`,
		`<svg><image href="http://example.com/a.png"/></svg>`,
	}
	invalid := []struct {
		html string
		want int
	}{
		{`<script src="http://cdn.example.com/a.js"></script>`, 1},
		{`<link rel="stylesheet" href="HTTP://cdn.example.com/a.css"><link rel="icon" href="http://example.com/favicon.ico">`, 2},
		{`<img src="a.png" srcset="a.png 1x, http://cdn.example.com/b.png 2x">`, 1},
		{`<iframe src="http://example.com/embed"></iframe>`, 1},
		{`<video src="http://example.com/a.mp4" poster="http://example.com/a.jpg"><track src="http://example.com/a.vtt"></video>`, 3},
		{`<picture><source srcset="http://example.com/a.webp"><img src="a.jpg"></picture>`, 1},
		{`<form action="http://example.com/subscribe"></form>`, 1},
	}

	for _, html := range valid {
		if got := linttest.Run(t, mixedContent{}, linttest.Page(html), nil); len(got) != 0 {
			t.Errorf("valid: %q\ngot %d diagnostics: %+v", html, len(got), got)
		}
	}
	for _, tc := range invalid {
		if got := linttest.Run(t, mixedContent{}, linttest.Page(tc.html), nil); len(got) != tc.want {
			t.Errorf("invalid: %q\nwant %d diagnostics, got %d: %+v", tc.html, tc.want, len(got), got)
		}
	}
}
