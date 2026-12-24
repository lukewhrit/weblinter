package seo

import (
	"strings"
	"testing"
	"testing/fstest"

	"github.com/lukewhrit/weblinter/internal/lint/linttest"
)

func TestDuplicateTitles(t *testing.T) {
	valid := []fstest.MapFS{
		{"index.html": page(`<title>Home</title>`), "a.html": page(`<title>About</title>`)},
		{"index.html": page(`<p>untitled</p>`), "a.html": page(`<p>untitled</p>`)},
		{
			"index.html": page(`<title>Home</title>`),
			"old.html":   page(`<title>Home</title><meta http-equiv="refresh" content="0; url=/">`),
			"draft.html": page(`<title>Home</title><meta name="robots" content="noindex, nofollow">`),
		},
	}
	for i, s := range valid {
		if got := linttest.Run(t, duplicateTitles{}, s, nil); len(got) != 0 {
			t.Errorf("valid[%d]: got %+v", i, got)
		}
	}

	dup := fstest.MapFS{
		"index.html": page(`<title>My site</title>`),
		"a.html":     page(`<title>  My   site </title>`),
		"b.html":     page(`<title>My site</title>`),
		"c.html":     page(`<title>Unique</title>`),
	}
	got := linttest.Run(t, duplicateTitles{}, dup, nil)
	if len(got) != 3 {
		t.Fatalf("want 3 diagnostics, got %+v", got)
	}
	if got[0].File != "a.html" || !strings.Contains(got[0].Message, "b.html, index.html") {
		t.Errorf("unexpected diagnostic %+v", got[0])
	}

	if s := listPages([]string{"a", "b", "c", "d", "e"}); s != "a, b, c and 2 more pages" {
		t.Errorf("listPages = %q", s)
	}
}
