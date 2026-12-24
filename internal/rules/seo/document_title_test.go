package seo

import (
	"testing"

	"github.com/lukewhrit/weblinter/internal/lint/linttest"
)

func TestDocumentTitle(t *testing.T) {
	valid := []string{
		`<title>Home</title>`,
		`<title>Home</title><body><svg><title>Icon</title></svg></body>`,
	}
	invalid := []string{
		`<p>no title</p>`,
		`<title>   </title>`,
		`<title>A</title><title>B</title>`,
		`<svg><title>Only an SVG title</title></svg>`,
	}
	for i, h := range valid {
		if got := linttest.Run(t, documentTitle{}, linttest.Page(h), nil); len(got) != 0 {
			t.Errorf("valid[%d] %s: got %+v", i, h, got)
		}
	}
	for i, h := range invalid {
		if got := linttest.Run(t, documentTitle{}, linttest.Page(h), nil); len(got) != 1 {
			t.Errorf("invalid[%d] %s: want 1 diagnostic, got %+v", i, h, got)
		}
	}
}
