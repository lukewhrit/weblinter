package seo

import (
	"strings"
	"testing"
	"testing/fstest"

	"github.com/lukewhrit/weblinter/internal/lint/linttest"
)

func TestCanonical(t *testing.T) {
	valid := []fstest.MapFS{
		linttest.Page(`<link rel="canonical" href="https://example.com/">`),
		linttest.Page(`<p>no canonical link, not required</p>`),
		{
			"index.html": page(`<link rel="canonical" href="https://example.com/">`),
			"a.html":     page(`<link rel="canonical" href="https://EXAMPLE.com/a">`),
		},
	}
	for i, s := range valid {
		if got := linttest.Run(t, canonical{}, s, nil); len(got) != 0 {
			t.Errorf("valid[%d]: got %+v", i, got)
		}
	}

	invalid := []struct {
		site fstest.MapFS
		want int
	}{
		{linttest.Page(`<link rel="canonical" href="/about">`), 1},
		{linttest.Page(`<link rel="canonical" href="">`), 1},
		{linttest.Page(`<link rel="canonical" href="ftp://example.com/">`), 1},
		{linttest.Page(`<link rel="canonical" href="https://a.com/"><link rel="canonical" href="https://a.com/x">`), 1},
		{fstest.MapFS{
			"index.html": page(`<link rel="canonical" href="https://example.com/">`),
			"a.html":     page(`<link rel="canonical" href="https://example.com/a">`),
			"b.html":     page(`<link rel="canonical" href="https://staging.example.com/b">`),
		}, 1},
	}
	for i, tc := range invalid {
		if got := linttest.Run(t, canonical{}, tc.site, nil); len(got) != tc.want {
			t.Errorf("invalid[%d]: want %d diagnostics, got %+v", i, tc.want, got)
		}
	}

	t.Run("host mismatch names the page", func(t *testing.T) {
		got := linttest.Run(t, canonical{}, invalid[4].site, nil)
		if len(got) != 1 || got[0].File != "b.html" || !strings.Contains(got[0].Message, "example.com") {
			t.Errorf("unexpected diagnostics %+v", got)
		}
	})

	t.Run("require", func(t *testing.T) {
		s := fstest.MapFS{
			"index.html": page(`<p>no canonical</p>`),
			"old.html":   page(`<meta http-equiv="refresh" content="0; url=/">`),
		}
		got := linttest.Run(t, canonical{}, s, map[string]any{"require": true})
		if len(got) != 1 || got[0].File != "index.html" {
			t.Errorf("want 1 diagnostic on index.html, got %+v", got)
		}
	})
}
