package seo

import (
	"testing"

	"github.com/lukewhrit/weblinter/internal/lint/linttest"
)

func TestMetaDescription(t *testing.T) {
	valid := []string{
		`<meta name="description" content="A page about things.">`,
		`<meta name="Description" content="Case-insensitive name.">`,
		`<meta http-equiv="refresh" content="0; url=/new/">`,
	}
	invalid := []string{
		`<title>No description</title>`,
		`<meta name="description" content="  ">`,
		`<meta name="description">`,
		`<meta property="og:description" content="Open Graph is not the meta description">`,
	}
	for i, h := range valid {
		if got := linttest.Run(t, metaDescription{}, linttest.Page(h), nil); len(got) != 0 {
			t.Errorf("valid[%d] %s: got %+v", i, h, got)
		}
	}
	for i, h := range invalid {
		if got := linttest.Run(t, metaDescription{}, linttest.Page(h), nil); len(got) != 1 {
			t.Errorf("invalid[%d] %s: want 1 diagnostic, got %+v", i, h, got)
		}
	}
}
